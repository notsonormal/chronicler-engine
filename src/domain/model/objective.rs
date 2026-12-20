//! [DOC: docs/diataxis/reference/game_flow.md]

use serde::{Deserialize, Serialize};

/// One step of the story of a World. A World has an ordered list of them, and one is current at
/// a time. Exactly one of `done_when` and `done_by` ends it, except on the last Objective,
/// which may have neither because it ends the story.
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq, Eq)]
pub struct Objective {
    pub key: String,
    /// What the narrator sees while the Objective is current: pressure from the world and the
    /// Characters, never a task for the Persona.
    pub direction: String,
    /// A sentence in the past tense that the Quantifier confirms or denies after a Narration.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub done_when: Option<String>,
    /// The key of a Trigger whose firing ends the Objective.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub done_by: Option<String>,
}
