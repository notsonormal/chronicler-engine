//! [DOC: docs/diataxis/reference/game_flow.md]

use serde::{Deserialize, Serialize};

use crate::domain::model::objective::Objective;

/// How far a Swipe state has come through the Objectives of its World.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum ObjectiveProgress {
    /// The Objective with this key is current. `narrations` counts the Narrations since it
    /// became current.
    Current { key: String, narrations: u32 },
    /// The last Objective is done, so none is current.
    Done,
}

impl ObjectiveProgress {
    /// The progress of a new Game: the Objective that the Scenario names, else the first.
    /// A World without Objectives gives none.
    pub fn starting(objectives: &[Objective], named: Option<&str>) -> Option<Self> {
        let first = objectives.first()?;
        let key = match named {
            Some(named) if objectives.iter().any(|objective| objective.key == named) => named,
            Some(named) => {
                tracing::warn!(
                    objective_key = %named,
                    reason = "missing_objective",
                    "Scenario starts at an Objective that the World lacks; starting at the first"
                );
                &first.key
            }
            None => &first.key,
        };
        Some(Self::Current {
            key: key.to_string(),
            narrations: 0,
        })
    }

    /// `None` when none is current, or when the World lacks the key of the state.
    pub fn current<'a>(&self, objectives: &'a [Objective]) -> Option<&'a Objective> {
        match self {
            Self::Current { key, .. } => objectives.iter().find(|objective| &objective.key == key),
            Self::Done => None,
        }
    }

    /// The key of the current Objective, `None` when the last one is done.
    pub fn current_key(&self) -> Option<&str> {
        match self {
            Self::Current { key, .. } => Some(key),
            Self::Done => None,
        }
    }

    pub fn narrations(&self) -> Option<u32> {
        match self {
            Self::Current { narrations, .. } => Some(*narrations),
            Self::Done => None,
        }
    }

    pub fn count_narration(&mut self) {
        if let Self::Current { narrations, .. } = self {
            *narrations = narrations.saturating_add(1);
        }
    }

    /// The Objective that the move made current, or `None` when the last one is done or the
    /// World lacks the key of the state. The count starts again at 0.
    pub fn advance<'a>(&mut self, objectives: &'a [Objective]) -> Option<&'a Objective> {
        let Self::Current { key, .. } = &*self else {
            return None;
        };
        let position = objectives
            .iter()
            .position(|objective| &objective.key == key)?;
        match objectives.get(position + 1) {
            Some(next) => {
                *self = Self::Current {
                    key: next.key.clone(),
                    narrations: 0,
                };
                Some(next)
            }
            None => {
                *self = Self::Done;
                None
            }
        }
    }
}
