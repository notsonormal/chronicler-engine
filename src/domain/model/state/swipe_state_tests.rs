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
