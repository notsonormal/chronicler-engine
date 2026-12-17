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

pub(super) struct NonEmptyTail {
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

    pub(super) fn into_vec(mut self) -> Vec<TailEntry> {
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

pub(super) enum JobHolder {
    /// An active Job owns the Game, possibly with older Jobs finishing in the tail.
    Active {
        entry: JobEntry,
        tail: Vec<TailEntry>,
    },
    /// No active Job remains, while at least one earlier Job still finishes in the tail.
    TailOnly(NonEmptyTail),
}

impl JobHolder {
    pub(super) fn remove_job(&mut self, id: u64) -> bool {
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

pub(super) enum Holder {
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
pub(super) enum JobSlotMut<'a> {
    Active(&'a mut JobEntry),
    Tail(&'a mut TailEntry),
}

impl Holder {
    pub(super) fn active_job(&self) -> Option<&JobEntry> {
        match self {
            Self::Job(JobHolder::Active { entry, .. }) => Some(entry),
            Self::Job(JobHolder::TailOnly(_)) => None,
            Self::Autoplay { job, .. } => job.as_ref(),
        }
    }

    pub(super) fn active_job_mut(&mut self) -> Option<&mut JobEntry> {
        match self {
            Self::Job(JobHolder::Active { entry, .. }) => Some(entry),
            Self::Job(JobHolder::TailOnly(_)) => None,
            Self::Autoplay { job, .. } => job.as_mut(),
        }
    }

    pub(super) fn slot_mut(&mut self, id: u64) -> Option<JobSlotMut<'_>> {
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

    pub(super) fn has_active_job(&self) -> bool {
        matches!(
            self,
            Self::Autoplay { .. } | Self::Job(JobHolder::Active { .. })
        )
    }

    pub(super) fn is_autoplay_run(&self, id: AutoplayRunId) -> bool {
        matches!(self, Self::Autoplay { run, .. } if *run == id)
    }

    pub(super) fn has_job(&self, id: u64) -> bool {
        match self {
            Self::Job(JobHolder::Active { entry, tail }) => {
                entry.id == id || tail.iter().any(|entry| entry.id == id)
            }
            Self::Job(JobHolder::TailOnly(tail)) => tail.contains(id),
            Self::Autoplay { job, .. } => job.as_ref().is_some_and(|entry| entry.id == id),
        }
    }

    pub(super) fn locks_game_settings(&self) -> bool {
        self.busy().locks_game_settings()
    }

    pub(super) fn busy(&self) -> Busy {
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

pub(super) type Holders = HashMap<GameId, Holder>;
