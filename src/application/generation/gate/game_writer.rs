//! [DOC: docs/diataxis/reference/game_flow.md]

mod accept;
mod status;
mod story_edits;

use std::collections::HashMap;
use std::sync::atomic::{AtomicU64, Ordering};
use std::sync::Arc;

use crate::adapters::driven::storage::{Storage, Tx};
use crate::application::errors::{ApplicationError, MissingRecord};
use crate::application::generation::gate::holder::{AutoplayRunId, Holder, Holders};
use crate::application::generation::gate::accept_outcome::NotAccepted;
use crate::application::generation::gate::registry::{BusyRegistry, TxOpener};
use crate::domain::model::character::CharacterCard;
use crate::domain::model::dock::DockRecord;
use crate::domain::model::game::{Game, GameId, GameSettingsSave, NewGame};
use crate::domain::model::generation::{PlanError, StoryEnd};
use crate::domain::model::message::Message;
use crate::domain::model::rewrite::RewriteChat;
use crate::domain::model::state::generation_status::{GenerationFailure, Record};
use crate::domain::model::tail::Tail;
use crate::error::EngineError;

#[derive(Clone)]
pub struct GameWriter {
    pub(super) storage: Arc<Storage>,
    busy: Arc<BusyRegistry>,
    next_job_id: Arc<AtomicU64>,
    next_autoplay_run_id: Arc<AtomicU64>,
}

impl GameWriter {
    pub fn new(storage: Arc<Storage>) -> Self {
        Self {
            storage,
            busy: Arc::new(BusyRegistry::new()),
            next_job_id: Arc::new(AtomicU64::new(0)),
            next_autoplay_run_id: Arc::new(AtomicU64::new(0)),
        }
    }

    fn next_job_id(&self) -> u64 {
        self.next_job_id
            .fetch_add(1, Ordering::SeqCst)
            .wrapping_add(1)
    }

    pub(super) fn hold<T>(&self, f: impl FnOnce(&mut Holders, &TxOpener) -> T) -> T {
        self.busy.hold(&self.storage, f)
    }

    pub fn is_job_live(&self, game: GameId, job_id: u64) -> bool {
        self.hold(|holders, _| {
            holders
                .get(&game)
                .is_some_and(|holder| holder.has_job(job_id))
        })
    }

    pub fn record_if_job_live(
        &self,
        game: GameId,
        job_id: u64,
        save: impl FnOnce() -> Result<(), EngineError>,
    ) -> Result<(), EngineError> {
        self.hold(|holders, _| {
            if holders
                .get(&game)
                .is_some_and(|holder| holder.has_job(job_id))
            {
                save()
            } else {
                Ok(())
            }
        })
    }

    fn next_autoplay_run_id(&self) -> AutoplayRunId {
        AutoplayRunId(
            self.next_autoplay_run_id
                .fetch_add(1, Ordering::SeqCst)
                .wrapping_add(1),
        )
    }

    /// The busy refusal comes before any other check of the request.
    fn require_idle(holders: &Holders, game: GameId) -> Result<(), NotAccepted> {
        if holders.contains_key(&game) {
            return Err(NotAccepted::StillThinking);
        }
        Ok(())
    }

    fn plan_refused(&self, game: GameId, plan_error: PlanError, opener: &TxOpener) -> NotAccepted {
        match plan_error {
            PlanError::BadRequest(line) => NotAccepted::BadRequest(line),
            PlanError::Missing(record) => self.missing(game, record, opener),
            PlanError::LastMessage(refusal) => refusal.into(),
        }
    }

    pub fn save_game_settings(
        &self,
        game: GameId,
        save: &GameSettingsSave,
    ) -> Result<(), ApplicationError> {
        self.hold(|holders, opener| {
            if holders.get(&game).is_some_and(Holder::locks_game_settings) {
                return Err(ApplicationError::NotAccepted(NotAccepted::StillThinking));
            }
            let current = self
                .storage
                .get_game(game.0)?
                .ok_or_else(|| ApplicationError::not_found(MissingRecord::Game))?;
            self.check_presets(&current.settings, &save.settings)?;
            opener.open(game, |tx| tx.set_game_settings(save))?;
            Ok(())
        })
    }

    pub fn stop(&self, game: GameId) -> Result<(), EngineError> {
        self.hold(|holders, opener| {
            // The read goes before the remove, so a failed read leaves the Job running.
            let record = DockRecord {
                offered: self.dock_of(game)?.offered,
                failure: None,
            };
            holders.remove(&game);
            opener.open(game, |tx| Self::clear_failure_and_put_dock(tx, &record))
        })
    }

    pub fn create(&self, new: &NewGame) -> Result<GameId, EngineError> {
        let opening = self.opening_message(new)?;
        self.hold(|_holders, opener| self.create_in_tx(new, &opening, opener))
    }

    /// The create runs first, so a failed create leaves the old Game and its holder as they were.
    pub fn replace(&self, old: GameId, new: &NewGame) -> Result<GameId, EngineError> {
        let opening = self.opening_message(new)?;
        self.hold(|holders, opener| {
            let new_id = self.create_in_tx(new, &opening, opener)?;
            holders.remove(&old);
            opener.open(old, |tx| {
                tx.give_llm_messages_to(new_id)?;
                tx.delete_game()
            })?;
            Ok(new_id)
        })
    }

    pub fn delete(&self, game: GameId) -> Result<(), EngineError> {
        self.hold(|holders, opener| {
            holders.remove(&game);
            opener.open(game, |tx| tx.delete_game())
        })
    }

    fn create_in_tx(
        &self,
        new: &NewGame,
        opening: &Message,
        opener: &TxOpener,
    ) -> Result<GameId, EngineError> {
        opener.open_new_game(new, |game_id, tx| {
            tx.put_dock(&DockRecord::default())?;
            tx.insert_message_with_swipes(opening)?;
            Ok(game_id)
        })
    }

    fn dock_of(&self, game: GameId) -> Result<DockRecord, EngineError> {
        Ok(self.storage.docks().get(game)?.unwrap_or_default())
    }

    fn tail_or_not_accepted(
        &self,
        game: GameId,
        opener: &TxOpener,
    ) -> Result<Option<Tail>, NotAccepted> {
        self.storage
            .stories()
            .tail(game)
            .map_err(|error| self.unreadable(game, Record::Story, &error, opener))
    }

    fn game_or_not_accepted(&self, game: GameId, opener: &TxOpener) -> Result<Game, NotAccepted> {
        match self.storage.get_game(game.0) {
            Ok(Some(row)) => Ok(row),
            Ok(None) => Err(self.missing(game, Record::Game, opener)),
            Err(error) => Err(self.unreadable(game, Record::Game, &error, opener)),
        }
    }

    fn missing(&self, game: GameId, record: Record, opener: &TxOpener) -> NotAccepted {
        self.not_accepted_with_failure(game, GenerationFailure::missing(record), opener)
    }

    fn unreadable(
        &self,
        game: GameId,
        record: Record,
        error: &EngineError,
        opener: &TxOpener,
    ) -> NotAccepted {
        self.not_accepted_with_failure(game, GenerationFailure::unreadable(record, error), opener)
    }

    fn save_failed(&self, game: GameId, error: &EngineError, opener: &TxOpener) -> NotAccepted {
        self.not_accepted_with_failure(game, GenerationFailure::save_failed(error), opener)
    }

    fn not_accepted_with_failure(
        &self,
        game: GameId,
        failure: GenerationFailure,
        opener: &TxOpener,
    ) -> NotAccepted {
        if let Err(error) = opener.open(game, |tx| tx.set_game_failure(Some(&failure))) {
            tracing::error!("accept: writing the failure line failed: {error}");
        }
        NotAccepted::Failed(failure)
    }

    fn story_end_or_not_accepted(
        &self,
        game: GameId,
        opener: &TxOpener,
    ) -> Result<StoryEnd, NotAccepted> {
        let tail = self.tail_or_not_accepted(game, opener)?;
        let has_text = self.story_has_text(game, opener)?;
        let chat = match &tail {
            Some(tail) => self.chat_or_not_accepted(game, tail.last.id, opener)?,
            None => RewriteChat::default(),
        };
        Ok(StoryEnd {
            tail,
            has_text,
            chat,
        })
    }

    fn chat_or_not_accepted(
        &self,
        game: GameId,
        message: u64,
        opener: &TxOpener,
    ) -> Result<RewriteChat, NotAccepted> {
        self.storage
            .rewrite()
            .chat(game, message)
            .map(Option::unwrap_or_default)
            .map_err(|error| self.unreadable(game, Record::Story, &error, opener))
    }

    fn clear_failure_and_put_dock(tx: &mut Tx<'_>, record: &DockRecord) -> Result<(), EngineError> {
        tx.set_game_failure(None)?;
        tx.put_dock(record)
    }

    fn story_has_text(&self, game: GameId, opener: &TxOpener) -> Result<bool, NotAccepted> {
        self.storage
            .stories()
            .has_text(game)
            .map_err(|error| self.unreadable(game, Record::Story, &error, opener))
    }

    /// These reads run before the transaction opens, because the transaction holds the
    /// connection mutex.
    fn opening_message(&self, new: &NewGame) -> Result<Message, EngineError> {
        let world_with_map = self.storage.require_world(&new.world_key)?;
        let persona = self.storage.require_persona(&new.persona_key)?;
        let characters: HashMap<String, CharacterCard> = self
            .storage
            .list_characters(world_with_map.world_id)?
            .into_iter()
            .map(|card| (card.id.clone(), card))
            .collect();
        let world = &world_with_map.world_card;
        Ok(crate::domain::model::utils::opening::opening_message(
            world,
            &persona.card.sheet.name,
            &characters,
        ))
    }
}
