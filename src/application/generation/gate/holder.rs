//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::HashMap;

use crate::application::generation::gate::busy::{Busy, JobProgress};
use crate::domain::model::game::GameId;
use crate::domain::model::generation::JobPlan;
use crate::domain::model::state::generation_status::Step;

pub(super) struct JobEntry {
    pub(super) id: u64,
    pub(super) progress: JobProgress,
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

    pub(super) fn into_tail(self) -> TailEntry {
        TailEntry {
            id: self.id,
            step: self.progress.step,
            can_write_options: true,
        }
    }
}

pub(super) struct TailEntry {
    pub(super) id: u64,
    pub(super) step: Step,
    pub(super) can_write_options: bool,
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

/// What holds one Game: an Autoplay run (which holds the Game from its start to its end, also
/// between two of its Jobs), the active Job, and the earlier Jobs that finish post-Quantifier
/// work in the tail, oldest first.
///
/// Two states are never built, and every transition keeps them out:
/// - a run with a tail: a run starts on an idle Game and its Jobs never move into a tail;
/// - an empty holder: the transition that empties it takes it out of the registry in the same
///   hold (`Holder::end_job`).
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

    /// The new Job becomes the active one. A Job that was active moves into the tail, and an
    /// incoming Options Job stops every tail Job from writing Options. The caller has checked
    /// `send_is_free`, so no run holds the Game.
    pub(super) fn accept_job(
        holders: &mut Holders,
        game: GameId,
        entry: JobEntry,
        is_options: bool,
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
        if is_options {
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

    /// Removes the Job `id` and, when that leaves nothing holding the Game, the holder. A run
    /// keeps the holder between its Jobs.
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

    pub(super) fn has_running_job(&self) -> bool {
        self.active.is_some()
    }

    pub(super) fn is_autoplay_run(&self, id: AutoplayRunId) -> bool {
        self.run.as_ref().is_some_and(|run| run.id == id)
    }

    pub(super) fn has_job(&self, id: u64) -> bool {
        self.active.as_ref().is_some_and(|entry| entry.id == id)
            || self.tail.iter().any(|entry| entry.id == id)
    }

    /// Whether a new Job of a kind that Send's release allows can take over the Game.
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

    /// Frees Send for the active Job `id`. A Job of a run never frees it: the run holds the
    /// Game. Returns whether `id` is the active Job.
    pub(super) fn release_send(&mut self, id: u64) -> bool {
        let is_active = self.active.as_ref().is_some_and(|entry| entry.id == id);
        if is_active && self.run.is_none() {
            if let Some(entry) = self.active.as_mut() {
                entry.progress.send_free = true;
            }
        }
        is_active
    }

    /// Sets the step of the Job `id`, active or in the tail. Returns whether `id` holds the Game.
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

    /// A Job that is not in the tail may write Options.
    pub(super) fn job_may_write_options(&self, id: u64) -> bool {
        self.tail
            .iter()
            .find(|entry| entry.id == id)
            .is_none_or(|entry| entry.can_write_options)
    }

    pub(super) fn locks_game_settings(&self) -> bool {
        self.busy().is_some_and(|busy| busy.locks_game_settings())
    }

    /// The busy state while a run or an active Job holds the Game, and `None` while only
    /// tail Jobs finish.
    pub(super) fn active_busy(&self) -> Option<Busy> {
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
