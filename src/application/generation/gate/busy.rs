//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::HashMap;

use crate::application::errors::ApplicationError;
use crate::application::generation::gate::holder::AutoplayProgress;
use crate::domain::model::game::{Game, GameId};
use crate::domain::model::generation::{JobPlan, PendingRow};
use crate::domain::model::state::generation_status::{GenerationFailure, Step};

#[derive(Debug, Clone, PartialEq)]
pub struct JobProgress {
    pub step: Step,
    pub pending: Option<PendingRow>,
    pub send_free: bool,
}

impl JobProgress {
    pub(super) fn of_plan(plan: &JobPlan) -> Self {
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
    pub(super) games: HashMap<GameId, Busy>,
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
