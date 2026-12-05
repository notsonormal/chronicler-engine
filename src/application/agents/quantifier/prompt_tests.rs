use crate::application::agents::room_context::AgentRoomContext;

use super::prompt::QuantifierPromptBuilder;
use crate::test_support::fixtures::TestPersona;
use crate::test_support::quantifier::{make_history, make_character, make_room};
use super::types::QuantifierPromptContext;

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

How to determine movement:
1. Read <CurrentRoom> — this is where the player is right now.
2. Read <LatestMessage> — this is what just happened.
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
    };

    let builder = QuantifierPromptBuilder::new(&context);
    let (system, user) = builder.build();

    assert!(system.contains("scene quantifier"));
    assert!(system.contains("characters_present"));
    assert!(system.contains("carla"));
    assert!(system.contains("gabriella"));
    assert!(system.contains("How to determine movement"));
    assert!(system.contains("Read <CurrentRoom>"));
    assert!(system.contains("Read <LatestMessage>"));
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
