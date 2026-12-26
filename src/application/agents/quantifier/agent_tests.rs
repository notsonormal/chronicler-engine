use std::collections::HashMap;
use std::sync::Arc;

use crate::application::agents::quantifier::agent::QuantifierAgent;
use crate::application::agents::trait_def::AfterNarrationAgent;
use crate::domain::model::agent::{AgentSettings, HookInput, WorldView};
use crate::domain::model::quantifier::{AddedRoomRegion, QuantifierResult};
use crate::domain::model::character::CharacterCard;
use crate::domain::model::map::MapDef;
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::test_support::fixtures::{
    create_test_world, default_story_row, prompt_block, TestCharacter, TestMap, TestPersona,
};
use crate::test_support::{
    sent_system_text, sent_user_text, make_test_recorder, make_test_recorder_with_storage,
    ScriptedModel,
};
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::game::GameId;
use crate::domain::model::llm_message::{CallKind, LlmMessagesFilter};

const CHARACTER_ID: &str = "character_1";

fn quantifier(model: Arc<ScriptedModel>) -> QuantifierAgent {
    QuantifierAgent::new(make_test_recorder(model))
}

struct Turn {
    world: crate::domain::model::world::WorldCard,
    map: MapDef,
    persona: crate::domain::model::character::PersonaCard,
    added_rooms: HashMap<String, crate::domain::model::map::Room>,
    characters: HashMap<String, CharacterCard>,
    present: Vec<CharacterCard>,
    story: Vec<StoryRow>,
    text: String,
}

impl Turn {
    fn new() -> Self {
        let map = TestMap::single_room("start");
        let persona = TestPersona::standard();
        let present = vec![TestCharacter::named(CHARACTER_ID, "Test Character")];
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
            story: vec![StoryRow {
                message_type: MessageType::Narration,
                text: "The innkeeper glances your way.".to_string(),
                ..default_story_row(MessageType::Narration)
            }],
            text: "You look around the inn.".to_string(),
        }
    }

    fn with_no_history(mut self) -> Self {
        self.story.clear();
        self
    }

    fn with_cards(mut self, cards: Vec<CharacterCard>, present: Vec<CharacterCard>) -> Self {
        self.characters = cards
            .into_iter()
            .map(|character| (character.id.clone(), character))
            .collect();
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
            loaded_entries: crate::domain::model::lorebook::LoadedEntries::none(),
            current_objectives: vec![],
        }
    }

    fn input<'a>(&'a self, world: &'a WorldView<'a>) -> HookInput<'a> {
        HookInput {
            text: Some(&self.text),
            story: &self.story,
            world,
        }
    }
}

fn settings() -> AgentSettings {
    AgentSettings::default()
}

#[test]
fn test_the_agent_returns_a_quantifier_result() {
    let turn = Turn::new();
    let model = Arc::new(ScriptedModel::new().after_narration(
        r#"{"characters_present": ["character_1"], "movement": {"type": "Entering", "destination": "room2"}}"#,
    ));
    let world = turn.world();
    let result = quantifier(Arc::clone(&model))
        .run(&turn.input(&world), &settings())
        .expect("a parsed report is a result");

    assert_eq!(
        result,
        QuantifierResult {
            present: vec![CHARACTER_ID.to_string()],
            destination: Some("room2".to_string()),
            new_room_description: None,
            new_room_region: AddedRoomRegion::OfTheCurrentRoom,
        }
    );
}

#[test]
fn test_parsed_report_names_the_characters_present() {
    let turn = Turn::new();
    let model = Arc::new(
        ScriptedModel::new().after_narration(r#"{"characters_present": ["character_1"]}"#),
    );
    let world = turn.world();
    let result = quantifier(Arc::clone(&model))
        .run(&turn.input(&world), &settings())
        .expect("a parsed report is a result");

    assert_eq!(result.present, vec![CHARACTER_ID.to_string()]);
}

#[test]
fn test_an_answer_with_the_old_field_name_still_parses() {
    let turn = Turn::new();
    let model = Arc::new(ScriptedModel::new().after_narration(
        r#"{"npcs_in_room": ["character_1"], "movement": {"type": "Entering", "destination": "room2"}}"#,
    ));
    let world = turn.world();
    let result = quantifier(Arc::clone(&model))
        .run(&turn.input(&world), &settings())
        .expect("an answer with the old field is a result");

    assert_eq!(result.present, vec![CHARACTER_ID.to_string()]);
    assert_eq!(result.destination.as_deref(), Some("room2"));
}

#[test]
fn test_an_empty_report_replaces_the_scenes_characters() {
    let turn = Turn::new();
    let model = Arc::new(ScriptedModel::new().after_narration(r#"{"characters_present": []}"#));
    let world = turn.world();
    let result = quantifier(Arc::clone(&model))
        .run(&turn.input(&world), &settings())
        .expect("a parsed report is a result");

    assert!(
        result.present.is_empty(),
        "a report that names nobody beats the scene's Characters"
    );
}

#[test]
fn test_an_unknown_character_id_is_dropped() {
    let turn = Turn::new();
    let model = Arc::new(
        ScriptedModel::new()
            .after_narration(r#"{"characters_present": ["character_1", "someone_else"]}"#),
    );
    let world = turn.world();
    let result = quantifier(Arc::clone(&model))
        .run(&turn.input(&world), &settings())
        .expect("a parsed report is a result");

    assert_eq!(result.present, vec![CHARACTER_ID.to_string()]);
}

#[test]
fn test_parsed_report_names_the_room_the_player_enters() {
    let turn = Turn::new();
    let model = Arc::new(ScriptedModel::new().after_narration(
        r#"{"characters_present": [], "movement": {"type": "Entering", "destination": "room2"}}"#,
    ));
    let world = turn.world();
    let result = quantifier(Arc::clone(&model))
        .run(&turn.input(&world), &settings())
        .expect("a parsed report is a result");

    assert_eq!(result.destination.as_deref(), Some("room2"));
}

#[test]
fn test_an_unparseable_answer_keeps_the_scenes_characters() {
    let turn = Turn::new();
    let model = Arc::new(
        ScriptedModel::new()
            .after_narration("I cannot tell who is here.")
            .after_narration("Still no room report."),
    );
    let world = turn.world();
    let result = quantifier(Arc::clone(&model))
        .run(&turn.input(&world), &settings())
        .expect("the fallback is a result");

    assert_eq!(result.present, vec![CHARACTER_ID.to_string()]);
    assert_eq!(result.destination, None);
}

#[test]
fn test_a_low_confidence_answer_is_read_again() {
    let turn = Turn::new();
    let model = Arc::new(
        ScriptedModel::new()
            .after_narration("no report in this answer")
            .after_narration(
                r#"{"characters_present": [], "movement": {"type": "Entering", "destination": "room2"}}"#,
            ),
    );
    let world = turn.world();
    let result = quantifier(Arc::clone(&model))
        .run(&turn.input(&world), &settings())
        .expect("the second answer is a result");

    assert_eq!(model.calls().len(), 2, "the first answer is read again");
    assert_eq!(
        result,
        QuantifierResult {
            present: vec![],
            destination: Some("room2".to_string()),
            new_room_description: None,
            new_room_region: AddedRoomRegion::OfTheCurrentRoom,
        },
        "the second answer wins"
    );
}

#[test]
fn test_the_settings_preset_reaches_the_prompt() {
    let turn = Turn::new();
    let model = Arc::new(ScriptedModel::new().after_narration(r#"{"characters_present": []}"#));
    let settings = AgentSettings {
        preset: Some("Report the Characters for {{user}}.".to_string()),
        ..Default::default()
    };
    let world = turn.world();
    quantifier(Arc::clone(&model))
        .run(&turn.input(&world), &settings)
        .expect("a parsed report is an output");

    let call = model.calls().into_iter().next().expect("one call");
    assert!(
        call.system_prompt().contains(&format!(
            "Report the Characters for {}.",
            turn.persona.sheet.name
        )),
        "the preset's macros must render: {}",
        call.system_prompt()
    );
}

#[test]
fn test_a_good_call_is_recorded_with_its_prompts() {
    let storage = Arc::new(crate::adapters::driven::storage::Storage::new_in_memory());
    let model = Arc::new(ScriptedModel::new().after_narration(r#"{"characters_present": []}"#));
    let recorder = make_test_recorder_with_storage(model, Arc::clone(&storage));
    let agent = QuantifierAgent::new(recorder);
    let turn = Turn::new();

    let world = turn.world();
    agent
        .run(&turn.input(&world), &settings())
        .expect("a parsed report is an output");

    let recorded = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .expect("the LLM message read back");
    let call = recorded
        .last()
        .expect("the call is recorded, so the panel can show it");
    assert_eq!(call.agent_name, "quantifier");
    assert_eq!(call.call_kind, Some(CallKind::Quantifier));
    assert!(call.error_message.is_none());
    assert!(sent_user_text(call).contains("<CurrentRoom>"));
    assert!(!sent_system_text(call).is_empty());
}

#[test]
fn test_a_low_confidence_answer_is_recorded_with_the_readers_error() {
    let storage = Arc::new(crate::adapters::driven::storage::Storage::new_in_memory());
    let model = Arc::new(
        ScriptedModel::new()
            .after_narration(r#"{"characters_present": "nobody"}"#)
            .after_narration(r#"{"characters_present": []}"#),
    );
    let recorder = make_test_recorder_with_storage(model, Arc::clone(&storage));
    let agent = QuantifierAgent::new(recorder);
    let turn = Turn::new();

    let world = turn.world();
    agent
        .run(&turn.input(&world), &settings())
        .expect("the second answer is an output");

    let mut recorded = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .expect("the LLM message read back");
    recorded.sort_by_key(|call| call.id);
    assert!(
        recorded
            .iter()
            .all(|call| call.call_kind == Some(CallKind::Quantifier))
    );
    let errors: Vec<_> = recorded
        .iter()
        .map(|call| call.error_message.as_deref())
        .collect();
    assert_eq!(errors.len(), 2);
    let refused = errors[0].expect("the refused answer is recorded with its error");
    let json_error = refused
        .strip_prefix("LLM Error: Failed to parse LLM response as a room report: ")
        .and_then(|rest| rest.strip_suffix(", and no known Character id is in the text"))
        .expect("the error is the reader's words around the JSON error");
    assert!(!json_error.is_empty(), "the JSON error is present");
    assert_eq!(errors[1], None);
}

fn order_of(block: &str, names: &[&str]) -> Vec<usize> {
    names
        .iter()
        .map(|name| {
            block
                .find(name)
                .unwrap_or_else(|| panic!("{name} renders: {block}"))
        })
        .collect()
}

#[test]
fn test_both_card_lists_render_in_character_id_order() {
    let cards = vec![
        TestCharacter::named("c", "Cid"),
        TestCharacter::named("a", "Ada"),
        TestCharacter::named("b", "Bea"),
    ];
    let present = vec![cards[2].clone(), cards[0].clone(), cards[1].clone()];
    let turn = Turn::new().with_cards(cards, present);
    let model = Arc::new(ScriptedModel::new().after_narration(r#"{"characters_present": []}"#));
    let world = turn.world();
    quantifier(Arc::clone(&model))
        .run(&turn.input(&world), &settings())
        .expect("a parsed report is an output");

    let call = model.calls().into_iter().next().expect("one call");
    for (prompt, open, close) in [
        (
            &call.system_prompt(),
            "<AvailableCharacterIds>",
            "</AvailableCharacterIds>",
        ),
        (
            &call.user_prompt(),
            "<PreviousCharactersPresent>",
            "</PreviousCharactersPresent>",
        ),
    ] {
        let positions = order_of(&prompt_block(prompt, open, close), &["Ada", "Bea", "Cid"]);
        assert!(
            positions.windows(2).all(|pair| pair[0] < pair[1]),
            "{open} renders its cards in id order: {prompt}"
        );
    }
}

#[test]
fn test_a_cards_text_renders_its_placeholders() {
    let mut card = TestCharacter::named(CHARACTER_ID, "Test Character");
    card.sheet.description = "A friend of {{user}}.".to_string();
    let turn = Turn::new().with_cards(vec![card.clone()], vec![card]);
    let model = Arc::new(ScriptedModel::new().after_narration(r#"{"characters_present": []}"#));
    let world = turn.world();
    quantifier(Arc::clone(&model))
        .run(&turn.input(&world), &settings())
        .expect("a parsed report is an output");

    let call = model.calls().into_iter().next().expect("one call");
    let present = prompt_block(
        &call.user_prompt(),
        "<PreviousCharactersPresent>",
        "</PreviousCharactersPresent>",
    );
    assert!(
        present.contains(&format!("A friend of {}.", turn.persona.sheet.name)),
        "the card text renders its placeholders: {present}"
    );
    assert!(
        !present.contains("{{user}}"),
        "no raw placeholder reaches the model: {present}"
    );
}

#[test]
fn test_the_newest_message_renders_in_the_latest_message_block() {
    let turn = Turn::new().with_no_history();
    let model = Arc::new(ScriptedModel::new().after_narration(r#"{"characters_present": []}"#));
    let world = turn.world();
    quantifier(Arc::clone(&model))
        .run(&turn.input(&world), &settings())
        .expect("a parsed report is an output");

    let call = model.calls().into_iter().next().expect("one call");
    assert!(
        call.user_prompt()
            .contains("<LatestMessage>\n  You look around the inn.\n</LatestMessage>\n\n"),
        "the block holds the saved text and no name prefix: {}",
        call.user_prompt()
    );
    assert!(
        call.user_prompt().contains("happens in <LatestMessage>"),
        "the closing sentence names the block: {}",
        call.user_prompt()
    );
    assert!(
        !call.user_prompt().contains("LatestNarration"),
        "no older tag name reaches the model: {}",
        call.user_prompt()
    );
}

#[test]
fn test_the_call_settings_reach_the_model_call() {
    let turn = Turn::new();
    let model = Arc::new(ScriptedModel::new().after_narration(r#"{"characters_present": []}"#));
    let mut connection = CallSettings::default().connection;
    connection.max_output_tokens = Some(300);
    let call = CallSettings {
        max_tokens: 300,
        temperature: Some(0.2),
        top_p: Some(0.8),
        custom: serde_json::json!({"top_k": 20})
            .as_object()
            .unwrap()
            .clone(),
        game: Some(GameId(7)),
        connection,
        ..CallSettings::default()
    };
    let settings = AgentSettings {
        call: call.clone(),
        ..Default::default()
    };
    let world = turn.world();
    quantifier(Arc::clone(&model))
        .run(&turn.input(&world), &settings)
        .expect("a parsed report is an output");

    let sent = model.calls().into_iter().next().expect("one call");
    assert_eq!(sent.settings, call);
}

#[test]
fn test_the_call_asks_for_the_room_its_prompt_leaves_in_the_window() {
    let turn = Turn::new();
    let model = Arc::new(ScriptedModel::new().after_narration(r#"{"characters_present": []}"#));
    let window = 8_192;
    let mut connection = CallSettings::default().connection;
    connection.max_context_tokens = Some(window);
    connection.max_output_tokens = Some(32_768);
    let settings = AgentSettings {
        call: CallSettings::new(connection, 32_768),
        ..Default::default()
    };
    let world = turn.world();
    quantifier(Arc::clone(&model))
        .run(&turn.input(&world), &settings)
        .expect("a parsed answer is a result");

    let sent = model.calls().into_iter().next().expect("one call");
    sent.assert_asks_for_the_room_left_in(window);
}

#[test]
fn test_the_quantifier_prompt_omits_world_story_frame_and_writing_style() {
    use crate::domain::model::template::STORY_FRAME_LEAD_IN;

    let mut turn = Turn::new();
    turn.world.story_frame = "Unique story frame text.".to_string();
    turn.world.writing_style = "Unique writing style text.".to_string();
    let model = Arc::new(ScriptedModel::new().after_narration(r#"{"characters_present": []}"#));
    let world = turn.world();
    quantifier(Arc::clone(&model))
        .run(&turn.input(&world), &settings())
        .expect("a parsed report is an output");

    let sent = model.calls().into_iter().next().expect("one call");
    let combined = format!("{}\n{}", sent.system_prompt(), sent.user_prompt());
    for forbidden in [
        "Unique story frame text.",
        "Unique writing style text.",
        "<StoryFrame>",
        "<WorldWritingStyle>",
        STORY_FRAME_LEAD_IN,
    ] {
        assert!(
            !combined.contains(forbidden),
            "Quantifier prompt must omit {forbidden:?}: {combined}"
        );
    }
}
