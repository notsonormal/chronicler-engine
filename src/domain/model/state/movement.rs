//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::HashMap;
use serde::{Deserialize, Serialize};
use crate::domain::model::map::Room;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct MovementState {
    pub current_room_id: String,
    /// The stored key is `dynamic_rooms`, the name before the added Room.
    #[serde(rename = "dynamic_rooms")]
    pub added_rooms: HashMap<String, Room>,
}
