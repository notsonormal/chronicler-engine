//! [DOC: docs/diataxis/reference/game_flow.md]

use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct EventRecord {
    pub trigger_key: String,
    pub repeat: bool,
    pub header_name: String,
    /// The Trigger's narration direction, with the Persona name already in it.
    pub direction: String,
}
