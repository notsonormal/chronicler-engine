use std::collections::HashMap;
use std::sync::Arc;

use crate::adapters::driven::llm::providers::MockBackend;
use crate::application::agents::quantifier::types::{
    MovementType, QuantifierConfidence, QuantifierPromptContext, QuantifierReading,
};
use crate::application::agents::room_context::AgentRoomContext;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::domain::model::agent::Role;
use crate::domain::model::character::CharacterCard;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::map::{MapDef, Overworld, Region, Room};
use crate::domain::model::state::message_types::StoryRow;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::test_support::fixtures::{create_test_world, TestCharacter, TestPersona, TestSwipeState};
use crate::test_support::quantifier::{make_character, make_room};
use crate::adapters::driven::storage::Storage;
use crate::domain::model::llm_message::LlmMessagesFilter;
use crate::test_support::{
    analysis_report, make_test_recorder, make_test_recorder_with_storage, ScriptedModel,
};

use super::orchestration::{determine_characters_present, quantify_room_with_llm_call};

fn recorder_with(model: Arc<ScriptedModel>) -> Arc<LlmCallRecorder> {
    make_test_recorder(model)
}

#[test]
fn test_quantifier_retry_on_low_confidence() {
    let room = make_room();
    let carla = make_character("carla", "Carla");
    let all_characters = vec![carla];
    let previous_characters: Vec<CharacterCard> = vec![];
    let history: Vec<StoryRow> = vec![];

    let context = QuantifierPromptContext {
        room_context: AgentRoomContext {
            room: &room,
            characters_present: &previous_characters,
            recent_history: &history,
            persona: &TestPersona::standard(),
        },
        all_known_characters: &all_characters,
        all_regions: &[],
        all_rooms: &[],
        latest_message: "I look around.",
        quantifier_prompt_override: None,
    };

    let recorder = make_test_recorder(Arc::new(MockBackend::default().with_prompt_responses(
        vec![
            "I am not sure what to say here.".to_string(),
            r#"{"characters_present": ["carla"], "movement": {"type": null}}"#.to_string(),
        ],
    )));
    let result = quantify_room_with_llm_call(&context, recorder.as_ref(), &CallSettings::default());

    assert_eq!(result.characters.character_ids, vec!["carla".to_string()]);
    assert_eq!(result.characters.confidence, QuantifierConfidence::High);
    assert_eq!(result.movement.movement_type, None);
}

#[test]
fn test_quantifier_no_retry_when_high_confidence() {
    let room = make_room();
    let carla = make_character("carla", "Carla");
    let all_characters = vec![carla];
    let previous_characters: Vec<CharacterCard> = vec![];
    let history: Vec<StoryRow> = vec![];

    let context = QuantifierPromptContext {
        room_context: AgentRoomContext {
            room: &room,
            characters_present: &previous_characters,
            recent_history: &history,
            persona: &TestPersona::standard(),
        },
        all_known_characters: &all_characters,
        all_regions: &[],
        all_rooms: &[],
        latest_message: "I look around.",
        quantifier_prompt_override: None,
    };

    let recorder = make_test_recorder(Arc::new(MockBackend::default().with_prompt_responses(
        vec![r#"{"characters_present": ["carla"], "movement": {"type": null}}"#.to_string()],
    )));
    let result = quantify_room_with_llm_call(&context, recorder.as_ref(), &CallSettings::default());

    assert_eq!(result.characters.confidence, QuantifierConfidence::High);
}

fn display_name_for_id(id: &str) -> String {
    match id {
        "carla" => "Carla".to_string(),
        "gabriella" => "Gabriella".to_string(),
        other => other.to_string(),
    }
}

fn character_map_from_ids(ids: &[String]) -> HashMap<String, CharacterCard> {
    ids.iter()
        .map(|id| TestCharacter::named(id, &display_name_for_id(id)))
        .map(|character| (character.id.clone(), character))
        .collect()
}

fn map_with_room(room: &Room) -> MapDef {
    MapDef {
        overworld: Overworld {
            id: "test_overworld".to_string(),
            name: "Test Overworld".to_string(),
            regions: vec![Region {
                id: "test_region".to_string(),
                name: "Test Region".to_string(),
                rooms: vec![room.clone()],
            }],
        },
    }
}

fn determine_characters_with_room(
    state: &mut SwipeState,
    current_room: &Room,
    character_pool_ids: &[String],
    scene_characters: &[CharacterCard],
    latest_message: &str,
    recorder: &LlmCallRecorder,
) -> QuantifierReading {
    determine_characters_with_settings(
        state,
        current_room,
        character_pool_ids,
        scene_characters,
        latest_message,
        recorder,
        &crate::domain::model::agent::AgentSettings::default(),
    )
}

fn determine_characters_with_settings(
    state: &mut SwipeState,
    current_room: &Room,
    character_pool_ids: &[String],
    scene_characters: &[CharacterCard],
    latest_message: &str,
    recorder: &LlmCallRecorder,
    settings: &crate::domain::model::agent::AgentSettings,
) -> QuantifierReading {
    use crate::domain::model::agent::{HookInput, WorldView};
    use crate::domain::model::state::message_types::StoryRow;
    let map = map_with_room(current_room);
    let persona = TestPersona::standard();
    let characters = character_map_from_ids(character_pool_ids);
    state.scene.characters_present = scene_characters
        .iter()
        .map(|character| character.id.clone())
        .collect();
    let story: Vec<StoryRow> = Vec::new();
    let world_card = create_test_world();
    let world = WorldView {
        world: &world_card,
        room: Some(current_room),
        added_rooms: &std::collections::HashMap::new(),
        map: &map,
        persona: &persona,
        characters: &characters,
        present: scene_characters.to_vec(),
        loaded_entries: crate::domain::model::lorebook::LoadedEntries::none(),
        current_objectives: vec![],
    };
    let input = HookInput {
        text: Some(latest_message),
        story: &story,
        world: &world,
    };
    determine_characters_present(&input, recorder, settings)
        .expect("test should not fail hook-input resolution")
}

#[test]
fn test_determine_characters_high_confidence() {
    let mut state = TestSwipeState::in_room("hall");
    let room = make_room();

    let recorder = recorder_with(Arc::new(
        ScriptedModel::new().after_narration(analysis_report(&["carla"], Some("kitchen"))),
    ));
    let result = determine_characters_with_room(
        &mut state,
        &room,
        &["carla".to_string(), "gabriella".to_string()],
        &[],
        "test",
        recorder.as_ref(),
    );

    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.characters.confidence, QuantifierConfidence::High);
    assert_eq!(result.movement.movement_type, Some(MovementType::Entering));
    assert_eq!(result.movement.destination, Some("kitchen".to_string()));
}

#[test]
fn test_determine_characters_medium_confidence() {
    let mut state = TestSwipeState::in_room("hall");
    let room = make_room();

    let recorder = recorder_with(Arc::new(
        ScriptedModel::new().after_narration("Carla is standing in the room."),
    ));
    let result = determine_characters_with_room(
        &mut state,
        &room,
        &["carla".to_string()],
        &[],
        "test",
        recorder.as_ref(),
    );

    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.characters.confidence, QuantifierConfidence::Medium);
}

#[test]
fn test_a_prompt_that_leaves_no_room_in_the_window_sends_no_call_and_keeps_the_characters_present()
{
    let mut state = TestSwipeState::in_room("hall");
    let room = make_room();
    let model = Arc::new(
        ScriptedModel::new()
            .after_narration(analysis_report(&["gabriella"], Some("kitchen")))
            .optional(),
    );
    let recorder = recorder_with(Arc::clone(&model));
    let mut connection = CallSettings::default().connection;
    connection.max_context_tokens = Some(300);
    let settings = crate::domain::model::agent::AgentSettings {
        call: CallSettings::new(connection, 300),
        ..Default::default()
    };
    let scene_characters = vec![make_character("carla", "Carla")];

    let result = determine_characters_with_settings(
        &mut state,
        &room,
        &["carla".to_string(), "gabriella".to_string()],
        &scene_characters,
        "test",
        recorder.as_ref(),
        &settings,
    );

    assert!(
        model.calls().is_empty(),
        "a prompt past the window sends no call"
    );
    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.characters.confidence, QuantifierConfidence::Low);
    assert!(
        result.movement.movement_type.is_none(),
        "no movement is read"
    );
}

#[test]
fn test_determine_characters_low_confidence_fallback() {
    let mut state = TestSwipeState::in_room("hall");
    let room = make_room();

    // An answer that reads no known Character is refused and asked again, so the
    // fallback takes both attempts of `complete_and_read`.
    let recorder = recorder_with(Arc::new(
        ScriptedModel::new()
            .empty(Role::Quantifier)
            .empty(Role::Quantifier),
    ));
    let scene_characters = vec![
        make_character("carla", "Carla"),
        make_character("gabriella", "Gabriella"),
    ];
    let result = determine_characters_with_room(
        &mut state,
        &room,
        &["carla".to_string(), "gabriella".to_string()],
        &scene_characters,
        "test",
        recorder.as_ref(),
    );

    assert_eq!(result.characters.character_ids, vec!["carla", "gabriella"]);
    assert_eq!(result.characters.confidence, QuantifierConfidence::Low);
}

#[test]
fn test_determine_characters_filters_unknown_backend_ids() {
    let mut state = TestSwipeState::in_room("hall");
    let room = make_room();

    let recorder = recorder_with(Arc::new(
        ScriptedModel::new()
            .after_narration(analysis_report(&["carla", "unknown"], Some("kitchen"))),
    ));
    let result = determine_characters_with_room(
        &mut state,
        &room,
        &["carla".to_string()],
        &[],
        "test",
        recorder.as_ref(),
    );

    assert_eq!(result.characters.character_ids, vec!["carla"]);
}

#[test]
fn test_quantifier_retry_on_llm_error() {
    let room = make_room();
    let carla = make_character("carla", "Carla");
    let all_characters = vec![carla];
    let previous_characters: Vec<CharacterCard> = vec![];
    let history: Vec<StoryRow> = vec![];

    let context = QuantifierPromptContext {
        room_context: AgentRoomContext {
            room: &room,
            characters_present: &previous_characters,
            recent_history: &history,
            persona: &TestPersona::standard(),
        },
        all_known_characters: &all_characters,
        all_regions: &[],
        all_rooms: &[],
        latest_message: "I look around.",
        quantifier_prompt_override: None,
    };

    let recorder = recorder_with(Arc::new(
        ScriptedModel::new()
            .failed(Role::Quantifier)
            .after_narration(analysis_report(&["carla"], None)),
    ));
    let result = quantify_room_with_llm_call(&context, recorder.as_ref(), &CallSettings::default());

    assert_eq!(result.characters.character_ids, vec!["carla"]);
}

#[test]
fn test_the_request_lists_the_added_rooms_after_the_map_rooms_in_id_order() {
    use crate::domain::model::agent::{HookInput, WorldView};
    let room = make_room();
    let map = map_with_room(&room);
    let persona = TestPersona::standard();
    let characters = character_map_from_ids(&["carla".to_string()]);
    let added_rooms: HashMap<String, Room> = ["added_b_cellar", "added_a_chandlery"]
        .into_iter()
        .map(|id| {
            let name = id.trim_start_matches("added_").replace('_', " ");
            let region = (id == "added_b_cellar").then(|| "test_region".to_string());
            (
                id.to_string(),
                Room::added(id.to_string(), &name, "d", region),
            )
        })
        .collect();
    let world_card = create_test_world();
    let world = WorldView {
        world: &world_card,
        room: Some(&room),
        added_rooms: &added_rooms,
        map: &map,
        persona: &persona,
        characters: &characters,
        present: vec![],
        loaded_entries: crate::domain::model::lorebook::LoadedEntries::none(),
        current_objectives: vec![],
    };
    let story: Vec<StoryRow> = Vec::new();
    let input = HookInput {
        text: Some("test"),
        story: &story,
        world: &world,
    };
    let model = Arc::new(ScriptedModel::new().after_narration(analysis_report(&["carla"], None)));
    let recorder = recorder_with(Arc::clone(&model));

    determine_characters_present(
        &input,
        recorder.as_ref(),
        &crate::domain::model::agent::AgentSettings::default(),
    )
    .expect("the Quantifier reads the answer");

    let system = model.calls()[0].system_prompt();
    let rooms_block = system
        .split("<AvailableRooms>")
        .nth(1)
        .expect("a Room list");
    let ids: Vec<&str> = rooms_block
        .lines()
        .filter_map(|line| line.split("id=\"").nth(1)?.split('"').next())
        .collect();
    assert_eq!(
        ids,
        [room.id.as_str(), "added_a_chandlery", "added_b_cellar"]
    );
    assert!(
        system.contains(
            "<AvailableRegions>\n  <Region id=\"test_region\" name=\"Test Region\"/>\n</AvailableRegions>"
        ),
        "the request lists the Regions of the map: {system}"
    );
    let room_line = |id: &str| {
        rooms_block
            .lines()
            .find(|line| line.contains(&format!("id=\"{id}\"")))
            .unwrap_or_else(|| panic!("a line for {id}: {rooms_block}"))
            .trim()
            .to_string()
    };
    assert_eq!(
        room_line(&room.id),
        format!(
            "<Room id=\"{}\" name=\"{}\" region=\"test_region\"/>",
            room.id, room.name
        ),
        "a map Room carries the Region that holds it"
    );
    assert_eq!(
        room_line("added_b_cellar"),
        "<Room id=\"added_b_cellar\" name=\"b cellar\" region=\"test_region\"/>",
        "an added Room carries its own Region"
    );
    assert_eq!(
        room_line("added_a_chandlery"),
        "<Room id=\"added_a_chandlery\" name=\"a chandlery\"/>",
        "an added Room outside every Region carries none"
    );
}

#[test]
fn test_cut_quantifier_retries_then_degrades_and_empty_json_list_stays_valid() {
    let room = make_room();
    let carla = make_character("carla", "Carla");
    let gabriella = make_character("gabriella", "Gabriella");
    let all_characters = vec![carla, gabriella];
    let previous_characters = vec![all_characters[0].clone(), all_characters[1].clone()];
    let history: Vec<StoryRow> = vec![];
    let context = QuantifierPromptContext {
        room_context: AgentRoomContext {
            room: &room,
            characters_present: &previous_characters,
            recent_history: &history,
            persona: &TestPersona::standard(),
        },
        all_known_characters: &all_characters,
        all_regions: &[],
        all_rooms: &[],
        latest_message: "I look around.",
        quantifier_prompt_override: None,
    };

    let storage = Arc::new(Storage::new_in_memory());
    let retry_model = Arc::new(
        ScriptedModel::new()
            .cut_off(Role::Quantifier, r#"{"characters_present": ["carla", "gab"#)
            .after_narration(analysis_report(&["carla", "gabriella"], None)),
    );
    let retry_recorder =
        make_test_recorder_with_storage(Arc::clone(&retry_model) as _, Arc::clone(&storage));
    let recovered =
        quantify_room_with_llm_call(&context, retry_recorder.as_ref(), &CallSettings::default());
    assert_eq!(
        recovered.characters.character_ids,
        vec!["carla", "gabriella"]
    );
    assert_eq!(retry_model.calls().len(), 2);
    assert!(
        storage
            .newest_llm_message_of_role(Role::Quantifier)
            .expect("query succeeds")
            .expect("row recorded")
            .error_message
            .is_none()
    );

    let fail_model = Arc::new(
        ScriptedModel::new()
            .cut_off(Role::Quantifier, r#"{"characters_present": ["carla"#)
            .cut_off(Role::Quantifier, r#"{"characters_present": ["gabri"#)
            .after_narration(r#"{"characters_present": []}"#),
    );
    let fail_recorder =
        make_test_recorder_with_storage(Arc::clone(&fail_model) as _, Arc::clone(&storage));
    let failed =
        quantify_room_with_llm_call(&context, fail_recorder.as_ref(), &CallSettings::default());
    assert_eq!(failed.characters.confidence, QuantifierConfidence::Low);
    assert!(failed.characters.character_ids.is_empty());
    let degraded_row = storage
        .newest_llm_message_of_role(Role::Quantifier)
        .expect("query succeeds")
        .expect("degraded row recorded");
    assert!(
        degraded_row
            .error_message
            .as_deref()
            .is_some_and(|e| e.contains("size limit")),
        "expected AnswerTooLong recorded, got: {degraded_row:?}"
    );

    let cleared =
        quantify_room_with_llm_call(&context, fail_recorder.as_ref(), &CallSettings::default());
    assert!(cleared.characters.character_ids.is_empty());
    assert_eq!(cleared.characters.confidence, QuantifierConfidence::High);
    assert!(
        storage
            .newest_llm_message_of_role(Role::Quantifier)
            .expect("query succeeds")
            .expect("recovered row recorded")
            .error_message
            .is_none(),
        "a valid JSON empty Character list must record a healthy call"
    );
    assert_eq!(
        storage
            .list_latest_llm_messages(LlmMessagesFilter::All, 10)
            .expect("list reads")
            .len(),
        5
    );
}
