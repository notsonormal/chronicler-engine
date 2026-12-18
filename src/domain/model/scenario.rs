//! [DOC: docs/diataxis/reference/game_flow.md]

use serde::{Deserialize, Serialize};

use crate::domain::model::utils::scenario_defaults;

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq, Default)]
pub struct StartingScenario {
    pub id: String,
    pub name: String,
    pub description: String,
    #[serde(default = "scenario_defaults::default_starting_room")]
    pub starting_room_id: String,
    #[serde(default)]
    pub text: String,
    #[serde(default, rename = "characters")]
    pub characters_present: Vec<String>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub fired_triggers: Vec<String>,
    /// The key of the Objective that a Game of this Scenario starts at. Every earlier
    /// Objective counts as done.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub objective: Option<String>,
}
