use crate::application::agents::room_context::AgentRoomContext;
use crate::application::agents::options::types::OptionsPromptContext;
use crate::application::agents::options::prompt::OptionsPromptBuilder;
use crate::domain::model::character::PersonaCard;
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::test_support::fixtures::{
    create_test_world, default_story_row, TestCharacter, TestMap, TestPersona,
};

fn make_context<'a>(
    world: &'a crate::domain::model::world::WorldCard,
    map: &'a crate::domain::model::map::MapDef,
    characters: &'a [crate::domain::model::character::CharacterCard],
    persona: &'a PersonaCard,
    override_text: Option<String>,
) -> OptionsPromptContext<'a> {
    let room = map
        .get_room_by_id("start")
        .expect("single_room map has 'start'");
    OptionsPromptContext {
        world,
        room_context: AgentRoomContext {
            room,
            characters_present: characters,
            recent_history: &[],
            persona,
        },
        options_prompt_override: override_text,
        option_count: 3,
        authors_note: "",
        narrative_perspective: Default::default(),
        narrative_tense: Default::default(),
    }
}

fn make_room_characters() -> Vec<crate::domain::model::character::CharacterCard> {
    vec![TestCharacter::named("character_1", "Carla")]
}

#[test]
fn whitespace_only_override_falls_back() {
    let world = create_test_world();
    let map = TestMap::single_room("start");
    let characters = make_room_characters();
    let persona = TestPersona::named("Julian");
    let (system, _user) = OptionsPromptBuilder::new(make_context(
        &world,
        &map,
        &characters,
        &persona,
        Some("   ".to_string()),
    ))
    .build();

    assert!(system.contains("<suggestion>"), "fallback prompt expected");
}

#[test]
fn user_prompt_carries_persona_world_room_names_and_history_without_character_cards() {
    let mut world = create_test_world();
    world.global_rules = vec!["{{user}} is new to the estate.".to_string()];
    let map = TestMap::single_room("start");
    let room = map.get_room_by_id("start").expect("room exists");
    let history = vec![
        StoryRow {
            text: "The hall is silent.".to_string(),
            message_type: MessageType::Narration,
            ..default_story_row(MessageType::Narration)
        },
        StoryRow {
            text: "I step inside.".to_string(),
            message_type: MessageType::Input,
            ..default_story_row(MessageType::Input)
        },
        StoryRow {
            text: "[System] note".to_string(),
            message_type: MessageType::System,
            ..default_story_row(MessageType::System)
        },
    ];
    let mut carla = TestCharacter::named("character_1", "Carla");
    carla.sheet.description = "SECRET_OTHER_DESCRIPTION".to_string();
    carla.sheet.secrets = "SECRET_OTHER_SECRET".to_string();
    let characters = vec![carla];
    let mut persona = TestPersona::named("Julian");
    persona.sheet.secrets = "Hiding a forged letter.".to_string();

    let context = OptionsPromptContext {
        world: &world,
        room_context: AgentRoomContext {
            room,
            characters_present: &characters,
            recent_history: &history,
            persona: &persona,
        },
        options_prompt_override: None,
        option_count: 3,
        authors_note: "",
        narrative_perspective: Default::default(),
        narrative_tense: Default::default(),
    };
    let (system, user) = OptionsPromptBuilder::new(context).build();

    assert!(system.contains("<global_rules>"));
    assert!(system.contains("Julian is new to the estate."));
    assert!(user.contains("<Persona>"));
    assert!(user.contains("Name: Julian"));
    assert!(user.contains("Secrets (dramatic irony): Hiding a forged letter."));
    assert!(user.contains("<WorldLore>"));
    assert!(user.contains(&world.description));
    assert!(user.contains("<CurrentRoom>"));
    assert!(user.contains("<Name>"));
    assert!(user.contains("<CharactersPresent>Carla</CharactersPresent>"));
    assert!(!user.contains("SECRET_OTHER_DESCRIPTION"));
    assert!(!user.contains("SECRET_OTHER_SECRET"));
    assert!(!user.contains("<CharacterCards>"));
    assert!(user.contains("<RecentHistory>"));
    assert!(user.contains("sender=\"Narrator\""));
    assert!(user.contains("sender=\"Julian\""));
    assert!(user.contains("sender=\"System\""));
}
