use std::collections::BTreeSet;

use crate::application::prompting::builders::sections::{
    LOADED_LORE_ADDED_HEADER, LOADED_LORE_POST_CUT_HEADER,
};
use crate::application::prompting::token_budget::{message_tokens, TokenBudget};
use crate::application::prompting::{AssembledPrompt, PromptAssembler, PromptContext};
use crate::domain::model::character::{CharacterCard, CharacterSheet, Relationship};
use crate::domain::model::lorebook::{
    CharacterMode, EntryMode, LoadedEntries, LoadedEntryKey, LoreEntry, Lorebook,
};
use crate::domain::model::memory_entry::{MemoryEntries, MemoryEntry};
use crate::domain::model::prompt_part::{PromptPart, PromptRole};
use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::error::EngineError;
use crate::test_support::fixtures::default_story_row;
use crate::test_support::prompt_scene::{prompt_preset, TestPromptScene};
use crate::test_support::scripted_model::joined_text_of_parts;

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

fn assemble_under(
    scene: &TestPromptScene,
    context: &PromptContext,
    preset: &PromptPreset,
    budget: TokenBudget,
) -> Result<AssembledPrompt, EngineError> {
    let reserved = PromptAssembler.reserve_cut(context, preset, &scene.world.global_rules, budget);
    PromptAssembler.assemble(
        context,
        preset,
        &scene.world.global_rules,
        budget,
        &reserved,
    )
}

fn assembled(
    scene: &TestPromptScene,
    context: &PromptContext,
    preset: &PromptPreset,
) -> AssembledPrompt {
    assemble_under(scene, context, preset, TokenBudget::fallback())
        .expect("the prompt fits the default window")
}

fn user_prompt(parts: &[PromptPart]) -> String {
    joined_text_of_parts(parts, |role| role != PromptRole::System)
}

#[test]
fn test_loaded_lore_placement_zero_mid_story_and_prefix_cache_stability() {
    let always_char = character_card("always", "Laurie", "", "Always present.", vec![]);
    let keyed_char = character_card("katryn", "Katryn", "Keyed secret.", "Keyed spy.", vec![]);
    let mut scene = TestPromptScene::standard()
        .with_characters(vec![always_char.clone(), keyed_char], vec![always_char]);
    scene.world.lorebook = Lorebook {
        character_modes: vec![CharacterMode {
            character_id: "katryn".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["Katryn".to_string()],
        }],
        entries: vec![
            LoreEntry {
                key: "premise_lore".to_string(),
                name: "City Charter".to_string(),
                text: "Always active lore.".to_string(),
                mode: EntryMode::AlwaysOn,
                keys: vec![],
            },
            LoreEntry {
                key: "open_lore".to_string(),
                name: "Starting Gate".to_string(),
                text: "Loaded at Scenario zero.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["gate".to_string()],
            },
            LoreEntry {
                key: "vault".to_string(),
                name: "Obsidian Vault".to_string(),
                text: "Loaded mid-story.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["vault".to_string()],
            },
        ],
    };
    let history_turn3 = vec![
        StoryRow {
            id: 1,
            message_type: MessageType::Narration,
            text: "You enter the city.".to_string(),
            ..default_story_row(MessageType::Narration)
        },
        StoryRow::typed_input(2, "Ask about Katryn.".to_string()),
        StoryRow {
            id: 3,
            message_type: MessageType::Narration,
            text: "The clerk whispers back.".to_string(),
            ..default_story_row(MessageType::Narration)
        },
        StoryRow::typed_input(4, "Walk on.".to_string()),
    ];
    let mut loaded_t3 = LoadedEntries::new();
    loaded_t3.record_if_absent(LoadedEntryKey::Lore("open_lore".to_string()), 0);
    loaded_t3.record_if_absent(LoadedEntryKey::Character("katryn".to_string()), 2);

    let p3 = assembled(
        &scene,
        &scene
            .prompt_context(&history_turn3, "Walk on.")
            .with_loaded_entries(&loaded_t3),
        &prompt_preset(),
    );
    // Layer 1 has Laurie + AlwaysOn City Charter; before also has 0-anchored Starting Gate after <WorldLore>.
    let before = &p3.parts[1].text;
    assert!(before.contains("--- Laurie ---"));
    assert!(!before.contains("--- Katryn ---"));
    assert!(before.contains("--- City Charter ---\nAlways active lore."));
    let world_pos = before.find("</WorldLore>").unwrap();
    let gate_pos = before
        .find(&format!(
            "<LoadedLore>\n{LOADED_LORE_ADDED_HEADER}\n--- Starting Gate ---"
        ))
        .unwrap();
    assert!(world_pos < gate_pos, "{before}");
    // No consecutive User roles anywhere.
    for pair in p3.parts.windows(2) {
        assert!(!(pair[0].role == PromptRole::User && pair[1].role == PromptRole::User));
    }
    // Message 2's Katryn block sits right after message 2 (parts[3]) and before message 3 (parts[4]).
    assert!(p3.parts[3].text.contains("Ask about Katryn."));
    assert!(
        p3.parts[3]
            .text
            .contains("<LoadedLore>\nAdded to the story here:\n--- Katryn ---")
    );
    assert!(p3.parts[4].text.contains("The clerk whispers back."));
    assert!(!user_prompt(&p3.parts).contains("Obsidian Vault"));

    // Turn 4: assistant message 5 + new input 6 that loads Obsidian Vault (and 3 loads nothing extra).
    let mut history_turn4 = history_turn3;
    history_turn4.push(StoryRow {
        id: 5,
        message_type: MessageType::Narration,
        text: "You reach an iron door.".to_string(),
        ..default_story_row(MessageType::Narration)
    });
    history_turn4.push(StoryRow::typed_input(6, "Inspect the vault.".to_string()));
    let mut loaded_t4 = loaded_t3.clone();
    loaded_t4.record_if_absent(LoadedEntryKey::Lore("vault".to_string()), 6);

    let p4 = assembled(
        &scene,
        &scene
            .prompt_context(&history_turn4, "Inspect the vault.")
            .with_loaded_entries(&loaded_t4),
        &prompt_preset(),
    );
    // Prefix cache: parts[0..=3] up through message 2 + Katryn <LoadedLore> are byte-identical!
    assert_eq!(
        p3.parts[..4],
        p4.parts[..4],
        "prefix before message 3 must be byte-identical"
    );
    assert!(
        p4.parts
            .last()
            .unwrap()
            .text
            .contains("--- Obsidian Vault ---\nLoaded mid-story.")
    );
}

#[test]
fn test_relationship_filtering_keeps_layer_one_stable_and_orders_loaded_partners() {
    let mut laurie = character_card(
        "laurie",
        "Laurie",
        "",
        "Always on.",
        vec![Relationship {
            with: "katryn".to_string(),
            static_text: "LAURIE_TO_KATRYN".to_string(),
        }],
    );
    laurie.relationships.push(Relationship {
        with: "octal".to_string(),
        static_text: "LAURIE_TO_OCTAL".to_string(),
    });
    let octal = character_card("octal", "Octal", "", "Always on ally.", vec![]);
    let katryn = character_card(
        "katryn",
        "Katryn",
        "",
        "Keyed first.",
        vec![
            Relationship {
                with: "bren".to_string(),
                static_text: "KATRYN_TO_BREN_FUTURE".to_string(),
            },
            Relationship {
                with: "octal".to_string(),
                static_text: "KATRYN_TO_OCTAL".to_string(),
            },
        ],
    );
    let bren = character_card(
        "bren",
        "Bren",
        "",
        "Keyed later.",
        vec![Relationship {
            with: "katryn".to_string(),
            static_text: "BREN_TO_KATRYN".to_string(),
        }],
    );
    let mut scene = TestPromptScene::standard()
        .with_characters(vec![laurie.clone(), octal, katryn, bren], vec![laurie]);
    scene.world.lorebook = Lorebook {
        character_modes: vec![
            CharacterMode {
                character_id: "katryn".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Katryn".to_string()],
            },
            CharacterMode {
                character_id: "bren".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Bren".to_string()],
            },
        ],
        entries: vec![],
    };
    let history = vec![
        StoryRow {
            id: 1,
            message_type: MessageType::Narration,
            text: "Start.".to_string(),
            ..default_story_row(MessageType::Narration)
        },
        StoryRow::typed_input(2, "Meet Katryn.".to_string()),
        StoryRow {
            id: 3,
            message_type: MessageType::Narration,
            text: "Katryn speaks.".to_string(),
            ..default_story_row(MessageType::Narration)
        },
        StoryRow::typed_input(4, "Meet Bren.".to_string()),
    ];
    let mut loaded = LoadedEntries::new();
    loaded.record_if_absent(LoadedEntryKey::Character("katryn".to_string()), 2);
    loaded.record_if_absent(LoadedEntryKey::Character("bren".to_string()), 4);

    let prompt = assembled(
        &scene,
        &scene
            .prompt_context(&history, "Meet Bren.")
            .with_loaded_entries(&loaded),
        &prompt_preset(),
    );
    let full = user_prompt(&prompt.parts);
    let layer1 = &prompt.parts[1].text;
    assert!(layer1.contains("LAURIE_TO_OCTAL"));
    assert!(!layer1.contains("LAURIE_TO_KATRYN"));
    assert!(full.contains("KATRYN_TO_OCTAL"));
    assert!(!full.contains("KATRYN_TO_BREN_FUTURE"));
    assert!(full.contains("BREN_TO_KATRYN"));
}

fn keyed_lorebook(chars: &[(&str, &str)]) -> Lorebook {
    Lorebook {
        character_modes: chars
            .iter()
            .map(|(id, name)| CharacterMode {
                character_id: (*id).to_string(),
                mode: EntryMode::Keyed,
                keys: vec![(*name).to_string()],
            })
            .collect(),
        entries: vec![],
    }
}

fn cut_history_with_filler(
    opening: &str,
    filler_unit: &str,
    filler_repeats: usize,
    last_id: u64,
    special: &[(u64, &str)],
) -> Vec<StoryRow> {
    let filler = filler_unit.repeat(filler_repeats);
    let mut rows = vec![StoryRow {
        id: 1,
        message_type: MessageType::Narration,
        text: opening.to_string(),
        ..default_story_row(MessageType::Narration)
    }];
    for id in 2..=last_id {
        let msg_type = if id % 2 == 0 {
            MessageType::Input
        } else {
            MessageType::Narration
        };
        let text = match special.iter().find(|(target, _)| *target == id) {
            Some((_, custom)) => format!("{custom} {filler}"),
            None => format!("Turn {id}: {filler}"),
        };
        rows.push(StoryRow {
            id,
            text,
            ..default_story_row(msg_type)
        });
    }
    rows
}

#[test]
fn test_history_cut_post_cut_block_and_reanchor_into_kept_history() {
    let opener_char = character_card("c_open", "Mara", "", "In opening.", vec![]);
    let mem_char = character_card("c_mem", "Orin", "", "In memory entry.", vec![]);
    let rep_char = character_card("c_rep", "Talia", "", "Held by repeat trigger.", vec![]);
    let kept_char = character_card("c_kept", "Dorian", "", "Re-named in kept history.", vec![]);
    let dropped_char = character_card("c_drop", "Bram", "", "Dropped out completely.", vec![]);

    let mut scene = TestPromptScene::standard().with_characters(
        vec![
            opener_char.clone(),
            mem_char,
            rep_char,
            kept_char,
            dropped_char,
        ],
        vec![opener_char],
    );
    scene.world.lorebook = keyed_lorebook(&[
        ("c_open", "Mara"),
        ("c_mem", "Orin"),
        ("c_rep", "Talia"),
        ("c_kept", "Dorian"),
        ("c_drop", "Bram"),
    ]);

    let mut history = cut_history_with_filler(
        "You arrive with Mara at the cold iron gate.",
        "The corridor stretches onward step after step. ",
        5,
        40,
        &[
            (2, "Meet Orin and Bram."),
            (3, "Dorian waited briefly then left."),
            (38, "You run into Dorian by the stairs."),
        ],
    );
    history.push(StoryRow::typed_input(41, "Keep walking.".to_string()));

    let memory = MemoryEntries::new(vec![MemoryEntry {
        from: 1,
        to: 4,
        time: "Day 1".to_string(),
        place: "Gate".to_string(),
        took_part: vec!["Mara".to_string(), "Orin".to_string()],
        others: vec![],
        what_happened: "Orin met the protagonist at the gate.".to_string(),
    }]);
    let mut loaded = LoadedEntries::new();
    loaded.record_if_absent(LoadedEntryKey::Character("c_open".to_string()), 0);
    loaded.record_if_absent(LoadedEntryKey::Character("c_mem".to_string()), 2);
    loaded.record_if_absent(LoadedEntryKey::Character("c_kept".to_string()), 3);
    loaded.record_if_absent(LoadedEntryKey::Character("c_drop".to_string()), 2);
    loaded.record_if_absent(LoadedEntryKey::Character("c_rep".to_string()), 2);
    let mut held = BTreeSet::new();
    held.insert(LoadedEntryKey::Character("c_rep".to_string()));

    let budget = TokenBudget {
        max_context_tokens: 1800,
        max_history_tokens: 800,
        max_tokens: 200,
    };
    let ctx = scene
        .prompt_context(&history, "Keep walking.")
        .with_memory_entries(&memory)
        .with_loaded_entries(&loaded)
        .with_held_by_repeating_triggers(&held);
    let reserved =
        PromptAssembler.reserve_cut(&ctx, &prompt_preset(), &scene.world.global_rules, budget);
    assert!(
        !reserved.cut().blocks().is_empty(),
        "history must be cut for this check"
    );
    let first_kept_id = history[reserved.cut().kept_from()].id;
    assert!(
        first_kept_id > 4 && first_kept_id <= 38,
        "cut expected between 5 and 38, got {first_kept_id}"
    );
    let prompt = PromptAssembler
        .assemble(
            &ctx,
            &prompt_preset(),
            &scene.world.global_rules,
            budget,
            &reserved,
        )
        .expect("cut prompt fits budget");

    let total_tokens: usize = prompt.parts.iter().map(|p| message_tokens(&p.text)).sum();
    assert!(
        total_tokens <= budget.input_limit(),
        "total {total_tokens} <= {}",
        budget.input_limit()
    );

    let before = &prompt.parts[1].text;
    let memory_end = before
        .find("</StoryMemory>")
        .expect("<StoryMemory> present");
    let post_cut_header = format!("<LoadedLore>\n{LOADED_LORE_POST_CUT_HEADER}");
    let post_cut_pos = before
        .find(&post_cut_header)
        .expect("post-cut <LoadedLore> present");
    assert!(memory_end < post_cut_pos, "{before}");
    assert!(
        before[post_cut_pos..].contains("--- Mara ---"),
        "Opening match in post-cut: {before}"
    );
    assert!(
        before[post_cut_pos..].contains("--- Orin ---"),
        "Memory match in post-cut: {before}"
    );
    assert!(
        before[post_cut_pos..].contains("--- Talia ---"),
        "Repeating trigger in post-cut: {before}"
    );
    assert!(
        !before[post_cut_pos..].contains("--- Dorian ---"),
        "Dorian not in post-cut: {before}"
    );

    let user_joined = user_prompt(&prompt.parts);
    assert!(
        !user_joined.contains("Dropped out completely."),
        "Bram stays dropped"
    );
    // Dorian re-anchors inside kept history at message 38 (since 38 >= first_kept_id).
    let dorian_part = prompt
        .parts
        .iter()
        .skip(2)
        .find(|p| p.text.contains("--- Dorian ---"))
        .expect("Dorian re-anchors into kept history");
    assert!(dorian_part.text.contains(LOADED_LORE_ADDED_HEADER));
}

#[test]
fn test_cut_drops_oldest_memory_entry_when_its_unlocked_lore_exceeds_input_limit() {
    let katryn = character_card(
        "katryn",
        "Katryn",
        "Huge secret.".repeat(60).as_str(),
        &"Long courier backstory. ".repeat(180),
        vec![],
    );
    let mut scene = TestPromptScene::standard().with_characters(vec![katryn.clone()], vec![]);
    scene.world.lorebook = keyed_lorebook(&[("katryn", "Katryn")]);
    let mut history = cut_history_with_filler(
        "You start at the gate.",
        "The road winds steadily onward without pause. ",
        14,
        30,
        &[],
    );
    history.push(StoryRow::typed_input(31, "Look ahead.".to_string()));

    let memory = MemoryEntries::new(vec![
        MemoryEntry {
            from: 2,
            to: 4,
            time: "Day 1".to_string(),
            place: "Gate".to_string(),
            took_part: vec![],
            others: vec![],
            what_happened: "Spoke briefly with Katryn.".to_string(),
        },
        MemoryEntry {
            from: 5,
            to: 6,
            time: "Day 1".to_string(),
            place: "Road".to_string(),
            took_part: vec![],
            others: vec![],
            what_happened: "Moved on down the road.".to_string(),
        },
    ]);
    let mut loaded = LoadedEntries::new();
    loaded.record_if_absent(LoadedEntryKey::Character("katryn".to_string()), 2);

    // Budget big enough for Opening + cut + small memory, too small if Katryn's huge post-cut card joins.
    let budget = TokenBudget {
        max_context_tokens: 2000,
        max_history_tokens: 900,
        max_tokens: 200,
    };
    let ctx = scene
        .prompt_context(&history, "Look ahead.")
        .with_memory_entries(&memory)
        .with_loaded_entries(&loaded);
    let reserved =
        PromptAssembler.reserve_cut(&ctx, &prompt_preset(), &scene.world.global_rules, budget);
    assert!(!reserved.cut().blocks().is_empty());
    let prompt = PromptAssembler
        .assemble(
            &ctx,
            &prompt_preset(),
            &scene.world.global_rules,
            budget,
            &reserved,
        )
        .expect("cut fits within tight budget");
    let total_tokens: usize = prompt.parts.iter().map(|p| message_tokens(&p.text)).sum();
    assert!(
        total_tokens <= budget.input_limit(),
        "prompt tokens {total_tokens} must stay <= input_limit {}",
        budget.input_limit()
    );
    let before = &prompt.parts[1].text;
    assert!(
        !before.contains("Spoke briefly with Katryn.") && !before.contains("--- Katryn ---"),
        "{before}"
    );
}

#[test]
fn test_guide_and_impersonate_resurface_pre_cut_keyed_entry_at_last_kept_message() {
    let katryn = character_card(
        "katryn",
        "Katryn",
        "Old courier.",
        "Knows the gate.",
        vec![],
    );
    let mut scene = TestPromptScene::standard().with_characters(vec![katryn], vec![]);
    scene.world.lorebook = keyed_lorebook(&[("katryn", "Katryn")]);
    let history = cut_history_with_filler(
        "You start at the gate.",
        "The road winds steadily onward without pause. ",
        6,
        36,
        &[],
    );
    let mut loaded = LoadedEntries::new();
    loaded.record_if_absent(LoadedEntryKey::Character("katryn".to_string()), 2);

    let budget = TokenBudget {
        max_context_tokens: 1800,
        max_history_tokens: 700,
        max_tokens: 200,
    };

    let quiet_ctx = scene
        .prompt_context(&history, "")
        .with_loaded_entries(&loaded)
        .with_guide(Some("Focus on the fog.".to_string()));
    let quiet_reserved = PromptAssembler.reserve_cut(
        &quiet_ctx,
        &prompt_preset(),
        &scene.world.global_rules,
        budget,
    );
    assert!(!quiet_reserved.cut().blocks().is_empty());
    assert!(history[quiet_reserved.cut().kept_from()].id > 2);
    let quiet = assemble_under(&scene, &quiet_ctx, &prompt_preset(), budget).unwrap();
    assert!(!user_prompt(&quiet.parts).contains("--- Katryn ---"));

    let guide_ctx = scene
        .prompt_context(&history, "")
        .with_loaded_entries(&loaded)
        .with_guide(Some("Ask what Katryn left behind.".to_string()));
    let guided = assemble_under(&scene, &guide_ctx, &prompt_preset(), budget).unwrap();
    let guided_last = guided.parts.last().unwrap().text.as_str();
    assert!(
        guided_last.contains("<LoadedLore>\nAdded to the story here:\n--- Katryn ---"),
        "{guided_last}"
    );
    assert!(guided_last.contains("<Guide>"), "{guided_last}");

    let imp_ctx = scene
        .prompt_context(&history, "Speak as though answering Katryn.")
        .with_loaded_entries(&loaded)
        .with_impersonate(true);
    let impersonated = assemble_under(&scene, &imp_ctx, &prompt_preset(), budget).unwrap();
    let imp_last = impersonated.parts.last().unwrap().text.as_str();
    assert!(
        imp_last.contains("<LoadedLore>\nAdded to the story here:\n--- Katryn ---"),
        "{imp_last}"
    );
}

#[test]
fn test_cut_accounts_for_post_cut_relationship_delta_in_kept_history() {
    let mara = character_card("mara", "Mara", "", "In opening.", vec![]);
    let orin = character_card("orin", "Orin", "", "Tiny memory card.", vec![]);
    let big_rel = "Quiet ledger tie stretching over winter. ".repeat(55);
    let katryn = character_card(
        "katryn",
        "Katryn",
        "",
        "At end of history.",
        vec![
            Relationship {
                with: "mara".to_string(),
                static_text: big_rel.clone(),
            },
            Relationship {
                with: "orin".to_string(),
                static_text: big_rel,
            },
        ],
    );
    let mut scene = TestPromptScene::standard().with_characters(vec![mara, orin, katryn], vec![]);
    scene.world.lorebook =
        keyed_lorebook(&[("mara", "Mara"), ("orin", "Orin"), ("katryn", "Katryn")]);

    let mut history = cut_history_with_filler(
        "You start with Mara at the iron gate.",
        "The quiet corridor stretches onward step after step. ",
        6,
        34,
        &[],
    );
    history.push(StoryRow::typed_input(35, "Meet Katryn.".to_string()));

    let mut loaded = LoadedEntries::new();
    loaded.record_if_absent(LoadedEntryKey::Character("mara".to_string()), 0);
    loaded.record_if_absent(LoadedEntryKey::Character("orin".to_string()), 2);
    loaded.record_if_absent(LoadedEntryKey::Character("katryn".to_string()), 35);

    let tight_open_budget = TokenBudget {
        max_context_tokens: 1850,
        max_history_tokens: 750,
        max_tokens: 200,
    };
    let open_ctx = scene
        .prompt_context(&history, "Meet Katryn.")
        .with_loaded_entries(&loaded);
    let open_prompt = assemble_under(&scene, &open_ctx, &prompt_preset(), tight_open_budget)
        .expect("Opening post-cut partner relationship in kept stays within budget");
    let open_tokens: usize = open_prompt
        .parts
        .iter()
        .map(|p| message_tokens(&p.text))
        .sum();
    assert!(
        open_tokens <= tight_open_budget.input_limit(),
        "{open_tokens} <= {}",
        tight_open_budget.input_limit()
    );
    assert!(user_prompt(&open_prompt.parts).contains("- Mara: Quiet ledger tie"));

    let memory = MemoryEntries::new(vec![MemoryEntry {
        from: 2,
        to: 4,
        time: "Day 1".to_string(),
        place: "Gate".to_string(),
        took_part: vec!["Orin".to_string()],
        others: vec![],
        what_happened: "Orin handed over the wax seal.".to_string(),
    }]);
    let mem_ctx = scene
        .prompt_context(&history, "Meet Katryn.")
        .with_memory_entries(&memory)
        .with_loaded_entries(&loaded);
    let mem_prompt = assemble_under(&scene, &mem_ctx, &prompt_preset(), tight_open_budget)
        .expect("prompt must never overflow when MemoryEntry relationship delta is bounded");
    let mem_tokens: usize = mem_prompt
        .parts
        .iter()
        .map(|p| message_tokens(&p.text))
        .sum();
    assert!(
        mem_tokens <= tight_open_budget.input_limit(),
        "total {mem_tokens} <= {}",
        tight_open_budget.input_limit()
    );
    assert!(
        !user_prompt(&mem_prompt.parts).contains("- Orin: Quiet ledger tie"),
        "{}",
        user_prompt(&mem_prompt.parts)
    );
}

#[test]
fn test_assembled_prompt_tracks_prompted_keyed_entries_across_cuts() {
    let mara = character_card("c_open", "Mara", "", "In opening.", vec![]);
    let orin = character_card("c_mem", "Orin", "", "In memory.", vec![]);
    let dorian = character_card("c_kept", "Dorian", "", "In kept history.", vec![]);
    let bram = character_card("c_drop", "Bram", "", "Cut out.", vec![]);
    let mut scene = TestPromptScene::standard()
        .with_characters(vec![mara.clone(), orin, dorian, bram], vec![mara]);
    scene.world.lorebook = keyed_lorebook(&[
        ("c_open", "Mara"),
        ("c_mem", "Orin"),
        ("c_kept", "Dorian"),
        ("c_drop", "Bram"),
    ]);
    scene.world.lorebook.entries.push(LoreEntry {
        key: "vault".to_string(),
        name: "Obsidian Vault".to_string(),
        text: "Beneath the chapel.".to_string(),
        mode: EntryMode::Keyed,
        keys: vec!["vault".to_string()],
    });
    let mut history = cut_history_with_filler(
        "You arrive with Mara.",
        "The corridor stretches onward step after step. ",
        5,
        40,
        &[
            (2, "Meet Orin and Bram."),
            (38, "You see Dorian by the stairs."),
        ],
    );
    history.push(StoryRow::typed_input(41, "Keep walking.".to_string()));
    let memory = MemoryEntries::new(vec![MemoryEntry {
        from: 1,
        to: 4,
        time: "Day 1".to_string(),
        place: "Gate".to_string(),
        took_part: vec!["Mara".to_string(), "Orin".to_string()],
        others: vec![],
        what_happened: "Orin met you at the gate.".to_string(),
    }]);
    let mut loaded = LoadedEntries::new();
    for (id, msg) in [("c_open", 0), ("c_mem", 2), ("c_drop", 2), ("c_kept", 3)] {
        loaded.record_if_absent(LoadedEntryKey::Character(id.to_string()), msg);
    }
    let budget = TokenBudget {
        max_context_tokens: 1800,
        max_history_tokens: 800,
        max_tokens: 200,
    };
    let ctx = scene
        .prompt_context(&history, "Keep walking.")
        .with_memory_entries(&memory)
        .with_loaded_entries(&loaded);
    let reserved =
        PromptAssembler.reserve_cut(&ctx, &prompt_preset(), &scene.world.global_rules, budget);
    assert!(!reserved.cut().blocks().is_empty());
    let prompt = PromptAssembler
        .assemble(
            &ctx,
            &prompt_preset(),
            &scene.world.global_rules,
            budget,
            &reserved,
        )
        .expect("cut prompt fits budget");
    let expected: BTreeSet<_> = ["c_open", "c_mem", "c_kept"]
        .into_iter()
        .map(|id| LoadedEntryKey::Character(id.to_string()))
        .collect();
    assert_eq!(prompt.prompted_entries, expected);
}
