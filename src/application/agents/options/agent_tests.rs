use std::collections::HashMap;
use std::sync::Arc;

use crate::adapters::driven::storage::Storage;
use crate::application::agents::options::agent::OptionsGeneratorAgent;
use crate::application::prompting::token_budget::{
    estimate_tokens, TokenBudget, MESSAGE_OVERHEAD_TOKENS, SAFETY_MARGIN_TOKENS,
};
use crate::application::agents::trait_def::EndOfJobAgent;
use crate::domain::model::agent::{AgentSettings, HookInput, WorldView};
use crate::domain::model::character::CharacterCard;
use crate::domain::model::lorebook::LoadedEntries;
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::test_support::fixtures::{
    create_test_world, default_story_row, prompt_block, TestMap, TestCharacter, TestPersona,
};
use crate::test_support::{
    sent_user_text, make_test_recorder, make_test_recorder_with_storage, ScriptedModel,
};
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::game::GameId;
use crate::domain::model::llm_message::{CallKind, LlmMessagesFilter};

const SET_A: &str = "<suggestion>Search the desk</suggestion>\
<suggestion>Question the guard</suggestion><suggestion>Leave the hall</suggestion>";

fn options_agent(model: Arc<ScriptedModel>) -> OptionsGeneratorAgent {
    OptionsGeneratorAgent::new(make_test_recorder(model))
}

struct Scene {
    world: crate::domain::model::world::WorldCard,
    map: crate::domain::model::map::MapDef,
    persona: crate::domain::model::character::PersonaCard,
    added_rooms: HashMap<String, crate::domain::model::map::Room>,
    characters: HashMap<String, CharacterCard>,
    present: Vec<CharacterCard>,
    loaded_entries: LoadedEntries,
    story: Vec<StoryRow>,
}

impl Scene {
    fn new() -> Self {
        let map = TestMap::single_room("start");
        let persona = TestPersona::standard();
        let present = vec![TestCharacter::named("character_1", "Test Character")];
        let characters = present
            .iter()
            .map(|character| (character.id.clone(), character.clone()))
            .collect();
        Self {
            world: create_test_world(),
            map,
            persona,
            added_rooms: HashMap::new(),
            characters,
            present,
            loaded_entries: LoadedEntries::new(),
            story: vec![StoryRow {
                message_type: MessageType::Narration,
                text: "The innkeeper glances your way.".to_string(),
                ..default_story_row(MessageType::Narration)
            }],
        }
    }

    fn with_present(mut self, present: Vec<CharacterCard>) -> Self {
        self.present = present;
        self
    }

    fn world(&self) -> WorldView<'_> {
        WorldView {
            world: &self.world,
            room: self.map.get_room_by_id("start"),
            added_rooms: &self.added_rooms,
            map: &self.map,
            persona: &self.persona,
            characters: &self.characters,
            present: self.present.clone(),
            loaded_entries: &self.loaded_entries,
        }
    }

    fn input<'a>(&'a self, world: &'a WorldView<'a>) -> HookInput<'a> {
        HookInput {
            text: Some("You look around the inn."),
            story: &self.story,
            world,
            direction: None,
        }
    }
}

#[test]
fn test_a_parsed_answer_is_the_offered_set() {
    let scene = Scene::new();
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    let world = scene.world();
    let offered = options_agent(Arc::clone(&model))
        .run(
            &scene.input(&world),
            &AgentSettings::default(),
            TokenBudget::fallback(),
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
            .options("<suggestion>Search the desk</suggestion>"),
    );
    let world = scene.world();
    let offered = options_agent(Arc::clone(&model))
        .run(
            &scene.input(&world),
            &AgentSettings::default(),
            TokenBudget::fallback(),
        )
        .expect("the second answer is an offered set");

    assert_eq!(offered.0, vec!["Search the desk"]);
}

#[test]
fn test_the_settings_preset_reaches_the_prompt() {
    let scene = Scene::new();
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    let settings = AgentSettings {
        preset: Some("Offer {{option_count}} bold moves for {{user}}.".to_string()),
        ..Default::default()
    };
    let world = scene.world();
    options_agent(Arc::clone(&model))
        .run(&scene.input(&world), &settings, TokenBudget::fallback())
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
    let world = scene.world();
    options_agent(Arc::clone(&model))
        .run(
            &scene.input(&world),
            &AgentSettings::default(),
            TokenBudget::fallback(),
        )
        .expect("a parsed answer is an offered set");

    let call = model.calls().into_iter().next().expect("one call");
    assert!(
        call.system_prompt()
            .contains("pickable next-turn options for"),
        "the fallback prompt must name what it is: {}",
        call.system_prompt()
    );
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

    let world = scene.world();
    agent
        .run(
            &scene.input(&world),
            &AgentSettings::default(),
            TokenBudget::fallback(),
        )
        .expect("a parsed answer is an offered set");

    let recorded = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .expect("the LLM message read back");
    let call = recorded.last().expect("the call is recorded");
    assert_eq!(call.agent_name, "options");
    assert_eq!(call.call_kind, Some(CallKind::Options));
    assert!(call.error_message.is_none());
    assert!(sent_user_text(call).contains("<CurrentRoom>"));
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

    let world = scene.world();
    agent
        .run(
            &scene.input(&world),
            &AgentSettings::default(),
            TokenBudget::fallback(),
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
                "LLM Error: Failed to parse LLM response as options as `<suggestion>` tags, \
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
    let world = scene.world();
    options_agent(Arc::clone(&model))
        .run(
            &scene.input(&world),
            &AgentSettings::default(),
            TokenBudget::fallback(),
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
    scene.characters.insert(card.id.clone(), card.clone());
    scene.present = vec![card];
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    let world = scene.world();
    options_agent(Arc::clone(&model))
        .run(
            &scene.input(&world),
            &AgentSettings::default(),
            TokenBudget::fallback(),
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
    let world = scene.world();
    options_agent(Arc::clone(&model))
        .run(
            &scene.input(&world),
            &AgentSettings::default(),
            TokenBudget::fallback(),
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
    let settings = AgentSettings {
        preset: Some("Offer {{option_count}} moves.".to_string()),
        option_count: Some(5),
        ..Default::default()
    };
    let world = scene.world();
    options_agent(Arc::clone(&model))
        .run(&scene.input(&world), &settings, TokenBudget::fallback())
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
    let world = scene.world();
    options_agent(Arc::clone(&model))
        .run(
            &scene.input(&world),
            &AgentSettings::default(),
            TokenBudget::fallback(),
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
    let call = CallSettings {
        max_tokens: 300,
        temperature: Some(1.2),
        top_p: Some(0.95),
        custom: serde_json::json!({"min_p": 0.05})
            .as_object()
            .unwrap()
            .clone(),
        game: Some(GameId(7)),
        ..CallSettings::default()
    };
    let settings = AgentSettings {
        call: call.clone(),
        ..Default::default()
    };
    let world = scene.world();
    options_agent(Arc::clone(&model))
        .run(
            &scene.input(&world),
            &settings,
            TokenBudget {
                max_output_tokens: 300,
                ..TokenBudget::fallback()
            },
        )
        .expect("a parsed answer is an offered set");

    let sent = model.calls().into_iter().next().expect("one call");
    assert_eq!(sent.settings, call);
}

#[test]
fn test_the_call_asks_for_the_room_its_prompt_leaves_in_the_window() {
    let scene = Scene::new();
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    let window = 8_192;
    let budget = TokenBudget {
        max_context_tokens: window,
        max_output_tokens: 32_768,
        ..TokenBudget::fallback()
    };
    let world = scene.world();
    options_agent(Arc::clone(&model))
        .run(&scene.input(&world), &AgentSettings::default(), budget)
        .expect("a parsed answer is a result");

    let sent = model.calls().into_iter().next().expect("one call");
    let prompt_tokens = estimate_tokens(&sent.system_prompt())
        + estimate_tokens(&sent.user_prompt())
        + 2 * MESSAGE_OVERHEAD_TOKENS;
    let asked = sent.settings.max_tokens as usize;
    assert!(
        asked < 32_768,
        "the window, not Max output, limits the call: {asked}"
    );
    assert!(
        prompt_tokens + asked + SAFETY_MARGIN_TOKENS as usize <= window as usize,
        "the prompt of {prompt_tokens} tokens, the {asked} output tokens and the safety margin fit the window"
    );
}

#[test]
fn test_the_option_count_of_the_settings_sets_the_text_and_the_cap() {
    let scene = Scene::new();
    let model = Arc::new(ScriptedModel::new().options(
        "<suggestion>One</suggestion><suggestion>Two</suggestion>\
         <suggestion>Three</suggestion><suggestion>Four</suggestion>",
    ));
    let settings = AgentSettings {
        preset: Some("Offer {{option_count}} moves.".to_string()),
        option_count: Some(2),
        ..Default::default()
    };
    let world = scene.world();

    let offered = options_agent(Arc::clone(&model))
        .run(&scene.input(&world), &settings, TokenBudget::fallback())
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
        "<suggestion>One</suggestion><suggestion>Two</suggestion>\
         <suggestion>Three</suggestion><suggestion>Four</suggestion>",
    ));
    let settings = AgentSettings {
        preset: Some("Offer {{option_count}} moves.".to_string()),
        ..Default::default()
    };
    let world = scene.world();

    let offered = options_agent(Arc::clone(&model))
        .run(&scene.input(&world), &settings, TokenBudget::fallback())
        .expect("a parsed answer is an offered set");

    let call = model.calls().into_iter().next().expect("one call");
    assert!(
        call.system_prompt().contains("Offer 3 moves."),
        "{}",
        call.system_prompt()
    );
    assert_eq!(offered.0.len(), 3);
}
