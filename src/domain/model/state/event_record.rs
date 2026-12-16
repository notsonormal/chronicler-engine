//! [DOC: docs/diataxis/reference/game_flow.md]

use serde::{Deserialize, Serialize};

/// The record of a fired Trigger. The Swipe state of the Swipe that fired it
/// holds it, and the event Narration is written from it.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct EventRecord {
    pub trigger_key: String,
    pub repeat: bool,
    /// The name the event header shows.
    pub header_name: String,
    /// The Trigger's narration direction, with the Persona name already in it.
    pub direction: String,
}
