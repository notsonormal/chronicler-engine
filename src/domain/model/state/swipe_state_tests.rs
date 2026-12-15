use std::collections::HashMap;

use crate::domain::model::character::CharacterCard;
use crate::domain::model::scenario::StartingScenario;
use crate::test_support::TestCharacter;

use super::swipe_state::SwipeState;

fn scenario_with(characters: &[&str]) -> StartingScenario {
    StartingScenario {
        id: "start".to_string(),
        name: "Start".to_string(),
        description: String::new(),
        starting_room_id: "room1".to_string(),
        text: "The gate opens.".to_string(),
        characters_present: characters.iter().map(|id| id.to_string()).collect(),
    }
}

fn characters(ids: &[&str]) -> HashMap<String, CharacterCard> {
    ids.iter()
        .map(|id| (id.to_string(), TestCharacter::named(id, "Carla")))
        .collect()
}

#[test]
fn starting_state_marks_each_starting_character_met_once_and_met_now() {
    let scenario = scenario_with(&["character_1", "character_2"]);

    let state = SwipeState::starting(
        Some(&scenario),
        &characters(&["character_1", "character_2"]),
        "room1",
    );

    assert_eq!(state.scene.characters_present.len(), 2);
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
    let mut state = SwipeState::starting(None, &HashMap::new(), "room1");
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
