//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::{BTreeMap, BTreeSet, HashSet};

use serde::{de, Deserialize, Deserializer, Serialize};

use crate::domain::model::lorebook::{LoadedEntries, LoadedEntryKey, Lorebook};
use crate::domain::model::map::{MapDef, Room};
use crate::domain::model::objective::Objective;
use crate::domain::model::scenario::StartingScenario;
use crate::domain::model::trigger::Encounters;
use crate::domain::model::utils::added_rooms::add_room;
use super::movement::{
    ChosenRoom, MovementState, RoomChoice, ROOM_DESCRIPTION_MAX_CHARS, ROOM_NAME_MAX_CHARS,
};
use super::objective_progress::ObjectiveProgress;
use super::scene_state::SceneState;
use super::event_record::EventRecord;

#[derive(Debug, Clone, PartialEq, Serialize)]
pub struct SwipeState {
    pub movement: MovementState,
    pub scene: SceneState,
    pub encounters: Encounters,
    #[serde(default)]
    pub fired_triggers: BTreeSet<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub event_record: Option<EventRecord>,
    #[serde(default, skip_serializing_if = "LoadedEntries::is_empty")]
    pub loaded_entries: LoadedEntries,
    #[serde(default, skip_serializing_if = "BTreeSet::is_empty")]
    pub held_by_repeating_triggers: BTreeSet<LoadedEntryKey>,
    /// Empty in a World without Objectives.
    #[serde(default, skip_serializing_if = "ObjectiveProgress::is_empty")]
    pub objectives: ObjectiveProgress,
    /// Narrations completed in this Game before the next Narration starts.
    #[serde(default, skip_serializing_if = "Self::is_zero")]
    pub narration_count: u32,
    /// Starting count (the Objective's Narration count, or `narration_count` when the Trigger
    /// names no Objective) at which each repeating nudge first showed.
    #[serde(default, skip_serializing_if = "BTreeMap::is_empty")]
    pub nudge_first_shown: BTreeMap<String, u32>,
}

#[derive(Deserialize)]
struct SwipeStateWire {
    movement: MovementState,
    scene: SceneState,
    encounters: Encounters,
    #[serde(default)]
    fired_triggers: BTreeSet<String>,
    #[serde(default)]
    event_record: Option<EventRecord>,
    #[serde(default)]
    loaded_entries: LoadedEntries,
    #[serde(default)]
    held_by_repeating_triggers: BTreeSet<LoadedEntryKey>,
    #[serde(default)]
    objectives: ObjectiveProgress,
    #[serde(default)]
    narration_count: u32,
    #[serde(default)]
    nudge_first_shown: BTreeMap<String, u32>,
    #[serde(default, deserialize_with = "SwipeStateWire::legacy_objective_present")]
    objective: bool,
}

impl SwipeStateWire {
    fn legacy_objective_present<'de, D>(deserializer: D) -> Result<bool, D::Error>
    where
        D: Deserializer<'de>,
    {
        let _ = de::IgnoredAny::deserialize(deserializer)?;
        Ok(true)
    }
}

impl<'de> Deserialize<'de> for SwipeState {
    fn deserialize<D>(deserializer: D) -> Result<Self, D::Error>
    where
        D: Deserializer<'de>,
    {
        let wire = SwipeStateWire::deserialize(deserializer)?;
        if wire.objective {
            return Err(de::Error::custom(
                "This database uses the old single-objective swipe state format (`objective`). \
                 There is no automatic upgrade step; please start a new database.",
            ));
        }
        Ok(Self {
            movement: wire.movement,
            scene: wire.scene,
            encounters: wire.encounters,
            fired_triggers: wire.fired_triggers,
            event_record: wire.event_record,
            loaded_entries: wire.loaded_entries,
            held_by_repeating_triggers: wire.held_by_repeating_triggers,
            objectives: wire.objectives,
            narration_count: wire.narration_count,
            nudge_first_shown: wire.nudge_first_shown,
        })
    }
}

impl SwipeState {
    fn is_zero(value: &u32) -> bool {
        *value == 0
    }

    pub fn starting(
        scenario: Option<&StartingScenario>,
        known_character_ids: &HashSet<String>,
        known_trigger_keys: &HashSet<String>,
        lorebook: &Lorebook,
        objectives: &[Objective],
        starting_room: &str,
    ) -> Self {
        let mut state = Self {
            movement: MovementState::at(starting_room),
            scene: SceneState::default(),
            encounters: Encounters::default(),
            fired_triggers: BTreeSet::new(),
            event_record: None,
            loaded_entries: LoadedEntries::new(),
            held_by_repeating_triggers: BTreeSet::new(),
            objectives: ObjectiveProgress::starting(
                objectives,
                scenario
                    .map(|scenario| scenario.objectives.as_slice())
                    .unwrap_or(&[]),
            ),
            narration_count: 0,
            nudge_first_shown: BTreeMap::new(),
        };
        if let Some(scenario) = scenario {
            state.init_scenario_characters(scenario, known_character_ids, lorebook);
            state.init_scenario_fired_triggers(scenario, known_trigger_keys);
        }
        state
    }

    pub fn room<'a>(&'a self, map: &'a MapDef) -> Option<&'a Room> {
        self.room_by_id(map, &self.movement.current_room_id)
    }

    pub fn room_by_id<'a>(&'a self, map: &'a MapDef, room_id: &str) -> Option<&'a Room> {
        map.get_room_by_id(room_id)
            .or_else(|| self.movement.added_rooms.get(room_id))
    }

    pub fn region_id_of<'a>(&'a self, map: &'a MapDef, room_id: &str) -> Option<&'a str> {
        map.region_of_room(room_id)
            .map(|region| region.id.as_str())
            .or_else(|| {
                self.movement
                    .added_rooms
                    .get(room_id)
                    .and_then(|room| room.region_id.as_deref())
            })
    }

    pub fn current_region_id<'a>(&'a self, map: &'a MapDef) -> Option<&'a str> {
        self.region_id_of(map, &self.movement.current_room_id)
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
                let region_id = self.current_region_id(map).map(str::to_string);
                let room_id = add_room(self, map, name, description, region_id);
                self.movement.current_room_id = room_id;
            }
        }
        self.movement.player_chosen_room = true;
        Ok(())
    }

    pub fn apply_chosen_room(&mut self, chosen: &ChosenRoom) {
        if let Some(room) = &chosen.added_room {
            self.movement
                .added_rooms
                .insert(chosen.room_id.clone(), room.clone());
        }
        self.movement.current_room_id = chosen.room_id.clone();
        self.movement.player_chosen_room = true;
    }

    pub fn init_scenario_characters(
        &mut self,
        scenario: &StartingScenario,
        known_character_ids: &HashSet<String>,
        lorebook: &Lorebook,
    ) {
        for character_id in &scenario.characters_present {
            if !known_character_ids.contains(character_id) {
                tracing::warn!(
                    scenario_id = %scenario.id,
                    character_id = %character_id,
                    "Scenario references missing Character; skipping"
                );
                continue;
            }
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
                .any(|id| id == character_id)
            {
                self.scene.characters_present.push(character_id.clone());
            }
            if lorebook.is_character_keyed(character_id) {
                self.loaded_entries
                    .record_if_absent(LoadedEntryKey::Character(character_id.clone()), 0);
            }
        }
    }

    fn init_scenario_fired_triggers(
        &mut self,
        scenario: &StartingScenario,
        known_trigger_keys: &HashSet<String>,
    ) {
        for trigger_key in &scenario.fired_triggers {
            if !known_trigger_keys.contains(trigger_key) {
                tracing::warn!(
                    scenario_id = %scenario.id,
                    trigger_key = %trigger_key,
                    "Scenario references missing Trigger; skipping"
                );
                continue;
            }
            self.fired_triggers.insert(trigger_key.clone());
        }
    }
}
