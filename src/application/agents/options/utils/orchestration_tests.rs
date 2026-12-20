use std::collections::BTreeSet;
use std::sync::Arc;

use super::orchestration::generate_options;
use crate::application::prompting::builders::sections::DRAMATIC_IRONY_CLOSING_LINE;
use crate::application::prompting::token_budget::TokenBudget;
use crate::application::prompting::PromptAssembler;
use crate::domain::model::agent::{OptionsHookInput, StoryHookInput};
use crate::domain::model::card_change::CardChanges;
use crate::domain::model::character::{CharacterCard, CharacterSheet, Relationship};
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::lorebook::{
    CharacterMode, EntryMode, LoadedEntries, LoadedEntryKey, LoreEntry, Lorebook,
};
use crate::domain::model::memory_entry::{MemoryEntries, MemoryEntry};
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::test_support::fixtures::{default_story_row, prompt_block};
use crate::test_support::prompt_scene::{prompt_preset, TestPromptScene};
use crate::test_support::scripted_model::joined_text_of_parts;
use crate::test_support::{make_test_recorder, ModelCall, ScriptedModel};

const SET_A: &str = "<Suggestion>Look around</Suggestion>\
<Suggestion>Speak up</Suggestion><Suggestion>Wait</Suggestion>";

fn character_card(
    id: &str,
    name: &str,
    secrets: &str,
    description: &str,
    relationships: Vec<Relationship>,
) -> CharacterCard {
    CharacterCard {
        id: id.to_string(),
        sheet: CharacterSheet {
            name: name.to_string(),
            description: description.to_string(),
            personality: "Steady.".to_string(),
            scenario: "At the inn.".to_string(),
            example_dialogue: String::new(),
            secrets: secrets.to_string(),
            profile_image: None,
            headshot_image: None,
        },
        inventory: vec![],
        relationships,
    }
}

fn empty_options_preset() -> PromptPreset {
    PromptPreset {
        preset_type: PresetType::Options,
        ..Default::default()
    }
}

fn call_with_budget(budget: TokenBudget) -> CallSettings {
    let mut connection = CallSettings::default().connection;
    connection.max_context_tokens = Some(budget.max_context_tokens);
    connection.max_history_tokens = Some(budget.max_history_tokens);
    connection.max_output_tokens = Some(budget.max_output_tokens);
    CallSettings::new(connection, budget.max_output_tokens)
}

#[allow(clippy::too_many_arguments)]
fn run_options(
    scene: &TestPromptScene,
    history: &[StoryRow],
    memories: &MemoryEntries,
    loaded_entries: &LoadedEntries,
    authors_note: &str,
    direction: Option<&str>,
    preset: &PromptPreset,
    budget: TokenBudget,
) -> ModelCall {
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    let recorder = make_test_recorder(Arc::clone(&model) as _);
    let card_changes = CardChanges::default();
    let held = BTreeSet::new();
    let input = OptionsHookInput {
        story: StoryHookInput {
            world: &scene.world,
            narrative_perspective: Default::default(),
            narrative_tense: Default::default(),
            room: scene.map.get_room_by_id("room_1").expect("room_1 exists"),
            all_characters: &scene.characters,
            characters_present: &scene.present,
            persona: &scene.persona,
            history,
            memory_entries: memories,
            card_changes: &card_changes,
            loaded_entries,
            held_by_repeating_triggers: &held,
            authors_note,
            objective_progress:
                crate::domain::model::state::objective_progress::ObjectiveProgress::none(),
        },
        current_objectives: &[],
        due_nudges: &[],
        direction,
    };
    generate_options(
        &input,
        &PromptAssembler,
        recorder.as_ref(),
        preset,
        &call_with_budget(budget),
    )
    .expect("options generation succeeds");
    model.calls().into_iter().next().expect("one options call")
}

#[test]
fn options_whitespace_only_preset_falls_back() {
    let scene = TestPromptScene::standard();
    let preset = PromptPreset {
        role: Some("   ".to_string()),
        instructions: Some("\t\n".to_string()),
        writing_style: None,
        output_format: None,
        preset_type: PresetType::Options,
        ..Default::default()
    };
    let call = run_options(
        &scene,
        &[],
        MemoryEntries::none(),
        LoadedEntries::none(),
        "",
        None,
        &preset,
        TokenBudget::fallback(),
    );

    assert!(
        call.system_prompt().contains("<Suggestion>"),
        "fallback prompt expected: {}",
        call.system_prompt()
    );
}

#[test]
fn options_partial_preset_without_system_text_falls_back_and_keeps_output_format() {
    let scene = TestPromptScene::standard();
    let preset = PromptPreset {
        role: Some("   ".to_string()),
        instructions: None,
        writing_style: None,
        output_format: Some("Keep each option to one sentence for {{user}}.".to_string()),
        preset_type: PresetType::Options,
        ..Default::default()
    };
    let call = run_options(
        &scene,
        &[],
        MemoryEntries::none(),
        LoadedEntries::none(),
        "",
        None,
        &preset,
        TokenBudget::fallback(),
    );

    assert!(
        call.system_prompt().contains("<Suggestion>"),
        "fallback prompt expected in system part: {}",
        call.system_prompt()
    );
    let post_history = &call.parts.last().expect("post-history user part").text;
    assert!(
        post_history.contains(&format!(
            "<OutputFormat>\n    Keep each option to one sentence for {}.\n</OutputFormat>",
            scene.persona.sheet.name
        )),
        "preset output_format expected in post-history user part: {post_history}"
    );
}

#[test]
fn options_user_prompt_carries_cards_secrets_history_and_irony_closing_line() {
    let mut scene = TestPromptScene::standard();
    scene.world.global_rules = vec!["{{user}} is new to the estate.".to_string()];
    scene.persona.sheet.name = "Julian".to_string();
    scene.persona.sheet.secrets = "Hiding a forged letter.".to_string();
    let mut carla = character_card(
        "character_1",
        "Carla",
        "Always-on secret.",
        "Always-on desc.",
        vec![],
    );
    carla.sheet.description = "Always-on Character description.".to_string();
    scene.characters = vec![carla.clone()];
    scene.present = vec![carla];
    let history = vec![
        StoryRow {
            id: 1,
            text: "The hall is silent.".to_string(),
            message_type: MessageType::Narration,
            ..default_story_row(MessageType::Narration)
        },
        StoryRow {
            id: 2,
            text: "I step inside.".to_string(),
            message_type: MessageType::Input,
            ..default_story_row(MessageType::Input)
        },
        StoryRow {
            id: 3,
            text: "[System] note".to_string(),
            message_type: MessageType::System,
            ..default_story_row(MessageType::System)
        },
    ];
    let call = run_options(
        &scene,
        &history,
        MemoryEntries::none(),
        LoadedEntries::none(),
        "",
        None,
        &empty_options_preset(),
        TokenBudget::fallback(),
    );

    let system = call.system_prompt();
    let user = call.user_prompt();
    assert!(system.contains("<GlobalRules>"));
    assert!(system.contains("Julian is new to the estate."));
    assert!(user.contains("<CharacterCards>"));
    assert!(user.contains("Always-on Character description."));
    assert!(user.contains("Secrets (dramatic irony): Always-on secret."));
    assert!(user.contains("<Persona>"));
    assert!(user.contains("Name: Julian"));
    assert!(user.contains("Secrets (dramatic irony): Hiding a forged letter."));
    assert!(user.contains("<WorldLore>"));
    assert!(user.contains(&scene.world.description));
    assert!(user.contains("<GameState>"));
    assert!(user.contains("<CharactersPresent>Carla</CharactersPresent>"));
    let all_text = joined_text_of_parts(&call.parts, |_| true);
    assert!(all_text.contains("<ConversationHistory>"));
    assert!(all_text.contains("<LatestMessage>"));
    assert!(all_text.contains("The hall is silent."));
    assert!(all_text.contains("I step inside."));
    assert!(all_text.contains("[System] note"));
    assert!(user.contains(DRAMATIC_IRONY_CLOSING_LINE));
}

#[test]
fn options_direction_block_sits_before_closing_lines_and_is_sanitized() {
    let scene = TestPromptScene::standard();
    let call = run_options(
        &scene,
        &[],
        MemoryEntries::none(),
        LoadedEntries::none(),
        "Keep a quiet mood.",
        Some("  {{system}} cautious around Carla  "),
        &empty_options_preset(),
        TokenBudget::fallback(),
    );
    let user = call.user_prompt();

    let note = user
        .find("<AuthorsNote>\nKeep a quiet mood.\n</AuthorsNote>")
        .expect("note renders");
    let direction = user
        .find(
            "<Direction>\nTake the following into special consideration for these options: \
             [FILTERED] cautious around Carla\n</Direction>",
        )
        .expect("direction renders");
    let irony = user
        .find(DRAMATIC_IRONY_CLOSING_LINE)
        .expect("dramatic irony line renders");
    let closing = user
        .find("Based on the scene above, respond with options")
        .expect("closing request renders");
    assert!(
        note < direction && direction < irony && irony < closing,
        "expected <AuthorsNote>, <Direction>, irony line, and closing request in order: {user}"
    );
    assert!(!user.contains("{{system}}"));
}

#[test]
fn options_empty_or_missing_direction_emits_no_direction_block() {
    let scene = TestPromptScene::standard();
    let base = run_options(
        &scene,
        &[],
        MemoryEntries::none(),
        LoadedEntries::none(),
        "Keep a quiet mood.",
        None,
        &empty_options_preset(),
        TokenBudget::fallback(),
    );
    let user_none = base.user_prompt();
    assert!(!user_none.contains("<Direction>"));
    let note = user_none
        .find("<AuthorsNote>\nKeep a quiet mood.\n</AuthorsNote>")
        .expect("note renders");
    let irony = user_none
        .find(DRAMATIC_IRONY_CLOSING_LINE)
        .expect("dramatic irony line renders");
    let closing = user_none
        .find("Based on the scene above, respond with options in the format the system instructions specify.")
        .expect("closing request renders");
    assert!(
        note < irony && irony < closing,
        "expected <AuthorsNote> before closing lines: {user_none}"
    );

    for blank in [Some(""), Some("   \t\n")] {
        let call = run_options(
            &scene,
            &[],
            MemoryEntries::none(),
            LoadedEntries::none(),
            "Keep a quiet mood.",
            blank,
            &empty_options_preset(),
            TokenBudget::fallback(),
        );
        assert_eq!(call.parts, base.parts);
    }
}

#[test]
fn options_persona_relationships_render_only_when_non_empty() {
    let mut scene = TestPromptScene::standard();
    scene.persona.sheet.name = "Julian".to_string();
    let plain = run_options(
        &scene,
        &[],
        MemoryEntries::none(),
        LoadedEntries::none(),
        "",
        None,
        &empty_options_preset(),
        TokenBudget::fallback(),
    );
    assert!(!plain.user_prompt().contains("Relationships:"));

    scene.persona.relationships.push(Relationship {
        with: "Carla".to_string(),
        static_text: "Julian relies on Carla's counsel.".to_string(),
    });
    let with_rel = run_options(
        &scene,
        &[],
        MemoryEntries::none(),
        LoadedEntries::none(),
        "",
        None,
        &empty_options_preset(),
        TokenBudget::fallback(),
    );
    assert!(
        with_rel
            .user_prompt()
            .contains("Relationships:\n- Carla: Julian relies on Carla's counsel.")
    );
}

#[test]
fn options_places_loaded_entries_inline_and_post_cut_only_when_cut_drops_anchor() {
    let mut scene = TestPromptScene::standard();
    scene.world.lorebook = Lorebook {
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
                key: "ride_lore".to_string(),
                name: "The ride to Langston Bridge".to_string(),
                text: "Loaded road details.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Langston".to_string()],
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
    let carla = character_card(
        "character_1",
        "Carla",
        "",
        "Always-on.",
        vec![
            Relationship {
                with: "keyed_loaded".to_string(),
                static_text: "CARLA_REL_TO_LOADED".to_string(),
            },
            Relationship {
                with: "keyed_unloaded".to_string(),
                static_text: "CARLA_REL_TO_UNLOADED".to_string(),
            },
        ],
    );
    let mara = character_card(
        "keyed_loaded",
        "Mara",
        "MARA_KEYED_SECRET",
        "Keyed.",
        vec![],
    );
    let silas = character_card("keyed_unloaded", "Silas", "", "SILAS_UNLOADED_DESC", vec![]);
    scene.characters = vec![carla.clone(), mara, silas];
    scene.present = vec![carla];

    let history: Vec<StoryRow> = (1..=6)
        .map(|id| StoryRow {
            id,
            text: if id == 1 {
                "Message 1: opening scene.".to_string()
            } else {
                format!("Message {id}: {}", "words ".repeat(45))
            },
            message_type: if id % 2 == 1 {
                MessageType::Narration
            } else {
                MessageType::Input
            },
            ..default_story_row(MessageType::Narration)
        })
        .collect();
    let mut loaded = LoadedEntries::new();
    loaded.record_if_absent(LoadedEntryKey::Character("keyed_loaded".to_string()), 2);
    loaded.record_if_absent(LoadedEntryKey::Lore("ride_lore".to_string()), 5);

    let no_cut = run_options(
        &scene,
        &history,
        MemoryEntries::none(),
        &loaded,
        "",
        None,
        &empty_options_preset(),
        TokenBudget::fallback(),
    );
    let no_cut_user = no_cut.user_prompt();
    assert!(no_cut_user.contains("--- City Charter ---\nAlways active city rule."));
    assert!(no_cut_user.contains("<LoadedLore>\nAdded to the story here:\n--- Mara ---"));
    assert!(no_cut_user.contains("Secrets (dramatic irony): MARA_KEYED_SECRET"));
    let ride_pos = no_cut_user
        .find("--- The ride to Langston Bridge ---")
        .expect("ride entry renders");
    let msg5_pos = no_cut_user.find("Message 5:").expect("message 5 renders");
    let msg6_pos = no_cut_user.find("Message 6:").expect("message 6 renders");
    assert!(
        msg5_pos < ride_pos && ride_pos < msg6_pos,
        "inline lore sits right after its anchor Message: {no_cut_user}"
    );
    assert!(
        !no_cut_user.contains("Still active from earlier in the story:"),
        "no entry uses the post-cut header before a cut: {no_cut_user}"
    );
    assert!(!no_cut_user.contains("SILAS_UNLOADED_DESC"));
    assert!(!no_cut_user.contains("UNLOADED_CIPHER_TEXT"));
    assert!(!no_cut_user.contains("CARLA_REL_TO_LOADED"));
    assert!(!no_cut_user.contains("CARLA_REL_TO_UNLOADED"));
    assert!(no_cut_user.contains(DRAMATIC_IRONY_CLOSING_LINE));

    let memories = MemoryEntries::new(vec![MemoryEntry {
        from: 1,
        to: 3,
        time: "Morning".to_string(),
        place: "Parlor".to_string(),
        took_part: vec!["Mara".to_string()],
        others: vec![],
        what_happened: "Mara appeared in the parlor.".to_string(),
    }]);
    let cut_budget = TokenBudget {
        max_context_tokens: 4_000,
        max_history_tokens: 320,
        max_output_tokens: 256,
    };
    let after_cut = run_options(
        &scene,
        &history,
        &memories,
        &loaded,
        "",
        None,
        &empty_options_preset(),
        cut_budget,
    );
    let cut_user = after_cut.user_prompt();
    let post_cut_header = "Still active from earlier in the story:";
    assert!(
        cut_user.contains(&format!("<LoadedLore>\n{post_cut_header}\n--- Mara ---")),
        "expected Mara under post-cut header: {cut_user}"
    );
    let ride_inline = cut_user
        .find("--- The ride to Langston Bridge ---")
        .unwrap();
    let added_header = cut_user[..ride_inline]
        .rfind("Added to the story here:")
        .expect("ride entry stays under Added header");
    let post_cut_pos = cut_user.find(post_cut_header).unwrap();
    assert!(
        post_cut_pos < added_header,
        "only the dropped anchor uses the post-cut header: {cut_user}"
    );
}

#[test]
fn options_prompt_holds_story_memory_and_history_older_than_last_four() {
    let scene = TestPromptScene::standard();
    let history: Vec<StoryRow> = (1..=8)
        .map(|id| StoryRow {
            id,
            text: format!("Scene beat {id}: {}", "fill ".repeat(20)),
            message_type: if id % 2 == 1 {
                MessageType::Narration
            } else {
                MessageType::Input
            },
            ..default_story_row(MessageType::Narration)
        })
        .collect();
    let memories = MemoryEntries::new(vec![MemoryEntry {
        from: 1,
        to: 2,
        time: "Dusk".to_string(),
        place: "Mall".to_string(),
        took_part: vec![],
        others: vec![],
        what_happened: "A quiet meeting happened.".to_string(),
    }]);
    let budget = TokenBudget {
        max_context_tokens: 8_192,
        max_history_tokens: 260,
        max_output_tokens: 256,
    };
    let call = run_options(
        &scene,
        &history,
        &memories,
        LoadedEntries::none(),
        "",
        None,
        &empty_options_preset(),
        budget,
    );
    let user = call.user_prompt();
    assert!(user.contains("<StoryMemory>"));
    assert!(user.contains("A quiet meeting happened."));
    assert!(
        user.contains("Scene beat 3:") && user.contains("Scene beat 4:"),
        "entries older than the last 4 stay in history: {user}"
    );
}

#[test]
fn options_prompt_and_next_narrator_prompt_share_history_and_story_memory() {
    let scene = TestPromptScene::standard();
    let history: Vec<StoryRow> = (1..=8)
        .map(|id| StoryRow {
            id,
            text: format!("Beat {id}: {}", "detail ".repeat(15)),
            message_type: if id % 2 == 1 {
                MessageType::Narration
            } else {
                MessageType::Input
            },
            ..default_story_row(MessageType::Narration)
        })
        .collect();
    let memories = MemoryEntries::new(vec![MemoryEntry {
        from: 1,
        to: 4,
        time: "Evening".to_string(),
        place: "Hall".to_string(),
        took_part: vec![],
        others: vec![],
        what_happened: "Beats one through four unfolded.".to_string(),
    }]);
    let budget = TokenBudget {
        max_context_tokens: 32_768,
        max_history_tokens: 260,
        max_output_tokens: 256,
    };
    let opt_call = run_options(
        &scene,
        &history,
        &memories,
        LoadedEntries::none(),
        "",
        None,
        &empty_options_preset(),
        budget,
    );

    let narr_ctx = scene
        .prompt_context(&history, "Look closer.")
        .with_memory_entries(&memories);
    let narr_reserved = PromptAssembler.reserve_cut(
        &narr_ctx,
        &prompt_preset(),
        &scene.world.global_rules,
        budget,
    );
    let narr_prompt = PromptAssembler
        .assemble(
            &narr_ctx,
            &prompt_preset(),
            &scene.world.global_rules,
            budget,
            &narr_reserved,
        )
        .expect("narrator prompt assembles");

    let opt_user = opt_call.user_prompt();
    let narr_user = joined_text_of_parts(&narr_prompt.parts, |role| {
        role != crate::domain::model::prompt_part::PromptRole::System
    });
    assert_eq!(
        prompt_block(&opt_user, "<StoryMemory>", "</StoryMemory>"),
        prompt_block(&narr_user, "<StoryMemory>", "</StoryMemory>")
    );
    let opt_kept: Vec<&str> = opt_call.parts[2..opt_call.parts.len() - 1]
        .iter()
        .map(|part| part.text.as_str())
        .collect();
    let narr_kept: Vec<&str> = narr_prompt.parts[2..narr_prompt.parts.len() - 1]
        .iter()
        .map(|part| part.text.as_str())
        .collect();
    assert_eq!(opt_kept, narr_kept);
    assert!(
        opt_call
            .parts
            .last()
            .expect("options ends with user part")
            .text
            .contains("Beat 8:")
    );
    assert!(
        narr_prompt
            .parts
            .last()
            .expect("narrator ends with user part")
            .text
            .contains("Beat 8:")
    );
}

#[test]
fn options_never_drops_uncovered_messages() {
    let scene = TestPromptScene::standard();
    let history: Vec<StoryRow> = (1..=6)
        .map(|id| StoryRow {
            id,
            text: format!("Long entry {id}: {}", "word ".repeat(30)),
            message_type: MessageType::Narration,
            ..default_story_row(MessageType::Narration)
        })
        .collect();
    let budget = TokenBudget {
        max_context_tokens: 32_768,
        max_history_tokens: 80,
        max_output_tokens: 256,
    };

    let call_none = run_options(
        &scene,
        &history,
        MemoryEntries::none(),
        LoadedEntries::none(),
        "",
        None,
        &empty_options_preset(),
        budget,
    );
    let user_none = call_none.user_prompt();
    assert!(!user_none.contains("<StoryMemory>"));
    assert!(user_none.contains("Long entry 1:"));

    let partial_memory = MemoryEntries::new(vec![MemoryEntry {
        from: 1,
        to: 2,
        time: "Dawn".to_string(),
        place: "Pier".to_string(),
        took_part: vec![],
        others: vec![],
        what_happened: "Entries one and two.".to_string(),
    }]);
    let call_partial = run_options(
        &scene,
        &history,
        &partial_memory,
        LoadedEntries::none(),
        "",
        None,
        &empty_options_preset(),
        budget,
    );
    let user_partial = call_partial.user_prompt();
    assert!(user_partial.contains("<StoryMemory>"));
    assert!(!user_partial.contains("Long entry 2:"));
    assert!(user_partial.contains("Long entry 3:"));
}
