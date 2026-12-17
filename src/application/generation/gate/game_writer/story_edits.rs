//! [DOC: docs/diataxis/reference/game_flow.md]

use crate::application::errors::{ApplicationError, MissingRecord};
use crate::application::generation::gate::game_writer::GameWriter;
use crate::application::generation::gate::accept_outcome::NotAccepted;
use crate::domain::model::dock::DockRecord;
use crate::domain::model::game::{GameId, GameSettings};
use crate::domain::model::state::generation_status::Record;
use crate::domain::model::state::movement::RoomChoice;
use crate::domain::model::tail::Tail;
use crate::domain::model::template::TemplateVars;

impl GameWriter {
    /// Unchanged preset ids skip validation under the same Mode so stale or deleted presets still save.
    pub(crate) fn check_presets(
        &self,
        base: &GameSettings,
        chosen: &GameSettings,
    ) -> Result<(), ApplicationError> {
        let mode = chosen.narrator_mode;
        let mode_changed = mode != base.narrator_mode;
        for ((_, new_id), (_, base_id)) in
            chosen.presets.slots().into_iter().zip(base.presets.slots())
        {
            if new_id == base_id && !mode_changed {
                continue;
            }
            let preset = self.storage.get_preset(new_id)?.ok_or_else(|| {
                ApplicationError::not_found(MissingRecord::Preset(Some(new_id.to_string())))
            })?;
            if !preset.allows(mode) {
                return Err(ApplicationError::invalid(format!(
                    "Preset not allowed for {} mode: {}",
                    mode.as_str(),
                    preset.name
                )));
            }
        }
        Ok(())
    }

    pub fn switch_swipe(
        &self,
        game: GameId,
        message: u64,
        index: usize,
    ) -> Result<(), NotAccepted> {
        self.hold(|holders, opener| {
            Self::require_idle(holders, game)?;
            let tail = self.tail_or_not_accepted(game, opener)?;
            let last =
                tail.ok_or_else(|| NotAccepted::BadRequest("No message to switch".to_string()))?;
            let at = last.accept_switch(message, index)?;
            opener
                .open(game, |tx| {
                    tx.set_active_swipe(at)?;
                    Self::clear_failure_and_put_dock(tx, &DockRecord::default())
                })
                .map_err(|error| self.save_failed(game, &error, opener))
        })
    }

    pub fn show_draft(&self, game: GameId, message: u64, draft: u64) -> Result<(), NotAccepted> {
        self.hold(|holders, opener| {
            Self::require_idle(holders, game)?;
            let story = self.story_end_or_not_accepted(game, opener)?;
            Tail::of_last_named(story.tail.as_ref(), message)?;
            story
                .chat
                .check_show(draft)
                .map_err(|refusal| self.plan_refused(game, refusal.into(), opener))?;
            opener
                .open(game, |tx| tx.show_draft(draft))
                .map_err(|error| self.save_failed(game, &error, opener))
        })
    }

    pub fn edit(&self, game: GameId, message: u64, text: &str) -> Result<(), NotAccepted> {
        self.hold(|holders, opener| {
            Self::require_idle(holders, game)?;
            let at = match self.storage.stories().active_swipe(game, message) {
                Ok(Some(at)) => at,
                Ok(None) => return Err(NotAccepted::NotFound(MissingRecord::Message)),
                Err(error) => return Err(self.unreadable(game, Record::Message, &error, opener)),
            };
            let row = match self.storage.get_game(game.0) {
                Ok(Some(row)) => row,
                Ok(None) => return Err(self.missing(game, Record::Game, opener)),
                Err(error) => return Err(self.unreadable(game, Record::Game, &error, opener)),
            };
            let text = TemplateVars::replace_user_placeholder(text, &row.persona_name);
            opener
                .open(game, |tx| tx.set_swipe_text(at, &text))
                .map_err(|error| self.save_failed(game, &error, opener))
        })
    }

    pub fn set_room(
        &self,
        game: GameId,
        message: u64,
        choice: RoomChoice,
    ) -> Result<(), NotAccepted> {
        self.hold(|holders, opener| {
            Self::require_idle(holders, game)?;
            let tail = self.tail_or_not_accepted(game, opener)?;
            let last = tail.ok_or_else(|| {
                NotAccepted::BadRequest("No message to change the Room on".to_string())
            })?;
            last.require_named(message)?;
            let row = match self.storage.get_game(game.0) {
                Ok(Some(row)) => row,
                Ok(None) => return Err(self.missing(game, Record::Game, opener)),
                Err(error) => return Err(self.unreadable(game, Record::Game, &error, opener)),
            };
            let world = match self.storage.require_world(&row.world_key) {
                Ok(world) => world,
                Err(error) => return Err(self.unreadable(game, Record::World, &error, opener)),
            };
            let mut state = last
                .current_state()
                .cloned()
                .ok_or_else(|| self.missing(game, Record::CurrentState, opener))?;
            state
                .apply_room_choice(&world.map, choice)
                .map_err(NotAccepted::BadRequest)?;
            let at = last.current_at();
            opener
                .open(game, |tx| tx.set_swipe_state(at, &state))
                .map_err(|error| self.save_failed(game, &error, opener))
        })
    }

    pub fn delete_last(&self, game: GameId, named: u64) -> Result<(), NotAccepted> {
        self.hold(|holders, opener| {
            Self::require_idle(holders, game)?;
            let tail = self.tail_or_not_accepted(game, opener)?;
            let last =
                tail.ok_or_else(|| NotAccepted::BadRequest("No message to delete".to_string()))?;
            last.accept_delete(named)?;
            opener
                .open(game, |tx| {
                    tx.delete_message(last.last.id)?;
                    Self::clear_failure_and_put_dock(tx, &DockRecord::default())
                })
                .map_err(|error| self.save_failed(game, &error, opener))
        })
    }
}
