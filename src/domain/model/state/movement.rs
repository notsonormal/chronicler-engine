//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::HashMap;
use serde::{Deserialize, Serialize};
use crate::domain::model::map::Room;

pub const ROOM_NAME_MAX_CHARS: usize = 120;
pub const ROOM_DESCRIPTION_MAX_CHARS: usize = 2000;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct MovementState {
    pub current_room_id: String,
    /// The stored key is `dynamic_rooms`, the name before the added Room.
    #[serde(rename = "dynamic_rooms")]
    pub added_rooms: HashMap<String, Room>,
    /// Set when the player picks or creates the Room on this Swipe; Retry and Rewrite of
    /// the same Message inherit it onto their start state, and a Quantifier move or a new
    /// Message clears it.
    #[serde(default, skip_serializing_if = "std::ops::Not::not")]
    pub player_chosen_room: bool,
}

impl MovementState {
    pub fn at(room_id: impl Into<String>) -> Self {
        Self {
            current_room_id: room_id.into(),
            added_rooms: HashMap::new(),
            player_chosen_room: false,
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum RoomChoice {
    /// Switch to an existing World map Room or an added Room already in this Swipe state.
    Existing { room_id: String },
    /// Create a new added Room with a custom name and optional description.
    New { name: String, description: String },
}

/// The player-chosen Room carried from the active Swipe onto a Retry or Rewrite start state.
#[derive(Debug, Clone, PartialEq)]
pub struct ChosenRoom {
    pub room_id: String,
    pub added_room: Option<Room>,
}
