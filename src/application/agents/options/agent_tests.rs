use std::collections::HashMap;
use std::sync::Arc;

use crate::adapters::driven::storage::Storage;
use crate::application::agents::options::agent::OptionsGeneratorAgent;
use crate::application::agents::trait_def::EndOfJobAgent;
use crate::domain::model::agent::{AgentSettings, HookInput, WorldView};
use crate::domain::model::character::CharacterCard;
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::test_support::fixtures::{
    default_story_row, prompt_block, TestMap, TestCharacter, TestPersona,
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
    map: crate::domain::model::map::MapDef,
    persona: crate::domain::model::character::PersonaCard,
    added_rooms: HashMap<String, crate::domain::model::map::Room>,
    characters: HashMap<String, CharacterCard>,
    present: Vec<CharacterCard>,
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
            map,
            persona,
            added_rooms: HashMap::new(),
            characters,
            present,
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
            room: self.map.get_room_by_id("start"),
            added_rooms: &self.added_rooms,
            map: &self.map,
            persona: &self.persona,
            characters: &self.characters,
            present: &self.present,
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
        .run(&scene.input(&world), &AgentSettings::default())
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
        .run(&scene.input(&world), &AgentSettings::default())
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
        .run(&scene.input(&world), &settings)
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
        .run(&scene.input(&world), &AgentSettings::default())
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
        .run(&scene.input(&world), &AgentSettings::default())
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
        .run(&scene.input(&world), &AgentSettings::default())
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
fn test_the_card_list_renders_in_character_id_order() {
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
        .run(&scene.input(&world), &AgentSettings::default())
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
        "the cards render in id order: {present_block}"
    );
}

#[test]
fn test_a_cards_text_renders_its_placeholders() {
    let mut card = TestCharacter::named("character_1", "Test Character");
    card.sheet.description = "A friend of {{user}}.".to_string();
    let scene = Scene::new().with_present(vec![card]);
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    let world = scene.world();
    options_agent(Arc::clone(&model))
        .run(&scene.input(&world), &AgentSettings::default())
        .expect("a parsed answer is an offered set");

    let call = model.calls().into_iter().next().expect("one call");
    let present_block = prompt_block(
        &call.user_prompt(),
        "<CharactersPresent>",
        "</CharactersPresent>",
    );
    assert!(
        present_block.contains(&format!("A friend of {}.", scene.persona.sheet.name)),
        "the card text renders its placeholders: {present_block}"
    );
    assert!(
        !present_block.contains("{{user}}"),
        "no raw placeholder reaches the model: {present_block}"
    );
}

#[test]
fn test_a_cards_option_count_renders_the_preset_count() {
    let mut card = TestCharacter::named("character_1", "Test Character");
    card.sheet.description = "One of {{option_count}} faces.".to_string();
    let scene = Scene::new().with_present(vec![card]);
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    let settings = AgentSettings {
        preset: Some("Offer {{option_count}} moves.".to_string()),
        option_count: Some(5),
        ..Default::default()
    };
    let world = scene.world();
    options_agent(Arc::clone(&model))
        .run(&scene.input(&world), &settings)
        .expect("a parsed answer is an offered set");

    let call = model.calls().into_iter().next().expect("one call");
    let present_block = prompt_block(
        &call.user_prompt(),
        "<CharactersPresent>",
        "</CharactersPresent>",
    );
    assert!(
        present_block.contains("One of 5 faces."),
        "the card text renders the count of the preset: {present_block}"
    );
}

#[test]
fn test_the_closing_line_names_no_count() {
    let scene = Scene::new();
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    let world = scene.world();
    options_agent(Arc::clone(&model))
        .run(&scene.input(&world), &AgentSettings::default())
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
        job: None,
    };
    let settings = AgentSettings {
        call: call.clone(),
        ..Default::default()
    };
    let world = scene.world();
    options_agent(Arc::clone(&model))
        .run(&scene.input(&world), &settings)
        .expect("a parsed answer is an offered set");

    let sent = model.calls().into_iter().next().expect("one call");
    assert_eq!(sent.settings, call);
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
        .run(&scene.input(&world), &settings)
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
        .run(&scene.input(&world), &settings)
        .expect("a parsed answer is an offered set");

    let call = model.calls().into_iter().next().expect("one call");
    assert!(
        call.system_prompt().contains("Offer 3 moves."),
        "{}",
        call.system_prompt()
    );
    assert_eq!(offered.0.len(), 3);
}

#[test]
fn test_direction_from_hook_input_reaches_user_prompt() {
    let scene = Scene::new();
    let model = Arc::new(ScriptedModel::new().options(SET_A));
    let world = scene.world();
    let mut input = scene.input(&world);
    input.direction = Some("focus on sneaking out");

    options_agent(Arc::clone(&model))
        .run(&input, &AgentSettings::default())
        .expect("a parsed answer is an offered set");

    let call = model.calls().into_iter().next().expect("one call");
    assert!(
        call.user_prompt().contains(
            "<Direction>\nTake the following into special consideration for these options: \
             focus on sneaking out\n</Direction>"
        ),
        "user prompt should include the HookInput direction: {}",
        call.user_prompt()
    );
}
