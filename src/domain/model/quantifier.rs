//! [DOC: docs/diataxis/reference/game_flow.md]

use crate::domain::model::character::CharacterCard;

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct QuantifierResult {
    pub present: Vec<String>,
    /// By id or name; a name that no Room has makes an added Room.
    pub destination: Option<String>,
    /// Read only when the destination matches no map Room and no added Room.
    pub new_room_description: Option<String>,
    /// Read only when the destination matches no map Room and no added Room.
    pub new_room_region: AddedRoomRegion,
}

/// The Region that the Quantifier gives an added Room.
#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub enum AddedRoomRegion {
    /// The answer did not say, or named a Region that the map does not have: the added Room
    /// joins the Region of the Room that the player leaves.
    #[default]
    OfTheCurrentRoom,
    /// The answer said the place lies outside every Region of the map.
    Outside,
    /// The id of a Region of the map.
    Named(String),
}

impl QuantifierResult {
    pub fn keeping_present(present: &[CharacterCard]) -> Self {
        Self {
            present: present
                .iter()
                .map(|character| character.id.clone())
                .collect(),
            destination: None,
            new_room_description: None,
            new_room_region: AddedRoomRegion::default(),
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum CharacterTransitionType {
    /// The Character was not among the Characters present and now is.
    Entered,
    /// The Character was among the Characters present and now is not.
    Left,
}

#[derive(Debug, Clone)]
pub struct CharacterTransition {
    pub character_id: String,
    pub event_type: CharacterTransitionType,
}

#[derive(Debug, Clone, Default)]
pub struct CharacterTransitions {
    pub events: Vec<CharacterTransition>,
}

impl CharacterTransitions {
    pub fn from_diff(previous_character_ids: &[String], current_character_ids: &[String]) -> Self {
        let previous_set: std::collections::HashSet<_> = previous_character_ids.iter().collect();
        let current_set: std::collections::HashSet<_> = current_character_ids.iter().collect();

        let mut events = Vec::new();

        for character_id in current_character_ids {
            if !previous_set.contains(character_id) {
                events.push(CharacterTransition {
                    character_id: character_id.clone(),
                    event_type: CharacterTransitionType::Entered,
                });
            }
        }
        for character_id in previous_character_ids {
            if !current_set.contains(character_id) {
                events.push(CharacterTransition {
                    character_id: character_id.clone(),
                    event_type: CharacterTransitionType::Left,
                });
            }
        }

        Self { events }
    }
}
