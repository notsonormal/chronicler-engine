//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::HashMap;

use serde::{Deserialize, Serialize};

use crate::domain::model::character::CharacterCard;
use crate::domain::model::map::{MapDef, Room};
use crate::domain::model::scenario::StartingScenario;
use crate::domain::model::trigger::Encounters;
use super::movement::{
    ChosenRoom, MovementState, RoomChoice, ROOM_DESCRIPTION_MAX_CHARS, ROOM_NAME_MAX_CHARS,
};
use super::scene_state::SceneState;
use super::event_record::EventRecord;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct SwipeState {
    pub movement: MovementState,
    pub scene: SceneState,
    #[serde(rename = "npc_encounter_log")]
    pub encounters: Encounters,
    #[serde(
        default,
        rename = "trigger_context",
        skip_serializing_if = "Option::is_none"
    )]
    pub event_record: Option<EventRecord>,
}

impl SwipeState {
    pub fn starting(
        scenario: Option<&StartingScenario>,
        characters: &HashMap<String, CharacterCard>,
        starting_room: &str,
    ) -> Self {
        let mut state = Self {
            movement: MovementState::at(starting_room),
            scene: SceneState::default(),
            encounters: Encounters::default(),
            event_record: None,
        };
        if let Some(scenario) = scenario {
            state.init_scenario_characters(scenario, characters);
        }
        state
    }

    pub fn room<'a>(&'a self, map: &'a MapDef) -> Option<&'a Room> {
        self.room_by_id(map, &self.movement.current_room_id)
    }

    pub fn room_by_id<'a>(&'a self, map: &'a MapDef, room_id: &str) -> Option<&'a Room> {
        map.get_room_by_id(room_id)
            .or_else(|| self.movement.dynamic_rooms.get(room_id))
    }

    pub fn add_room(&mut self, map: &MapDef, name: &str, description: &str) -> String {
        let id = self.movement.next_added_room_id(map);
        let room = Room::added(id.clone(), name, description);
        self.movement.current_room_id = id.clone();
        self.movement.dynamic_rooms.insert(id.clone(), room);
        id
    }

    pub fn apply_room_choice(
        &mut self,
        map: &MapDef,
        choice: RoomChoice,
    ) -> std::result::Result<(), String> {
        match choice {
            RoomChoice::Existing { room_id } => {
                let room_id = room_id.trim();
                if room_id.is_empty() || self.room_by_id(map, room_id).is_none() {
                    return Err("Room not found".to_string());
                }
                self.movement.current_room_id = room_id.to_string();
            }
            RoomChoice::New { name, description } => {
                let name = name.trim();
                if name.is_empty() {
                    return Err("Room name cannot be empty".to_string());
                }
                if name.chars().count() > ROOM_NAME_MAX_CHARS {
                    return Err(format!(
                        "Room name must be {ROOM_NAME_MAX_CHARS} characters or fewer"
                    ));
                }
                let description = description.trim();
                if description.chars().count() > ROOM_DESCRIPTION_MAX_CHARS {
                    return Err(format!(
                        "Room description must be {ROOM_DESCRIPTION_MAX_CHARS} characters or fewer"
                    ));
                }
                self.add_room(map, name, description);
            }
        }
        self.movement.player_chosen_room = true;
        Ok(())
    }

    pub fn apply_chosen_room(&mut self, chosen: &ChosenRoom) {
        if let Some(room) = &chosen.added_room {
            self.movement
                .dynamic_rooms
                .insert(chosen.room_id.clone(), room.clone());
        }
        self.movement.current_room_id = chosen.room_id.clone();
        self.movement.player_chosen_room = true;
    }

    pub fn init_scenario_characters(
        &mut self,
        scenario: &StartingScenario,
        characters: &HashMap<String, CharacterCard>,
    ) {
        for character_id in &scenario.characters_present {
            if let Some(character) = characters.get(character_id).cloned() {
                let encounter = self
                    .encounters
                    .characters
                    .entry(character_id.clone())
                    .or_default();
                encounter.times_met = 1;
                encounter.currently_meeting = true;
                if !self
                    .scene
                    .characters_present
                    .iter()
                    .any(|n| n.id == *character_id)
                {
                    self.scene.characters_present.push(character);
                }
            }
        }
    }
}
