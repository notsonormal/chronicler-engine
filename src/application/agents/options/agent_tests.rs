use std::collections::BTreeSet;
use std::sync::Arc;

use crate::adapters::driven::storage::Storage;
use crate::application::agents::options::agent::OptionsGeneratorAgent;
use crate::application::agents::trait_def::EndOfJobAgent;
use crate::application::prompting::token_budget::{message_tokens, TokenBudget};
use crate::domain::model::agent::{OptionsHookInput, StoryHookInput};
use crate::domain::model::card_change::CardChanges;
use crate::domain::model::character::CharacterCard;
use crate::domain::model::game::GameId;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_message::{CallKind, LlmMessagesFilter};
use crate::domain::model::lorebook::{LoadedEntries, LoadedEntryKey};
use crate::domain::model::memory_entry::MemoryEntries;
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::test_support::fixtures::{
    create_test_world, default_story_row, prompt_block, TestCharacter, TestMap, TestPersona,
};
use crate::test_support::{
    make_test_recorder, make_test_recorder_with_storage, sent_user_text, ScriptedModel,
};

const SET_A: &str = "<Suggestion>Search the desk</Suggestion>\
<Suggestion>Question the guard</Suggestion><Suggestion>Leave the hall</Suggestion>";

fn options_agent(model: Arc<ScriptedModel>) -> OptionsGeneratorAgent {
    OptionsGeneratorAgent::new(make_test_recorder(model))
}

fn empty_options_preset() -> PromptPreset {
    PromptPreset {
        preset_type: PresetType::Options,
        ..Default::default()
    }
}

fn preset_with_role(role: &str, option_count: Option<u32>) -> PromptPreset {
    PromptPreset {
        role: Some(role.to_string()),
        preset_type: PresetType::Options,
        option_count,
        ..Default::default()
    }
}

struct Scene {
    world: crate::domain::model::world::WorldCard,
    map: crate::domain::model::map::MapDef,
    persona: crate::domain::model::character::PersonaCard,
    all_characters: Vec<CharacterCard>,
    present: Vec<CharacterCard>,
    loaded_entries: LoadedEntries,
    held: BTreeSet<LoadedEntryKey>,
    memory_entries: MemoryEntries,
    card_changes: CardChanges,
    story: Vec<StoryRow>,
}

impl Scene {
    fn new() -> Self {
        let map = TestMap::single_room("start");
        let persona = TestPersona::standard();
        let present = vec![TestCharacter::named("character_1", "Test Character")];
        Self {
            world: create_test_world(),
            map,
            persona,
            all_characters: present.clone(),
            present,
            loaded_entries: LoadedEntries::new(),
            held: BTreeSet::new(),
            memory_entries: MemoryEntries::default(),
            card_changes: CardChanges::default(),
            story: vec![StoryRow {
                message_type: MessageType::Narration,
                text: "The innkeeper glances your way.".to_string(),
                ..default_story_row(MessageType::Narration)
            }],
        }
    }

    fn with_present(mut self, present: Vec<CharacterCard>) -> Self {
        self.all_characters = present.clone();
        self.present = present;
        self
    }

    fn input(&self) -> OptionsHookInput<'_> {
        OptionsHookInput {
            story: StoryHookInput {
                world: &self.world,
                narrative_perspective: Default::default(),
                narrative_tense: Default::default(),
                room: self
                    .map
                    .get_room_by_id("start")
                    .expect("single_room map has 'start'"),
                all_characters: &self.all_characters,
                characters_present: &self.present,
                persona: &self.persona,
                history: &self.story,
                memory_entries: &self.memory_entries,
                card_changes: &self.card_changes,
                loaded_entries: &self.loaded_entries,
                held_by_repeating_triggers: &self.held,
                authors_note: "",
                objective_progress:
                    crate::domain::model::state::objective_progress::ObjectiveProgress::none(),
            },
            current_objectives: &[],
            due_nudges: &[],
            direction: None,
        }
    }
}

#[test]
fn test_a_parsed_answer_is_the_offered_set() {
    let scene = Scene::new();
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    let offered = options_agent(Arc::clone(&model))
        .run(
            &scene.input(),
            &empty_options_preset(),
            &CallSettings::default(),
        )
        .expect("a parsed answer is an offered set");

    assert_eq!(
        offered.0,
        vec!["Search the desk", "Question the guard", "Leave the hall"]
    );
}

#[test]
fn test_an_answer_with_no_option_is_read_again() {
    let scene = Scene::new();
    let model = Arc::new(
        ScriptedModel::new()
            .options("The model rambled about the weather.")
            .options("<Suggestion>Search the desk</Suggestion>"),
    );
    let offered = options_agent(Arc::clone(&model))
        .run(
            &scene.input(),
            &empty_options_preset(),
            &CallSettings::default(),
        )
        .expect("the second answer is an offered set");

    assert_eq!(offered.0, vec!["Search the desk"]);
}

#[test]
fn test_the_settings_preset_reaches_the_prompt() {
    let scene = Scene::new();
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    let preset = preset_with_role("Offer {{option_count}} bold moves for {{user}}.", None);
    options_agent(Arc::clone(&model))
        .run(&scene.input(), &preset, &CallSettings::default())
        .expect("a parsed answer is an offered set");

    let call = model.calls().into_iter().next().expect("one call");
    assert!(
        call.system_prompt().contains(&format!(
            "Offer 3 bold moves for {}.",
            scene.persona.sheet.name
        )),
        "the preset's macros must render: {}",
        call.system_prompt()
    );
}

#[test]
fn test_without_a_preset_the_fallback_prompt_renders_its_macros() {
    let scene = Scene::new();
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    options_agent(Arc::clone(&model))
        .run(
            &scene.input(),
            &empty_options_preset(),
            &CallSettings::default(),
        )
        .expect("a parsed answer is an offered set");

    let call = model.calls().into_iter().next().expect("one call");
    assert!(
        call.system_prompt().contains("pickable next options for"),
        "the fallback prompt must name what it is: {}",
        call.system_prompt()
    );
    for required in [
        "narrator reference only",
        "Persona card",
        "established relationships with",
        "unintroduced people",
        "unseen places",
        "unrevealed facts",
    ] {
        assert!(
            call.system_prompt().contains(required),
            "the fallback prompt must carry knowledge-boundary phrase {required:?}: {}",
            call.system_prompt()
        );
    }
    for forbidden_tag in ["<WorldLore>", "<LoadedLore>", "<GameState>", "<Objective>"] {
        assert!(
            !call.system_prompt().contains(forbidden_tag),
            "the fallback prompt must not enumerate XML tag {forbidden_tag:?}: {}",
            call.system_prompt()
        );
    }
    assert!(
        !call.system_prompt().contains("{{"),
        "no macro may reach the model: {}",
        call.system_prompt()
    );
}

#[test]
fn test_a_good_call_is_recorded_with_its_prompts() {
    let storage = Arc::new(Storage::new_in_memory());
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    let recorder = make_test_recorder_with_storage(model, Arc::clone(&storage));
    let agent = OptionsGeneratorAgent::new(recorder);
    let scene = Scene::new();

    agent
        .run(
            &scene.input(),
            &empty_options_preset(),
            &CallSettings::default(),
        )
        .expect("a parsed answer is an offered set");

    let recorded = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .expect("the LLM message read back");
    let call = recorded.last().expect("the call is recorded");
    assert_eq!(call.agent_name, "options");
    assert_eq!(call.call_kind, Some(CallKind::Options));
    assert!(call.error_message.is_none());
    assert!(sent_user_text(call).contains("<GameState>"));
}

#[test]
fn test_an_answer_with_no_option_is_recorded_with_the_readers_error() {
    let storage = Arc::new(Storage::new_in_memory());
    let model = Arc::new(
        ScriptedModel::new()
            .options("The model rambled about the weather.")
            .options(SET_A),
    );
    let recorder = make_test_recorder_with_storage(model, Arc::clone(&storage));
    let agent = OptionsGeneratorAgent::new(recorder);
    let scene = Scene::new();

    agent
        .run(
            &scene.input(),
            &empty_options_preset(),
            &CallSettings::default(),
        )
        .expect("the second answer is an offered set");

    let mut recorded = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .expect("the LLM message read back");
    recorded.sort_by_key(|call| call.id);
    assert!(
        recorded
            .iter()
            .all(|call| call.call_kind == Some(CallKind::Options))
    );
    let errors: Vec<_> = recorded
        .iter()
        .map(|call| call.error_message.as_deref())
        .collect();
    assert_eq!(
        errors,
        vec![
            Some(
                "LLM Error: Failed to parse LLM response as options as `<Suggestion>` tags, \
                 a numbered list or `Suggestion N:` lines: the answer has none of these shapes"
            ),
            None,
        ]
    );
}

#[test]
fn test_present_names_render_in_character_id_order() {
    let cards = vec![
        TestCharacter::named("c", "Cid"),
        TestCharacter::named("a", "Ada"),
        TestCharacter::named("b", "Bea"),
    ];
    let present = vec![cards[2].clone(), cards[0].clone(), cards[1].clone()];
    let scene = Scene::new().with_present(present);
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    options_agent(Arc::clone(&model))
        .run(
            &scene.input(),
            &empty_options_preset(),
            &CallSettings::default(),
        )
        .expect("a parsed answer is an offered set");

    let call = model.calls().into_iter().next().expect("one call");
    let present_block = prompt_block(
        &call.user_prompt(),
        "<CharactersPresent>",
        "</CharactersPresent>",
    );
    let positions: Vec<usize> = ["Ada", "Bea", "Cid"]
        .iter()
        .map(|name| {
            present_block
                .find(name)
                .unwrap_or_else(|| panic!("{name} renders: {present_block}"))
        })
        .collect();
    assert!(
        positions.windows(2).all(|pair| pair[0] < pair[1]),
        "present Character names render in id order: {present_block}"
    );
}

#[test]
fn test_a_persona_and_world_render_their_placeholders() {
    let mut scene = Scene::new();
    scene.world.global_rules = vec!["Protect {{user}} in the hall.".to_string()];
    scene.world.description = "The manor awaits {{user}}.".to_string();
    scene.persona.sheet.description = "Heir known as {{user}}.".to_string();
    let mut card = TestCharacter::named("character_1", "Test Character");
    card.sheet.description = "Character detail for {{user}}.".to_string();
    scene.all_characters = vec![card.clone()];
    scene.present = vec![card];
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    options_agent(Arc::clone(&model))
        .run(
            &scene.input(),
            &empty_options_preset(),
            &CallSettings::default(),
        )
        .expect("a parsed answer is an offered set");

    let call = model.calls().into_iter().next().expect("one call");
    let system = call.system_prompt();
    let user = call.user_prompt();
    assert!(
        system.contains("Protect Hero in the hall."),
        "global_rules render placeholders: {system}"
    );
    assert!(
        user.contains("The manor awaits Hero.")
            && user.contains("Heir known as Hero.")
            && user.contains("Character detail for Hero."),
        "WorldLore, Persona, and CharacterCards render placeholders: {user}"
    );
    let present_block = prompt_block(&user, "<CharactersPresent>", "</CharactersPresent>");
    assert_eq!(
        present_block,
        "<CharactersPresent>Test Character</CharactersPresent>"
    );
    assert!(
        !user.contains("{{user}}"),
        "raw placeholders do not reach the model: {user}"
    );
}

#[test]
fn test_empty_present_renders_nobody_in_options() {
    let scene = Scene::new().with_present(vec![]);
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    options_agent(Arc::clone(&model))
        .run(
            &scene.input(),
            &empty_options_preset(),
            &CallSettings::default(),
        )
        .expect("a parsed answer is an offered set");

    let call = model.calls().into_iter().next().expect("one call");
    assert_eq!(
        prompt_block(
            &call.user_prompt(),
            "<CharactersPresent>",
            "</CharactersPresent>"
        ),
        "<CharactersPresent>nobody</CharactersPresent>"
    );
}

#[test]
fn test_the_option_count_renders_the_preset_count() {
    let mut scene = Scene::new();
    scene.world.global_rules = vec!["Generate {{option_count}} moves.".to_string()];
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    let preset = preset_with_role("Offer {{option_count}} moves.", Some(5));
    options_agent(Arc::clone(&model))
        .run(&scene.input(), &preset, &CallSettings::default())
        .expect("a parsed answer is an offered set");

    let call = model.calls().into_iter().next().expect("one call");
    let system = call.system_prompt();
    assert!(
        system.contains("Offer 5 moves.") && system.contains("Generate 5 moves."),
        "the preset and rules render the option count: {system}"
    );
}

#[test]
fn test_the_closing_line_names_no_count() {
    let scene = Scene::new();
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    options_agent(Arc::clone(&model))
        .run(
            &scene.input(),
            &empty_options_preset(),
            &CallSettings::default(),
        )
        .expect("a parsed answer is an offered set");

    let call = model.calls().into_iter().next().expect("one call");
    let expected = "Based on the scene above, respond with options in the format the system \
         instructions specify. Each option is a possible player move — something the protagonist \
         could say or do next — not a story outcome or another character's reaction.";
    assert!(
        call.user_prompt().contains(expected),
        "the closing line is the whole sentence: {}",
        call.user_prompt()
    );
}

#[test]
fn test_the_call_settings_reach_the_model_call() {
    let scene = Scene::new();
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    let mut connection = CallSettings::default().connection;
    connection.max_output_tokens = Some(300);
    let call = CallSettings {
        max_tokens: 300,
        temperature: Some(1.2),
        top_p: Some(0.95),
        custom: serde_json::json!({"min_p": 0.05})
            .as_object()
            .unwrap()
            .clone(),
        game: Some(GameId(7)),
        connection,
        ..CallSettings::default()
    };
    options_agent(Arc::clone(&model))
        .run(&scene.input(), &empty_options_preset(), &call)
        .expect("a parsed answer is an offered set");

    let sent = model.calls().into_iter().next().expect("one call");
    assert_eq!(sent.settings, call);
}

#[test]
fn test_the_call_asks_for_the_room_its_prompt_leaves_in_the_window() {
    let scene = Scene::new();
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    let window = 8_192;
    let mut connection = CallSettings::default().connection;
    connection.max_context_tokens = Some(window);
    connection.max_output_tokens = Some(32_768);
    let call = CallSettings::new(connection.clone(), 32_768);
    options_agent(Arc::clone(&model))
        .run(&scene.input(), &empty_options_preset(), &call)
        .expect("a parsed answer is a result");

    let sent = model.calls().into_iter().next().expect("one call");
    let system_tokens = message_tokens(&sent.parts[0].text);
    let tokens_after_system: usize = sent.parts[1..]
        .iter()
        .map(|p| message_tokens(&p.text))
        .sum();
    let expected = TokenBudget::of(&connection)
        .response_tokens(system_tokens, tokens_after_system)
        .expect("fits in window");
    assert_eq!(sent.settings.max_tokens, expected);
}

#[test]
fn test_the_option_count_of_the_settings_sets_the_text_and_the_cap() {
    let scene = Scene::new();
    let model = Arc::new(ScriptedModel::new().options(
        "<Suggestion>One</Suggestion><Suggestion>Two</Suggestion>\
         <Suggestion>Three</Suggestion><Suggestion>Four</Suggestion>",
    ));
    let preset = preset_with_role("Offer {{option_count}} moves.", Some(2));

    let offered = options_agent(Arc::clone(&model))
        .run(&scene.input(), &preset, &CallSettings::default())
        .expect("a parsed answer is an offered set");

    let call = model.calls().into_iter().next().expect("one call");
    assert!(
        call.system_prompt().contains("Offer 2 moves."),
        "{}",
        call.system_prompt()
    );
    assert_eq!(offered.0, ["One", "Two"]);
}

#[test]
fn test_without_an_option_count_the_default_of_three_applies() {
    let scene = Scene::new();
    let model = Arc::new(ScriptedModel::new().options(
        "<Suggestion>One</Suggestion><Suggestion>Two</Suggestion>\
         <Suggestion>Three</Suggestion><Suggestion>Four</Suggestion>",
    ));
    let preset = preset_with_role("Offer {{option_count}} moves.", None);

    let offered = options_agent(Arc::clone(&model))
        .run(&scene.input(), &preset, &CallSettings::default())
        .expect("a parsed answer is an offered set");

    let call = model.calls().into_iter().next().expect("one call");
    assert!(
        call.system_prompt().contains("Offer 3 moves."),
        "{}",
        call.system_prompt()
    );
    assert_eq!(offered.0.len(), 3);
}
