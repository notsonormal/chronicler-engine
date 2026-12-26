use crate::application::agents::room_context::AgentRoomContext;

use super::prompt::QuantifierPromptBuilder;
use crate::test_support::fixtures::TestPersona;
use crate::test_support::quantifier::{make_history, make_character, make_room};
use super::types::{QuantifierPromptContext, RegionInfo, RoomInfo};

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
        all_regions: &[],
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
        all_regions: &[],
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
        "<AvailableCharacterIds>\n  <Character id=\"carla\" name=\"Carla\"/>\n</AvailableCharacterIds>\n\n\
         <AvailableRooms>\n</AvailableRooms>\n"
    );
}

#[test]
fn test_the_room_list_holds_the_rooms_in_the_order_given() {
    let room = make_room();
    let rooms = vec![
        RoomInfo {
            id: "hall".to_string(),
            name: "Hall".to_string(),
            region_id: Some("manor".to_string()),
        },
        RoomInfo {
            id: "added_widows_counter".to_string(),
            name: "The Widow's Counter".to_string(),
            region_id: None,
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
        all_regions: &[],
        all_rooms: &rooms,
        latest_message: "I look around.",
        quantifier_prompt_override: None,
    };

    let system = QuantifierPromptBuilder::new(&context).build().0;

    assert!(system.ends_with(
        "<AvailableRooms>\n  <Room id=\"hall\" name=\"Hall\" region=\"manor\"/>\n  \
         <Room id=\"added_widows_counter\" name=\"The Widow's Counter\"/>\n</AvailableRooms>\n"
    ));
}

#[test]
fn test_the_region_list_comes_between_the_characters_and_the_rooms() {
    let room = make_room();
    let regions = vec![RegionInfo {
        id: "manor".to_string(),
        name: "The Manor".to_string(),
    }];
    let context = QuantifierPromptContext {
        room_context: AgentRoomContext {
            room: &room,
            characters_present: &[],
            recent_history: &[],
            persona: &TestPersona::standard(),
        },
        all_known_characters: &[],
        all_regions: &regions,
        all_rooms: &[],
        latest_message: "I look around.",
        quantifier_prompt_override: None,
    };

    let system = QuantifierPromptBuilder::new(&context).build().0;

    assert_eq!(
        system,
        "<AvailableCharacterIds>\n</AvailableCharacterIds>\n\n\
         <AvailableRegions>\n  <Region id=\"manor\" name=\"The Manor\"/>\n</AvailableRegions>\n\n\
         <AvailableRooms>\n</AvailableRooms>\n"
    );
}
