//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::HashMap;
use std::sync::atomic::{AtomicU64, Ordering};
use std::sync::{Arc, Mutex};

use crate::adapters::driven::storage::{Storage, Tx, TxToken};
use crate::application::errors::{ApplicationError, MissingRecord};
use crate::domain::model::character::CharacterCard;
use crate::domain::model::dock::{DockRecord, OptionsFailure};
use crate::domain::model::game::{Game, GameId, GameSettings, GameSettingsSave, NewGame};
use crate::domain::model::agent::Kind;
pub use crate::domain::model::generation::PendingRow;
use crate::domain::model::generation::{
    DraftOrder, Generation, GenerationOrder, JobPlan, JobRequest, NewSwipe, PendingInput,
    PlanError, Place, StoryEnd,
};
use crate::domain::model::lorebook::LoreScanner;
use crate::domain::model::message::{Message, Swipe, SwipeAt};
use crate::domain::model::rewrite::{RewriteChat, UsedDraft};
use crate::domain::model::memory_entry::MemoryEntry;
use crate::domain::model::state::generation_status::{GenerationFailure, Record, Step};
use crate::domain::model::state::movement::RoomChoice;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::tail::Tail;
use crate::domain::model::template::TemplateVars;
use crate::error::EngineError;

#[derive(Debug, Clone, PartialEq)]
pub enum NotAccepted {
    /// The Game is busy: `409` "Still thinking...".
    StillThinking,
    /// The Message that the request names is no longer the last one: `409`.
    LastMessageChanged,
    /// The Game that the request names is no longer the active Game: `409`.
    GameChanged,
    /// A record that the request named does not exist: `400`.
    NotFound(MissingRecord),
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
            Self::NotFound(record) => record.to_string(),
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

#[derive(Debug, Clone, Copy)]
enum SwipeMemory<'a> {
    /// The entries that the writer before the narrator call wrote.
    Written(&'a [MemoryEntry]),
    /// The text is a used Draft. The Swipe takes the entries of the Swipe `from` that
    /// cover only the Messages before its own, as a Retry would have read them, and the
    /// Draft is marked used.
    OfUsedDraft { draft: u64, from: SwipeAt },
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
    writes_a_draft: bool,
}

impl JobEntry {
    fn of_plan(id: u64, plan: &JobPlan) -> Self {
        Self {
            id,
            progress: JobProgress::of_plan(plan),
            writes_a_draft: matches!(plan, JobPlan::Draft(_)),
        }
    }

    fn busy(&self) -> Busy {
        match self.writes_a_draft {
            true => Busy::Draft(self.progress.step.clone()),
            false => Busy::Job(self.progress.clone()),
        }
    }

    fn into_tail(self) -> TailEntry {
        TailEntry {
            id: self.id,
            step: self.progress.step,
            can_write_options: true,
        }
    }
}

struct TailEntry {
    id: u64,
    step: Step,
    can_write_options: bool,
}

impl TailEntry {
    fn busy(&self) -> Busy {
        Busy::Job(JobProgress {
            step: self.step.clone(),
            pending: None,
            send_free: true,
        })
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct AutoplayRunId(u64);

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

struct NonEmptyTail {
    older: Vec<TailEntry>,
    newest: TailEntry,
}

impl NonEmptyTail {
    fn from_vec(mut entries: Vec<TailEntry>) -> Option<Self> {
        let newest = entries.pop()?;
        Some(Self {
            older: entries,
            newest,
        })
    }

    fn into_vec(mut self) -> Vec<TailEntry> {
        self.older.push(self.newest);
        self.older
    }

    fn find_mut(&mut self, id: u64) -> Option<&mut TailEntry> {
        if self.newest.id == id {
            Some(&mut self.newest)
        } else {
            self.older.iter_mut().find(|entry| entry.id == id)
        }
    }

    fn contains(&self, id: u64) -> bool {
        self.newest.id == id || self.older.iter().any(|entry| entry.id == id)
    }

    fn retain_excluding(&mut self, id: u64) -> bool {
        if self.newest.id == id {
            let Some(previous) = self.older.pop() else {
                return false;
            };
            self.newest = previous;
        } else {
            self.older.retain(|entry| entry.id != id);
        }
        true
    }
}

enum JobHolder {
    /// An active Job owns the Game, possibly with older Jobs finishing in the tail.
    Active {
        entry: JobEntry,
        tail: Vec<TailEntry>,
    },
    /// No active Job remains, while at least one earlier Job still finishes in the tail.
    TailOnly(NonEmptyTail),
}

impl JobHolder {
    fn remove_job(&mut self, id: u64) -> bool {
        match self {
            Self::Active { entry, tail } if entry.id == id => {
                let Some(non_empty) = NonEmptyTail::from_vec(std::mem::take(tail)) else {
                    return true;
                };
                *self = Self::TailOnly(non_empty);
                false
            }
            Self::Active { tail, .. } => {
                tail.retain(|entry| entry.id != id);
                false
            }
            Self::TailOnly(tail) => !tail.retain_excluding(id),
        }
    }
}

enum Holder {
    /// Holds the Game for a plain Job, plus any earlier Jobs finishing post-Quantifier work.
    Job(JobHolder),
    /// An Autoplay run holds the Game from its start to its end, also between two
    /// of its Jobs. `job` is the Job entry of the run's running Job.
    Autoplay {
        run: AutoplayRunId,
        progress: AutoplayProgress,
        job: Option<JobEntry>,
    },
}

/// [TRIVIAL_ENUM]
enum JobSlotMut<'a> {
    Active(&'a mut JobEntry),
    Tail(&'a mut TailEntry),
}

impl Holder {
    fn active_job(&self) -> Option<&JobEntry> {
        match self {
            Self::Job(JobHolder::Active { entry, .. }) => Some(entry),
            Self::Job(JobHolder::TailOnly(_)) => None,
            Self::Autoplay { job, .. } => job.as_ref(),
        }
    }

    fn active_job_mut(&mut self) -> Option<&mut JobEntry> {
        match self {
            Self::Job(JobHolder::Active { entry, .. }) => Some(entry),
            Self::Job(JobHolder::TailOnly(_)) => None,
            Self::Autoplay { job, .. } => job.as_mut(),
        }
    }

    fn slot_mut(&mut self, id: u64) -> Option<JobSlotMut<'_>> {
        match self {
            Self::Job(JobHolder::Active { entry, tail }) => {
                if entry.id == id {
                    return Some(JobSlotMut::Active(entry));
                }
                tail.iter_mut()
                    .find(|entry| entry.id == id)
                    .map(JobSlotMut::Tail)
            }
            Self::Job(JobHolder::TailOnly(tail)) => tail.find_mut(id).map(JobSlotMut::Tail),
            Self::Autoplay { job, .. } => job
                .as_mut()
                .filter(|entry| entry.id == id)
                .map(JobSlotMut::Active),
        }
    }

    fn has_active_job(&self) -> bool {
        matches!(
            self,
            Self::Autoplay { .. } | Self::Job(JobHolder::Active { .. })
        )
    }

    fn is_autoplay_run(&self, id: AutoplayRunId) -> bool {
        matches!(self, Self::Autoplay { run, .. } if *run == id)
    }

    fn has_job(&self, id: u64) -> bool {
        match self {
            Self::Job(JobHolder::Active { entry, tail }) => {
                entry.id == id || tail.iter().any(|entry| entry.id == id)
            }
            Self::Job(JobHolder::TailOnly(tail)) => tail.contains(id),
            Self::Autoplay { job, .. } => job.as_ref().is_some_and(|entry| entry.id == id),
        }
    }

    fn locks_game_settings(&self) -> bool {
        self.busy().locks_game_settings()
    }

    fn busy(&self) -> Busy {
        match self {
            Self::Job(JobHolder::Active { entry, .. }) => entry.busy(),
            Self::Job(JobHolder::TailOnly(tail)) => tail.newest.busy(),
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

#[derive(Debug, Clone, PartialEq)]
pub struct JobProgress {
    pub step: Step,
    pub pending: Option<PendingRow>,
    pub send_free: bool,
}

impl JobProgress {
    fn of_plan(plan: &JobPlan) -> Self {
        let pending = match plan {
            JobPlan::Story(story) if story.draft.is_none() => story.input.clone(),
            JobPlan::Story(_) | JobPlan::Draft(_) => None,
        };
        Self {
            step: plan.first_step(),
            pending,
            send_free: false,
        }
    }
}

#[derive(Debug, Clone, PartialEq)]
pub enum Busy {
    /// One Job holds the Game; it ends when the Job does.
    Job(JobProgress),
    /// A Draft Job runs: the Rewrite panel shows that it waits for a Draft.
    Draft(Step),
    /// An Autoplay run holds the Game, with the progress of its current Job if one is running.
    Autoplay {
        progress: AutoplayProgress,
        job: Option<JobProgress>,
    },
}

impl Busy {
    pub fn step(&self) -> Option<&Step> {
        match self {
            Self::Job(job) => Some(&job.step),
            Self::Draft(step) => Some(step),
            Self::Autoplay { job, .. } => job.as_ref().map(|job| &job.step),
        }
    }

    pub fn pending_row(&self) -> Option<&PendingRow> {
        match self {
            Self::Job(job) => job.pending.as_ref(),
            Self::Draft(_) => None,
            Self::Autoplay { job, .. } => job.as_ref().and_then(|job| job.pending.as_ref()),
        }
    }

    pub fn is_autoplay(&self) -> bool {
        matches!(self, Self::Autoplay { .. })
    }

    pub fn is_send_free(&self) -> bool {
        matches!(self, Self::Job(job) if job.send_free)
    }

    pub fn locks_game_settings(&self) -> bool {
        !self.is_send_free()
    }

    pub fn writes_story_memory(&self) -> bool {
        matches!(
            self.step(),
            Some(Step::WritingStoryMemory | Step::WritingAhead)
        )
    }
}

#[derive(Debug, Clone, Default)]
pub struct BusySnapshot {
    games: HashMap<GameId, Busy>,
}

impl BusySnapshot {
    pub fn of(&self, game: Option<GameId>) -> Option<&Busy> {
        game.and_then(|game_id| self.games.get(&game_id))
    }

    pub fn is_busy(&self, game: Option<GameId>) -> bool {
        self.of(game).is_some()
    }

    pub fn is_send_locked(&self, game: Option<GameId>) -> bool {
        self.of(game).is_some_and(|busy| !busy.is_send_free())
    }

    pub fn autoplay_holds(&self, game_id: GameId) -> bool {
        self.games.get(&game_id).is_some_and(Busy::is_autoplay)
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
    Accepted(Box<AcceptedJob>, AutoplayProgress),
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

pub enum Status {
    /// A Job runs or an Autoplay run holds the Game.
    Busy(Busy),
    /// The Game holds a failure line.
    Failed(GenerationFailure),
    /// Nothing runs and no line stands.
    Idle,
}

pub struct ScreenSnapshot {
    pub busy: BusySnapshot,
    pub active_game: Option<Result<Option<Game>, ApplicationError>>,
    pub status: Result<Status, GenerationFailure>,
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

    fn next_job_id(&self) -> u64 {
        self.next_job_id
            .fetch_add(1, Ordering::SeqCst)
            .wrapping_add(1)
    }

    fn hold<T>(&self, f: impl FnOnce(&mut Holders, &TxOpener) -> T) -> T {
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

    fn allows_during_send_free(request: &JobRequest) -> bool {
        matches!(
            request,
            JobRequest::Action(_)
                | JobRequest::Guide(_)
                | JobRequest::Impersonate(_)
                | JobRequest::Options(_)
        )
    }

    fn check_accept_slot(
        holders: &Holders,
        game: GameId,
        request: &JobRequest,
    ) -> Result<(), NotAccepted> {
        match holders.get(&game) {
            None => Ok(()),
            Some(Holder::Job(job_holder))
                if Self::allows_during_send_free(request)
                    && match job_holder {
                        JobHolder::Active { entry, .. } => entry.progress.send_free,
                        JobHolder::TailOnly(_) => true,
                    } =>
            {
                Ok(())
            }
            Some(_) => Err(NotAccepted::StillThinking),
        }
    }

    pub fn accept(&self, game: GameId, request: JobRequest) -> Result<AcceptedJob, NotAccepted> {
        self.hold(|holders, opener| {
            Self::check_accept_slot(holders, game, &request)?;
            let job_id = self.next_job_id();
            let story = self.story_end_or_not_accepted(game, opener)?;
            let is_options = matches!(request, JobRequest::Options(_));
            let plan = self.plan_and_start(opener, game, story, request)?;
            let mut tail = match holders.remove(&game) {
                Some(Holder::Job(JobHolder::Active { entry, mut tail })) => {
                    tail.push(entry.into_tail());
                    tail
                }
                Some(Holder::Job(JobHolder::TailOnly(tail))) => tail.into_vec(),
                _ => Vec::new(),
            };
            if is_options {
                for entry in &mut tail {
                    entry.can_write_options = false;
                }
            }
            holders.insert(
                game,
                Holder::Job(JobHolder::Active {
                    entry: JobEntry::of_plan(job_id, &plan),
                    tail,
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
        decide: impl FnOnce(&StoryEnd, &[String]) -> Decision,
    ) -> AutoplayAccept {
        self.hold(|holders, opener| {
            let between_jobs = holders
                .get(&game)
                .filter(|holder| holder.is_autoplay_run(run))
                .map(|holder| holder.active_job().is_none());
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
        decide: impl FnOnce(&StoryEnd, &[String]) -> Decision,
    ) -> AutoplayAccept {
        let job_id = self.next_job_id();
        let story = match self.story_end_or_not_accepted(game, opener) {
            Ok(story) => story,
            Err(not_accepted) => return AutoplayAccept::NotAccepted(not_accepted),
        };
        let offered = match self.dock_of(game) {
            Ok(dock) => dock.offered,
            Err(error) => {
                return AutoplayAccept::NotAccepted(self.unreadable(
                    game,
                    Record::Story,
                    &error,
                    opener,
                ));
            }
        };
        let (progress, request) = match decide(&story, &offered) {
            Decision::Finish(progress) => {
                holders.remove(&game);
                return AutoplayAccept::Finished(progress);
            }
            Decision::Next(progress, request) => (progress, request),
        };
        let plan = match self.plan_and_start(opener, game, story, request) {
            Ok(plan) => plan,
            Err(not_accepted) => return AutoplayAccept::NotAccepted(not_accepted),
        };
        holders.insert(
            game,
            Holder::Autoplay {
                run,
                progress,
                job: Some(JobEntry::of_plan(job_id, &plan)),
            },
        );
        AutoplayAccept::Accepted(Box::new(self.accepted(game, job_id, plan)), progress)
    }

    fn plan_and_start(
        &self,
        opener: &TxOpener,
        game: GameId,
        story: StoryEnd,
        request: JobRequest,
    ) -> Result<JobPlan, NotAccepted> {
        let row = self.require_game_and_persona(game, opener)?;
        let request = request.with_user_placeholder_replaced(&row.persona_name);
        let plan = JobPlan::for_request(&request, story)
            .map_err(|plan_error| self.plan_refused(game, plan_error, opener))?;
        self.require_start_state(game, &plan, opener)?;
        self.accept_in_tx(game, &plan, opener)?;
        Ok(plan)
    }

    fn plan_refused(&self, game: GameId, plan_error: PlanError, opener: &TxOpener) -> NotAccepted {
        match plan_error {
            PlanError::BadRequest(line) => NotAccepted::BadRequest(line),
            PlanError::Missing(record) => self.missing(game, record, opener),
            PlanError::LastMessageChanged => NotAccepted::LastMessageChanged,
        }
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

    fn status_from_loaded(holder: Option<&Holder>, row: Option<&Game>) -> Status {
        if let Some(holder) = holder.filter(|holder| holder.has_active_job()) {
            return Status::Busy(holder.busy());
        }
        if let Some(failure) = row.and_then(|game| game.failure.as_ref()) {
            return Status::Failed(failure.clone());
        }
        match holder {
            Some(holder) => Status::Busy(holder.busy()),
            None => Status::Idle,
        }
    }

    pub fn status(&self, game: GameId) -> Result<Status, EngineError> {
        self.hold(|holders, _opener| {
            let holder = holders.get(&game);
            if let Some(active) = holder.filter(|holder| holder.has_active_job()) {
                return Ok(Status::Busy(active.busy()));
            }
            let row = self.storage.get_game(game.0)?;
            Ok(Self::status_from_loaded(holder, row.as_ref()))
        })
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

    pub fn busy(&self, game: GameId) -> Option<Busy> {
        self.hold(|holders, _opener| holders.get(&game).map(Holder::busy))
    }

    fn status_from_result(
        holder: Option<&Holder>,
        loaded: &Result<Option<Game>, EngineError>,
    ) -> Result<Status, GenerationFailure> {
        if let Some(active) = holder.filter(|holder| holder.has_active_job()) {
            return Ok(Status::Busy(active.busy()));
        }
        match loaded {
            Ok(game_row) => Ok(Self::status_from_loaded(holder, game_row.as_ref())),
            Err(error) => {
                tracing::error!("render_status_display: {error}");
                Err(GenerationFailure::unreadable(Record::Game, error))
            }
        }
    }

    pub fn screen_snapshot(&self, game: Option<GameId>) -> ScreenSnapshot {
        self.hold(|holders, _opener| {
            let busy = BusySnapshot {
                games: BusyRegistry::busy_of_each(holders),
            };
            let row = game.map(|game_id| self.storage.get_game(game_id.0));
            let status = match (game, row.as_ref()) {
                (Some(game_id), Some(loaded)) => {
                    Self::status_from_result(holders.get(&game_id), loaded)
                }
                _ => Ok(Status::Idle),
            };
            let active_game = row.map(|result| result.map_err(ApplicationError::from));
            ScreenSnapshot {
                busy,
                active_game,
                status,
            }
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

    pub fn show_draft(&self, game: GameId, message: u64, draft: u64) -> Result<(), NotAccepted> {
        self.hold(|holders, opener| {
            Self::require_idle(holders, game)?;
            let story = self.story_end_or_not_accepted(game, opener)?;
            let named_last = story
                .tail
                .as_ref()
                .is_some_and(|tail| tail.last.id == message);
            if !named_last {
                return Err(NotAccepted::LastMessageChanged);
            }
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
            if last.last.id != message {
                return Err(NotAccepted::LastMessageChanged);
            }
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

    fn require_game_and_persona(
        &self,
        game: GameId,
        opener: &TxOpener,
    ) -> Result<Game, NotAccepted> {
        let row = match self.storage.get_game(game.0) {
            Ok(Some(row)) => row,
            Ok(None) => return Err(self.missing(game, Record::Game, opener)),
            Err(error) => return Err(self.unreadable(game, Record::Game, &error, opener)),
        };
        if let Err(error) = self.storage.require_persona(&row.persona_key) {
            return Err(self.unreadable(game, Record::Persona, &error, opener));
        }
        Ok(row)
    }

    fn require_start_state(
        &self,
        game: GameId,
        plan: &JobPlan,
        opener: &TxOpener,
    ) -> Result<(), NotAccepted> {
        let Some(order) = plan.first_order() else {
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

    fn accept_in_tx(
        &self,
        game: GameId,
        plan: &JobPlan,
        opener: &TxOpener,
    ) -> Result<(), NotAccepted> {
        opener
            .open(game, |tx| {
                tx.set_game_failure(None)?;
                if let JobPlan::Draft(DraftOrder {
                    message,
                    request: Some(text),
                    ..
                }) = plan
                {
                    tx.add_rewrite_request(*message, text)?;
                }
                Ok(())
            })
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
            &persona.card.sheet.name,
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

    fn hold_active<T>(
        &self,
        f: impl FnOnce(&mut JobEntry, &TxOpener) -> Result<T, JobFailure>,
    ) -> Result<T, JobFailure> {
        let (game, id) = (self.game, self.id);
        self.writer.hold(|holders, opener| {
            match holders.get_mut(&game).and_then(Holder::active_job_mut) {
                Some(entry) if entry.id == id => f(entry, opener),
                _ => Err(JobFailure::EntryMoved),
            }
        })
    }

    fn hold_any<T>(
        &self,
        f: impl FnOnce(JobSlotMut<'_>, &TxOpener) -> Result<T, JobFailure>,
    ) -> Result<T, JobFailure> {
        let (game, id) = (self.game, self.id);
        self.writer.hold(|holders, opener| {
            match holders
                .get_mut(&game)
                .and_then(|holder| holder.slot_mut(id))
            {
                Some(slot) => f(slot, opener),
                None => Err(JobFailure::EntryMoved),
            }
        })
    }

    pub fn release_send(&self) -> Result<(), JobFailure> {
        let (game, id) = (self.game, self.id);
        self.writer
            .hold(|holders, _opener| match holders.get_mut(&game) {
                Some(Holder::Job(JobHolder::Active { entry, .. })) if entry.id == id => {
                    entry.progress.send_free = true;
                    Ok(())
                }
                Some(Holder::Autoplay {
                    job: Some(entry), ..
                }) if entry.id == id => Ok(()),
                _ => Err(JobFailure::EntryMoved),
            })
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

    pub fn save_text(
        &self,
        order: &GenerationOrder,
        narrated: NarratedText,
        start: &SwipeState,
        tail: &Tail,
    ) -> Result<SavedText, JobFailure> {
        let write = SaveWrite {
            order,
            text: narrated.text,
            start,
            scanner: &narrated.scanner,
        };
        self.save(
            write,
            narrated.input.as_ref(),
            tail,
            SwipeMemory::Written(&narrated.memory_entries),
        )
    }

    /// `order` must be a Retry of the rewritten Message.
    pub fn save_used_draft(
        &self,
        order: &GenerationOrder,
        draft: &UsedDraft,
        scanner: &LoreScanner,
        start: &SwipeState,
        tail: &Tail,
    ) -> Result<SavedText, JobFailure> {
        let write = SaveWrite {
            order,
            text: draft.text.clone(),
            start,
            scanner,
        };
        self.save(
            write,
            None,
            tail,
            SwipeMemory::OfUsedDraft {
                draft: draft.id,
                from: tail.current_at(),
            },
        )
    }

    fn save(
        &self,
        write: SaveWrite<'_>,
        input: Option<&PendingInput>,
        tail: &Tail,
        memory: SwipeMemory<'_>,
    ) -> Result<SavedText, JobFailure> {
        self.hold_active(|entry, opener| {
            let at = match write.order.place {
                Place::NewMessage => self.write_new_message(write, input, memory, opener)?,
                Place::NewSwipeOnLast => self.write_new_swipe(write, tail, memory, opener)?,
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
        self.hold_any(|_slot, opener| {
            let covered = self
                .writer
                .storage
                .stories()
                .memory_entries(self.game, None)
                .map_err(|error| JobFailure::Line(GenerationFailure::save_failed(&error)))?;
            let uncovered: Vec<MemoryEntry> = entries
                .iter()
                .filter(|entry| {
                    !covered
                        .entries()
                        .iter()
                        .any(|existing| existing.from <= entry.to && existing.to >= entry.from)
                })
                .cloned()
                .collect();
            if uncovered.is_empty() {
                return Ok(());
            }
            Self::in_tx(opener, self.game, |tx| {
                tx.insert_memory_entries(at, &uncovered)
            })
        })
    }

    pub fn save_draft(&self, message: u64, text: &str) -> Result<(), JobFailure> {
        self.hold_active(|_entry, opener| {
            Self::in_tx(opener, self.game, |tx| {
                tx.add_draft(message, text).map(|_| ())
            })
        })
    }

    pub fn save_state_update(&self, saved: SavedText, state: SwipeState) -> Result<(), JobFailure> {
        self.hold_active(|_entry, opener| {
            opener
                .open(self.game, |tx| tx.set_swipe_state(saved.at, &state))
                .map_err(|error| GenerationFailure::contradiction(error.to_string()).into())
        })
    }

    pub fn save_failure(&self, failure: GenerationFailure) -> Result<(), JobFailure> {
        self.hold_active(|_entry, opener| {
            Self::in_tx(opener, self.game, |tx| tx.set_game_failure(Some(&failure)))
        })
    }

    pub fn save_options(
        &self,
        target_at: SwipeAt,
        result: OptionsResult,
    ) -> Result<(), JobFailure> {
        self.hold_any(|slot, opener| {
            if matches!(slot, JobSlotMut::Tail(tail) if !tail.can_write_options) {
                return Ok(());
            }
            let current_at = self
                .writer
                .storage
                .stories()
                .tail(self.game)
                .map_err(|error| GenerationFailure::unreadable(Record::Story, &error))?
                .map(|tail| tail.current_at());
            if current_at != Some(target_at) {
                return Ok(());
            }
            match result {
                OptionsResult::Offered(offered) => Self::in_tx(opener, self.game, |tx| {
                    tx.put_dock(&DockRecord {
                        offered,
                        failure: None,
                    })
                }),
                OptionsResult::Unavailable { reason, raw } => {
                    Self::in_tx(opener, self.game, |tx| {
                        tx.put_options_failure(&OptionsFailure { reason, raw })
                    })
                }
            }
        })
    }

    pub fn step(&self, step: Step) -> Result<(), JobFailure> {
        self.hold_any(|slot, _opener| {
            match slot {
                JobSlotMut::Active(entry) => entry.progress.step = step,
                JobSlotMut::Tail(tail) => tail.step = step,
            }
            Ok(())
        })
    }

    pub fn start_generation(
        &self,
        kind: Kind,
        input: Option<&PendingRow>,
    ) -> Result<(), JobFailure> {
        self.hold_active(|entry, _opener| {
            entry.progress = JobProgress {
                step: kind.step(),
                pending: input.cloned(),
                send_free: entry.progress.send_free,
            };
            Ok(())
        })
    }

    fn write_new_message(
        &self,
        write: SaveWrite<'_>,
        input: Option<&PendingInput>,
        memory: SwipeMemory<'_>,
        opener: &TxOpener,
    ) -> Result<SwipeAt, JobFailure> {
        let SaveWrite {
            order,
            text,
            start,
            scanner,
        } = write;
        let empties_the_dock = order.kind().saves_a_narration();
        Self::in_tx(opener, self.game, |tx| {
            let mut swipe_start = start.clone();
            if let Some(input) = input {
                let mut input_message = input.message();
                let input_msg_id = tx.insert_message(&input_message)?;
                let input_swipe = &mut input_message.swipes[0];
                scanner.record_matches_at(
                    &input_swipe.text,
                    input_msg_id as i64,
                    &mut input_swipe.state.loaded_entries,
                );
                tx.insert_swipe(
                    SwipeAt {
                        message: input_msg_id,
                        swipe: 0,
                    },
                    input_swipe,
                )?;
                swipe_start = input_swipe.state.clone();
            }
            let NewSwipe {
                message_type,
                kind,
                swipe,
            } = Self::build_order_swipe(scanner, order, text, &swipe_start);
            let message = Message::new(message_type, kind, swipe.clone());
            let at = SwipeAt {
                message: tx.insert_message(&message)?,
                swipe: 0,
            };
            Self::write_scanned_swipe(tx, scanner, at, swipe, memory, empties_the_dock)?;
            Ok(at)
        })
    }

    fn write_new_swipe(
        &self,
        write: SaveWrite<'_>,
        tail: &Tail,
        memory: SwipeMemory<'_>,
        opener: &TxOpener,
    ) -> Result<SwipeAt, JobFailure> {
        let empties_the_dock = write.order.kind().saves_a_narration();
        let scanner = write.scanner;
        let NewSwipe { swipe, .. } =
            Self::build_order_swipe(scanner, write.order, write.text, write.start);
        let at = SwipeAt {
            message: tail.last.id,
            swipe: tail.last.swipes.len(),
        };
        Self::in_tx(opener, self.game, |tx| {
            Self::write_scanned_swipe(tx, scanner, at, swipe, memory, empties_the_dock)?;
            tx.set_active_swipe(at)
        })?;
        Ok(at)
    }

    fn build_order_swipe(
        scanner: &LoreScanner,
        order: &GenerationOrder,
        text: String,
        start: &SwipeState,
    ) -> NewSwipe {
        let mut swipe_start = start.clone();
        if let Some(dir) = Self::pre_narration_text(order) {
            scanner.record_matches_at(
                dir,
                order.start.message as i64,
                &mut swipe_start.loaded_entries,
            );
        }
        order.write(text, &swipe_start)
    }

    fn write_scanned_swipe(
        tx: &mut Tx<'_>,
        scanner: &LoreScanner,
        at: SwipeAt,
        mut swipe: Swipe,
        memory: SwipeMemory<'_>,
        empties_the_dock: bool,
    ) -> Result<(), EngineError> {
        scanner.record_matches_at(
            &swipe.text,
            at.message as i64,
            &mut swipe.state.loaded_entries,
        );
        let new = NewText {
            swipe: &swipe,
            memory,
            empties_the_dock,
        };
        Self::write_swipe(tx, at, &new)
    }

    fn pre_narration_text(order: &GenerationOrder) -> Option<&str> {
        match &order.generation {
            Generation::Narration { guide } => guide.as_deref(),
            Generation::Impersonate { direction } => direction.as_deref(),
            Generation::Event(_) | Generation::TypedInputDraft => None,
        }
    }

    fn write_swipe(tx: &mut Tx<'_>, at: SwipeAt, new: &NewText<'_>) -> Result<(), EngineError> {
        tx.insert_swipe(at, new.swipe)?;
        match new.memory {
            SwipeMemory::Written([]) => {}
            SwipeMemory::Written(entries) => tx.insert_memory_entries(at, entries)?,
            SwipeMemory::OfUsedDraft { draft, from } => {
                tx.copy_memory_entries(from, at, at.message)?;
                tx.mark_draft_used(draft)?;
            }
        }
        if new.empties_the_dock {
            tx.put_dock(&DockRecord::default())?;
        }
        Ok(())
    }
}

pub struct NarratedText {
    pub text: String,
    pub input: Option<PendingInput>,
    pub memory_entries: Vec<MemoryEntry>,
    pub scanner: LoreScanner,
}

struct SaveWrite<'a> {
    order: &'a GenerationOrder,
    text: String,
    start: &'a SwipeState,
    scanner: &'a LoreScanner,
}

struct NewText<'a> {
    swipe: &'a Swipe,
    memory: SwipeMemory<'a>,
    empties_the_dock: bool,
}

impl Drop for JobWriter {
    fn drop(&mut self) {
        let (game, id) = (self.game, self.id);
        self.writer
            .hold(|holders, _opener| match holders.get_mut(&game) {
                Some(Holder::Autoplay { job, .. }) => {
                    if job.as_ref().is_some_and(|entry| entry.id == id) {
                        *job = None;
                    }
                }
                Some(Holder::Job(job_holder)) => {
                    if job_holder.remove_job(id) {
                        holders.remove(&game);
                    }
                }
                None => {}
            });
    }
}
