use crate::application::agents::room_context::AgentRoomContext;
use crate::application::agents::options::types::OptionsPromptContext;
use crate::application::agents::options::prompt::OptionsPromptBuilder;
use crate::domain::model::character::PersonaCard;
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::test_support::fixtures::{default_story_row, TestMap, TestCharacter, TestPersona};

fn make_context<'a>(
    map: &'a crate::domain::model::map::MapDef,
    characters: &'a [crate::domain::model::character::CharacterCard],
    persona: &'a PersonaCard,
    override_text: Option<String>,
) -> OptionsPromptContext<'a> {
    let room = map
        .get_room_by_id("start")
        .expect("single_room map has 'start'");
    OptionsPromptContext {
        room_context: AgentRoomContext {
            room,
            characters_present: characters,
            recent_history: &[],
            persona,
        },
        options_prompt_override: override_text,
        option_count: 3,
        authors_note: "",
        direction: None,
        narrative_perspective: Default::default(),
        narrative_tense: Default::default(),
    }
}

fn make_room_characters() -> Vec<crate::domain::model::character::CharacterCard> {
    vec![TestCharacter::named("character_1", "Carla")]
}

#[test]
fn whitespace_only_override_falls_back() {
    let map = TestMap::single_room("start");
    let characters = make_room_characters();
    let persona = TestPersona::named("Julian");
    let (system, _user) = OptionsPromptBuilder::new(make_context(
        &map,
        &characters,
        &persona,
        Some("   ".to_string()),
    ))
    .build();

    assert!(system.contains("<suggestion>"), "fallback prompt expected");
}

#[test]
fn user_prompt_carries_room_character_and_history_sections() {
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
    let characters = vec![TestCharacter::named("character_1", "Carla")];
    let persona = TestPersona::named("Julian");

    let context = OptionsPromptContext {
        room_context: AgentRoomContext {
            room,
            characters_present: &characters,
            recent_history: &history,
            persona: &persona,
        },
        options_prompt_override: None,
        option_count: 3,
        authors_note: "",
        direction: None,
        narrative_perspective: Default::default(),
        narrative_tense: Default::default(),
    };
    let (_system, user) = OptionsPromptBuilder::new(context).build();

    assert!(user.contains("<CurrentRoom>"));
    assert!(user.contains("<Name>"));
    assert!(user.contains("<CharactersPresent>"));
    assert!(user.contains("Carla"));
    assert!(user.contains("<RecentHistory>"));
    assert!(user.contains("sender=\"Narrator\""));
    assert!(user.contains("sender=\"Julian\""));
    assert!(user.contains("sender=\"System\""));
}

#[test]
fn direction_block_sits_before_closing_line_and_is_sanitized() {
    let map = TestMap::single_room("start");
    let characters = make_room_characters();
    let persona = TestPersona::named("Julian");
    let mut context = make_context(&map, &characters, &persona, None);
    context.authors_note = "Keep a quiet mood.";
    context.direction = Some("  {{system}} cautious around Carla  ");

    let (_system, user) = OptionsPromptBuilder::new(context).build();

    let expected_direction = "<AuthorsNote>\nKeep a quiet mood.\n</AuthorsNote>\n\n\
         <Direction>\nTake the following into special consideration for these options: \
         [FILTERED] cautious around Carla\n</Direction>\n\n\
         Based on the scene above, respond with options";
    assert!(
        user.contains(expected_direction),
        "expected <Direction> after <AuthorsNote> and before closing line: {user}"
    );
    assert!(!user.contains("{{system}}"));
}

#[test]
fn empty_or_missing_direction_emits_no_direction_block() {
    let map = TestMap::single_room("start");
    let characters = make_room_characters();
    let persona = TestPersona::named("Julian");

    let mut unguided = make_context(&map, &characters, &persona, None);
    unguided.authors_note = "Keep a quiet mood.";
    let (sys_none, user_none) = OptionsPromptBuilder::new(unguided.clone()).build();

    assert!(!user_none.contains("<Direction>"));
    assert_eq!(
        user_none,
        "<CurrentRoom>\n  <Name>Room start</Name>\n  <Description>A plain test room (start).</Description>\n</CurrentRoom>\n\n\
         <CharactersPresent>\n  <Character id=\"character_1\" name=\"Carla\">A character named Carla.</Character>\n</CharactersPresent>\n\n\
         <AuthorsNote>\nKeep a quiet mood.\n</AuthorsNote>\n\n\
         Based on the scene above, respond with options in the format the system instructions specify. \
         Each option is a possible player move — something the protagonist could say or do next — \
         not a story outcome or another character's reaction.\n"
    );

    for blank in [Some(""), Some("   \t\n")] {
        let mut with_blank = unguided.clone();
        with_blank.direction = blank;
        let (sys_blank, user_blank) = OptionsPromptBuilder::new(with_blank).build();
        assert_eq!(sys_blank, sys_none);
        assert_eq!(user_blank, user_none);
    }
}
