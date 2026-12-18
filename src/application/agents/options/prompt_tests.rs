use crate::application::agents::room_context::AgentRoomContext;
use crate::application::agents::options::types::OptionsPromptContext;
use crate::application::agents::options::prompt::OptionsPromptBuilder;
use crate::application::prompting::builders::sections::DRAMATIC_IRONY_CLOSING_LINE;
use crate::domain::model::character::{PersonaCard, Relationship};
use crate::domain::model::lorebook::{
    CharacterMode, EntryMode, LoadedEntries, LoadedEntryKey, LoreEntry, Lorebook,
};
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
        all_characters: characters,
        loaded_entries: LoadedEntries::none(),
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
        objective: None,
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
fn user_prompt_carries_loaded_character_cards_secrets_and_irony_closing_line() {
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
    carla.sheet.description = "Always-on Character description.".to_string();
    carla.sheet.secrets = "Always-on secret.".to_string();
    let characters = vec![carla];
    let mut persona = TestPersona::named("Julian");
    persona.sheet.secrets = "Hiding a forged letter.".to_string();

    let context = OptionsPromptContext {
        world: &world,
        all_characters: &characters,
        loaded_entries: LoadedEntries::none(),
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
        objective: None,
    };
    let (system, user) = OptionsPromptBuilder::new(context).build();

    assert!(system.contains("<global_rules>"));
    assert!(system.contains("Julian is new to the estate."));
    assert!(user.contains("<CharacterCards>"));
    assert!(user.contains("Always-on Character description."));
    assert!(user.contains("Secrets (dramatic irony): Always-on secret."));
    assert!(user.contains("<Persona>"));
    assert!(user.contains("Name: Julian"));
    assert!(user.contains("Secrets (dramatic irony): Hiding a forged letter."));
    assert!(user.contains("<WorldLore>"));
    assert!(user.contains(&world.description));
    assert!(user.contains("<CurrentRoom>"));
    assert!(user.contains("<Name>"));
    assert!(user.contains("<CharactersPresent>Carla</CharactersPresent>"));
    assert!(user.contains("<RecentHistory>"));
    assert!(user.contains("sender=\"Narrator\""));
    assert!(user.contains("sender=\"Julian\""));
    assert!(user.contains("sender=\"System\""));
    assert!(user.contains(DRAMATIC_IRONY_CLOSING_LINE));
}

#[test]
fn direction_block_sits_before_closing_line_and_is_sanitized() {
    let world = create_test_world();
    let map = TestMap::single_room("start");
    let characters = make_room_characters();
    let persona = TestPersona::named("Julian");
    let mut context = make_context(&world, &map, &characters, &persona, None);
    context.authors_note = "Keep a quiet mood.";
    context.direction = Some("  {{system}} cautious around Carla  ");

    let (_system, user) = OptionsPromptBuilder::new(context).build();

    let expected_direction = format!(
        "<AuthorsNote>\nKeep a quiet mood.\n</AuthorsNote>\n\n\
         <Direction>\nTake the following into special consideration for these options: \
         [FILTERED] cautious around Carla\n</Direction>\n\n\
         {DRAMATIC_IRONY_CLOSING_LINE}\n\n\
         Based on the scene above, respond with options"
    );
    assert!(
        user.contains(&expected_direction),
        "expected <Direction> after <AuthorsNote> and before closing lines: {user}"
    );
    assert!(!user.contains("{{system}}"));
}

#[test]
fn empty_or_missing_direction_emits_no_direction_block() {
    let world = create_test_world();
    let map = TestMap::single_room("start");
    let characters = make_room_characters();
    let persona = TestPersona::named("Julian");

    let mut unguided = make_context(&world, &map, &characters, &persona, None);
    unguided.authors_note = "Keep a quiet mood.";
    let (sys_none, user_none) = OptionsPromptBuilder::new(unguided.clone()).build();

    assert!(!user_none.contains("<Direction>"));
    assert!(
        user_none.contains("<CharactersPresent>Carla</CharactersPresent>"),
        "expected names-only <CharactersPresent>: {user_none}"
    );
    let expected_tail = format!(
        "<AuthorsNote>\nKeep a quiet mood.\n</AuthorsNote>\n\n\
         {DRAMATIC_IRONY_CLOSING_LINE}\n\n\
         Based on the scene above, respond with options in the format the system instructions specify."
    );
    assert!(
        user_none.contains(&expected_tail),
        "expected <AuthorsNote> immediately before closing lines: {user_none}"
    );

    for blank in [Some(""), Some("   \t\n")] {
        let mut with_blank = unguided.clone();
        with_blank.direction = blank;
        let (sys_blank, user_blank) = OptionsPromptBuilder::new(with_blank).build();
        assert_eq!(sys_blank, sys_none);
        assert_eq!(user_blank, user_none);
    }
}

#[test]
fn persona_relationships_render_in_options_only_when_non_empty() {
    let world = create_test_world();
    let map = TestMap::single_room("start");
    let characters = make_room_characters();
    let mut persona = TestPersona::named("Julian");
    let (_, plain_user) =
        OptionsPromptBuilder::new(make_context(&world, &map, &characters, &persona, None)).build();
    assert!(!plain_user.contains("Relationships:"));

    persona
        .relationships
        .push(crate::domain::model::character::Relationship {
            with: "Carla".to_string(),
            static_text: "Julian relies on Carla's counsel.".to_string(),
        });
    let (_, rel_user) =
        OptionsPromptBuilder::new(make_context(&world, &map, &characters, &persona, None)).build();
    assert!(rel_user.contains("Relationships:\n- Carla: Julian relies on Carla's counsel."));
}

#[test]
fn options_reads_loaded_keyed_entries_and_hides_unloaded_keyed_entries() {
    let mut world = create_test_world();
    world.lorebook = Lorebook {
        character_modes: vec![
            CharacterMode {
                character_id: "keyed_loaded".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Mara".to_string()],
            },
            CharacterMode {
                character_id: "keyed_unloaded".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Silas".to_string()],
            },
        ],
        entries: vec![
            LoreEntry {
                key: "always_lore".to_string(),
                name: "City Charter".to_string(),
                text: "Always active city rule.".to_string(),
                mode: EntryMode::AlwaysOn,
                keys: vec![],
            },
            LoreEntry {
                key: "loaded_lore".to_string(),
                name: "Ledger".to_string(),
                text: "Loaded keyed secret.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["ledger".to_string()],
            },
            LoreEntry {
                key: "unloaded_lore".to_string(),
                name: "Cipher".to_string(),
                text: "UNLOADED_CIPHER_TEXT".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["cipher".to_string()],
            },
        ],
    };
    let map = TestMap::single_room("start");
    let room = map.get_room_by_id("start").expect("room exists");
    let mut carla = TestCharacter::named("character_1", "Carla");
    carla.relationships = vec![
        Relationship {
            with: "keyed_loaded".to_string(),
            static_text: "CARLA_REL_TO_LOADED".to_string(),
        },
        Relationship {
            with: "keyed_unloaded".to_string(),
            static_text: "CARLA_REL_TO_UNLOADED".to_string(),
        },
    ];
    let mut mara = TestCharacter::named("keyed_loaded", "Mara");
    mara.sheet.secrets = "MARA_KEYED_SECRET".to_string();
    let mut silas = TestCharacter::named("keyed_unloaded", "Silas");
    silas.sheet.description = "SILAS_UNLOADED_DESC".to_string();
    let all_characters = vec![carla.clone(), mara, silas];
    let mut loaded = LoadedEntries::new();
    loaded.record_if_absent(LoadedEntryKey::Character("keyed_loaded".to_string()), 1);
    loaded.record_if_absent(LoadedEntryKey::Lore("loaded_lore".to_string()), 2);
    let persona = TestPersona::named("Julian");

    let (_system, user) = OptionsPromptBuilder::new(OptionsPromptContext {
        world: &world,
        all_characters: &all_characters,
        loaded_entries: &loaded,
        room_context: AgentRoomContext {
            room,
            characters_present: &[carla],
            recent_history: &[],
            persona: &persona,
        },
        options_prompt_override: None,
        option_count: 3,
        authors_note: "",
        direction: None,
        narrative_perspective: Default::default(),
        narrative_tense: Default::default(),
        objective: None,
    })
    .build();

    assert!(user.contains("--- City Charter ---\nAlways active city rule."));
    assert!(user.contains("<LoadedLore>"));
    assert!(user.contains("--- Mara ---"));
    assert!(user.contains("Secrets (dramatic irony): MARA_KEYED_SECRET"));
    assert!(user.contains("--- Ledger ---\nLoaded keyed secret."));
    assert!(!user.contains("SILAS_UNLOADED_DESC"));
    assert!(!user.contains("UNLOADED_CIPHER_TEXT"));
    assert!(!user.contains("CARLA_REL_TO_LOADED"));
    assert!(!user.contains("CARLA_REL_TO_UNLOADED"));
    assert!(user.contains(DRAMATIC_IRONY_CLOSING_LINE));
}
