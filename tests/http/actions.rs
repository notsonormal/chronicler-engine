use std::sync::Arc;

use axum::http::StatusCode;

use chronicler_engine::adapters::driven::storage::{StorageCall, TestOverride};
use chronicler_engine::adapters::driving::http::AppState;

use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::lorebook::{CharacterMode, EntryMode, LoreEntry, Lorebook};
use chronicler_engine::domain::model::prompt_part::PromptRole;
use chronicler_engine::domain::model::settings::{AppSettings, TextCheckMode, TextCheckSettings};
use chronicler_engine::domain::model::map::Room;
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::test_support::{
    active_game_of, analysis_report, analysis_report_of_new_place, configured_runner_without,
    empty_sqlite_storage, prompt_block, ScriptedModel, TestAppBuilder, TestCharacter,
    TestDataBuilder, TestMap, TestPersona, TestWorld,
};

use crate::support::app_wiring::{
    app_with_model, app_with_model_and_settings, app_with_script_and_agents,
};
use crate::support::http_assertions::{
    assert_story_log_ends_with_message, llm_call_count, pending_row_of, status_error_message,
};
use crate::support::http_fixtures::{
    break_start_room, corrupt_start_state, room_header_of, story_of, OFFERED_SET,
};
use crate::support::http_requests::{
    assert_answers_nothing, fetch_body, fetch_busy_status, fetch_part, fetch_status_label,
    post_action, post_action_check, post_empty, post_form, post_on_last_message, response_body,
    wait_settled,
};

// [docs/specs/actions.md] SCENARIO: 1
#[tokio::test]
async fn test_action_succeeds_one_narration_idle_http() {
    let (app, state) = app_with_model(Arc::new(
        ScriptedModel::new().turn("You see a small wooden room."),
    ));

    let resp = post_action(&app, "look").await;
    assert_answers_nothing(resp).await;
    assert!(wait_settled(&state, 2000).await, "action should complete");

    let messages = story_of(&state);
    let inputs: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Input)
        .collect();
    assert_eq!(inputs.len(), 1, "one Input");
    assert_eq!(inputs[0].text(), "look");
    let narrations: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Narration)
        .collect();
    assert_eq!(
        narrations.len(),
        2,
        "the opening Narration and the Action's Narration"
    );
    assert_eq!(
        narrations.last().map(|m| m.text()),
        Some("You see a small wooden room.")
    );
    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "action should finish in the Idle state"
    );
}

// [docs/specs/actions.md] SCENARIO: 2
#[tokio::test]
async fn test_input_persisted_before_narration_http() {
    let (app, state) = app_with_model(Arc::new(
        ScriptedModel::new().turn("It is a small wooden room."),
    ));

    let resp = post_action(&app, "examine the room").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 2000).await);

    let messages = story_of(&state);
    let input_idx = messages
        .iter()
        .position(|m| m.message_type == MessageType::Input)
        .expect("Input should exist");
    let narration_idx = messages
        .iter()
        .rposition(|m| m.message_type == MessageType::Narration)
        .expect("Narration should exist");
    assert!(
        input_idx < narration_idx,
        "Input should appear before the Action's Narration"
    );
    assert_eq!(messages[input_idx].text(), "examine the room");
    assert_eq!(messages[narration_idx].text(), "It is a small wooden room.");
    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "input persistence should finish in the Idle state"
    );
}

// [docs/specs/actions.md] SCENARIO: 3
#[tokio::test]
async fn test_quantifier_character_fires_trigger_http() {
    use chronicler_engine::domain::model::character::CharacterCard;
    use chronicler_engine::domain::model::trigger::{
        ComparisonOperator, Trigger, TriggerLoads, TriggerNarration, TriggerRequirement,
    };

    let character = CharacterCard {
        id: "character_1".to_string(),
        sheet: chronicler_engine::test_support::TestPersona::standard().sheet,
        inventory: vec![],
        relationships: vec![],
    };
    let trigger = Trigger {
        key: "greeting".to_string(),
        character_id: Some("character_1".to_string()),
        requirement: Some(TriggerRequirement {
            operator: ComparisonOperator::Eq,
            threshold: 0,
        }),
        narration: Some(TriggerNarration {
            name: "Greeting".to_string(),
            narration_prompt: "The Character greets you warmly.".to_string(),
        }),
        repeat: false,
        room_id: None,
        region_id: None,
        loads: TriggerLoads::default(),
        objective: None,
        after: None,
        nudge: None,
        every: None,
    };
    let data = TestDataBuilder::default_test()
        .characters(vec![character])
        .trigger(trigger)
        .build();

    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(
            ScriptedModel::new()
                .narration("The main narration.")
                .after_narration(analysis_report(&["character_1"], None))
                .event_narration("The Character greets you warmly.")
                .after_narration(analysis_report(&["character_1"], None)),
        ))
        .build_with_state();

    let resp = post_action(&app, "enter the shop").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 2000).await);

    let messages = story_of(&state);
    let has_event = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Narration)
        .any(|m| m.event_header().is_some());
    assert!(has_event, "trigger should fire (event_header set)");
    let narration_count = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Narration)
        .count();
    assert!(
        narration_count >= 2,
        "main + trigger continuation narrations, got {narration_count}"
    );
    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "trigger action should finish in the Idle state"
    );
}

// [docs/specs/actions.md] SCENARIO: 6
#[tokio::test]
async fn test_no_trigger_character_produces_narration_no_event_http() {
    use chronicler_engine::test_support::TestCharacter;

    let character = TestCharacter::named("bartender", "Bartender");
    let data = TestDataBuilder::default_test()
        .characters(vec![character])
        .build();

    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(
            ScriptedModel::new()
                .narration("The bartender nods.")
                .after_narration(analysis_report(&["bartender"], None)),
        ))
        .build_with_state();

    let resp = post_action(&app, "talk to bartender").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 2000).await, "action should complete");

    let messages = story_of(&state);
    let narrations: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Narration)
        .collect();
    assert!(!narrations.is_empty(), "should have at least one Narration");
    for n in &narrations {
        assert!(
            n.event_header().is_none(),
            "no trigger should fire (no triggers defined); got event_header = {:?}",
            n.event_header()
        );
    }
    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "no-trigger action should finish in the Idle state"
    );
}

// [docs/specs/actions.md] SCENARIO: 7
#[tokio::test]
async fn test_trigger_does_not_refire_on_second_encounter_http() {
    use chronicler_engine::domain::model::trigger::ComparisonOperator;
    use chronicler_engine::test_support::{TestCharacter, TestTrigger};

    let shopkeeper = TestCharacter::named("shopkeeper", "Shopkeeper Sarah");
    let trigger =
        TestTrigger::times_met("shopkeeper", "Shopkeeper Sarah", ComparisonOperator::Eq, 0);
    let data = TestDataBuilder::default_test()
        .characters(vec![shopkeeper])
        .trigger(trigger)
        .build();

    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(
            ScriptedModel::new()
                .narration("The shopkeeper greets you.")
                .after_narration(analysis_report(&["shopkeeper"], None))
                .event_narration("The shopkeeper greets you.")
                .after_narration(analysis_report(&["shopkeeper"], None))
                .narration("The shopkeeper greets you again.")
                .after_narration(analysis_report(&["shopkeeper"], None)),
        ))
        .build_with_state();

    let resp = post_action(&app, "talk to shopkeeper").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "first action should complete"
    );

    let resp = post_action(&app, "talk to shopkeeper").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "second action should complete"
    );

    let messages = story_of(&state);
    let trigger_narrations = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Narration)
        .filter(|m| m.event_header().is_some())
        .count();
    assert!(
        trigger_narrations <= 1,
        "one-shot trigger should fire at most once, got {trigger_narrations} trigger narrations"
    );
    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "second encounter should finish in the Idle state"
    );
}

// [docs/specs/actions.md] SCENARIO: 4
#[tokio::test]
async fn test_empty_command_continuation_no_input_http() {
    let (app, state) = app_with_model(Arc::new(ScriptedModel::new().turn("The scene continues.")));

    let resp = post_action(&app, "").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 2000).await);

    let messages = story_of(&state);
    let inputs: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Input)
        .collect();
    assert!(inputs.is_empty(), "empty input should not add Input");
    let narrations: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Narration)
        .collect();
    assert_eq!(
        narrations.len(),
        2,
        "the opening Narration and the continuation"
    );
    assert_eq!(
        narrations.last().map(|m| m.text()),
        Some("The scene continues.")
    );
    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "continuation should finish in the Idle state"
    );
}

// [docs/specs/actions.md] SCENARIO: 5
#[tokio::test]
async fn test_trigger_continuation_reruns_quantifier_detects_new_character_http() {
    use chronicler_engine::domain::model::trigger::ComparisonOperator;
    use chronicler_engine::test_support::{TestCharacter, TestTrigger};

    // evaluate_triggers checks every World Trigger, not just characters_present, so the
    // shopkeeper's times_met trigger fires the continuation.
    let shopkeeper = TestCharacter::named("shopkeeper", "Shopkeeper Sarah");
    let trigger =
        TestTrigger::times_met("shopkeeper", "Shopkeeper Sarah", ComparisonOperator::Eq, 0);
    let gabriella = TestCharacter::named("gabriella", "Gabriella");
    let data = chronicler_engine::test_support::TestDataBuilder::default_test()
        .characters(vec![shopkeeper, gabriella])
        .trigger(trigger)
        .room_character("gabriella")
        .build();

    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(
            ScriptedModel::new()
                .narration("You step into the shop.")
                .after_narration(analysis_report(&[], None))
                .event_narration("Gabriella emerges from the shadows.")
                .after_narration(analysis_report(&["gabriella"], None)),
        ))
        .build_with_state();

    let resp = post_action(&app, "enter shop").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 2000).await, "action should complete");

    let debug = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed");
    assert!(
        debug.characters_present.contains(&"gabriella".to_string()),
        "gabriella should be in characters_present after trigger continuation, got: {:?}",
        debug.characters_present
    );
    let gabriella_state = debug
        .encounters
        .get("gabriella")
        .expect("gabriella should have encounter-log entry");
    assert_eq!(gabriella_state.times_met, 1, "times_met should be 1");
    assert!(
        gabriella_state.currently_meeting,
        "currently_meeting should be true"
    );
}

// [docs/specs/actions.md] SCENARIO: 19
#[tokio::test]
async fn test_nonexistent_room_sets_failed_status_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .model(Arc::new(ScriptedModel::new()))
        .build_with_state();
    break_start_room(&storage, active_game_of(&state), "non_existent_room");

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 2000).await);

    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains("The room non_existent_room is not on the map."),
        "the failure names the invalid room, got: {status}"
    );
    let narrations = story_of(&state)
        .iter()
        .filter(|m| m.message_type == MessageType::Narration)
        .count();
    assert_eq!(
        narrations, 1,
        "the Action in an invalid room appends no Narration beyond the opening"
    );
}

// [docs/specs/actions.md] SCENARIO: 20
#[tokio::test]
async fn test_failing_narrator_sets_failed_status_http() {
    let (app, state) = app_with_model(Arc::new(ScriptedModel::new().failed(Role::Narrator)));

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 2000).await);

    let status = fetch_busy_status(&app).await;
    let message = status_error_message(&status);
    assert!(!message.is_empty(), "error message should be non-empty");
}

// [docs/specs/actions.md] SCENARIO: 21
#[tokio::test]
async fn test_trigger_narration_failure_preserves_main_sets_failed_http() {
    use chronicler_engine::domain::model::character::CharacterCard;
    use chronicler_engine::domain::model::trigger::{
        ComparisonOperator, Trigger, TriggerLoads, TriggerNarration, TriggerRequirement,
    };

    let character = CharacterCard {
        id: "character_1".to_string(),
        sheet: chronicler_engine::test_support::TestPersona::standard().sheet,
        inventory: vec![],
        relationships: vec![],
    };
    let trigger = Trigger {
        key: "greeting".to_string(),
        character_id: Some("character_1".to_string()),
        requirement: Some(TriggerRequirement {
            operator: ComparisonOperator::Eq,
            threshold: 0,
        }),
        narration: Some(TriggerNarration {
            name: "Greeting".to_string(),
            narration_prompt: "The Character greets you.".to_string(),
        }),
        repeat: false,
        room_id: None,
        region_id: None,
        loads: TriggerLoads::default(),
        objective: None,
        after: None,
        nudge: None,
        every: None,
    };
    let data = TestDataBuilder::default_test()
        .characters(vec![character])
        .trigger(trigger)
        .build();

    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(
            ScriptedModel::new()
                .narration("Main narration preserved.")
                .after_narration(analysis_report(&["character_1"], None))
                .failed(Role::Trigger),
        ))
        .build_with_state();

    let resp = post_action(&app, "examine the character").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 2000).await);

    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains("The event narration failed."),
        "the failure line of a failed event narration, got: {status}"
    );
    assert!(
        status.contains("answer could not be read."),
        "the disclosure holds the narrator call's own line, got: {status}"
    );
    let messages = story_of(&state);
    assert!(
        messages.iter().any(|m| {
            m.message_type == MessageType::Narration
                && m.text().contains("Main narration preserved")
        }),
        "main narration should be preserved"
    );
    assert!(
        !messages
            .iter()
            .any(|m| m.message_type == MessageType::System),
        "a failed trigger must not append a story-log entry, and the engine error must not be written into it: {messages:?}"
    );
    assert_eq!(
        messages.last().map(|m| m.message_type.clone()),
        Some(MessageType::Narration),
        "the main narration must stay the last entry: {messages:?}"
    );

    let story_log = fetch_part(&app, "story-log").await;
    assert!(
        story_log.contains("retrigger-btn"),
        "the failed trigger must leave Retrigger available: {story_log}"
    );
    assert_story_log_ends_with_message(
        &story_log,
        messages
            .last()
            .expect("the main narration survives the failed trigger")
            .id,
        "the main narration must be the last rendered entry",
    );
}

// [docs/specs/actions.md] SCENARIO: 22
#[tokio::test]
async fn test_quantifier_failure_completes_action_and_keeps_characters_http() {
    // Quantifier retries once, so each failure case consumes two scripted replies.
    let failed_twice = ScriptedModel::new()
        .narration("The innkeeper glances your way.")
        .failed(Role::Quantifier)
        .failed(Role::Quantifier);
    let unparseable_twice = ScriptedModel::new()
        .narration("The innkeeper glances your way.")
        .after_narration("There is no room report in this answer.")
        .after_narration("There is no room report in this answer.");
    let cut_twice = ScriptedModel::new()
        .narration("The innkeeper glances your way.")
        .cut_off(Role::Quantifier, r#"{"characters_present": ["character_1""#)
        .cut_off(Role::Quantifier, r#"{"characters_present": ["character_1""#);
    for model in [failed_twice, unparseable_twice, cut_twice] {
        assert_quantifier_failure_keeps_characters(Arc::new(model)).await;
    }
}

async fn assert_quantifier_failure_keeps_characters(model: Arc<ScriptedModel>) {
    let (app, state) = app_with_model(Arc::clone(&model));

    let characters_before = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed")
        .characters_present;
    assert!(
        !characters_before.is_empty(),
        "the setup must start from a non-empty Character set: {characters_before:?}"
    );

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "a quantifier failure must not stop the action"
    );

    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "the action must finish in the Idle state"
    );
    let characters_after = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed")
        .characters_present;
    assert_eq!(
        characters_after, characters_before,
        "the scene must keep its prior Character set after a quantifier failure"
    );
    assert_eq!(
        llm_call_count(&state, "quantifier"),
        2,
        "the analysis retries once before it falls back"
    );
    let banner = fetch_part(&app, "failure-banner").await;
    assert!(
        banner.contains("Quantifier failed"),
        "the failure banner must name the Quantifier: {banner}"
    );
}

// [docs/specs/actions.md] SCENARIO: 24
#[tokio::test]
async fn test_action_without_a_quantifier_agent_keeps_characters_http() {
    let (app, state, _storage) = app_with_script_and_agents(
        Arc::new(ScriptedModel::new().narration("The innkeeper glances your way.")),
        AppSettings::default(),
        |recorder| configured_runner_without(recorder, "quantifier"),
    );

    let characters_before = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed")
        .characters_present;
    assert!(
        !characters_before.is_empty(),
        "the setup must start from a non-empty Character set: {characters_before:?}"
    );

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the action must complete with no Quantifier Agent"
    );

    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "the action must finish in the Idle state"
    );
    let characters_after = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed")
        .characters_present;
    assert_eq!(
        characters_after, characters_before,
        "the scene must keep its prior Character set with no Quantifier Agent"
    );
    assert_eq!(
        llm_call_count(&state, "quantifier"),
        0,
        "no Quantifier Agent makes no quantifier call"
    );
}

// [docs/specs/actions.md] SCENARIO: 25
#[tokio::test]
async fn test_delayed_llm_completes_without_deadlock_http() {
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let hold = model.hold(Role::Narrator);
    let (app, state) = app_with_model(Arc::clone(&model));

    let resp = post_action(&app, "look around").await;
    assert!(
        resp.status() != StatusCode::INTERNAL_SERVER_ERROR,
        "should not 500"
    );
    assert!(
        hold.wait_started(1000),
        "the held narration call should reach the model"
    );
    hold.release();
    assert!(
        wait_settled(&state, 2000).await,
        "a held LLM call should complete once released"
    );
    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "status should not be Busy"
    );
}

// [docs/specs/actions.md] SCENARIO: 27
#[tokio::test]
async fn test_three_actions_in_sequence_http() {
    let (app, state) = app_with_model(Arc::new(
        ScriptedModel::new()
            .turn("You examine the room.")
            .narration("You look around.")
            .after_narration(analysis_report(&[], None))
            .narration("You check your inventory.")
            .after_narration(analysis_report(&[], None)),
    ));

    for command in ["examine room", "look around", "check inventory"] {
        let resp = post_action(&app, command).await;
        assert!(resp.status().is_success(), "action {command} should accept");
        assert!(
            wait_settled(&state, 2000).await,
            "action '{command}' should complete"
        );
    }

    let messages = story_of(&state);
    let inputs: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Input)
        .collect();
    assert_eq!(inputs.len(), 3, "should have 3 Input entries");
    assert_eq!(inputs[0].text(), "examine room");
    assert_eq!(inputs[1].text(), "look around");
    assert_eq!(inputs[2].text(), "check inventory");

    let narrations: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Narration)
        .collect();
    assert!(
        narrations.len() >= 3,
        "should have at least 3 Narration entries, got {}",
        narrations.len()
    );
}

// [docs/specs/actions.md] SCENARIO: 28
#[tokio::test]
async fn test_sequential_execute_retry_execute_http() {
    let (app, state) = app_with_model(Arc::new(
        ScriptedModel::new()
            .turn("You examine the room.")
            .narration("You examine the room again.")
            .after_narration(analysis_report(&[], None))
            .narration("You look around.")
            .after_narration(analysis_report(&[], None)),
    ));

    let _ = post_action(&app, "examine room").await;
    assert!(wait_settled(&state, 2000).await, "action A should complete");

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(wait_settled(&state, 2000).await, "retry A should complete");

    let _ = post_action(&app, "look around").await;
    assert!(wait_settled(&state, 2000).await, "action B should complete");

    let messages = story_of(&state);
    let inputs: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Input)
        .collect();
    assert_eq!(inputs.len(), 2, "should have 2 Input entries");
    let narrations: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Narration)
        .collect();
    assert!(
        narrations.len() >= 2,
        "should have at least 2 Narration entries, got {}",
        narrations.len()
    );
}

// [docs/specs/actions.md] SCENARIO: 29
#[tokio::test]
async fn test_async_action_sequence_then_retry_http() {
    let (app, state) = app_with_model(Arc::new(
        ScriptedModel::new()
            .turn("You greet the room.")
            .narration("You examine the room.")
            .after_narration(analysis_report(&[], None))
            .narration("You examine the room again.")
            .after_narration(analysis_report(&[], None)),
    ));

    let _ = post_action(&app, "hello").await;
    assert!(wait_settled(&state, 2000).await);
    let _ = post_action(&app, "examine room").await;
    assert!(wait_settled(&state, 2000).await);

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(wait_settled(&state, 2000).await, "retry should complete");

    let messages = story_of(&state);
    let inputs: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Input)
        .collect();
    assert_eq!(inputs.len(), 2, "should have 2 Input entries");
}

// [docs/specs/actions.md] SCENARIO: 31
#[tokio::test]
async fn test_slash_impersonate_produces_input_http() {
    let (app, state) = app_with_model(Arc::new(ScriptedModel::new().turn("You say hello.")));

    let resp = post_action(&app, "/impersonate hello").await;
    assert!(resp.status().is_success(), "/impersonate should accept");
    assert!(
        wait_settled(&state, 2000).await,
        "impersonate action should complete"
    );

    let messages = story_of(&state);
    let inputs: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Input)
        .collect();
    assert_eq!(
        inputs.len(),
        1,
        "impersonate should produce exactly one Input entry"
    );

    let raw_command: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Input && m.text().contains("/impersonate hello"))
        .collect();
    assert_eq!(
        raw_command.len(),
        0,
        "impersonate should not persist the raw command as an Input entry"
    );

    let input_entry = inputs.first().expect("exactly one Input entry");
    assert!(
        input_entry.impersonated(),
        "the impersonate flag must be stored on the swipe"
    );
    assert_eq!(
        input_entry.impersonate_direction(),
        Some("hello"),
        "the impersonate direction must be stored on the swipe"
    );
}

// [docs/specs/actions.md] SCENARIO: 32
#[tokio::test]
async fn test_bare_slash_impersonate_produces_input_http() {
    let (app, state) = app_with_model(Arc::new(ScriptedModel::new().turn("You say hello.")));

    let resp = post_action(&app, "/impersonate").await;
    assert!(
        resp.status().is_success(),
        "a bare /impersonate should accept"
    );
    assert!(
        wait_settled(&state, 2000).await,
        "the bare impersonate should complete"
    );

    let messages = story_of(&state);
    let inputs: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Input)
        .collect();
    assert_eq!(inputs.len(), 1, "one Input entry: {messages:?}");
    let input = inputs[0];
    assert_eq!(input.text(), "You say hello.");
    assert!(input.impersonated(), "the impersonate flag is stored");
    assert_eq!(
        input.impersonate_direction(),
        None,
        "a bare /impersonate stores no direction"
    );
    assert_eq!(fetch_status_label(&app).await, "Ready");
}

// [docs/specs/actions.md] SCENARIO: 33
#[tokio::test]
async fn test_slash_guide_does_not_persist_input_http() {
    let (app, state) = app_with_model(Arc::new(ScriptedModel::new().turn("You look around.")));

    let resp = post_action(&app, "/guide look around").await;
    assert!(resp.status().is_success(), "/guide should accept");
    assert!(
        wait_settled(&state, 2000).await,
        "guide action should complete"
    );

    let messages = story_of(&state);
    let narrations: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Narration)
        .collect();
    assert_eq!(
        narrations.len(),
        2,
        "the guide appends its Narration after the opening"
    );

    let inputs: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Input)
        .collect();
    assert_eq!(inputs.len(), 0, "guide should not persist an Input entry");

    let narration = narrations
        .last()
        .expect("the guide appends a Narration after the opening");
    assert_eq!(
        narration.guide_text(),
        Some("look around"),
        "the guide must be stored on the swipe"
    );
    assert!(
        !narration.impersonated(),
        "guide inputs must not set the impersonate flag"
    );
}

// [docs/specs/actions.md] SCENARIO: 34
#[tokio::test]
async fn test_blank_slash_guide_returns_400_and_starts_no_job_http() {
    let model = Arc::new(ScriptedModel::new());
    let (app, state) = app_with_model(Arc::clone(&model));
    let initial_messages = story_of(&state).len();
    assert_eq!(
        initial_messages, 1,
        "starts with only the opening Narration"
    );

    for command in ["/guide", "/guide   "] {
        for resp in [
            post_action(&app, command).await,
            post_action_check(&app, command).await,
        ] {
            assert_eq!(
                resp.status(),
                StatusCode::BAD_REQUEST,
                "blank {command:?} must answer 400"
            );
            let body = response_body(resp).await;
            assert!(
                body.contains("Enter a direction after /guide"),
                "blank {command:?} must name the missing direction: {body}"
            );
            assert_eq!(
                fetch_status_label(&app).await,
                "Ready",
                "blank {command:?} starts no Job and leaves the Game Idle"
            );
            assert!(
                model.calls().is_empty(),
                "blank {command:?} must make no model call: {:?}",
                model.calls()
            );
            assert_eq!(
                story_of(&state).len(),
                initial_messages,
                "blank {command:?} must persist no Message"
            );
        }
    }
}

// [docs/specs/actions.md] SCENARIO: 36
#[tokio::test]
async fn test_slash_command_bypasses_text_check_http() {
    let settings = text_check_settings(TextCheckMode::Spell);
    let (app, state) = app_with_model_and_settings(
        Arc::new(
            ScriptedModel::new()
                .turn("You look at the castle.")
                .options(OFFERED_SET)
                .options(OFFERED_SET),
        ),
        settings,
    );

    let resp = post_action_check(&app, "/guide look at the casle").await;
    assert_answers_nothing(resp).await;
    assert!(
        wait_settled(&state, 2000).await,
        "guide action should complete"
    );

    // `/options` needs story text, which the `/guide` leg above already wrote.
    for command in ["/options", "/options look at the casle"] {
        let resp = post_action_check(&app, command).await;
        assert_answers_nothing(resp).await;
        assert!(
            wait_settled(&state, 2000).await,
            "{command} action should complete"
        );
    }

    let resp = post_action_check(&app, "look at the casle").await;
    assert!(resp.status().is_success());
    let body = axum::body::to_bytes(resp.into_body(), 8192).await.unwrap();
    let body_str = String::from_utf8_lossy(&body);
    assert!(
        body_str.contains("text-check-preview"),
        "plain input should surface the text-check preview: {body_str}"
    );
}

// [docs/specs/actions.md] SCENARIO: 37
#[tokio::test]
async fn test_text_check_preview_lists_each_issue_with_its_kind_http() {
    let settings = text_check_settings(TextCheckMode::Spell);
    let (app, _state) = app_with_model_and_settings(Arc::new(ScriptedModel::new()), settings);

    let resp = post_action_check(&app, "look at the casle").await;
    assert!(resp.status().is_success());
    let body = response_body(resp).await;
    assert!(
        body.contains("text-check-preview"),
        "plain input surfaces the text-check preview: {body}"
    );
    let issues = body
        .split(r#"<div class="preview-issues">"#)
        .nth(1)
        .and_then(|rest| rest.split("</div>").next())
        .unwrap_or_else(|| panic!("the preview holds the issue list: {body}"));
    let issues = issues.trim();
    assert!(
        issues.starts_with(r#"<span class="issue-tag spell">"#)
            && issues.ends_with("</span>")
            && issues.matches("<span").count() == 1
            && issues.contains("casle"),
        "the preview lists the one spelling issue as a tag of the kind spell, with its message: {issues}"
    );
}

// [docs/specs/actions.md] SCENARIO: 38
#[tokio::test]
async fn test_text_check_ignores_the_names_of_the_active_game_http() {
    let data = TestDataBuilder::default_test()
        .world(WorldCard {
            name: "Vexmoor Reach".to_string(),
            ..TestWorld::minimal()
        })
        .persona(TestPersona::named("Thrandil"))
        .characters(vec![TestCharacter::named("character_1", "Qorvath Ilsen")])
        .room(Room {
            name: "Brindlemark Hall".to_string(),
            ..TestMap::room("hall")
        })
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(
            ScriptedModel::new()
                .narration("You wander into a hollow.")
                .after_narration(analysis_report(&[], Some("Glimmerfell Hollow")))
                .turn("Qorvath nods.")
                .turn("Qorvath nods again."),
        ))
        .build_with_state();

    assert!(post_action(&app, "wander on").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action that adds the room should complete"
    );

    let command = "Ask Qorvath Ilsen and Thrandil about Vexmoor Reach, \
                   Brindlemark Hall and Glimmerfell Hollow.";
    for mode in ["spell", "spell_grammar"] {
        let saved = post_form(&app, "/settings/text-check", &format!("check_mode={mode}")).await;
        assert!(saved.status().is_success(), "the {mode} mode must save");

        let resp = post_action_check(&app, command).await;
        assert!(resp.status().is_success());
        let body = response_body(resp).await;
        assert!(
            body.is_empty(),
            "the names of the active Game must not open a preview in {mode} mode: {body}"
        );
        assert!(
            wait_settled(&state, 2000).await,
            "the checked Action should complete in {mode} mode"
        );
    }

    let settings = state.settings().expect("settings read");
    assert!(
        settings.text_check.ignored_words.is_empty(),
        "the names must not go into the stored ignored words: {:?}",
        settings.text_check.ignored_words
    );

    let resp = post_action_check(&app, "Ask Qorvath about the casle.").await;
    let body = response_body(resp).await;
    let issues = body
        .split(r#"<div class="preview-issues">"#)
        .nth(1)
        .and_then(|rest| rest.split("</div>").next())
        .unwrap_or_else(|| panic!("a misspelling next to a name still opens the preview: {body}"));
    assert!(
        issues.matches("<span").count() == 1 && issues.contains("casle"),
        "the preview flags the misspelling and not the name: {issues}"
    );
}

// [docs/specs/actions.md] SCENARIO: 12
#[tokio::test]
async fn test_moving_narration_shows_the_room_it_arrives_in_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .storage(Arc::clone(&storage))
        .model(Arc::new(
            ScriptedModel::new()
                .narration("You walk north into the next room.")
                .after_narration(analysis_report(&[], Some("room2")))
                .narration("You look around the new room.")
                .after_narration(analysis_report(&[], None)),
        ))
        .build_with_state();

    assert!(post_action(&app, "walk north").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action that moves the player should complete"
    );

    let messages = story_of(&state);
    let narration = messages
        .iter()
        .rfind(|m| m.message_type == MessageType::Narration)
        .expect("the Action appends a Narration");
    assert_eq!(
        room_header_of(&state, narration.id).as_deref(),
        Some("Room room2"),
        "the Narration that moved the player shows the room it arrived in"
    );
    let input = messages
        .iter()
        .find(|m| m.message_type == MessageType::Input)
        .expect("the Action appends a player input");
    assert_eq!(
        room_header_of(&state, input.id),
        None,
        "the player input that leaves a room shows no room"
    );

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the later, stationary Action should complete"
    );

    let messages = story_of(&state);
    let later: Vec<_> = messages.iter().skip(3).collect();
    assert_eq!(
        later.len(),
        2,
        "the second Action adds a player input and a Narration"
    );
    let later_headers: Vec<_> = later.iter().map(|m| room_header_of(&state, m.id)).collect();
    assert!(
        later_headers.iter().all(Option::is_none),
        "the room name must not repeat on the Action after the movement: {later_headers:?}"
    );
}

fn last_narration_id(state: &AppState) -> u64 {
    story_of(state)
        .iter()
        .rfind(|m| m.message_type == MessageType::Narration)
        .expect("the Action appends a Narration")
        .id
}

fn current_room_id(state: &AppState) -> String {
    state
        .game_view_query
        .get_debug_state(active_game_of(state))
        .expect("get_debug_state should succeed")
        .current_room_id
}

// [docs/specs/actions.md] SCENARIO: 13
#[tokio::test]
async fn test_narration_that_names_the_current_room_shows_no_room_http() {
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(
            ScriptedModel::new()
                .narration("You look around.")
                .after_narration(analysis_report(&[], Some("room_1"))),
        ))
        .build_with_state();

    assert!(post_action(&app, "look around").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should complete"
    );

    assert_eq!(current_room_id(&state), "room_1", "the player did not move");
    assert_eq!(
        room_header_of(&state, last_narration_id(&state)),
        None,
        "naming the room the player is in changes no room name"
    );
}

// [docs/specs/actions.md] SCENARIO: 16
#[tokio::test]
async fn test_a_destination_that_spells_an_added_room_moves_the_player_into_it_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .model(Arc::new(
            ScriptedModel::new()
                .narration("You walk back.")
                .after_narration(analysis_report(&[], Some("the misty glade!"))),
        ))
        .build_with_state();
    let seeded_room = Room::added(
        "added_misty_glade".to_string(),
        "Misty Glade",
        "A glade the player visited before.",
        None,
    );
    corrupt_start_state(&storage, active_game_of(&state), |start| {
        start
            .movement
            .added_rooms
            .insert(seeded_room.id.clone(), seeded_room.clone());
    });

    assert!(post_action(&app, "walk back").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should complete"
    );

    assert_eq!(
        current_room_id(&state),
        seeded_room.id,
        "the player returned to the added room"
    );
    let debug = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed");
    assert_eq!(debug.added_rooms, vec![seeded_room.id.clone()]);
    assert_eq!(
        room_header_of(&state, last_narration_id(&state)).as_deref(),
        Some("Misty Glade"),
        "the Narration that returned the player shows the room it arrived in"
    );
}

// [docs/specs/actions.md] SCENARIO: 15
#[tokio::test]
async fn test_a_destination_that_no_room_has_adds_a_room_with_its_own_description_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .model(Arc::new(
            ScriptedModel::new()
                .narration("You step into the chandlery.")
                .after_narration(analysis_report_of_new_place(
                    "Salt Lane Chandlery",
                    "A cramped shop that smells of tar and rope.",
                )),
        ))
        .build_with_state();

    assert!(
        post_action(&app, "go to the chandlery")
            .await
            .status()
            .is_success()
    );
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should complete"
    );

    assert_eq!(current_room_id(&state), "added_salt_lane_chandlery");
    let tail = storage
        .stories()
        .tail(active_game_of(&state))
        .expect("the story reads back")
        .expect("a Game holds its story");
    let added = &tail
        .current_state()
        .expect("the story holds a current state")
        .movement
        .added_rooms["added_salt_lane_chandlery"];
    assert_eq!(added.name, "Salt Lane Chandlery");
    assert_eq!(
        added.description,
        "A cramped shop that smells of tar and rope."
    );
    assert_eq!(
        room_header_of(&state, last_narration_id(&state)).as_deref(),
        Some("Salt Lane Chandlery"),
        "the Narration that moved the player shows the new room"
    );
}

// [docs/specs/actions.md] SCENARIO: 17
#[tokio::test]
async fn test_the_next_narration_request_shows_the_added_room_the_player_stands_in_http() {
    let model = Arc::new(
        ScriptedModel::new()
            .narration("You step into the chandlery.")
            .after_narration(analysis_report_of_new_place(
                "Salt Lane Chandlery",
                "A cramped shop that smells of tar and rope.",
            ))
            .turn("You look around the shop."),
    );
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model) as Arc<_>)
        .build_with_state();

    for command in ["go to the chandlery", "look around"] {
        assert!(post_action(&app, command).await.status().is_success());
        assert!(
            wait_settled(&state, 2000).await,
            "the Action should complete"
        );
    }

    let narrator_calls: Vec<_> = model
        .calls()
        .into_iter()
        .filter(|call| call.role == Role::Narrator)
        .collect();
    assert_eq!(narrator_calls.len(), 2);
    let second = narrator_calls[1].user_prompt();
    let game_state = prompt_block(&second, "<GameState>", "</GameState>");
    assert!(
        game_state.contains("Current Room: Salt Lane Chandlery"),
        "{game_state}"
    );
    assert!(
        game_state.contains("A cramped shop that smells of tar and rope."),
        "{game_state}"
    );
}

// [docs/specs/actions.md] SCENARIO: 14
#[tokio::test]
async fn test_a_move_between_two_map_rooms_with_the_same_name_shows_no_room_http() {
    let mut map = TestMap::two_rooms("room_1", "room2");
    let shared_name = map.overworld.regions[0].rooms[0].name.clone();
    map.overworld.regions[0].rooms[1].name = shared_name;
    let data = TestDataBuilder::default_test().map(map).build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(
            ScriptedModel::new()
                .narration("You walk north.")
                .after_narration(analysis_report(&[], Some("room2"))),
        ))
        .build_with_state();

    assert!(post_action(&app, "walk north").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should complete"
    );

    assert_eq!(current_room_id(&state), "room2", "the player moved");
    assert_eq!(
        room_header_of(&state, last_narration_id(&state)),
        None,
        "the two rooms share a name, so the move shows no room"
    );
}

// [docs/specs/actions.md] SCENARIO: 43
#[tokio::test]
async fn test_a_preview_send_dispatches_and_answers_nothing() {
    let (app, state) = app_with_model(Arc::new(ScriptedModel::new().turn("You look around.")));

    let resp = post_form(&app, "/action", "command=look").await;
    assert_answers_nothing(resp).await;
    assert!(
        wait_settled(&state, 2000).await,
        "the preview send should complete"
    );
}

// [docs/specs/actions.md] SCENARIO: 23
#[tokio::test]
async fn test_missing_persona_answers_500_with_the_missing_data_line_http() {
    let raw = "the persona record cannot be read";
    let line = "The data for this request is missing: the persona.";
    let storage = Arc::new(
        empty_sqlite_storage().with_failure(StorageCall::GetPersona, TestOverride::internal(raw)),
    );
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .model(Arc::new(ScriptedModel::new()))
        .build_with_state();
    let before = story_of(&state).len();

    let resp = post_action(&app, "look").await;
    assert_eq!(
        resp.status(),
        StatusCode::INTERNAL_SERVER_ERROR,
        "an Action whose needed data is missing is not a user error"
    );
    let body = response_body(resp).await;
    assert!(
        body.contains(line),
        "the answer carries the missing-data line that names the record: {body}"
    );
    assert!(
        !body.contains(raw),
        "the unreadable error text stays out of the answer: {body}"
    );

    let after = story_of(&state).len();
    assert_eq!(
        after, before,
        "the refused Action gains no Message, so the story log keeps its entries"
    );

    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains(line),
        "the Game carries the same missing-data line: {status}"
    );
    let pre_start = status
        .find(r#"<pre class="error-detail-raw">"#)
        .expect("the disclosure holds the unreadable error");
    let pre_end = status[pre_start..]
        .find("</pre>")
        .expect("the disclosure's raw block closes")
        + pre_start;
    assert_eq!(
        status.matches(raw).count(),
        1,
        "the unreadable error text appears once: {status}"
    );
    assert!(
        status
            .find(raw)
            .is_some_and(|at| at > pre_start && at < pre_end),
        "the unreadable error text belongs inside the disclosure: {status}"
    );
}

// [docs/specs/actions.md] SCENARIO: 18
#[tokio::test]
async fn test_typed_input_replaces_user_placeholder_and_leaves_other_macros_http() {
    let model = Arc::new(ScriptedModel::new().turn("Julian opens the chest."));
    let hold = model.hold(Role::Narrator);
    let data = TestDataBuilder::default_test()
        .persona(TestPersona::named("Julian"))
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::clone(&model))
        .build_with_state();

    let resp = post_action(&app, "{{user}} checks {{persona_background}}.").await;
    assert_answers_nothing(resp).await;
    assert!(
        hold.wait_started(1000),
        "the narrator call should start and hold"
    );

    let story_log = fetch_part(&app, "story-log").await;
    let pending = pending_row_of(&story_log).expect("the pending row should be rendered");
    assert_eq!(
        pending.text, "Julian checks {{persona_background}}.",
        "the Pending row must show the Persona's name without expanding other macros"
    );

    hold.release();
    assert!(wait_settled(&state, 2000).await, "action should complete");

    let messages = story_of(&state);
    let input = messages
        .iter()
        .find(|m| m.message_type == MessageType::Input)
        .expect("Input should be saved");
    assert_eq!(input.text(), "Julian checks {{persona_background}}.");

    let narrator_call = model
        .calls()
        .into_iter()
        .find(|call| call.role == Role::Narrator)
        .expect("the narrator call should be recorded");
    let history_entry = narrator_call
        .parts
        .iter()
        .find(|part| part.role == PromptRole::User && part.text.contains("<LatestMessage>"))
        .expect("the narrator prompt history should carry the Input");
    let last_message = history_entry
        .text
        .split("<LatestMessage>\n")
        .nth(1)
        .and_then(|rest| rest.split("\n</LatestMessage>").next())
        .unwrap_or_else(|| panic!("expected <LatestMessage> block: {}", history_entry.text));
    assert_eq!(
        last_message, "Julian checks {{persona_background}}.",
        "prompt history must replace {{user}} and leave other macros unexpanded"
    );
}

// [docs/specs/actions.md] SCENARIO: 39
#[tokio::test]
async fn test_text_check_replaces_user_placeholder_before_checking_http() {
    let settings = text_check_settings(TextCheckMode::Spell);
    let data = TestDataBuilder::default_test()
        .persona(TestPersona::named("Thrandil"))
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .settings(settings)
        .model(Arc::new(
            ScriptedModel::new().turn("Thrandil glances around."),
        ))
        .build_with_state();

    let resp = post_action_check(&app, "{{user}} looks at the casle.").await;
    assert!(resp.status().is_success());
    let body = response_body(resp).await;
    assert!(
        body.contains("text-check-preview"),
        "typo should open preview: {body}"
    );
    assert!(
        body.contains("Thrandil looks at the casle."),
        "preview original should hold Persona's name: {body}"
    );
    let suggested = body
        .split(r#"id="corrected-textarea">"#)
        .nth(1)
        .and_then(|rest| rest.split("</textarea>").next())
        .unwrap_or_else(|| panic!("preview should hold suggested textarea: {body}"));
    assert!(
        suggested.starts_with("Thrandil "),
        "preview suggested text should start with Persona's name: {suggested}"
    );
    assert!(
        !body.contains("{{user}}"),
        "preview must not contain raw {{user}}: {body}"
    );
    let issues = body
        .split(r#"<div class="preview-issues">"#)
        .nth(1)
        .and_then(|rest| rest.split("</div>").next())
        .unwrap_or_else(|| panic!("preview should hold issues: {body}"));
    assert!(
        issues.matches("<span").count() == 1 && issues.contains("casle"),
        "only the misspelling should be flagged, not {{user}} or Thrandil: {issues}"
    );

    let resp = post_action_check(&app, "{{user}} looks around.").await;
    assert_answers_nothing(resp).await;
    assert!(
        wait_settled(&state, 2000).await,
        "clean checked action should dispatch and settle"
    );

    let messages = story_of(&state);
    let input = messages
        .iter()
        .find(|m| m.message_type == MessageType::Input)
        .expect("Input should be saved");
    assert_eq!(input.text(), "Thrandil looks around.");
}

// [docs/specs/actions.md] SCENARIO: 40
#[tokio::test]
async fn test_a_checked_action_is_sent_as_typed_not_as_the_checked_copy_http() {
    let settings = text_check_settings(TextCheckMode::Spell);
    let data = TestDataBuilder::default_test()
        .persona(TestPersona::named("/guide"))
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .settings(settings)
        .model(Arc::new(ScriptedModel::new().turn("The guard nods back.")))
        .build_with_state();

    let resp = post_action_check(&app, "{{user}} waves.").await;
    assert_answers_nothing(resp).await;
    assert!(
        wait_settled(&state, 2000).await,
        "clean checked action should dispatch and settle"
    );

    let messages = story_of(&state);
    let input = messages
        .iter()
        .find(|m| m.message_type == MessageType::Input)
        .expect("the typed Input should be saved, not sent as a /guide");
    assert_eq!(input.text(), "/guide waves.");
}

fn text_check_settings(mode: TextCheckMode) -> AppSettings {
    AppSettings {
        text_check: TextCheckSettings {
            mode,
            ignored_words: vec![],
        },
        ..Default::default()
    }
}

// [docs/specs/actions.md] SCENARIO: 41
#[tokio::test]
async fn test_a_disabled_text_check_sends_the_action_at_once_http() {
    let (app, state) = TestAppBuilder::default_test()
        .settings(text_check_settings(TextCheckMode::Disabled))
        .model(Arc::new(
            ScriptedModel::new().turn("The castle gate stands open."),
        ))
        .build_with_state();

    let resp = post_action_check(&app, "look at the casle").await;
    assert_answers_nothing(resp).await;
    assert!(
        wait_settled(&state, 2000).await,
        "the unchecked Action should dispatch and settle"
    );

    let input = story_of(&state)
        .into_iter()
        .find(|m| m.message_type == MessageType::Input)
        .expect("the typed Input should be saved");
    assert_eq!(input.text(), "look at the casle");
}

// [docs/specs/actions.md] SCENARIO: 42
#[tokio::test]
async fn test_a_failed_settings_read_sends_the_action_without_a_check_http() {
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::new(storage))
        .settings(text_check_settings(TextCheckMode::Spell))
        .build_with_state();
    let body = response_body(post_action_check(&app, "look at the casle").await).await;
    assert!(
        body.contains("text-check-preview"),
        "the saved mode opens a preview while the settings read: {body}"
    );

    failures.set(
        StorageCall::GetSettings,
        TestOverride::internal("settings read failure"),
    );
    let resp = post_action_check(&app, "look at the casle").await;
    assert_answers_nothing(resp).await;
    assert!(
        wait_settled(&state, 2000).await,
        "the sent Action should settle"
    );

    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains(r#"data-status="failed""#),
        "the sent Action starts a Job, which fails on its own settings read: {status}"
    );
    assert!(
        status_error_message(&status).contains("settings read failure"),
        "the Job's failure names the settings read: {status}"
    );
}

// [docs/specs/actions.md] SCENARIO: 35
#[tokio::test]
async fn test_guide_and_impersonate_replace_user_placeholder_while_filtering_other_macros_http() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn("The door creaks.")
            .turn("Julian asks to open the gate."),
    );
    let data = TestDataBuilder::default_test()
        .persona(TestPersona::named("Julian"))
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::clone(&model))
        .build_with_state();

    let resp = post_action(&app, "/guide {{user}} notices the door.").await;
    assert_answers_nothing(resp).await;
    assert!(wait_settled(&state, 2000).await, "guide should complete");

    let messages = story_of(&state);
    let guide_narration = messages.last().expect("guide narration should exist");
    assert_eq!(
        guide_narration.guide_text(),
        Some("Julian notices the door.")
    );

    let guide_call = model
        .calls()
        .into_iter()
        .filter(|call| call.role == Role::Narrator)
        .next_back()
        .expect("guide narrator call should exist");
    let guide_prompt = guide_call.user_prompt();
    assert!(
        guide_prompt.contains("<Guide>\nTake the following into special consideration for your next message: Julian notices the door.\n</Guide>"),
        "guide prompt must hold Persona's name: {guide_prompt}"
    );
    assert!(
        !guide_prompt.contains("{{user}}"),
        "guide prompt must not hold raw {{user}}: {guide_prompt}"
    );

    let resp = post_action(&app, "/impersonate {{user}} asks {{system}} to open.").await;
    assert_answers_nothing(resp).await;
    assert!(
        wait_settled(&state, 2000).await,
        "impersonate should complete"
    );

    let messages = story_of(&state);
    let impersonate_input = messages.last().expect("impersonate input should exist");
    assert_eq!(
        impersonate_input.impersonate_direction(),
        Some("Julian asks {{system}} to open.")
    );

    let impersonate_call = model
        .calls()
        .into_iter()
        .filter(|call| call.role == Role::Narrator)
        .next_back()
        .expect("impersonate narrator call should exist");
    let impersonate_prompt = impersonate_call.user_prompt();
    assert!(
        impersonate_prompt
            .contains("<PlayerInput>\nJulian asks [FILTERED] to open.\n</PlayerInput>"),
        "impersonate prompt must keep Persona's name and filter {{system}}: {impersonate_prompt}"
    );
    assert!(
        !impersonate_prompt.contains("{{user}}"),
        "impersonate prompt must not hold raw {{user}}: {impersonate_prompt}"
    );
}

// [docs/specs/actions.md] SCENARIO: 8
#[tokio::test]
async fn test_region_scoped_trigger_fires_in_authored_and_added_rooms_http() {
    use chronicler_engine::domain::model::map::{MapDef, Overworld, Region};
    use chronicler_engine::domain::model::trigger::{Trigger, TriggerLoads, TriggerNarration};

    let map = MapDef {
        overworld: Overworld {
            id: "ow".to_string(),
            name: "World".to_string(),
            regions: vec![
                Region {
                    id: "mall".to_string(),
                    name: "Mall".to_string(),
                    rooms: vec![TestMap::room("fountain")],
                },
                Region {
                    id: "valley".to_string(),
                    name: "Valley".to_string(),
                    rooms: vec![TestMap::room("valley_road")],
                },
            ],
        },
    };
    let triggers = vec![
        Trigger {
            key: "valley_arrival".to_string(),
            character_id: None,
            requirement: None,
            narration: Some(TriggerNarration {
                name: "Valley Arrival".to_string(),
                narration_prompt: "Cold wind sweeps the valley.".to_string(),
            }),
            repeat: false,
            room_id: None,
            region_id: Some("valley".to_string()),
            loads: TriggerLoads::default(),
            objective: None,
            after: None,
            nudge: None,
            every: None,
        },
        Trigger {
            key: "valley_echo".to_string(),
            character_id: None,
            requirement: None,
            narration: Some(TriggerNarration {
                name: "Valley Echo".to_string(),
                narration_prompt: "Distant hum in the valley.".to_string(),
            }),
            repeat: true,
            room_id: None,
            region_id: Some("valley".to_string()),
            loads: TriggerLoads::default(),
            objective: None,
            after: None,
            nudge: None,
            every: None,
        },
    ];
    let data = TestDataBuilder::default_test()
        .map(map)
        .triggers(triggers)
        .build();
    let model = Arc::new(
        ScriptedModel::new()
            .narration("You reach the valley road.")
            .after_narration(analysis_report(&[], Some("valley_road")))
            .event_narration("A cold wind greets you.")
            .after_narration(analysis_report(&[], None))
            .narration("You slip into an old shed.")
            .after_narration(analysis_report_of_new_place("Old Shed", "A rusted shed."))
            .event_narration("The hum reaches even inside the shed.")
            .after_narration(analysis_report(&[], None))
            .narration("You head back to the mall.")
            .after_narration(analysis_report(&[], Some("fountain"))),
    );
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(model)
        .build_with_state();

    assert_answers_nothing(post_action(&app, "walk to valley").await).await;
    assert!(wait_settled(&state, 2000).await);
    assert_answers_nothing(post_action(&app, "enter old shed").await).await;
    assert!(wait_settled(&state, 2000).await);
    assert_answers_nothing(post_action(&app, "return to mall").await).await;
    assert!(wait_settled(&state, 2000).await);

    let messages = story_of(&state);
    let events: Vec<&str> = messages.iter().filter_map(|m| m.event_header()).collect();
    assert_eq!(events, vec!["Valley Arrival", "Valley Echo"]);
}

// [docs/specs/actions.md] SCENARIO: 9
#[tokio::test]
async fn test_load_only_and_multi_match_triggers_http() {
    use chronicler_engine::domain::model::trigger::{Trigger, TriggerLoads, TriggerNarration};

    let triggers = vec![
        Trigger {
            key: "silent_load".to_string(),
            character_id: None,
            requirement: None,
            narration: None,
            repeat: false,
            room_id: None,
            region_id: None,
            loads: TriggerLoads::default(),
            objective: None,
            after: None,
            nudge: None,
            every: None,
        },
        Trigger {
            key: "first_event".to_string(),
            character_id: None,
            requirement: None,
            narration: Some(TriggerNarration {
                name: "First Event".to_string(),
                narration_prompt: "First event happens.".to_string(),
            }),
            repeat: false,
            room_id: None,
            region_id: None,
            loads: TriggerLoads::default(),
            objective: None,
            after: None,
            nudge: None,
            every: None,
        },
        Trigger {
            key: "second_event".to_string(),
            character_id: None,
            requirement: None,
            narration: Some(TriggerNarration {
                name: "Second Event".to_string(),
                narration_prompt: "Second event happens.".to_string(),
            }),
            repeat: false,
            room_id: None,
            region_id: None,
            loads: TriggerLoads::default(),
            objective: None,
            after: None,
            nudge: None,
            every: None,
        },
    ];
    let data = TestDataBuilder::default_test().triggers(triggers).build();
    let model = Arc::new(
        ScriptedModel::new()
            .narration("You look around.")
            .after_narration(analysis_report(&[], None))
            .event_narration("First event strikes.")
            .after_narration(analysis_report(&[], None))
            .narration("You look again.")
            .after_narration(analysis_report(&[], None))
            .event_narration("Second event strikes.")
            .after_narration(analysis_report(&[], None)),
    );
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(model)
        .build_with_state();

    assert_answers_nothing(post_action(&app, "look").await).await;
    assert!(wait_settled(&state, 2000).await);

    let debug_after_first = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("debug state");
    assert!(debug_after_first.fired_triggers.contains("silent_load"));
    assert!(debug_after_first.fired_triggers.contains("first_event"));
    assert!(!debug_after_first.fired_triggers.contains("second_event"));
    let events_after_first: Vec<String> = story_of(&state)
        .iter()
        .filter_map(|m| m.event_header().map(str::to_string))
        .collect();
    assert_eq!(events_after_first, vec!["First Event"]);

    assert_answers_nothing(post_action(&app, "look again").await).await;
    assert!(wait_settled(&state, 2000).await);

    let events_after_second: Vec<String> = story_of(&state)
        .iter()
        .filter_map(|m| m.event_header().map(str::to_string))
        .collect();
    assert_eq!(events_after_second, vec!["First Event", "Second Event"]);
}

// [docs/specs/actions.md] SCENARIO: 10
#[tokio::test]
async fn test_lorebook_real_sqlite_anchors_impersonate_and_swipe_rollback_http() {
    const DRAMATIC_IRONY_CLOSING_LINE: &str = "Each Character speaks only from what she has seen or been told in the story. Secrets work as dramatic irony: they shape how their owner acts, as subtext, until the story reveals them.";

    let mut katryn = TestCharacter::named("katryn", "Katryn");
    katryn.sheet.secrets = "Carries a forged seal.".to_string();
    let lorebook = Lorebook {
        character_modes: vec![CharacterMode {
            character_id: "katryn".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["Katryn".to_string()],
        }],
        entries: vec![
            LoreEntry {
                key: "vault".to_string(),
                name: "Obsidian Vault".to_string(),
                text: "Hidden beneath the chapel.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["vault".to_string()],
            },
            LoreEntry {
                key: "cipher".to_string(),
                name: "Broken Cipher".to_string(),
                text: "Used once in the courtyard.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["cipher".to_string()],
            },
        ],
    };
    let data = TestDataBuilder::default_test()
        .characters(vec![katryn])
        .lorebook(lorebook)
        .build();
    let model = Arc::new(
        ScriptedModel::new()
            .turn("Temporary narration.")
            .turn("You uncover the obsidian vault under the chapel.")
            .turn("Nothing stands near the altar.")
            .turn("Let me check behind the altar."),
    );
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::clone(&model))
        .build_with_state();

    assert_answers_nothing(post_action(&app, "look first").await).await;
    assert!(wait_settled(&state, 2000).await);
    for _ in 0..2 {
        assert!(
            post_on_last_message(&app, "/history/delete")
                .await
                .status()
                .is_success()
        );
    }
    let id_before_action = story_of(&state).last().expect("opening left").id;

    assert_answers_nothing(post_action(&app, "Ask about Katryn.").await).await;
    assert!(wait_settled(&state, 2000).await);

    let msgs = story_of(&state);
    let input_msg = msgs.iter().rev().nth(1).expect("saved Input");
    let narr_msg = msgs.last().expect("saved Narration");
    let synthetic_id = (id_before_action + 1) as i64;
    assert!(
        input_msg.id > id_before_action + 1,
        "deleted messages created an AUTOINCREMENT gap above {id_before_action}: {}",
        input_msg.id
    );

    let debug_json: serde_json::Value =
        serde_json::from_str(&fetch_body(&app, "/debug/state").await).expect("debug json");
    assert_eq!(
        debug_json["loaded_entries"]["characters"]["katryn"].as_i64(),
        Some(input_msg.id as i64),
        "Katryn must anchor at real Input SQLite id, not synthetic {synthetic_id}: {debug_json}"
    );
    assert_eq!(
        debug_json["loaded_entries"]["lore"]["vault"].as_i64(),
        Some(narr_msg.id as i64),
        "vault must anchor at real Narration SQLite id: {debug_json}"
    );

    assert!(
        post_on_last_message(&app, "/swipe/new")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await);
    let debug_retry: serde_json::Value =
        serde_json::from_str(&fetch_body(&app, "/debug/state").await).expect("debug json");
    assert!(
        debug_retry["loaded_entries"]["lore"].get("vault").is_none(),
        "retried swipe without vault keyword removes vault: {debug_retry}"
    );

    let switch_to_0 = post_empty(&app, &format!("/message/{}/swipe/0", narr_msg.id)).await;
    assert!(switch_to_0.status().is_success());
    let debug_sw0: serde_json::Value =
        serde_json::from_str(&fetch_body(&app, "/debug/state").await).expect("debug json");
    assert_eq!(
        debug_sw0["loaded_entries"]["lore"]["vault"].as_i64(),
        Some(narr_msg.id as i64)
    );

    assert_answers_nothing(post_action(&app, "/impersonate").await).await;
    assert!(wait_settled(&state, 2000).await);
    let imp_call = model
        .calls()
        .into_iter()
        .filter(|c| c.role == Role::Narrator)
        .next_back()
        .expect("impersonate call recorded")
        .user_prompt();
    assert!(imp_call.contains("--- Katryn ---"), "{imp_call}");
    assert!(
        imp_call.contains("Secrets (dramatic irony): Carries a forged seal."),
        "{imp_call}"
    );
    assert!(
        imp_call.contains("--- Obsidian Vault ---\nHidden beneath the chapel."),
        "{imp_call}"
    );
    assert!(imp_call.contains(DRAMATIC_IRONY_CLOSING_LINE), "{imp_call}");
    assert!(!imp_call.contains("Broken Cipher"), "{imp_call}");
}

// [docs/specs/actions.md] SCENARIO: 11
#[tokio::test]
async fn test_trigger_loads_enter_event_narration_prompt_and_hold_on_retrigger_http() {
    use chronicler_engine::domain::model::trigger::{Trigger, TriggerLoads, TriggerNarration};

    let mut katryn = TestCharacter::named("katryn", "Katryn");
    katryn.sheet.secrets = "Guards the east gate.".to_string();
    let lorebook = Lorebook {
        character_modes: vec![CharacterMode {
            character_id: "katryn".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["Katryn".to_string()],
        }],
        entries: vec![LoreEntry {
            key: "vault".to_string(),
            name: "Obsidian Vault".to_string(),
            text: "Sealed under iron.".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["vault".to_string()],
        }],
    };
    let trigger = Trigger {
        key: "vault_arrival".to_string(),
        character_id: None,
        requirement: None,
        narration: Some(TriggerNarration {
            name: "Vault Arrival".to_string(),
            narration_prompt: "Show Katryn opening the sealed room.".to_string(),
        }),
        repeat: false,
        room_id: None,
        region_id: None,
        loads: TriggerLoads {
            characters: vec!["katryn".to_string()],
            lore: vec!["vault".to_string()],
        },
        objective: None,
        after: None,
        nudge: None,
        every: None,
    };
    let data = TestDataBuilder::default_test()
        .characters(vec![katryn])
        .lorebook(lorebook)
        .trigger(trigger)
        .build();
    let model = Arc::new(
        ScriptedModel::new()
            .narration("You hear chains rattle.")
            .after_narration(analysis_report(&[], None))
            .event_narration("Katryn unbolts the iron door.")
            .after_narration(analysis_report(&[], None))
            .event_narration("The iron vault groans open.")
            .after_narration(analysis_report(&[], None)),
    );
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::clone(&model))
        .build_with_state();

    assert_answers_nothing(post_action(&app, "look").await).await;
    assert!(wait_settled(&state, 2000).await);

    // Trigger ran on the main narration; delete the first event narration so main narration is last for Retrigger.
    assert!(
        post_on_last_message(&app, "/history/delete")
            .await
            .status()
            .is_success()
    );
    assert!(
        post_on_last_message(&app, "/retrigger")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await);

    let event_calls: Vec<_> = model
        .calls()
        .into_iter()
        .filter(|c| c.role == Role::Trigger)
        .collect();
    assert_eq!(
        event_calls.len(),
        2,
        "expected initial Event + Retrigger Event"
    );
    for call in &event_calls {
        let prompt = call.user_prompt();
        assert!(
            prompt.contains("<LoadedLore>")
                && prompt.contains("--- Katryn ---")
                && prompt.contains("--- Obsidian Vault ---\nSealed under iron."),
            "event and retrigger event prompts both read Trigger-loaded entries: {prompt}"
        );
    }
    let debug_json: serde_json::Value =
        serde_json::from_str(&fetch_body(&app, "/debug/state").await).expect("debug json");
    assert!(
        debug_json["loaded_entries"]["characters"]
            .get("katryn")
            .is_some()
    );
    assert!(debug_json["loaded_entries"]["lore"].get("vault").is_some());
}
