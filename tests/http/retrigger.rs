use std::sync::Arc;

use axum::http::StatusCode;

use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::domain::model::trigger::ComparisonOperator;
use chronicler_engine::test_support::{
    active_game_of, analysis_report, empty_sqlite_storage, set_game_settings_row, ModelCall,
    ScriptedModel, TestAppBuilder, TestCharacter, TestDataBuilder, TestMap, TestTrigger,
};

use crate::support::app_wiring::{
    app_ready_to_retrigger_after_a_failed_event, app_with_a_triggered_character,
};
use crate::support::http_assertions::assert_story_log_ends_with_message;
use crate::support::http_fixtures::{seed_offered_set, story_of};
use crate::support::http_requests::{
    fetch_status_label, assert_answers_nothing, fetch_busy_status, post_action, wait_settled,
    post_on_last_message, fetch_part, wait_for_jobs,
};

fn story_log_holds_event_narration(state: &AppState) -> bool {
    story_of(state)
        .iter()
        .any(|message| message.event_header().is_some())
}

// [docs/specs/retrigger.md] SCENARIO: 1
#[tokio::test]
async fn test_retrigger_creates_new_event_narration_no_rollback_http() {
    let character = TestCharacter::named("character_1", "Test Character");
    let trigger =
        TestTrigger::times_met("character_1", "Test Character", ComparisonOperator::Eq, 0);
    let model = ScriptedModel::new()
        .narration("Main narration")
        .after_narration(analysis_report(&["character_1"], None))
        .failed(Role::Trigger)
        .event_narration("The event fires again.")
        .after_narration(analysis_report(&["character_1"], None));
    let (app, state) =
        app_with_a_triggered_character(TestMap::single_room("room_1"), character, trigger, model);

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should settle after its failed continuation"
    );
    let n = story_of(&state).len();

    let resp = post_on_last_message(&app, "/retrigger").await;
    assert_answers_nothing(resp).await;
    assert!(
        wait_settled(&state, 2000).await,
        "retrigger should complete"
    );

    let messages_after = story_of(&state);
    assert_eq!(
        messages_after.len(),
        n + 1,
        "retrigger appends exactly one new message (no rollback)"
    );
    let new_msg = messages_after.last().expect("new message");
    assert_eq!(new_msg.message_type, MessageType::Narration);
    assert!(
        new_msg.event_header().is_some(),
        "new message should have event_header"
    );
    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "retrigger should finish in the Idle state"
    );
}

// [docs/specs/retrigger.md] SCENARIO: 2
#[tokio::test]
async fn test_retrigger_does_not_move_the_player_http() {
    // The event's analysis names "room_1" as a tripwire because a retrigger applies no movement.
    let character = TestCharacter::named("character_1", "Test Character");
    let trigger =
        TestTrigger::times_met("character_1", "Test Character", ComparisonOperator::Eq, 0);
    let model = ScriptedModel::new()
        .narration("You walk into the next room.")
        .after_narration(analysis_report(&["character_1"], Some("room2")))
        .failed(Role::Trigger)
        .event_narration("The event fires again.")
        .after_narration(analysis_report(&[], Some("room_1")));
    let (app, state) = app_with_a_triggered_character(
        TestMap::two_rooms("room_1", "room2"),
        character,
        trigger,
        model,
    );

    assert!(post_action(&app, "walk north").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the moving Action should settle after its failed continuation"
    );
    let room_before = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed")
        .current_room_id;
    assert_eq!(room_before, "room2", "the Action moved the player");

    let resp = post_on_last_message(&app, "/retrigger").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "retrigger should complete"
    );

    let room_after = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed")
        .current_room_id;
    assert_eq!(
        room_before, room_after,
        "retrigger must not re-run quantifier (room unchanged)"
    );
}

// [docs/specs/retrigger.md] SCENARIO: 3
#[tokio::test]
async fn test_retrigger_sends_the_rendered_direction_to_the_model_http() {
    use chronicler_engine::domain::model::trigger::TriggerNarration;
    let character = TestCharacter::named("character_1", "Test Character");
    let mut trigger =
        TestTrigger::times_met("character_1", "Test Character", ComparisonOperator::Eq, 0);
    trigger.narration = Some(TriggerNarration {
        name: trigger.narration.map_or_else(String::new, |n| n.name),
        narration_prompt: "{{user}} notices the lamp.".to_string(),
    });
    let model = Arc::new(
        ScriptedModel::new()
            .narration("Main narration")
            .after_narration(analysis_report(&["character_1"], None))
            .failed(Role::Trigger)
            .event_narration("The event fires again.")
            .after_narration(analysis_report(&["character_1"], None)),
    );
    let data = TestDataBuilder::default_test()
        .map(TestMap::single_room("room_1"))
        .characters(vec![character])
        .trigger(trigger)
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::clone(&model))
        .build_with_state();

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should settle after its failed continuation"
    );

    let resp = post_on_last_message(&app, "/retrigger").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "retrigger should complete"
    );

    let event_calls: Vec<_> = model
        .calls()
        .into_iter()
        .filter(|call| call.role == Role::Trigger)
        .collect();
    assert_eq!(
        event_calls.len(),
        2,
        "the Action's event call and the Retrigger's"
    );
    let retrigger_call = event_calls.last().expect("the Retrigger's event call");
    let prompt = format!(
        "{}\n{}",
        retrigger_call.system_prompt(),
        retrigger_call.user_prompt()
    );
    assert!(
        prompt.contains("Test Player notices the lamp."),
        "the call carries the rendered direction: {prompt}"
    );
    assert!(
        !prompt.contains("{{user}}"),
        "the call carries no unreplaced placeholder: {prompt}"
    );
}

// [docs/specs/retrigger.md] SCENARIO: 4
#[tokio::test]
async fn test_retrigger_on_an_impersonate_input_runs_http() {
    let (app, state) = app_ready_to_retrigger_after_a_failed_event().await;
    let before = story_of(&state).len();

    let resp = post_on_last_message(&app, "/retrigger").await;

    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "retrigger should complete"
    );
    let messages = story_of(&state);
    assert_eq!(
        messages.len(),
        before + 1,
        "the event Narration is appended"
    );
    let new_message = messages.last().expect("the new message");
    assert_eq!(new_message.message_type, MessageType::Narration);
    assert!(
        new_message.event_header().is_some(),
        "the new message is an event Narration"
    );
    assert_eq!(fetch_status_label(&app).await, "Ready");
}

// [docs/specs/retrigger.md] SCENARIO: 6
#[tokio::test]
async fn test_retrigger_no_event_record_returns_400_http() {
    let (app, state) = TestAppBuilder::default_test().build_with_state();
    let before = story_of(&state);

    let resp = post_on_last_message(&app, "/retrigger").await;
    assert_eq!(
        resp.status(),
        StatusCode::BAD_REQUEST,
        "Retrigger with no event record should return bad request"
    );

    assert!(
        !story_log_holds_event_narration(&state),
        "no retrigger was started: its event Narration never lands"
    );
    assert_eq!(
        story_of(&state).len(),
        before.len(),
        "the refused Retrigger saves no Message"
    );
}

// [docs/specs/retrigger.md] SCENARIO: 7
#[tokio::test]
async fn test_retrigger_last_message_is_a_typed_input_returns_400_http() {
    // A typed Input copies the state of the Narration before it.
    let character = TestCharacter::named("character_1", "Test Character");
    let trigger =
        TestTrigger::times_met("character_1", "Test Character", ComparisonOperator::Eq, 0);
    let model = ScriptedModel::new()
        .narration("Main narration")
        .after_narration(analysis_report(&["character_1"], None))
        .failed(Role::Trigger)
        .narration("You look again.")
        .after_narration(analysis_report(&["character_1"], None))
        .failed(Role::Trigger);
    let (app, state) =
        app_with_a_triggered_character(TestMap::single_room("room_1"), character, trigger, model);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the first Action should settle after its failed continuation"
    );
    assert!(post_action(&app, "look again").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the second Action should complete"
    );
    let resp = post_on_last_message(&app, "/history/delete").await;
    assert_eq!(resp.status(), StatusCode::OK, "the delete should accept");
    let last = story_of(&state).pop().expect("the story is not empty");
    assert_eq!(
        last.text(),
        "look again",
        "the story ends on the typed Input"
    );
    assert!(
        last.swipes[last.active_swipe_index]
            .state
            .event_record
            .is_some(),
        "the typed Input's state holds the event record"
    );
    let story_log = fetch_part(&app, "story-log").await;
    assert!(
        !story_log.contains("retrigger-btn"),
        "a typed Input offers no Retrigger: {story_log}"
    );

    let before = story_of(&state).len();
    let response = post_on_last_message(&app, "/retrigger").await;

    assert_eq!(
        response.status(),
        StatusCode::BAD_REQUEST,
        "Retrigger when the last message is a typed Input should return bad request"
    );
    assert_eq!(story_of(&state).len(), before, "no generation started");
}

// [docs/specs/retrigger.md] SCENARIO: 8
#[tokio::test]
async fn test_retrigger_last_message_is_event_continuation_returns_400_http() {
    let character = TestCharacter::named("character_1", "Test Character");
    let trigger =
        TestTrigger::times_met("character_1", "Test Character", ComparisonOperator::Eq, 0);
    let model = ScriptedModel::new()
        .narration("Main narration")
        .after_narration(analysis_report(&["character_1"], None))
        .event_narration("The event lands.")
        .after_narration(analysis_report(&["character_1"], None));
    let (app, state) =
        app_with_a_triggered_character(TestMap::single_room("room_1"), character, trigger, model);

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should complete"
    );
    assert!(
        story_log_holds_event_narration(&state),
        "the Action's Trigger fires, so an event Narration lands"
    );

    let response = post_on_last_message(&app, "/retrigger").await;

    assert_eq!(
        response.status(),
        StatusCode::BAD_REQUEST,
        "Retrigger when last message is event continuation should return bad request"
    );
    let story_log = fetch_part(&app, "story-log").await;
    assert!(
        !story_log.contains("retrigger-btn"),
        "an event Narration offers no Retrigger: {story_log}"
    );
}

// [docs/specs/retrigger.md] SCENARIO: 9
#[tokio::test]
async fn test_retrigger_trigger_narration_failure_sets_failed_http() {
    let character = TestCharacter::named("character_1", "Test Character");
    let trigger =
        TestTrigger::times_met("character_1", "Test Character", ComparisonOperator::Eq, 0);
    let model = ScriptedModel::new()
        .narration("Main narration")
        .after_narration(analysis_report(&["character_1"], None))
        .failed(Role::Trigger)
        .failed(Role::Trigger);
    let (app, state) =
        app_with_a_triggered_character(TestMap::single_room("room_1"), character, trigger, model);

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should settle after its failed continuation"
    );

    let resp = post_on_last_message(&app, "/retrigger").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 1000).await,
        "retrigger should complete (with error)"
    );

    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains("The event narration failed."),
        "the failure line of a failed event narration, got: {status}"
    );
    let messages_after = story_of(&state);
    let new_event_narrations = messages_after
        .iter()
        .filter(|m| m.message_type == MessageType::Narration && m.event_header().is_some())
        .count();
    assert_eq!(
        new_event_narrations, 0,
        "failed retrigger should not persist a new event narration"
    );
    assert!(
        !messages_after.iter().any(|m| {
            m.message_type == MessageType::System
                && m.text().contains("The event narration failed.")
        }),
        "the engine error must not be written into the story log: {messages_after:?}"
    );
    let last = messages_after
        .last()
        .expect("the main narration survives the failed retrigger");
    assert_eq!(
        last.message_type,
        MessageType::Narration,
        "the main narration must stay the last entry: {messages_after:?}"
    );

    let story_log = fetch_part(&app, "story-log").await;
    assert!(
        story_log.contains("retrigger-btn"),
        "the failed trigger must leave Retrigger available: {story_log}"
    );
    assert_story_log_ends_with_message(
        &story_log,
        last.id,
        "the main narration must be the last rendered entry",
    );
}

const SET_A: &str = "Search the desk";
const SET_B: &str = "<Suggestion>Open the gate</Suggestion><Suggestion>Feed the horse</Suggestion>";

/// A Retrigger after a main Narration whose event Narration failed, with the dock showing set A
/// and a Quantifier that would move the player to `room2`.
async fn retrigger_with_options(options_always_on: bool) -> (AppState, Vec<ModelCall>) {
    let character = TestCharacter::named("character_1", "Test Character");
    let trigger =
        TestTrigger::times_met("character_1", "Test Character", ComparisonOperator::Eq, 0);
    let model = Arc::new(
        ScriptedModel::new()
            .narration("Main narration")
            .after_narration(analysis_report(&["character_1"], None))
            .failed(Role::Trigger)
            .event_narration("The event fires again.")
            .after_narration(analysis_report(&["character_1"], Some("room2")))
            .options(SET_B)
            .optional(),
    );
    let storage = Arc::new(empty_sqlite_storage());
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .characters(vec![character])
        .trigger(trigger)
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .storage(Arc::clone(&storage))
        .model(Arc::clone(&model))
        .build_with_state();
    let game = active_game_of(&state);

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "the Action settles");
    seed_offered_set(&state, &[SET_A]);
    let mut row = state
        .game_catalogue
        .game(game)
        .expect("the Game reads back")
        .expect("the Game exists");
    row.settings.options_always_on = options_always_on;
    set_game_settings_row(&storage, &row);

    let seen = model.calls().len();
    let resp = post_on_last_message(&app, "/retrigger").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(wait_settled(&state, 2000).await, "the Retrigger settles");
    assert!(wait_for_jobs(&state, 2000).await, "the Job ends");
    let calls = model.calls().into_iter().skip(seen).collect();
    (state, calls)
}

// [docs/specs/retrigger.md] SCENARIO: 10
#[tokio::test]
async fn test_after_a_retriggers_event_narration_the_quantifier_runs_without_a_move_then_options_when_on()
 {
    let (state, calls) = retrigger_with_options(true).await;
    let game = active_game_of(&state);
    let quantifier = calls
        .iter()
        .find(|call| call.role == Role::Quantifier)
        .expect("the Quantifier ran after the event Narration");
    assert!(
        quantifier.user_prompt().contains("The event fires again."),
        "the Quantifier read the new event Narration: {}",
        quantifier.user_prompt()
    );
    assert_eq!(
        state
            .game_view_query
            .get_debug_state(game)
            .expect("the debug state reads back")
            .current_room_id,
        "room_1",
        "the player has not moved"
    );
    assert_eq!(
        state
            .game_view_query
            .dock(game)
            .expect("dock reads")
            .offered,
        ["Open the gate", "Feed the horse"],
        "the dock renders set B"
    );

    let (state, calls) = retrigger_with_options(false).await;
    assert!(
        calls.iter().all(|call| call.role != Role::Options),
        "the model received no Options call"
    );
    assert!(
        state
            .game_view_query
            .dock(active_game_of(&state))
            .expect("dock reads")
            .offered
            .is_empty(),
        "the dock renders no options strip"
    );
}

// [docs/specs/retrigger.md] SCENARIO: 5
#[tokio::test]
async fn test_retrigger_runs_from_stored_event_record_after_trigger_is_removed_http() {
    use chronicler_engine::test_support::empty_sqlite_storage;

    let storage = Arc::new(empty_sqlite_storage());
    use chronicler_engine::domain::model::trigger::TriggerNarration;
    let character = TestCharacter::named("character_1", "Test Character");
    let mut trigger =
        TestTrigger::times_met("character_1", "Test Character", ComparisonOperator::Eq, 0);
    trigger.narration = Some(TriggerNarration {
        name: "Secret Bell".to_string(),
        narration_prompt: "{{user}} hears a distant bell.".to_string(),
    });
    let data = TestDataBuilder::default_test()
        .map(TestMap::single_room("room_1"))
        .characters(vec![character])
        .trigger(trigger)
        .build();
    let model = Arc::new(
        ScriptedModel::new()
            .narration("Main narration")
            .after_narration(analysis_report(&["character_1"], None))
            .failed(Role::Trigger)
            .event_narration("The bell echoes through the hall.")
            .after_narration(analysis_report(&["character_1"], None)),
    );
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .storage(Arc::clone(&storage))
        .model(Arc::clone(&model))
        .build_with_state();

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should settle after its failed continuation"
    );

    let mut world = storage.require_world("test").expect("world reads");
    world.world_card.triggers.clear();
    storage
        .update_world(world.world_id, &world.world_card, &world.map)
        .expect("removing the Trigger lands");

    let resp = post_on_last_message(&app, "/retrigger").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "retrigger should succeed even after the Trigger was removed"
    );

    let event_message = story_of(&state)
        .into_iter()
        .rfind(|m| m.message_type == MessageType::Narration && m.event_header().is_some())
        .expect("event narration landed");
    assert_eq!(event_message.event_header(), Some("Secret Bell"));
    let retrigger_call = model
        .calls()
        .into_iter()
        .rfind(|call| call.role == Role::Trigger)
        .expect("retrigger made an event call");
    assert!(
        retrigger_call
            .user_prompt()
            .contains("Test Player hears a distant bell.")
    );
}
