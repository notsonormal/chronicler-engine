use std::sync::Arc;

use crate::adapters::driven::storage::Storage;
use crate::application::narration::{NarrationValues, Narrated, Narrator, Writing};
use crate::application::prompting::builders::sections::DRAMATIC_IRONY_CLOSING_LINE;
use crate::application::prompting::token_budget::{
    estimate_tokens, TokenBudget, MAX_CONTEXT_TOKENS, MESSAGE_OVERHEAD_TOKENS,
};
use crate::application::prompting::{CharacterContext, PromptAssembler, PromptContext};
use crate::domain::model::agent::Role;
use crate::domain::model::game::GameId;
use crate::domain::model::generation::{Generation, PendingInput, PendingRow};
use crate::domain::model::generation_parameters::{CallSettings, GenerationParameters};
use crate::domain::model::llm_message::LlmMessagesFilter;
use crate::domain::model::lorebook::{
    CharacterMode, EntryMode, LoadedEntries, LoadedEntryKey, LoreEntry, Lorebook, UnpromptedEntry,
    UnpromptedEntryKind,
};
use crate::domain::model::prompt_part::PromptPart;
use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::card_change::CardChanges;
use crate::domain::model::memory_entry::MemoryEntries;
use crate::domain::model::rewrite::DraftOf;
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense, DEFAULT_MAX_HISTORY_TOKENS};
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::domain::model::state::event_record::EventRecord;
use crate::application::prompting::RewriteBlock;
use crate::test_support::fixtures::{
    capture_info_logs, default_story_row, prompt_block, TestSwipeState,
};
use crate::test_support::prompt_scene::{prompt_preset, TestPromptScene};
use crate::test_support::{
    make_test_recorder, make_test_recorder_with_storage, ModelCall, ScriptedModel,
};
use crate::domain::model::state::generation_status::{GenerationFailure, GenerationFailureKind};

struct Fixture {
    scene: TestPromptScene,
}

impl Fixture {
    fn new() -> Self {
        Self {
            scene: TestPromptScene::standard(),
        }
    }

    fn narration<'a>(
        &'a self,
        history: &'a [StoryRow],
        user_message: &'a str,
    ) -> NarrationCase<'a> {
        self.case_for(
            Generation::Narration { guide: None },
            history,
            Some(user_message),
        )
    }

    fn case_for<'a>(
        &'a self,
        generation: Generation,
        history: &'a [StoryRow],
        input: Option<&'a str>,
    ) -> NarrationCase<'a> {
        let scene = &self.scene;
        NarrationCase {
            generation,
            values: NarrationValues {
                world: &scene.world,
                narrative_perspective: NarrativePerspective::Second,
                narrative_tense: NarrativeTense::Present,
                room: scene.room(),
                characters: CharacterContext {
                    all_characters: &scene.characters,
                    characters_present: &scene.present,
                },
                persona: &scene.persona,
                history,
                input,
                memory_entries: MemoryEntries::none(),
                card_changes: CardChanges::none(),
                loaded_entries: LoadedEntries::none(),
                held_by_repeating_triggers: PromptContext::empty_held(),
                authors_note: "",
                current_objectives: &[],
                due_nudges: &[],
                objective_progress:
                    crate::domain::model::state::objective_progress::ObjectiveProgress::none(),
            },
        }
    }
}

const TYPED_INPUT: &str = "I try the door.";

struct NarrationCase<'a> {
    generation: Generation,
    values: NarrationValues<'a>,
}

impl NarrationCase<'_> {
    fn impersonating(mut self, direction: Option<String>) -> Self {
        self.generation = Generation::Impersonate { direction };
        self
    }
}

fn narrator(model: Arc<ScriptedModel>) -> Narrator {
    let recorder = make_test_recorder(model);
    Narrator::new(PromptAssembler, recorder)
}

fn narrate_with(
    model: &Arc<ScriptedModel>,
    case: &NarrationCase,
    preset: &PromptPreset,
    budget: TokenBudget,
) -> Result<Narrated, GenerationFailure> {
    narrate_on(&narrator(Arc::clone(model)), case, preset, budget)
}

fn narrate_on(
    narrator: &Narrator,
    case: &NarrationCase,
    preset: &PromptPreset,
    budget: TokenBudget,
) -> Result<Narrated, GenerationFailure> {
    let call = CallSettings::of(
        CallSettings::default().connection,
        &preset.parameters,
        budget.max_output_tokens,
        GameId(7),
    );
    let writing = Writing::Generation(&case.generation);
    let reserved = narrator.reserve_cut(writing, &case.values, preset, budget);
    narrator.narrate(writing, &case.values, preset, &call, budget, &reserved)
}

fn sent_prompt(case: &NarrationCase, preset: &PromptPreset) -> ModelCall {
    let model = Arc::new(match case.generation {
        Generation::Event(_) => ScriptedModel::new().event_narration("You look around."),
        _ => ScriptedModel::new().narration("You look around."),
    });
    narrate_with(&model, case, preset, TokenBudget::fallback()).expect("a narration is a result");
    prompt_of(&model)
}

fn prompt_of(model: &ScriptedModel) -> ModelCall {
    model
        .calls()
        .into_iter()
        .next()
        .expect("the narrator makes one call")
}

fn event_record() -> EventRecord {
    EventRecord {
        trigger_key: "the_gate_opens".to_string(),
        repeat: false,
        header_name: "The gate opens".to_string(),
        direction: "the gate swings open".to_string(),
    }
}

#[test]
fn test_each_generation_makes_its_user_message_and_flags() {
    let fixture = Fixture::new();
    let history = fixture.scene.history.clone();
    let rows = [
        (
            Generation::Narration {
                guide: Some("Add tension.".to_string()),
            },
            Some("I open the door."),
            "I open the door.",
            Some("Add tension."),
            true,
        ),
        (
            Generation::Impersonate {
                direction: Some("Ask about the gate.".to_string()),
            },
            None,
            "Ask about the gate.",
            None,
            false,
        ),
        (
            Generation::Event(Box::new(event_record())),
            None,
            "Previous narration:\nYou enter the inn.\n\nTrigger direction: the gate swings open\n\nContinue the scene naturally",
            None,
            true,
        ),
    ];

    for (generation, input, message, guide, player_layer) in rows {
        let label = format!("{:?}", generation.kind());
        let case = fixture.case_for(generation, &history, input);

        let user = sent_prompt(&case, &prompt_preset()).user_prompt();

        let rendered = prompt_block(&user, "<PlayerInput>", "</PlayerInput>");
        assert!(
            rendered.contains(message),
            "{label}: the user message: {rendered}"
        );
        assert_eq!(
            user.contains("<Persona>"),
            player_layer,
            "{label}: the player layer: {user}"
        );
        assert!(
            user.contains("<CharacterCards>"),
            "{label}: all modes receive <CharacterCards>: {user}"
        );
        assert!(
            user.contains(DRAMATIC_IRONY_CLOSING_LINE),
            "{label}: all modes receive the dramatic-irony closing line: {user}"
        );
        assert_eq!(
            prompt_block(&user, "<CharactersPresent>", "</CharactersPresent>"),
            "<CharactersPresent>Test Character</CharactersPresent>",
            "{label}: names-only present block: {user}"
        );
        match guide {
            Some(guide) => assert!(user.contains(guide), "{label}: the guide: {user}"),
            None => assert!(!user.contains("<Guide>"), "{label}: no guide: {user}"),
        }
    }
}

#[test]
fn test_a_pending_typed_input_gives_the_prompt_of_the_same_input_saved() {
    let fixture = Fixture::new();
    let mut saved = fixture.scene.history.clone();
    saved.push(StoryRow {
        id: 2,
        text: TYPED_INPUT.to_string(),
        timestamp: chrono::Utc::now() - chrono::Duration::hours(1),
        ..default_story_row(MessageType::Input)
    });
    let pending_input = PendingInput::new(
        &PendingRow::new(TYPED_INPUT),
        &TestSwipeState::in_room("room_1"),
    );
    let mut pending = fixture.scene.history.clone();
    pending.push(pending_input.story_row(2));

    let saved_case = fixture.narration(&saved, TYPED_INPUT);
    let pending_case = fixture.narration(&pending, TYPED_INPUT);
    assert_eq!(saved_case.values.input, Some(TYPED_INPUT));
    assert_eq!(pending_case.values.input, Some(TYPED_INPUT));

    let saved_call = sent_prompt(&saved_case, &prompt_preset());
    let pending_call = sent_prompt(&pending_case, &prompt_preset());
    assert_eq!(
        pending_call.system_prompt(),
        saved_call.system_prompt(),
        "the system prompt does not depend on the save of the Input"
    );
    assert_eq!(
        pending_call.parts, saved_call.parts,
        "every message is the one that the saved Input gives"
    );
    assert_eq!(
        pending_call.settings, saved_call.settings,
        "the call settings, max_tokens among them, are the ones that the saved Input gives"
    );
}

#[test]
fn test_a_continue_whose_input_left_the_history_still_sends_that_input() {
    let fixture = Fixture::new();
    let mut ends_in_input = fixture.scene.history.clone();
    ends_in_input.push(StoryRow {
        id: 2,
        text: "I wait.".to_string(),
        message_type: MessageType::Input,
        ..default_story_row(MessageType::Input)
    });
    let no_history_space = TokenBudget {
        max_history_tokens: 0,
        ..TokenBudget::fallback()
    };
    let case = fixture.narration(&ends_in_input, "");
    let model = Arc::new(ScriptedModel::new().narration("Narration."));

    narrate_with(&model, &case, &prompt_preset(), no_history_space)
        .expect("a narration is a result");

    let user = prompt_of(&model).user_prompt();
    assert!(
        user.contains("<PlayerInput>\nI wait.\n</PlayerInput>"),
        "the history keeps no entry, so the Input that ends the window goes in as the Player Input: {user}"
    );
}

#[test]
fn test_the_response_length_is_clamped_to_the_room_the_prompt_leaves() {
    let fixture = Fixture::new();
    let small_window = TokenBudget {
        max_context_tokens: 2048,
        max_history_tokens: DEFAULT_MAX_HISTORY_TOKENS,
        max_output_tokens: 2000,
    };
    let case = fixture.narration(&fixture.scene.history, TYPED_INPUT);
    let model = Arc::new(ScriptedModel::new().narration("Narration."));

    narrate_with(&model, &case, &prompt_preset(), small_window).expect("a narration is a result");

    let call = prompt_of(&model);
    let tokens_of = |part: &PromptPart| estimate_tokens(&part.text) + MESSAGE_OVERHEAD_TOKENS;
    let system_tokens = tokens_of(&call.parts[0]);
    let tokens_after_system: usize = call.parts[1..].iter().map(tokens_of).sum();
    let room_the_prompt_leaves = small_window
        .response_tokens(system_tokens, tokens_after_system)
        .expect("the prompt fits the window");
    assert!(
        room_the_prompt_leaves < small_window.max_output_tokens,
        "the window must clamp the asked length, or the test shows nothing: {room_the_prompt_leaves}"
    );
    assert_eq!(
        call.settings.max_tokens, room_the_prompt_leaves,
        "the call sends the clamped length, not the asked one"
    );
}

#[test]
fn test_the_preset_samplers_and_the_game_reach_the_model_call() {
    let tuned = PromptPreset {
        parameters: GenerationParameters {
            temperature: Some(0.45),
            top_p: Some(0.85),
            custom: serde_json::json!({"top_k": 30})
                .as_object()
                .unwrap()
                .clone(),
        },
        ..prompt_preset()
    };
    let fixture = Fixture::new();
    let budget = TokenBudget {
        max_context_tokens: MAX_CONTEXT_TOKENS,
        max_history_tokens: DEFAULT_MAX_HISTORY_TOKENS,
        max_output_tokens: 700,
    };
    for case in [
        fixture.narration(&fixture.scene.history, TYPED_INPUT),
        fixture
            .narration(&fixture.scene.history, TYPED_INPUT)
            .impersonating(None),
    ] {
        let model = Arc::new(ScriptedModel::new().narration("Narration."));

        narrate_on(&narrator(Arc::clone(&model)), &case, &tuned, budget)
            .expect("a narration is a result");

        let sent = prompt_of(&model).settings;
        assert_eq!(sent.temperature, Some(0.45));
        assert_eq!(sent.top_p, Some(0.85));
        assert_eq!(sent.custom["top_k"], serde_json::json!(30));
        assert_eq!(sent.game, Some(GameId(7)));
        assert_eq!(
            sent.max_tokens, 700,
            "the call asks for the budget's Max output tokens"
        );
    }
}

#[test]
fn test_empty_narration_records_failed_call_and_returns_empty_text() {
    let fixture = Fixture::new();
    let case = fixture.narration(&fixture.scene.history, TYPED_INPUT);
    let budget = TokenBudget {
        max_context_tokens: MAX_CONTEXT_TOKENS,
        max_history_tokens: DEFAULT_MAX_HISTORY_TOKENS,
        max_output_tokens: 700,
    };
    let empty_answers = [
        (
            "empty once the line-break tags are taken out",
            ScriptedModel::new().narration("<br>   "),
        ),
        (
            "empty on the wire",
            ScriptedModel::new().empty_on_the_wire(Role::Narrator),
        ),
    ];

    for (which, scripted) in empty_answers {
        let storage = Arc::new(Storage::new_in_memory());
        let recorder = make_test_recorder_with_storage(Arc::new(scripted), Arc::clone(&storage));
        let narrator = Narrator::new(PromptAssembler, recorder);

        let failure = narrate_on(&narrator, &case, &prompt_preset(), budget)
            .expect_err("an empty Narration must fail");
        assert_eq!(failure.kind, GenerationFailureKind::EmptyText, "{which}");

        let saved = storage
            .list_latest_llm_messages(LlmMessagesFilter::All, 5)
            .expect("list reads")
            .pop()
            .expect("an empty Narration must still save an LLM call row");
        assert!(
            saved.error_message.is_some(),
            "{which}: an empty Narration must be recorded as failed so Narrator degrades: {saved:?}"
        );
    }
}

#[test]
fn test_narrator_scans_input_continue_guide_and_impersonate_direction_for_keyed_lore() {
    let mut fixture = Fixture::new();
    let mut katryn = crate::test_support::TestCharacter::named("katryn", "Katryn");
    katryn.sheet.description = "Hidden courier from the north.".to_string();
    katryn.sheet.secrets = "Carries a forged seal.".to_string();
    fixture.scene.characters.push(katryn);
    fixture.scene.world.lorebook = Lorebook {
        character_modes: vec![CharacterMode {
            character_id: "katryn".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["Katryn".to_string()],
        }],
        entries: vec![LoreEntry {
            key: "vault".to_string(),
            name: "Obsidian Vault".to_string(),
            text: "Beneath the chapel.".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["vault".to_string()],
        }],
    };
    fixture.scene.history = vec![StoryRow {
        id: 1,
        text: "You enter the inn.".to_string(),
        ..default_story_row(MessageType::Narration)
    }];

    let mut action_history = fixture.scene.history.clone();
    action_history.push(StoryRow::typed_input(2, "Ask about Katryn.".to_string()));
    let action_case = fixture.case_for(
        Generation::Narration { guide: None },
        &action_history,
        Some("Ask about Katryn."),
    );
    let action_prompt = sent_prompt(&action_case, &prompt_preset()).user_prompt();
    assert!(action_prompt.contains("<LoadedLore>\nAdded to the story here:\n--- Katryn ---"));
    assert!(!action_prompt.contains("Obsidian Vault"));

    let continue_case = fixture.case_for(
        Generation::Narration {
            guide: Some("Reveal the vault door.".to_string()),
        },
        &fixture.scene.history,
        None,
    );
    let continue_prompt = sent_prompt(&continue_case, &prompt_preset()).user_prompt();
    assert!(continue_prompt.contains("--- Obsidian Vault ---\nBeneath the chapel."));
    assert!(!continue_prompt.contains("Hidden courier from the north."));

    let imp_case = fixture.case_for(
        Generation::Impersonate {
            direction: Some("Mention the vault.".to_string()),
        },
        &fixture.scene.history,
        None,
    );
    let imp_prompt = sent_prompt(&imp_case, &prompt_preset()).user_prompt();
    assert!(imp_prompt.contains("<CharacterCards>"));
    assert!(imp_prompt.contains("--- Obsidian Vault ---\nBeneath the chapel."));
    assert!(imp_prompt.contains(DRAMATIC_IRONY_CLOSING_LINE));
}

#[test]
fn test_narrator_resurfaces_pre_cut_entry_via_guide_and_impersonate_after_history_cut() {
    let mut fixture = Fixture::new();
    let mut katryn = crate::test_support::TestCharacter::named("katryn", "Katryn");
    katryn.sheet.description = "Courier loaded before the cut.".to_string();
    fixture.scene.characters.push(katryn);
    fixture.scene.world.lorebook = Lorebook {
        character_modes: vec![CharacterMode {
            character_id: "katryn".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["Katryn".to_string()],
        }],
        entries: vec![],
    };
    let filler = "The quiet corridor stretches onward step after step. ".repeat(6);
    let mut history = vec![StoryRow {
        id: 1,
        text: "You enter the gate.".to_string(),
        ..default_story_row(MessageType::Narration)
    }];
    for id in 2..=36 {
        let msg_type = if id % 2 == 0 {
            MessageType::Input
        } else {
            MessageType::Narration
        };
        history.push(StoryRow {
            id,
            text: format!("Turn {id}: {filler}"),
            ..default_story_row(msg_type)
        });
    }
    let mut loaded = LoadedEntries::new();
    loaded.record_if_absent(
        crate::domain::model::lorebook::LoadedEntryKey::Character("katryn".to_string()),
        2,
    );

    let budget = TokenBudget {
        max_context_tokens: 1800,
        max_history_tokens: 700,
        max_output_tokens: 200,
    };

    for writing in [
        Generation::Narration {
            guide: Some("Bring Katryn back into the room.".to_string()),
        },
        Generation::Impersonate {
            direction: Some("Ask where Katryn went.".to_string()),
        },
    ] {
        let mut case = fixture.case_for(writing, &history, None);
        case.values.loaded_entries = &loaded;
        let model = Arc::new(ScriptedModel::new().narration("Ok."));
        let narr = narrator(Arc::clone(&model));
        let reserved = narr.reserve_cut(
            Writing::Generation(&case.generation),
            &case.values,
            &prompt_preset(),
            budget,
        );
        assert!(!reserved.cut().blocks().is_empty());
        narr.narrate(
            Writing::Generation(&case.generation),
            &case.values,
            &prompt_preset(),
            &CallSettings::default(),
            budget,
            &reserved,
        )
        .expect("narrate succeeds");
        let sent = prompt_of(&model).user_prompt();
        assert!(
            sent.contains("--- Katryn ---\nDescription: Courier loaded before the cut."),
            "steering text resurfaces pre-cut Katryn: {sent}"
        );
    }
}

#[test]
fn test_narration_and_event_record_unprompted_entries_while_impersonate_and_draft_record_none() {
    let mut fixture = Fixture::new();
    let mut katryn = crate::test_support::TestCharacter::named("katryn", "Katryn");
    katryn.sheet.description = "Courier from the north.".to_string();
    let mut bren = crate::test_support::TestCharacter::named("bren", "Bren");
    bren.sheet.description = "Loaded via Input.".to_string();
    fixture.scene.characters.push(katryn);
    fixture.scene.characters.push(bren);
    fixture.scene.world.lorebook = Lorebook {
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
        entries: vec![
            LoreEntry {
                key: "rosa_org".to_string(),
                name: "R.O.S.A.".to_string(),
                text: "Always present.".to_string(),
                mode: EntryMode::AlwaysOn,
                keys: vec!["R.O.S.A.".to_string()],
            },
            LoreEntry {
                key: "vault".to_string(),
                name: "Obsidian Vault".to_string(),
                text: "Beneath the chapel.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["vault".to_string()],
            },
        ],
    };
    fixture.scene.history = vec![
        StoryRow {
            id: 1,
            text: "You enter the inn.".to_string(),
            ..default_story_row(MessageType::Narration)
        },
        StoryRow::typed_input(2, "Ask Bren about the chapel.".to_string()),
    ];

    let storage = Arc::new(Storage::new_in_memory());
    let scripted = Arc::new(
        ScriptedModel::new()
            .narration("Test Character and Bren speak of R.O.S.A., Katryn, and the vault.")
            .event_narration("A bell tolls for Katryn inside the vault.")
            .narration("I ask Katryn about the vault.")
            .narration("Draft naming Katryn and the vault."),
    );
    let recorder = make_test_recorder_with_storage(scripted, Arc::clone(&storage));
    let narr = Narrator::new(PromptAssembler, recorder);

    let narration_case = fixture.narration(&fixture.scene.history, "Ask Bren about the chapel.");
    let narration_logs = capture_info_logs(|| {
        narrate_on(
            &narr,
            &narration_case,
            &prompt_preset(),
            TokenBudget::fallback(),
        )
        .expect("narration succeeds");
    });

    let event_case = fixture.case_for(
        Generation::Event(Box::new(event_record())),
        &fixture.scene.history,
        None,
    );
    let event_logs = capture_info_logs(|| {
        narrate_on(
            &narr,
            &event_case,
            &prompt_preset(),
            TokenBudget::fallback(),
        )
        .expect("event narration succeeds");
    });

    let impersonate_case = fixture
        .narration(&fixture.scene.history, "")
        .impersonating(Some("Say something.".to_string()));
    let impersonate_logs = capture_info_logs(|| {
        narrate_on(
            &narr,
            &impersonate_case,
            &prompt_preset(),
            TokenBudget::fallback(),
        )
        .expect("impersonate succeeds");
    });

    let draft_logs = capture_info_logs(|| {
        let draft_writing = Writing::Draft(RewriteBlock {
            of: DraftOf::Narration,
            current_text: "Original text.",
            chat: &[],
        });
        let draft_values = fixture.narration(&fixture.scene.history, "").values;
        let call = CallSettings::of(
            CallSettings::default().connection,
            &prompt_preset().parameters,
            500,
            GameId(7),
        );
        let reserved = narr.reserve_cut(
            draft_writing,
            &draft_values,
            &prompt_preset(),
            TokenBudget::fallback(),
        );
        narr.narrate(
            draft_writing,
            &draft_values,
            &prompt_preset(),
            &call,
            TokenBudget::fallback(),
            &reserved,
        )
        .expect("draft succeeds");
    });

    let saved = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .expect("list reads");
    assert_eq!(saved.len(), 4);

    let expected_unprompted = vec![
        UnpromptedEntry {
            kind: UnpromptedEntryKind::Character,
            key: "katryn".to_string(),
            name: "Katryn".to_string(),
        },
        UnpromptedEntry {
            kind: UnpromptedEntryKind::Lore,
            key: "vault".to_string(),
            name: "Obsidian Vault".to_string(),
        },
    ];
    assert_eq!(saved[0].unprompted_entries, expected_unprompted);
    assert_eq!(saved[0].error_message, None);
    assert_eq!(saved[1].unprompted_entries, expected_unprompted);
    assert_eq!(saved[1].error_message, None);
    assert!(
        saved[2].unprompted_entries.is_empty(),
        "Impersonate must record no unprompted entries"
    );
    assert!(
        saved[3].unprompted_entries.is_empty(),
        "Draft must record no unprompted entries"
    );
    assert!(narration_logs.contains("Narration named unprompted keyed entries"));
    assert!(event_logs.contains("Narration named unprompted keyed entries"));
    assert!(!impersonate_logs.contains("Narration named unprompted keyed entries"));
    assert!(!draft_logs.contains("Narration named unprompted keyed entries"));
}

#[test]
fn test_narration_records_pre_cut_dropped_keyed_entry_as_unprompted_when_named() {
    let mut fixture = Fixture::new();
    let mut katryn = crate::test_support::TestCharacter::named("katryn", "Katryn");
    katryn.sheet.description = "Courier loaded before the cut.".to_string();
    fixture.scene.characters.push(katryn);
    fixture.scene.world.lorebook = Lorebook {
        character_modes: vec![CharacterMode {
            character_id: "katryn".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["Katryn".to_string()],
        }],
        entries: vec![],
    };
    let filler = "The quiet corridor stretches onward step after step. ".repeat(6);
    let mut history = vec![StoryRow {
        id: 1,
        text: "You enter the gate.".to_string(),
        ..default_story_row(MessageType::Narration)
    }];
    for id in 2..=36 {
        let msg_type = if id % 2 == 0 {
            MessageType::Input
        } else {
            MessageType::Narration
        };
        history.push(StoryRow {
            id,
            text: format!("Turn {id}: {filler}"),
            ..default_story_row(msg_type)
        });
    }
    let mut loaded = LoadedEntries::new();
    loaded.record_if_absent(LoadedEntryKey::Character("katryn".to_string()), 2);

    let budget = TokenBudget {
        max_context_tokens: 1800,
        max_history_tokens: 700,
        max_output_tokens: 200,
    };
    let mut case = fixture.case_for(Generation::Narration { guide: None }, &history, None);
    case.values.loaded_entries = &loaded;

    let storage = Arc::new(Storage::new_in_memory());
    let scripted = Arc::new(ScriptedModel::new().narration("Katryn waits ahead."));
    let recorder = make_test_recorder_with_storage(scripted, Arc::clone(&storage));
    let narr = Narrator::new(PromptAssembler, recorder);

    let reserved = narr.reserve_cut(
        Writing::Generation(&case.generation),
        &case.values,
        &prompt_preset(),
        budget,
    );
    assert!(!reserved.cut().blocks().is_empty());
    narr.narrate(
        Writing::Generation(&case.generation),
        &case.values,
        &prompt_preset(),
        &CallSettings::default(),
        budget,
        &reserved,
    )
    .expect("narrate succeeds");

    let saved = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 5)
        .expect("list reads")
        .pop()
        .expect("saved");
    assert_eq!(
        saved.unprompted_entries,
        vec![UnpromptedEntry {
            kind: UnpromptedEntryKind::Character,
            key: "katryn".to_string(),
            name: "Katryn".to_string(),
        }],
        "a keyed entry dropped by a history cut was not in the prompt, so naming it records it"
    );
}

#[test]
fn test_the_direction_of_the_current_objective_shows_only_in_a_call_that_writes_the_story() {
    use crate::domain::model::objective::Objective;

    let fixture = Fixture::new();
    let history = fixture.scene.history.clone();
    let objective = Objective {
        key: "arrive".to_string(),
        direction: "The storm presses against the shutters.".to_string(),
        done_when: None,
        done_by: None,
        needs: vec![],
        material: vec![],
    };
    let lead_in = "Where the author wants the story to go next. It has not happened unless the story above shows it.";
    let shown =
        format!("<Objective>\n{lead_in}\nThe storm presses against the shutters.\n</Objective>");
    let rewrite = |of: DraftOf| RewriteBlock {
        of,
        current_text: "Original text.",
        chat: &[],
    };
    let narration = Generation::Narration { guide: None };
    let event = Generation::Event(Box::new(event_record()));
    let impersonate = Generation::Impersonate { direction: None };
    let typed_input_draft = Generation::TypedInputDraft;
    let writings: [(&str, Writing, bool); 6] = [
        ("Narration", Writing::Generation(&narration), true),
        ("event Narration", Writing::Generation(&event), true),
        (
            "Rewrite of a Narration",
            Writing::Draft(rewrite(DraftOf::Narration)),
            true,
        ),
        ("Impersonate", Writing::Generation(&impersonate), false),
        (
            "Draft of typed input",
            Writing::Generation(&typed_input_draft),
            false,
        ),
        (
            "Rewrite of an Input",
            Writing::Draft(rewrite(DraftOf::Input)),
            false,
        ),
    ];

    for (label, writing, sees_it) in writings {
        let model = Arc::new(if label == "event Narration" {
            ScriptedModel::new().event_narration("You look around.")
        } else {
            ScriptedModel::new().narration("You look around.")
        });
        let mut values = fixture.narration(&history, "I look.").values;
        values.current_objectives = std::slice::from_ref(&objective);
        let preset = prompt_preset();
        let narrator = narrator(Arc::clone(&model));
        let call = CallSettings::of(
            CallSettings::default().connection,
            &preset.parameters,
            500,
            GameId(7),
        );
        let reserved = narrator.reserve_cut(writing, &values, &preset, TokenBudget::fallback());
        narrator
            .narrate(
                writing,
                &values,
                &preset,
                &call,
                TokenBudget::fallback(),
                &reserved,
            )
            .unwrap_or_else(|_| panic!("{label} writes"));

        let user = prompt_of(&model).user_prompt();
        assert_eq!(user.contains(&shown), sees_it, "{label}: {user}");
        assert_eq!(user.contains(lead_in), sees_it, "{label}: {user}");
    }
}

#[test]
fn test_only_narration_event_and_narration_rewrite_receive_nudges() {
    let fixture = Fixture::new();
    let history = fixture.scene.history.clone();
    let nudge = "Laurie stifles a yawn.".to_string();
    let lead_in = "The narrator may let the Characters or the world bring this up, and the player may decline it.";
    let event_generation = Generation::Event(Box::new(event_record()));
    let impersonate = Generation::Impersonate { direction: None };
    let typed_input_draft = Generation::TypedInputDraft;
    let narration = Generation::Narration { guide: None };
    let rewrite = |of| RewriteBlock {
        of,
        current_text: "The fire crackles.",
        chat: &[],
    };
    let writings = [
        ("Narration", Writing::Generation(&narration), true),
        (
            "event Narration",
            Writing::Generation(&event_generation),
            true,
        ),
        (
            "Rewrite of a Narration",
            Writing::Draft(rewrite(DraftOf::Narration)),
            true,
        ),
        ("Impersonate", Writing::Generation(&impersonate), false),
        (
            "Draft of typed input",
            Writing::Generation(&typed_input_draft),
            false,
        ),
        (
            "Rewrite of an Input",
            Writing::Draft(rewrite(DraftOf::Input)),
            false,
        ),
    ];

    for (label, writing, sees_it) in writings {
        let model = Arc::new(if label == "event Narration" {
            ScriptedModel::new().event_narration("A knock sounds.")
        } else {
            ScriptedModel::new().narration("A quiet reply.")
        });
        let mut values = fixture.narration(&history, "I nod.").values;
        values.due_nudges = std::slice::from_ref(&nudge);
        let preset = prompt_preset();
        let narrator = narrator(Arc::clone(&model));
        let call = CallSettings::of(
            CallSettings::default().connection,
            &preset.parameters,
            500,
            GameId(7),
        );
        let reserved = narrator.reserve_cut(writing, &values, &preset, TokenBudget::fallback());
        narrator
            .narrate(
                writing,
                &values,
                &preset,
                &call,
                TokenBudget::fallback(),
                &reserved,
            )
            .unwrap_or_else(|_| panic!("{label} writes"));

        let user = prompt_of(&model).user_prompt();
        assert_eq!(user.contains("<Nudge>"), sees_it, "{label}: {user}");
        assert_eq!(user.contains(lead_in), sees_it, "{label}: {user}");
        assert_eq!(user.contains(&nudge), sees_it, "{label}: {user}");
    }
}
