use std::collections::HashSet;

use crate::domain::model::lorebook::Lorebook;
use crate::domain::model::scenario::StartingScenario;

use super::swipe_state::SwipeState;

fn scenario_with(characters: &[&str]) -> StartingScenario {
    StartingScenario {
        id: "start".to_string(),
        name: "Start".to_string(),
        description: String::new(),
        starting_room_id: "room1".to_string(),
        text: "The gate opens.".to_string(),
        characters_present: characters.iter().map(|id| id.to_string()).collect(),
        fired_triggers: vec![],
        objectives: vec![],
    }
}

fn character_ids(ids: &[&str]) -> HashSet<String> {
    ids.iter().map(|id| id.to_string()).collect()
}

#[test]
fn starting_state_marks_each_starting_character_met_once_and_met_now() {
    let scenario = scenario_with(&["character_1", "character_2"]);

    let state = SwipeState::starting(
        Some(&scenario),
        &character_ids(&["character_1", "character_2"]),
        &HashSet::new(),
        &Lorebook::default(),
        &[],
        "room1",
    );

    assert_eq!(
        state.scene.characters_present,
        vec!["character_1".to_string(), "character_2".to_string()]
    );
    for id in ["character_1", "character_2"] {
        assert_eq!(state.encounters.get_times_met(id), 1, "{id}");
        assert!(
            state.encounters.characters[id].currently_meeting,
            "{id} is met now"
        );
    }
}

#[test]
fn a_room_the_player_creates_gets_its_id_from_the_name_and_is_new_even_when_the_name_is_taken() {
    use crate::domain::model::state::movement::RoomChoice;
    use crate::test_support::TestMap;

    let map = TestMap::two_rooms("room1", "room2");
    let mut state = SwipeState::starting(
        None,
        &HashSet::new(),
        &HashSet::new(),
        &Lorebook::default(),
        &[],
        "room1",
    );
    let create = |state: &mut SwipeState, name: &str| {
        state
            .apply_room_choice(
                &map,
                RoomChoice::New {
                    name: name.to_string(),
                    description: String::new(),
                },
            )
            .expect("the choice is valid");
        state.movement.current_room_id.clone()
    };

    assert_eq!(create(&mut state, "Downtown Café"), "added_downtown_café");
    assert_eq!(create(&mut state, "downtown cafe!"), "added_downtown_cafe");
    assert_eq!(create(&mut state, "Downtown Café"), "added_downtown_café_2");
    assert_eq!(state.movement.added_rooms.len(), 3);
    assert!(state.movement.player_chosen_room);
}

#[test]
fn starting_state_seeds_fired_triggers_and_preloads_keyed_scenario_characters() {
    use crate::domain::model::lorebook::{CharacterMode, EntryMode, LoadedEntryKey};
    use crate::test_support::capture_warn_logs;

    let mut scenario = scenario_with(&["laurie", "ethan", "missing_char"]);
    scenario.fired_triggers = vec!["ch1_intro".to_string(), "missing_trigger".to_string()];
    let lorebook = Lorebook {
        character_modes: vec![
            CharacterMode {
                character_id: "laurie".to_string(),
                mode: EntryMode::AlwaysOn,
                keys: vec![],
            },
            CharacterMode {
                character_id: "ethan".to_string(),
                mode: EntryMode::Keyed,
                keys: vec![],
            },
        ],
        entries: vec![],
    };
    let known_triggers: HashSet<String> = ["ch1_intro".to_string()].into_iter().collect();

    let mut state = None;
    let logs = capture_warn_logs(|| {
        state = Some(SwipeState::starting(
            Some(&scenario),
            &character_ids(&["laurie", "ethan"]),
            &known_triggers,
            &lorebook,
            &[],
            "room1",
        ));
    });
    let state = state.unwrap();

    assert!(state.fired_triggers.contains("ch1_intro"));
    assert!(!state.fired_triggers.contains("missing_trigger"));
    assert_eq!(
        state
            .loaded_entries
            .get(&LoadedEntryKey::Character("ethan".to_string())),
        Some(0),
        "keyed Character in Scenario.characters loads at Opening (message 0)"
    );
    assert_eq!(
        state
            .loaded_entries
            .get(&LoadedEntryKey::Character("laurie".to_string())),
        None,
        "always_on Character in Scenario.characters does not enter loaded_entries"
    );
    assert!(logs.contains("missing_char") && logs.contains("missing_trigger"));
}

#[test]
fn added_room_from_player_choice_inherits_starting_room_region() {
    use crate::domain::model::map::{MapDef, Overworld, Region};
    use crate::domain::model::state::movement::RoomChoice;
    use crate::test_support::TestMap;

    let map = MapDef {
        overworld: Overworld {
            id: "ow".to_string(),
            name: "World".to_string(),
            regions: vec![Region {
                id: "valley".to_string(),
                name: "Valley".to_string(),
                rooms: vec![TestMap::room("road")],
            }],
        },
    };
    let mut state = SwipeState::starting(
        None,
        &HashSet::new(),
        &HashSet::new(),
        &Lorebook::default(),
        &[],
        "road",
    );

    state
        .apply_room_choice(
            &map,
            RoomChoice::New {
                name: "Old Shed".to_string(),
                description: String::new(),
            },
        )
        .unwrap();
    assert_eq!(state.current_region_id(&map), Some("valley"));
    assert_eq!(
        state.movement.added_rooms["added_old_shed"]
            .region_id
            .as_deref(),
        Some("valley")
    );

    state
        .apply_room_choice(
            &map,
            RoomChoice::New {
                name: "Root Cellar".to_string(),
                description: String::new(),
            },
        )
        .unwrap();
    assert_eq!(
        state.movement.added_rooms["added_root_cellar"]
            .region_id
            .as_deref(),
        Some("valley"),
        "adding a second Room from an added Room inherits its Region too"
    );
}

#[test]
fn deserializing_legacy_single_objective_swipe_state_fails_with_new_database_message() {
    let base = SwipeState::starting(
        None,
        &HashSet::new(),
        &HashSet::new(),
        &Lorebook::default(),
        &[],
        "room1",
    );
    for legacy in [
        serde_json::json!({ "current": { "key": "a", "narrations": 2 } }),
        serde_json::json!("done"),
        serde_json::Value::Null,
    ] {
        let mut value = serde_json::to_value(&base).unwrap();
        value
            .as_object_mut()
            .unwrap()
            .insert("objective".to_string(), legacy.clone());
        let json = serde_json::to_string(&value).unwrap();
        let err = serde_json::from_str::<SwipeState>(&json)
            .expect_err("legacy single-objective SwipeState must be refused");
        let message = err.to_string();
        assert!(
            message.contains("start a new database"),
            "expected actionable new-database error for {legacy}, got: {message}"
        );
    }
}

#[test]
fn swipe_state_without_objectives_roundtrips_cleanly() {
    let state = SwipeState::starting(
        None,
        &HashSet::new(),
        &HashSet::new(),
        &Lorebook::default(),
        &[],
        "room1",
    );
    let json = serde_json::to_string(&state).unwrap();
    let decoded: SwipeState = serde_json::from_str(&json).unwrap();
    assert_eq!(decoded, state);
}
