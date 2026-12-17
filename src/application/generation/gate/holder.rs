//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::HashMap;

use crate::application::generation::gate::busy::{Busy, JobProgress};
use crate::domain::model::game::GameId;
use crate::domain::model::generation::{JobPlan, PendingRow};
use crate::domain::model::state::generation_status::Step;

pub(super) struct JobEntry {
    id: u64,
    progress: JobProgress,
    writes_a_draft: bool,
}

impl JobEntry {
    pub(super) fn of_plan(id: u64, plan: &JobPlan) -> Self {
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

    pub(super) fn clear_pending(&mut self) {
        self.progress.pending = None;
    }

    /// Send stays free or held as it was.
    pub(super) fn start_generation(&mut self, step: Step, pending: Option<PendingRow>) {
        self.progress = JobProgress {
            step,
            pending,
            send_free: self.progress.send_free,
        };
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
pub struct AutoplayRunId(pub(super) u64);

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

struct RunHold {
    id: AutoplayRunId,
    progress: AutoplayProgress,
}

/// `tail` runs oldest first, so its last entry is the newest. Two states are never built, and
/// every transition keeps them out:
/// - a run with a tail: a run starts on an idle Game and its Jobs never move into a tail;
/// - an empty holder: `end_job` removes the holder in the same hold that empties it.
pub(super) struct Holder {
    run: Option<RunHold>,
    active: Option<JobEntry>,
    tail: Vec<TailEntry>,
}

pub(super) type Holders = HashMap<GameId, Holder>;

impl Holder {
    pub(super) fn of_run(
        run: AutoplayRunId,
        progress: AutoplayProgress,
        job: Option<JobEntry>,
    ) -> Self {
        Self {
            run: Some(RunHold { id: run, progress }),
            active: job,
            tail: Vec::new(),
        }
    }

    /// The caller has checked `send_is_free`, so no run holds the Game.
    pub(super) fn accept_job(
        holders: &mut Holders,
        game: GameId,
        entry: JobEntry,
        fences_tail_options: bool,
    ) {
        let mut tail = match holders.remove(&game) {
            Some(previous) => {
                debug_assert!(previous.run.is_none());
                let mut tail = previous.tail;
                tail.extend(previous.active.map(JobEntry::into_tail));
                tail
            }
            None => Vec::new(),
        };
        if fences_tail_options {
            for earlier in &mut tail {
                earlier.can_write_options = false;
            }
        }
        holders.insert(
            game,
            Self {
                run: None,
                active: Some(entry),
                tail,
            },
        );
    }

    /// A run keeps the holder between its Jobs.
    pub(super) fn end_job(holders: &mut Holders, game: GameId, id: u64) {
        let Some(holder) = holders.get_mut(&game) else {
            return;
        };
        if holder.active.as_ref().is_some_and(|entry| entry.id == id) {
            holder.active = None;
        } else {
            holder.tail.retain(|entry| entry.id != id);
        }
        if holder.is_free() {
            holders.remove(&game);
        }
    }

    fn is_free(&self) -> bool {
        self.run.is_none() && self.active.is_none() && self.tail.is_empty()
    }

    pub(super) fn has_active_job(&self) -> bool {
        self.active.is_some()
    }

    pub(super) fn is_autoplay_run(&self, id: AutoplayRunId) -> bool {
        self.run.as_ref().is_some_and(|run| run.id == id)
    }

    pub(super) fn has_job(&self, id: u64) -> bool {
        self.active.as_ref().is_some_and(|entry| entry.id == id)
            || self.tail.iter().any(|entry| entry.id == id)
    }

    pub(super) fn send_is_free(&self) -> bool {
        self.run.is_none()
            && self
                .active
                .as_ref()
                .is_none_or(|entry| entry.progress.send_free)
    }

    pub(super) fn active_job_mut(&mut self, id: u64) -> Option<&mut JobEntry> {
        self.active.as_mut().filter(|entry| entry.id == id)
    }

    /// A Job of a run never frees Send: the run holds the Game. Returns whether `id` is the
    /// active Job.
    pub(super) fn release_send(&mut self, id: u64) -> bool {
        match self.active.as_mut().filter(|entry| entry.id == id) {
            Some(entry) => {
                if self.run.is_none() {
                    entry.progress.send_free = true;
                }
                true
            }
            None => false,
        }
    }

    /// Returns whether `id` is the active Job or in the tail.
    pub(super) fn set_step(&mut self, id: u64, step: Step) -> bool {
        if let Some(entry) = self.active_job_mut(id) {
            entry.progress.step = step;
            return true;
        }
        match self.tail.iter_mut().find(|entry| entry.id == id) {
            Some(entry) => {
                entry.step = step;
                true
            }
            None => false,
        }
    }

    pub(super) fn job_may_write_options(&self, id: u64) -> bool {
        self.tail
            .iter()
            .find(|entry| entry.id == id)
            .is_none_or(|entry| entry.can_write_options)
    }

    pub(super) fn locks_game_settings(&self) -> bool {
        self.busy().is_some_and(|busy| busy.locks_game_settings())
    }

    /// `None` while only tail Jobs finish. A run between two Jobs still gives `Some`.
    pub(super) fn busy_unless_tail_only(&self) -> Option<Busy> {
        match (&self.run, &self.active) {
            (None, None) => None,
            _ => self.busy(),
        }
    }

    /// `None` only for a holder with nothing in it, which the registry never keeps.
    pub(super) fn busy(&self) -> Option<Busy> {
        if let Some(run) = &self.run {
            return Some(Busy::Autoplay {
                progress: run.progress,
                job: self.active.as_ref().map(|entry| entry.progress.clone()),
            });
        }
        match &self.active {
            Some(entry) => Some(entry.busy()),
            None => self.tail.last().map(TailEntry::busy),
        }
    }
}
