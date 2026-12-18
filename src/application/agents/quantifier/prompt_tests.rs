use crate::application::agents::room_context::AgentRoomContext;

use super::prompt::QuantifierPromptBuilder;
use crate::test_support::fixtures::TestPersona;
use crate::test_support::quantifier::{make_history, make_character, make_room};
use super::types::{QuantifierPromptContext, RoomInfo};

#[test]
fn test_quantifier_prompt_builder_basic() {
    let room = make_room();
    let carla = make_character("carla", "Carla");
    let gabriella = make_character("gabriella", "Gabriella");
    let all_characters = vec![carla.clone(), gabriella.clone()];
    let previous_characters = vec![carla];
    let history = make_history();

    let override_text = r#"You are a scene quantifier for a text adventure game.
Your task is to determine which Characters are present in the current room.

Respond ONLY with a JSON object in this exact format:
{"characters_present": ["id1", "id2"]}

Rules:
- If it is unclear, the player has not moved.
"#;

    let context = QuantifierPromptContext {
        room_context: AgentRoomContext {
            room: &room,
            characters_present: &previous_characters,
            recent_history: &history,
            persona: &TestPersona::standard(),
        },
        all_known_characters: &all_characters,
        all_rooms: &[],
        latest_message: "I walk into the entrance hall.",
        quantifier_prompt_override: Some(override_text.to_string()),
        objective_done_when: None,
    };

    let builder = QuantifierPromptBuilder::new(&context);
    let (system, user) = builder.build();

    assert!(system.contains("scene quantifier"));
    assert!(system.contains("characters_present"));
    assert!(system.contains("carla"));
    assert!(system.contains("gabriella"));
    assert!(system.contains("Rules:"));
    assert!(system.contains("If it is unclear, the player has not moved"));
    assert!(user.contains("Base your decision on what happens in <LatestMessage>"));
    assert!(user.contains("Entrance Hall"));
    assert!(user.contains("Carla"));
    assert!(user.contains("Hero"));
    assert!(!system.contains("<QuantifierTask>"));
    assert!(!system.contains("<AuxiliaryInstructions>"));
    assert!(!user.contains("<Query>"));
}

fn system_prompt_with(override_text: Option<&str>) -> String {
    let room = make_room();
    let all_characters = vec![make_character("carla", "Carla")];
    let context = QuantifierPromptContext {
        room_context: AgentRoomContext {
            room: &room,
            characters_present: &[],
            recent_history: &[],
            persona: &TestPersona::standard(),
        },
        all_known_characters: &all_characters,
        all_rooms: &[],
        latest_message: "I look around.",
        quantifier_prompt_override: override_text.map(str::to_string),
        objective_done_when: None,
    };
    QuantifierPromptBuilder::new(&context).build().0
}

#[test]
fn test_a_prompt_without_an_override_starts_with_the_character_list() {
    let system = system_prompt_with(None);

    assert_eq!(
        system,
        "<available_character_ids>\n  <Character id=\"carla\" name=\"Carla\"/>\n</available_character_ids>\n\n\
         <available_rooms>\n</available_rooms>\n"
    );
}

#[test]
fn test_the_room_list_holds_the_rooms_in_the_order_given() {
    let room = make_room();
    let rooms = vec![
        RoomInfo {
            id: "hall".to_string(),
            name: "Hall".to_string(),
        },
        RoomInfo {
            id: "added_widows_counter".to_string(),
            name: "The Widow's Counter".to_string(),
        },
    ];
    let context = QuantifierPromptContext {
        room_context: AgentRoomContext {
            room: &room,
            characters_present: &[],
            recent_history: &[],
            persona: &TestPersona::standard(),
        },
        all_known_characters: &[],
        all_rooms: &rooms,
        latest_message: "I look around.",
        quantifier_prompt_override: None,
        objective_done_when: None,
    };

    let system = QuantifierPromptBuilder::new(&context).build().0;

    assert!(system.ends_with(
        "<available_rooms>\n  <Room id=\"hall\" name=\"Hall\"/>\n  \
         <Room id=\"added_widows_counter\" name=\"The Widow's Counter\"/>\n</available_rooms>\n"
    ));
}
