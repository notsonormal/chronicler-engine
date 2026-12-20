//! [DOC: docs/diataxis/reference/game_flow.md]

use serde::{Deserialize, Serialize};

/// One step of the story of a World. Each Objective names the Objectives it `needs` before it
/// becomes current, and the lore entries in `material` that load when it becomes current.
/// Exactly one of `done_when` and `done_by` ends it, except on a final Objective, which may
/// have neither because it ends the story.
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq, Eq)]
pub struct Objective {
    pub key: String,
    /// What the narrator sees while the Objective is current: pressure from the world and the
    /// Characters, never a task for the Persona.
    pub direction: String,
    /// A sentence in the past tense that the Objective call confirms or denies after a Narration.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub done_when: Option<String>,
    /// The key of a Trigger whose firing ends the Objective.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub done_by: Option<String>,
    /// Keys of Objectives that must be done or skipped before this Objective becomes current.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub needs: Vec<String>,
    /// Keys of lore entries loaded when this Objective becomes current.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub material: Vec<String>,
}

/// One Objective confirmed as done by an Objective check or a `done_by` Trigger.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct CompletedObjective {
    pub key: String,
    pub quote: Option<String>,
}

impl CompletedObjective {
    pub fn without_quote(key: impl Into<String>) -> Self {
        Self {
            key: key.into(),
            quote: None,
        }
    }
}

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct ObjectiveCheckResult {
    pub done: Vec<CompletedObjective>,
}
