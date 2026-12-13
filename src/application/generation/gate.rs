//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::HashMap;
use std::sync::atomic::{AtomicU64, Ordering};
use std::sync::{Arc, Mutex};

use crate::adapters::driven::storage::{Storage, Tx, TxToken};
use crate::application::errors::ApplicationError;
use crate::domain::model::character::CharacterCard;
use crate::domain::model::dock::{DockRecord, OptionsFailure};
use crate::domain::model::game::{GameSettingsSave, GameId, NewGame};
use crate::domain::model::agent::Kind;
use crate::domain::model::generation::{
    GenerationOrder, JobPlan, JobRequest, NewSwipe, PendingInput, PlanError, Place, StoryEnd,
};
use crate::domain::model::message::{Message, Swipe, SwipeAt};
use crate::domain::model::memory_entry::MemoryEntry;
use crate::domain::model::state::generation_status::{GenerationFailure, Record, Step};
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::tail::Tail;
use crate::error::EngineError;

#[derive(Debug, Clone, PartialEq)]
pub enum NotAccepted {
    /// The Game is busy: `409` "Still thinking...".
    StillThinking,
    /// The Message that the request names is no longer the last one: `409`.
    LastMessageChanged,
    /// The Game that the request names is no longer the active Game: `409`.
    GameChanged,
    /// The request itself is wrong: `400`, with the reason line.
    BadRequest(String),
    /// The request could not run: `500`, carrying the failure's own line. The accept wrote
    /// the Game's failure line from the same failure, so the answer and the status agree.
    Failed(GenerationFailure),
}

impl NotAccepted {
    pub fn line(&self) -> String {
        match self {
            Self::StillThinking => "Still thinking...".to_string(),
            Self::LastMessageChanged => {
                "The page showed a Message that is no longer the last one.".to_string()
            }
            Self::GameChanged => "The request named a Game that is no longer active.".to_string(),
            Self::BadRequest(line) => line.clone(),
            Self::Failed(failure) => failure.line(),
        }
    }
}

#[derive(Debug)]
pub enum JobFailure {
    /// The Game's Job entry no longer holds this Job's id: a stop or a reset
    /// ended the Job, so its late writes land nowhere.
    EntryMoved,
    /// The Job writes this line and ends.
    Line(GenerationFailure),
}

impl From<GenerationFailure> for JobFailure {
    fn from(failure: GenerationFailure) -> Self {
        Self::Line(failure)
    }
}

impl JobFailure {
    pub fn of_generation(self, kind: Kind) -> Self {
        match self {
            Self::Line(line) => Self::Line(line.of_generation(kind)),
            Self::EntryMoved => Self::EntryMoved,
        }
    }
}

#[derive(Debug, Clone, PartialEq)]
pub enum OptionsResult {
    /// The set the dock shows as pickable options.
    Offered(Vec<String>),
    /// The run wrote no set: the dock shows an Options failure with the reason, and the raw
    /// text behind its disclosure.
    Unavailable { reason: String, raw: String },
}

/// `save_state_update` consumes it, so a Swipe's state is written at most twice:
/// the pre-analysis state, then the analysed one.
#[derive(Debug, PartialEq, Eq)]
pub struct SavedText {
    at: SwipeAt,
}

impl SavedText {
    pub fn at(&self) -> SwipeAt {
        self.at
    }
}

struct JobEntry {
    id: u64,
    progress: JobProgress,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct AutoplayRunId(u64);

/// The Autoplay loop owns the budget rule.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct AutoplayProgress {
    pub done: u32,
    pub budget: u32,
}

impl AutoplayProgress {
    pub fn cycle(&self) -> u32 {
        self.done + 1
    }
}

enum Holder {
    /// One Job holds the Game; it ends when the Job does.
    Job(JobEntry),
    /// An Autoplay run holds the Game from its start to its end, also between two
    /// of its Jobs. `job` is the Job entry of the run's running Job.
    Autoplay {
        run: AutoplayRunId,
        progress: AutoplayProgress,
        job: Option<JobEntry>,
    },
}

impl Holder {
    fn job(&self) -> Option<&JobEntry> {
        match self {
            Self::Job(entry) => Some(entry),
            Self::Autoplay { job, .. } => job.as_ref(),
        }
    }

    fn job_mut(&mut self) -> Option<&mut JobEntry> {
        match self {
            Self::Job(entry) => Some(entry),
            Self::Autoplay { job, .. } => job.as_mut(),
        }
    }

    fn is_autoplay_run(&self, id: AutoplayRunId) -> bool {
        matches!(self, Self::Autoplay { run, .. } if *run == id)
    }

    fn busy(&self) -> Busy {
        match self {
            Self::Job(entry) => Busy::Job(entry.progress.clone()),
            Self::Autoplay { progress, job, .. } => Busy::Autoplay {
                progress: *progress,
                job: job.as_ref().map(|entry| entry.progress.clone()),
            },
        }
    }
}

type Holders = HashMap<GameId, Holder>;

struct BusyRegistry {
    busy: Mutex<Holders>,
}

impl BusyRegistry {
    fn new() -> Self {
        Self {
            busy: Mutex::new(HashMap::new()),
        }
    }

    /// `f` must not take the `ActiveGame` mutex: the lock order is in the doc of `ActiveGame`.
    /// The busy state is memory only, so its change bumps the revision here.
    fn hold<T>(&self, storage: &Arc<Storage>, f: impl FnOnce(&mut Holders, &TxOpener) -> T) -> T {
        let opener = TxOpener {
            storage: Arc::clone(storage),
            token: TxToken::new(),
        };
        let mut busy = self
            .busy
            .lock()
            .unwrap_or_else(|poisoned| poisoned.into_inner());
        let before = Self::busy_of_each(&busy);
        let result = f(&mut busy, &opener);
        if Self::busy_of_each(&busy) != before {
            storage.changes().bump();
        }
        result
    }

    fn busy_of_each(holders: &Holders) -> HashMap<GameId, Busy> {
        holders
            .iter()
            .map(|(game, holder)| (*game, holder.busy()))
            .collect()
    }
}

/// Only `BusyRegistry::hold` makes one, so every transaction of record writes opens
/// inside a hold.
struct TxOpener {
    storage: Arc<Storage>,
    token: TxToken,
}

impl TxOpener {
    fn open<T>(
        &self,
        game: GameId,
        f: impl FnOnce(&mut Tx<'_>) -> Result<T, EngineError>,
    ) -> Result<T, EngineError> {
        self.storage.transaction(game, self.token.clone(), f)
    }

    fn open_new_game<T>(
        &self,
        new: &NewGame,
        f: impl FnOnce(GameId, &mut Tx<'_>) -> Result<T, EngineError>,
    ) -> Result<T, EngineError> {
        self.storage
            .transaction_new_game(new, self.token.clone(), f)
    }
}

/// The in-flight generation of a running Job before its text is saved.
#[derive(Debug, Clone, PartialEq)]
pub struct PendingRow {
    pub kind: Kind,
    /// The typed Input of the generation: the one text known before the model answers.
    pub text: Option<String>,
}

/// What a running Job is doing, held in memory only: the registry drops it with the Job
/// entry, so a stop or the end of the Job clears it.
#[derive(Debug, Clone, PartialEq)]
pub struct JobProgress {
    pub step: Step,
    /// `None` once the text save landed, and during the Options run.
    pub pending: Option<PendingRow>,
}

impl JobProgress {
    fn of_plan(plan: &JobPlan) -> Self {
        Self {
            step: plan.first_step(),
            pending: plan.first.as_ref().map(|order| PendingRow {
                kind: order.kind(),
                text: plan.input.clone(),
            }),
        }
    }
}

#[derive(Debug, Clone, PartialEq)]
pub enum Busy {
    /// One Job holds the Game; it ends when the Job does.
    Job(JobProgress),
    /// An Autoplay run holds the Game. `job` is the progress of the run's Job, and `None`
    /// between two Jobs of the run.
    Autoplay {
        progress: AutoplayProgress,
        job: Option<JobProgress>,
    },
}

impl Busy {
    fn job(&self) -> Option<&JobProgress> {
        match self {
            Self::Job(job) => Some(job),
            Self::Autoplay { job, .. } => job.as_ref(),
        }
    }

    pub fn step(&self) -> Option<&Step> {
        self.job().map(|job| &job.step)
    }

    /// The story log shows the pending row as its last row until the text lands.
    pub fn pending_row(&self) -> Option<&PendingRow> {
        self.job().and_then(|job| job.pending.as_ref())
    }

    pub fn is_autoplay(&self) -> bool {
        matches!(self, Self::Autoplay { .. })
    }

    pub fn writes_story_memory(&self) -> bool {
        matches!(
            self.step(),
            Some(Step::WritingStoryMemory | Step::WritingAhead)
        )
    }

    /// An Autoplay run writes the story by itself. The write ahead runs after the Job's text
    /// is on screen, where an enabled control would only meet a busy refusal; the other steps
    /// of a plain Job leave the player in control (autoplay.md 41.18).
    pub fn story_is_view_only(&self) -> bool {
        self.is_autoplay() || self.writes_ahead()
    }

    pub fn writes_ahead(&self) -> bool {
        matches!(self.step(), Some(Step::WritingAhead))
    }
}

#[derive(Debug, Clone, PartialEq)]
pub enum Decision {
    /// The run goes on: this request becomes its next Job.
    Next(AutoplayProgress, JobRequest),
    /// The Autoplay run is over: the gate removes the holder.
    Finish(AutoplayProgress),
}

pub enum AutoplayAccept {
    /// The Job runs, and the holder keeps this progress.
    Accepted(AcceptedJob, AutoplayProgress),
    /// The loop decided to finish: the holder is gone.
    Finished(AutoplayProgress),
    /// The holder of the Game is gone or holds another run's id: a stop, a reset or
    /// a delete ended the run. Nothing is written.
    Ended,
    /// The failure line is written when the outcome is `Failed`. A plan error or a failed
    /// story read removed the holder; a refusal because the run's own Job is still in
    /// flight leaves it for `end_autoplay`.
    NotAccepted(NotAccepted),
}

pub struct AcceptedJob {
    pub writer: JobWriter,
    pub plan: JobPlan,
}

#[derive(Clone)]
pub struct GameWriter {
    storage: Arc<Storage>,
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

    fn hold<T>(&self, f: impl FnOnce(&mut Holders, &TxOpener) -> T) -> T {
        self.busy.hold(&self.storage, f)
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

    pub fn accept(&self, game: GameId, request: JobRequest) -> Result<AcceptedJob, NotAccepted> {
        self.hold(|holders, opener| {
            Self::require_idle(holders, game)?;
            let job_id = self.next_job_id();
            let story = self.story_end_or_not_accepted(game, opener)?;
            let (plan, progress) = self.plan_and_start(opener, game, story, &request)?;
            holders.insert(
                game,
                Holder::Job(JobEntry {
                    id: job_id,
                    progress,
                }),
            );
            Ok(self.accepted(game, job_id, plan))
        })
    }

    /// `decide` runs under the registry hold, so it must not call `GameWriter`.
    pub fn accept_for_autoplay(
        &self,
        game: GameId,
        run: AutoplayRunId,
        decide: impl FnOnce(&StoryEnd) -> Decision,
    ) -> AutoplayAccept {
        self.hold(|holders, opener| {
            let between_jobs = holders
                .get(&game)
                .filter(|holder| holder.is_autoplay_run(run))
                .map(|holder| holder.job().is_none());
            match between_jobs {
                None => return AutoplayAccept::Ended,
                // The loop asks for its next Job only after its last Job ended, so this is a
                // guard against a caller that breaks that order. It keeps the holder.
                Some(false) => return AutoplayAccept::NotAccepted(NotAccepted::StillThinking),
                Some(true) => {}
            }
            let accepted = self.accept_in_autoplay_hold(holders, opener, game, run, decide);
            if matches!(accepted, AutoplayAccept::NotAccepted(_)) {
                holders.remove(&game);
            }
            accepted
        })
    }

    fn accept_in_autoplay_hold(
        &self,
        holders: &mut Holders,
        opener: &TxOpener,
        game: GameId,
        run: AutoplayRunId,
        decide: impl FnOnce(&StoryEnd) -> Decision,
    ) -> AutoplayAccept {
        let job_id = self.next_job_id();
        let story = match self.story_end_or_not_accepted(game, opener) {
            Ok(story) => story,
            Err(not_accepted) => return AutoplayAccept::NotAccepted(not_accepted),
        };
        let (progress, request) = match decide(&story) {
            Decision::Finish(progress) => {
                holders.remove(&game);
                return AutoplayAccept::Finished(progress);
            }
            Decision::Next(progress, request) => (progress, request),
        };
        let (plan, job_progress) = match self.plan_and_start(opener, game, story, &request) {
            Ok(started) => started,
            Err(not_accepted) => return AutoplayAccept::NotAccepted(not_accepted),
        };
        holders.insert(
            game,
            Holder::Autoplay {
                run,
                progress,
                job: Some(JobEntry {
                    id: job_id,
                    progress: job_progress,
                }),
            },
        );
        AutoplayAccept::Accepted(self.accepted(game, job_id, plan), progress)
    }

    /// The caller inserts the entry only after this returns, so a refused accept leaves
    /// the Game idle.
    fn plan_and_start(
        &self,
        opener: &TxOpener,
        game: GameId,
        story: StoryEnd,
        request: &JobRequest,
    ) -> Result<(JobPlan, JobProgress), NotAccepted> {
        let plan = JobPlan::for_request(request, story).map_err(|plan_error| match plan_error {
            PlanError::BadRequest(line) => NotAccepted::BadRequest(line),
            PlanError::Missing(record) => self.missing(game, record, opener),
            PlanError::LastMessageChanged => NotAccepted::LastMessageChanged,
        })?;
        self.require_records(game, &plan, opener)?;
        let progress = JobProgress::of_plan(&plan);
        self.accept_in_tx(game, opener)?;
        Ok((plan, progress))
    }

    fn accepted(&self, game: GameId, job_id: u64, plan: JobPlan) -> AcceptedJob {
        AcceptedJob {
            writer: JobWriter {
                writer: self.clone(),
                game,
                id: job_id,
            },
            plan,
        }
    }

    pub fn reserve_for_autoplay(
        &self,
        game: GameId,
        progress: AutoplayProgress,
    ) -> Result<AutoplayRunId, NotAccepted> {
        let run = self.next_autoplay_run_id();
        self.hold(|holders, _opener| {
            Self::require_idle(holders, game)?;
            holders.insert(
                game,
                Holder::Autoplay {
                    run,
                    progress,
                    job: None,
                },
            );
            Ok(run)
        })
    }

    pub fn end_autoplay(&self, game: GameId, run: AutoplayRunId) {
        self.hold(|holders, _opener| {
            if holders
                .get(&game)
                .is_some_and(|holder| holder.is_autoplay_run(run))
            {
                holders.remove(&game);
            }
        });
    }

    pub fn save_game_settings(
        &self,
        game: GameId,
        save: &GameSettingsSave,
    ) -> Result<(), ApplicationError> {
        self.hold(|holders, opener| {
            if matches!(holders.get(&game), Some(Holder::Autoplay { .. })) {
                return Err(ApplicationError::NotAccepted(NotAccepted::StillThinking));
            }
            opener.open(game, |tx| tx.set_game_settings(save))?;
            Ok(())
        })
    }

    pub fn busy(&self, game: GameId) -> Option<Busy> {
        self.hold(|holders, _opener| holders.get(&game).map(Holder::busy))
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
            if last.last.id != message {
                return Err(NotAccepted::LastMessageChanged);
            }
            if index >= last.last.swipes.len() {
                return Err(NotAccepted::BadRequest(
                    "Swipe index out of bounds".to_string(),
                ));
            }
            let at = SwipeAt {
                message,
                swipe: index,
            };
            opener
                .open(game, |tx| {
                    tx.set_active_swipe(at)?;
                    Self::clear_failure_and_put_dock(tx, &DockRecord::default())
                })
                .map_err(|error| self.save_failed(game, &error, opener))
        })
    }

    pub fn edit(&self, game: GameId, message: u64, text: &str) -> Result<(), NotAccepted> {
        self.hold(|holders, opener| {
            Self::require_idle(holders, game)?;
            let at = match self.storage.stories().active_swipe(game, message) {
                Ok(Some(at)) => at,
                Ok(None) => return Err(NotAccepted::BadRequest("Message not found".to_string())),
                Err(error) => return Err(self.unreadable(game, Record::Message, &error, opener)),
            };
            opener
                .open(game, |tx| tx.set_swipe_text(at, text))
                .map_err(|error| self.save_failed(game, &error, opener))
        })
    }

    pub fn delete_last(&self, game: GameId, named: u64) -> Result<(), NotAccepted> {
        self.hold(|holders, opener| {
            Self::require_idle(holders, game)?;
            let tail = self.tail_or_not_accepted(game, opener)?;
            let last =
                tail.ok_or_else(|| NotAccepted::BadRequest("No message to delete".to_string()))?;
            if last.last.id != named {
                return Err(NotAccepted::LastMessageChanged);
            }
            if !last.can_delete() {
                return Err(NotAccepted::BadRequest(
                    "The story keeps its last message".to_string(),
                ));
            }
            opener
                .open(game, |tx| {
                    tx.delete_message(last.last.id)?;
                    Self::clear_failure_and_put_dock(tx, &DockRecord::default())
                })
                .map_err(|error| self.save_failed(game, &error, opener))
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

    fn require_records(
        &self,
        game: GameId,
        plan: &JobPlan,
        opener: &TxOpener,
    ) -> Result<(), NotAccepted> {
        let row = match self.storage.get_game(game.0) {
            Ok(Some(row)) => row,
            Ok(None) => return Err(self.missing(game, Record::Game, opener)),
            Err(error) => return Err(self.unreadable(game, Record::Game, &error, opener)),
        };
        if let Err(error) = self.storage.require_persona(&row.persona_key) {
            return Err(self.unreadable(game, Record::Persona, &error, opener));
        }

        let Some(order) = &plan.first else {
            return Ok(());
        };
        match self.storage.stories().swipe_state(game, order.start) {
            Ok(Some(_)) => Ok(()),
            Ok(None) => Err(self.missing(game, Record::StartState, opener)),
            Err(error) => Err(self.unreadable(game, Record::StartState, &error, opener)),
        }
    }

    fn story_end_or_not_accepted(
        &self,
        game: GameId,
        opener: &TxOpener,
    ) -> Result<StoryEnd, NotAccepted> {
        let tail = self.tail_or_not_accepted(game, opener)?;
        let has_text = self.story_has_text(game, opener)?;
        Ok(StoryEnd { tail, has_text })
    }

    fn clear_failure_and_put_dock(tx: &mut Tx<'_>, record: &DockRecord) -> Result<(), EngineError> {
        tx.set_game_failure(None)?;
        tx.put_dock(record)
    }

    fn accept_in_tx(&self, game: GameId, opener: &TxOpener) -> Result<(), NotAccepted> {
        opener
            .open(game, |tx| tx.set_game_failure(None))
            .map_err(|error| self.save_failed(game, &error, opener))
    }

    fn story_has_text(&self, game: GameId, opener: &TxOpener) -> Result<bool, NotAccepted> {
        self.storage
            .stories()
            .has_text(game)
            .map_err(|error| self.unreadable(game, Record::Story, &error, opener))
    }

    /// These reads run before the transaction opens, because the transaction holds the
    /// backend mutex.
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
            &persona.sheet.name,
            &characters,
        ))
    }
}

pub struct JobWriter {
    writer: GameWriter,
    game: GameId,
    id: u64,
}

impl JobWriter {
    pub fn game(&self) -> GameId {
        self.game
    }

    pub fn job_id(&self) -> u64 {
        self.id
    }

    fn hold<T>(
        &self,
        f: impl FnOnce(&mut JobEntry, &TxOpener) -> Result<T, JobFailure>,
    ) -> Result<T, JobFailure> {
        let (game, id) = (self.game, self.id);
        self.writer.hold(
            |holders, opener| match holders.get_mut(&game).and_then(Holder::job_mut) {
                Some(entry) if entry.id == id => f(entry, opener),
                _ => Err(JobFailure::EntryMoved),
            },
        )
    }

    fn in_tx<T>(
        opener: &TxOpener,
        game: GameId,
        f: impl FnOnce(&mut Tx<'_>) -> Result<T, EngineError>,
    ) -> Result<T, JobFailure> {
        opener
            .open(game, f)
            .map_err(|error| GenerationFailure::save_failed(&error).into())
    }

    /// The typed Input of the generation lands in the transaction of its text, so the
    /// story never holds a typed Input without its Narration. The hold ends the pending
    /// row with the save, so the story log shows the saved Messages in its place.
    pub fn save_text(
        &self,
        order: &GenerationOrder,
        narrated: NarratedText,
        start: &SwipeState,
        tail: &Tail,
    ) -> Result<SavedText, JobFailure> {
        self.hold(|entry, opener| {
            let empties_the_dock = order.kind().saves_a_narration();
            let NewSwipe {
                message_type,
                kind,
                swipe,
            } = order.write(narrated.text, start);
            let new = NewText {
                swipe: &swipe,
                memory_entries: &narrated.memory_entries,
                empties_the_dock,
            };
            let at = match order.place {
                Place::NewMessage => {
                    let message = Message::new(message_type, kind, swipe.clone());
                    self.write_new_message(narrated.input.as_ref(), &message, &new, opener)?
                }
                Place::NewSwipeOnLast => self.write_new_swipe(tail, &new, opener)?,
            };
            entry.progress.pending = None;
            Ok(SavedText { at })
        })
    }

    /// Each writer call saves on its own, so a stop during a later call keeps the entries
    /// of the calls before it, with no gap.
    pub fn save_memory_entries(
        &self,
        at: SwipeAt,
        entries: &[MemoryEntry],
    ) -> Result<(), JobFailure> {
        self.hold(|_entry, opener| {
            Self::in_tx(opener, self.game, |tx| {
                tx.insert_memory_entries(at, entries)
            })
        })
    }

    pub fn save_state_update(&self, saved: SavedText, state: SwipeState) -> Result<(), JobFailure> {
        self.hold(|_entry, opener| {
            opener
                .open(self.game, |tx| tx.set_swipe_state(saved.at, &state))
                .map_err(|error| GenerationFailure::contradiction(error.to_string()).into())
        })
    }

    pub fn save_failure(&self, failure: GenerationFailure) -> Result<(), JobFailure> {
        self.hold(|_entry, opener| {
            Self::in_tx(opener, self.game, |tx| tx.set_game_failure(Some(&failure)))
        })
    }

    /// A failed run keeps the offered set; after a Narration the text save has already
    /// emptied it.
    pub fn save_options(&self, result: OptionsResult) -> Result<(), JobFailure> {
        self.hold(|_entry, opener| match result {
            OptionsResult::Offered(offered) => Self::in_tx(opener, self.game, |tx| {
                tx.put_dock(&DockRecord {
                    offered,
                    failure: None,
                })
            }),
            OptionsResult::Unavailable { reason, raw } => Self::in_tx(opener, self.game, |tx| {
                tx.put_options_failure(&OptionsFailure { reason, raw })
            }),
        })
    }

    pub fn step(&self, step: Step) -> Result<(), JobFailure> {
        self.hold(|entry, _opener| {
            entry.progress.step = step;
            Ok(())
        })
    }

    pub fn start_generation(&self, kind: Kind, input: Option<&str>) -> Result<(), JobFailure> {
        self.hold(|entry, _opener| {
            entry.progress = JobProgress {
                step: kind.step(),
                pending: Some(PendingRow {
                    kind,
                    text: input.map(str::to_string),
                }),
            };
            Ok(())
        })
    }

    fn write_new_message(
        &self,
        input: Option<&PendingInput>,
        message: &Message,
        new: &NewText<'_>,
        opener: &TxOpener,
    ) -> Result<SwipeAt, JobFailure> {
        Self::in_tx(opener, self.game, |tx| {
            if let Some(input) = input {
                tx.insert_message_with_swipes(&input.message())?;
            }
            let at = SwipeAt {
                message: tx.insert_message(message)?,
                swipe: 0,
            };
            Self::write_swipe(tx, at, new)?;
            Ok(at)
        })
    }

    fn write_new_swipe(
        &self,
        tail: &Tail,
        new: &NewText<'_>,
        opener: &TxOpener,
    ) -> Result<SwipeAt, JobFailure> {
        let at = SwipeAt {
            message: tail.last.id,
            swipe: tail.last.swipes.len(),
        };
        Self::in_tx(opener, self.game, |tx| {
            Self::write_swipe(tx, at, new)?;
            tx.set_active_swipe(at)
        })?;
        Ok(at)
    }

    /// The memory entries of the writer before the narrator call land in the unit of
    /// their Swipe, so a failed text save loses both.
    fn write_swipe(tx: &mut Tx<'_>, at: SwipeAt, new: &NewText<'_>) -> Result<(), EngineError> {
        tx.insert_swipe(at, new.swipe)?;
        if !new.memory_entries.is_empty() {
            tx.insert_memory_entries(at, new.memory_entries)?;
        }
        if new.empties_the_dock {
            tx.put_dock(&DockRecord::default())?;
        }
        Ok(())
    }
}

/// The answer of a narrator call, with what lands in the transaction of its text.
pub struct NarratedText {
    pub text: String,
    /// The typed Input of the generation, saved as the Message before the new text.
    pub input: Option<PendingInput>,
    /// The entries of the story memory writer before the narrator call.
    pub memory_entries: Vec<MemoryEntry>,
}

struct NewText<'a> {
    swipe: &'a Swipe,
    memory_entries: &'a [MemoryEntry],
    empties_the_dock: bool,
}

impl Drop for JobWriter {
    fn drop(&mut self) {
        let (game, id) = (self.game, self.id);
        self.writer.hold(|holders, _opener| {
            let ours = holders
                .get(&game)
                .and_then(Holder::job)
                .is_some_and(|entry| entry.id == id);
            if !ours {
                return;
            }
            match holders.get_mut(&game) {
                Some(Holder::Autoplay { job, .. }) => *job = None,
                _ => {
                    holders.remove(&game);
                }
            }
        });
    }
}
