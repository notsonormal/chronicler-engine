use std::sync::Arc;

use axum::http::StatusCode;

use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::llm_message::LlmMessagesFilter;
use chronicler_engine::domain::model::settings::AppSettings;
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::test_support::{
    active_game_of, analysis_report, analysis_report_of_new_place, configured_runner,
    empty_sqlite_storage, prompt_block, sent_system_text, sent_user_text, set_game_settings_row,
    ScriptedModel, TestAppBuilder, TestDataBuilder, TestMap,
};

use crate::support::app_wiring::{
    app_with_a_triggered_character, app_with_data_and_script, app_with_model,
    app_with_model_and_storage,
};
use crate::support::http_assertions::status_error_message;
use crate::support::http_fixtures::{
    append_typed_input_with_swipes, break_start_room, create_game_in, room_header_of,
    seed_offered_set, story_of, two_scenario_data,
};
use crate::support::http_requests::{
    fetch_status_label, fetch_part, assert_answers_nothing, fetch_busy_status, post_action,
    post_empty, post_form, wait_for_jobs, wait_settled, post_on_last_message, post_on_message,
    response_body,
};

fn newest_swipes(state: &AppState, message_type: MessageType) -> usize {
    story_of(state)
        .into_iter()
        .rfind(|m| m.message_type == message_type)
        .map(|m| m.swipes.len())
        .unwrap_or(0)
}

async fn app_with_an_event_that_meets_gabriella() -> (axum::Router, AppState, u64) {
    use chronicler_engine::domain::model::trigger::ComparisonOperator;
    use chronicler_engine::test_support::{TestCharacter, TestTrigger};

    let storage = Arc::new(empty_sqlite_storage());
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .characters(vec![TestCharacter::named("gabriella", "Gabriella")])
        .trigger(TestTrigger::room_scoped(
            "gabriella",
            "Gabriella",
            ComparisonOperator::Eq,
            0,
            "room2",
        ))
        .build();
    let model = Arc::new(
        ScriptedModel::new()
            .narration("You walk into the next room.")
            .after_narration(analysis_report(&[], Some("room2")))
            .event_narration("Gabriella is here.")
            .after_narration(analysis_report(&["gabriella"], None))
            .event_narration("Gabriella is here again.")
            .after_narration(analysis_report(&[], None)),
    );
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .storage(Arc::clone(&storage))
        .model(model)
        .build_with_state();

    let resp = post_action(&app, "walk around").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the trigger turn should complete"
    );

    let event_id = story_of(&state)
        .iter()
        .find(|m| m.event_header().is_some())
        .map(|m| m.id)
        .expect("the trigger turn appends an event narration");
    (app, state, event_id)
}

fn encounter_times_met(state: &AppState, character_id: &str) -> u32 {
    state
        .game_view_query
        .get_debug_state(active_game_of(state))
        .expect("get_debug_state should succeed")
        .encounters
        .get(character_id)
        .map(|encounter| encounter.times_met)
        .unwrap_or(0)
}

// [docs/specs/swipe_new.md] SCENARIO: 8
#[tokio::test]
async fn test_retry_that_stays_put_starts_from_the_state_without_the_added_room_http() {
    let model = ScriptedModel::new()
        .narration("You step into the chandlery.")
        .after_narration(analysis_report_of_new_place(
            "Salt Lane Chandlery",
            "A cramped shop that smells of tar and rope.",
        ))
        .turn("You stay where you are.");
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::new(model))
        .build_with_state();
    let debug = || {
        state
            .game_view_query
            .get_debug_state(active_game_of(&state))
            .expect("get_debug_state should succeed")
    };

    assert!(
        post_action(&app, "go to the chandlery")
            .await
            .status()
            .is_success()
    );
    assert!(
        wait_settled(&state, 2000).await,
        "the moving Action should complete"
    );
    assert_eq!(debug().added_rooms, vec!["added_salt_lane_chandlery"]);

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(wait_settled(&state, 2000).await, "retry should complete");

    let after_the_retry = debug();
    assert_eq!(after_the_retry.current_room_id, "room_1");
    assert!(
        after_the_retry.added_rooms.is_empty(),
        "the redo starts from the state before the move: {:?}",
        after_the_retry.added_rooms
    );

    let narration = story_of(&state)
        .iter()
        .rfind(|m| m.message_type == MessageType::Narration)
        .expect("the generation appends a Narration")
        .id;
    let resp = post_empty(&app, &format!("/message/{narration}/swipe/0")).await;
    assert_eq!(resp.status(), StatusCode::OK);
    let after_the_switch = debug();
    assert_eq!(
        after_the_switch.current_room_id,
        "added_salt_lane_chandlery"
    );
    assert_eq!(
        after_the_switch.added_rooms,
        vec!["added_salt_lane_chandlery"]
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 9
#[tokio::test]
async fn test_a_retry_of_the_opening_starts_from_the_scenario_the_player_switched_to_http() {
    let model = Arc::new(
        ScriptedModel::new()
            .narration("Giles waits for you by the stairs.")
            .after_narration(analysis_report(&[], None)),
    );
    let (app, state, _storage) =
        app_with_data_and_script(two_scenario_data(Some("gates")), Arc::clone(&model));

    let opening_id = create_game_in(&app, &state).await;
    let response = post_empty(&app, &format!("/message/{opening_id}/swipe/1")).await;
    assert_eq!(response.status(), StatusCode::OK);

    let response = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(response.status(), StatusCode::OK);
    assert!(wait_settled(&state, 2000).await, "the Retry completes");

    let calls = model.calls();
    let narrator = calls
        .iter()
        .find(|call| call.role == Role::Narrator)
        .expect("the Retry calls the narrator");
    let prompt = narrator.user_prompt();
    let state_block = prompt_block(&prompt, "<GameState>", "</GameState>");
    assert!(
        state_block.contains("Room room2"),
        "the Retry starts in the Room of the second Scenario: {state_block}"
    );
    let present = prompt_block(&prompt, "<CharactersPresent>", "</CharactersPresent>");
    assert!(
        present.contains("Giles"),
        "the Retry starts with the Characters of the second Scenario: {present}"
    );
    assert!(
        !present.contains("Carla"),
        "the Retry starts from the second Scenario, not the first: {present}"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 1
#[tokio::test]
async fn test_retry_replaces_narration_with_new_swipe_http() {
    let (app, state) = app_with_model(Arc::new(
        ScriptedModel::new()
            .turn("First.")
            .narration("Second.")
            .after_narration(analysis_report(&[], None)),
    ));

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 2000).await, "action should complete");

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_answers_nothing(resp).await;
    assert!(wait_settled(&state, 2000).await, "retry should complete");

    let messages = story_of(&state);
    let narrations: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Narration)
        .collect();
    assert_eq!(
        narrations.len(),
        2,
        "the opening Narration and the Action's Narration"
    );
    let retried = narrations.last().expect("the Action appends a Narration");
    assert_eq!(retried.swipes.len(), 2, "retry appended a swipe");
    assert_eq!(retried.text(), "Second.", "active swipe is the retry");
    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "retry should finish in the Idle state"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 2
#[tokio::test]
async fn test_retry_reruns_quantifier_moves_player_http() {
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .build();
    let model = ScriptedModel::new()
        .turn("You walk around.")
        .narration("You enter room2.")
        .after_narration(analysis_report(&[], Some("room2")));
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(model))
        .build_with_state();

    let resp = post_action(&app, "walk around").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 2000).await, "action should complete");
    {
        let room = state
            .game_view_query
            .get_debug_state(active_game_of(&state))
            .expect("get_debug_state should succeed")
            .current_room_id;
        assert_eq!(room, "room_1", "first action: stay");
    }

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(wait_settled(&state, 2000).await, "retry should complete");
    let room = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed")
        .current_room_id;
    assert_eq!(room, "room2", "retry re-ran quantifier → moved to room2");

    let messages = story_of(&state);
    let narration = messages
        .iter()
        .rfind(|m| m.message_type == MessageType::Narration)
        .expect("the generation appends a Narration");
    assert_eq!(
        room_header_of(&state, narration.id).as_deref(),
        Some("Room room2"),
        "the redo's Swipe shows the room it moved the player into"
    );

    let resp = post_empty(&app, &format!("/message/{}/swipe/0", narration.id)).await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert_eq!(
        room_header_of(&state, narration.id),
        None,
        "after a switch to the first Swipe, whose generation did not move, the Narration shows no room"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 3
#[tokio::test]
async fn test_retry_preserves_input_message_http() {
    let (app, state) = app_with_model(Arc::new(
        ScriptedModel::new()
            .turn("You walk around.")
            .narration("You walk around again.")
            .after_narration(analysis_report(&[], None)),
    ));

    let resp = post_action(&app, "walk around").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 2000).await);

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(wait_settled(&state, 2000).await, "retry should complete");

    let messages = story_of(&state);
    let input = messages
        .iter()
        .find(|m| m.message_type == MessageType::Input)
        .expect("Input message must exist");
    assert_eq!(input.text(), "walk around", "Input text preserved by retry");
}

// [docs/specs/swipe_new.md] SCENARIO: 4
#[tokio::test]
async fn test_retry_uses_edited_input_text_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let model = ScriptedModel::new()
        .turn("You walk around.")
        .turn("You sprint forward.");
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .model(Arc::new(model))
        .build_with_state();

    let resp = post_action(&app, "walk around").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 2000).await);

    let messages = story_of(&state);
    let input = messages
        .iter()
        .find(|m| m.message_type == MessageType::Input)
        .expect("Input message");
    let input_id = input.id;
    let edit = post_form(&app, &format!("/history/{input_id}"), "text=sprint+forward").await;
    assert_eq!(edit.status(), StatusCode::OK, "the edit should succeed");

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(wait_settled(&state, 2000).await, "retry should complete");

    let messages = story_of(&state);
    let retry_narration = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Narration)
        .next_back()
        .expect("retry narration");
    assert!(
        retry_narration.text().contains("sprint forward"),
        "retry narration should reflect edited input, got: {}",
        retry_narration.text()
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 5
#[tokio::test]
async fn test_retry_reevaluates_triggers_http() {
    use chronicler_engine::domain::model::trigger::ComparisonOperator;
    use chronicler_engine::test_support::{TestCharacter, TestTrigger};

    let shopkeeper = TestCharacter::named("shopkeeper", "Shopkeeper Sarah");
    let trigger = TestTrigger::room_scoped(
        "shopkeeper",
        "Shopkeeper Sarah",
        ComparisonOperator::Eq,
        0,
        "room2",
    );
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .characters(vec![shopkeeper])
        .trigger(trigger)
        .build();

    let model = ScriptedModel::new()
        .turn("You walk around.")
        .narration("You enter room2.")
        .after_narration(analysis_report(&[], Some("room2")))
        .event_narration("The shopkeeper greets you.")
        .after_narration(analysis_report(&[], None));
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(model))
        .build_with_state();

    let resp = post_action(&app, "walk around").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 2000).await, "action should complete");
    {
        let events = story_of(&state)
            .iter()
            .filter(|m| m.event_header().is_some())
            .count();
        assert_eq!(events, 0, "first action: no trigger (player not in room2)");
    }

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(wait_settled(&state, 2000).await, "retry should complete");
    let events = story_of(&state)
        .iter()
        .filter(|m| m.event_header().is_some())
        .count();
    assert_eq!(
        events, 1,
        "retry moved player to room2 → trigger should fire"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 6
#[tokio::test]
async fn test_retry_completes_when_quantifier_returns_no_movement_http() {
    let model = ScriptedModel::new()
        .turn("You walk around.")
        .turn("You walk around again.");
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::new(model))
        .build_with_state();

    let resp = post_action(&app, "walk around").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 2000).await);

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "retry should complete even with no movement"
    );
    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "status should not be Busy"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 7
#[tokio::test]
async fn test_retry_swipe_without_movement_shows_no_room_http() {
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .build();
    let model = ScriptedModel::new()
        .narration("You walk north.")
        .after_narration(analysis_report(&[], Some("room2")))
        .narration("You stand still.")
        .after_narration(analysis_report(&[], None));
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(model))
        .build_with_state();

    assert!(post_action(&app, "walk north").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the moving Action should complete"
    );

    let moved = story_of(&state)
        .iter()
        .rfind(|m| m.message_type == MessageType::Narration)
        .expect("the Action appends a Narration")
        .id;
    assert_eq!(
        room_header_of(&state, moved).as_deref(),
        Some("Room room2"),
        "the first Swipe arrived in room2"
    );

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(wait_settled(&state, 2000).await, "retry should complete");

    let messages = story_of(&state);
    let narration = messages
        .iter()
        .rfind(|m| m.message_type == MessageType::Narration)
        .expect("the generation appends a Narration");
    assert_eq!(
        narration.swipes.len(),
        2,
        "the redo appends one Swipe to the Narration"
    );
    assert_eq!(
        room_header_of(&state, narration.id),
        None,
        "a redo that stays put must not keep the room its sibling arrived in"
    );

    let resp = post_empty(&app, &format!("/message/{}/swipe/0", narration.id)).await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert_eq!(
        room_header_of(&state, narration.id).as_deref(),
        Some("Room room2"),
        "after a switch to the first Swipe, the Narration shows the room its own generation arrived in"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 10
#[tokio::test]
async fn test_event_retry_replaces_event_narration_with_new_swipe_http() {
    use chronicler_engine::domain::model::trigger::ComparisonOperator;
    use chronicler_engine::test_support::{TestCharacter, TestTrigger};

    let character = TestCharacter::named("gabriella", "Gabriella");
    let trigger =
        TestTrigger::room_scoped("gabriella", "Gabriella", ComparisonOperator::Eq, 0, "room2");
    let model = ScriptedModel::new()
        .narration("You walk into the next room.")
        .after_narration(analysis_report(&[], Some("room2")))
        .event_narration("Gabriella is here.")
        .after_narration(analysis_report(&["gabriella"], None))
        .event_narration("The event happens again.")
        .after_narration(analysis_report(&[], None));
    let (app, state) = app_with_a_triggered_character(
        TestMap::two_rooms("room_1", "room2"),
        character,
        trigger,
        model,
    );

    assert!(post_action(&app, "walk north").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action that fires the Trigger should complete"
    );

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "event retry should complete"
    );

    let messages = story_of(&state);
    let narrations: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Narration)
        .collect();
    assert_eq!(
        narrations.len(),
        3,
        "the opening Narration, the main narration and the event narration"
    );
    let event_narration = narrations
        .iter()
        .find(|m| m.event_header().is_some())
        .expect("event narration with event_header");
    assert_eq!(
        event_narration.swipes.len(),
        2,
        "event retry appends exactly one swipe (original + new)"
    );
    assert_eq!(
        event_narration.active_swipe_index, 1,
        "new swipe should be the active swipe"
    );
    assert_eq!(
        event_narration.text(),
        "The event happens again.",
        "active swipe text should be the new retry narration, not the original"
    );
    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "event retry should finish in the Idle state"
    );
}

const OFFERED_A: &str =
    "<suggestion>Search the desk</suggestion><suggestion>Leave the hall</suggestion>";

/// The World where Gabriella waits in `room2`, over a Game whose Options toggle is `options_always_on`.
fn gabriella_app(model: &Arc<ScriptedModel>, options_always_on: bool) -> (axum::Router, AppState) {
    use chronicler_engine::domain::model::trigger::ComparisonOperator;
    use chronicler_engine::test_support::{TestCharacter, TestTrigger};

    let storage = Arc::new(empty_sqlite_storage());
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .characters(vec![TestCharacter::named("gabriella", "Gabriella")])
        .trigger(TestTrigger::room_scoped(
            "gabriella",
            "Gabriella",
            ComparisonOperator::Eq,
            0,
            "room2",
        ))
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .storage(Arc::clone(&storage))
        .model(Arc::clone(model))
        .build_with_state();
    set_options_toggle(&state, options_always_on);
    (app, state)
}

fn set_options_toggle(state: &AppState, options_always_on: bool) {
    let mut row = state
        .game_catalogue
        .game(active_game_of(state))
        .expect("the Game reads back")
        .expect("the Game exists");
    row.settings.options_always_on = options_always_on;
    set_game_settings_row(&state.job_deps.storage, &row);
}

fn calls_of(model: &ScriptedModel, role: Role) -> Vec<String> {
    model
        .calls()
        .iter()
        .filter(|call| call.role == role)
        .map(|call| call.user_prompt())
        .collect()
}

fn event_narrations(state: &AppState) -> usize {
    story_of(state)
        .iter()
        .filter(|message| message.event_header().is_some())
        .count()
}

// [docs/specs/swipe_new.md] SCENARIO: 31
#[tokio::test]
async fn test_a_retry_of_the_opening_narration_runs_the_quantifier_and_the_game_rules_then_options()
{
    let model = Arc::new(
        ScriptedModel::new()
            .narration("A new opening.")
            .after_narration(analysis_report(&["gabriella"], Some("room2")))
            .event_narration("Gabriella is here.")
            .after_narration(analysis_report(&["gabriella"], None))
            .options(OFFERED_A),
    );
    let (app, state) = gabriella_app(&model, true);
    let game = active_game_of(&state);
    let opening = story_of(&state)[0].id;

    let resp = post_on_message(&app, "/swipe/new", opening).await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(wait_settled(&state, 2000).await, "the retry settles");
    assert!(wait_for_jobs(&state, 2000).await, "the Job ends");

    let story = story_of(&state);
    assert_eq!(
        story[0].swipes.len(),
        2,
        "the opening Narration has 2 Swipes"
    );
    assert!(
        calls_of(&model, Role::Quantifier)
            .iter()
            .any(|prompt| prompt.contains("A new opening.")),
        "the Quantifier read the new Swipe"
    );
    let debug = state
        .game_view_query
        .get_debug_state(game)
        .expect("the debug state reads back");
    assert_eq!(debug.current_room_id, "room2", "the player stands in room2");
    assert!(
        debug.characters_present.contains(&"gabriella".to_string()),
        "the Character is present: {:?}",
        debug.characters_present
    );
    assert!(
        story[1..]
            .iter()
            .any(|message| message.event_header().is_some()),
        "the story log holds an event Narration after the opening Narration"
    );
    assert_eq!(
        state
            .game_view_query
            .dock(game)
            .expect("dock reads")
            .offered,
        ["Search the desk", "Leave the hall"],
        "the dock renders set A"
    );

    let model = Arc::new(
        ScriptedModel::new()
            .narration("A new opening.")
            .after_narration(analysis_report(&["gabriella"], Some("room2")))
            .event_narration("Gabriella is here.")
            .after_narration(analysis_report(&["gabriella"], None)),
    );
    let (app, state) = gabriella_app(&model, false);
    seed_offered_set(&state, &["Old option"]);
    let opening = story_of(&state)[0].id;

    let resp = post_on_message(&app, "/swipe/new", opening).await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(wait_settled(&state, 2000).await);
    assert!(wait_for_jobs(&state, 2000).await);
    assert!(
        calls_of(&model, Role::Options).is_empty(),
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

// [docs/specs/swipe_new.md] SCENARIO: 32
#[tokio::test]
async fn test_a_retry_of_an_event_narration_runs_the_quantifier_moves_nobody_then_options() {
    for options_always_on in [true, false] {
        let model = Arc::new(
            ScriptedModel::new()
                .narration("You walk into the next room.")
                .after_narration(analysis_report(&[], Some("room2")))
                .event_narration("Gabriella is here.")
                .after_narration(analysis_report(&["gabriella"], None))
                .event_narration("Gabriella is here, again.")
                .after_narration(analysis_report(&["gabriella"], Some("room_1")))
                .options(OFFERED_A)
                .optional(),
        );
        let (app, state) = gabriella_app(&model, false);
        let game = active_game_of(&state);
        assert!(post_action(&app, "walk north").await.status().is_success());
        assert!(wait_settled(&state, 2000).await);
        assert!(wait_for_jobs(&state, 2000).await);
        let events_before = event_narrations(&state);
        assert_eq!(events_before, 1, "the Action fired the Trigger once");
        set_options_toggle(&state, options_always_on);
        seed_offered_set(&state, &["Old option"]);
        let seen = model.calls().len();

        let resp = post_on_last_message(&app, "/swipe/new").await;
        assert_eq!(resp.status(), StatusCode::OK);
        assert!(wait_settled(&state, 2000).await);
        assert!(wait_for_jobs(&state, 2000).await);

        let story = story_of(&state);
        let event = story
            .iter()
            .find(|message| message.event_header().is_some())
            .expect("the event Narration");
        assert_eq!(event.swipes.len(), 2, "the event Narration has 2 Swipes");
        let calls: Vec<_> = model.calls().into_iter().skip(seen).collect();
        assert!(
            calls.iter().any(|call| call.role == Role::Quantifier
                && call.user_prompt().contains("Gabriella is here, again.")),
            "the Quantifier read the new Swipe"
        );
        assert_eq!(
            state
                .game_view_query
                .get_debug_state(game)
                .expect("the debug state reads back")
                .current_room_id,
            "room2",
            "the player has not moved"
        );
        assert_eq!(
            event_narrations(&state),
            events_before,
            "the story log holds no new event Narration"
        );
        let offered = state
            .game_view_query
            .dock(game)
            .expect("dock reads")
            .offered;
        if options_always_on {
            assert_eq!(offered, ["Search the desk", "Leave the hall"], "set A");
        } else {
            assert!(
                calls.iter().all(|call| call.role != Role::Options),
                "the model received no Options call"
            );
            assert!(offered.is_empty(), "the dock renders no options strip");
        }
    }
}

// [docs/specs/swipe_new.md] SCENARIO: 11
#[tokio::test]
async fn test_event_retry_does_not_move_the_player_http() {
    use chronicler_engine::domain::model::trigger::ComparisonOperator;
    use chronicler_engine::test_support::{TestCharacter, TestTrigger};

    // The retry's analysis names "room_1" as a tripwire: an event generation
    // applies no movement.
    let character = TestCharacter::named("gabriella", "Gabriella");
    let trigger =
        TestTrigger::room_scoped("gabriella", "Gabriella", ComparisonOperator::Eq, 0, "room2");
    let model = ScriptedModel::new()
        .narration("You walk into the next room.")
        .after_narration(analysis_report(&[], Some("room2")))
        .event_narration("Gabriella is here.")
        .after_narration(analysis_report(&["gabriella"], None))
        .event_narration("The event happens again.")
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
        "the Action that fires the Trigger should complete"
    );

    let room_before = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed")
        .current_room_id;
    assert_eq!(room_before, "room2", "the Action moved the player");

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "event retry should complete"
    );

    let room_after = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed")
        .current_room_id;
    assert_eq!(
        room_before, room_after,
        "event retry must not re-run quantifier (room unchanged)"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 17
#[tokio::test]
async fn test_event_retry_runs_from_stored_event_record_after_trigger_is_removed_http() {
    use chronicler_engine::domain::model::trigger::{ComparisonOperator, TriggerNarration};
    use chronicler_engine::test_support::{TestCharacter, TestTrigger};

    let storage = Arc::new(empty_sqlite_storage());
    let character = TestCharacter::named("gabriella", "Gabriella");
    let mut trigger =
        TestTrigger::room_scoped("gabriella", "Gabriella", ComparisonOperator::Eq, 0, "room2");
    trigger.narration = Some(TriggerNarration {
        name: "Distant Chime".to_string(),
        narration_prompt: "{{user}} notices the silver chime.".to_string(),
    });
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .characters(vec![character])
        .trigger(trigger)
        .build();
    let model = Arc::new(
        ScriptedModel::new()
            .narration("You walk into the next room.")
            .after_narration(analysis_report(&[], Some("room2")))
            .event_narration("The chime rings once.")
            .after_narration(analysis_report(&["gabriella"], None))
            .event_narration("The chime rings again.")
            .after_narration(analysis_report(&[], None)),
    );
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .storage(Arc::clone(&storage))
        .model(Arc::clone(&model))
        .build_with_state();

    assert!(post_action(&app, "walk north").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action that fires the Trigger should complete"
    );

    let mut world = storage.require_world("test").expect("world reads");
    world.world_card.triggers.clear();
    storage
        .update_world(world.world_id, &world.world_card, &world.map)
        .expect("removing the Trigger lands");

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "event retry should complete even after the Trigger was removed"
    );

    let event_narration = story_of(&state)
        .into_iter()
        .rfind(|m| m.message_type == MessageType::Narration && m.event_header().is_some())
        .expect("event narration exists");
    assert_eq!(event_narration.swipes.len(), 2);
    assert_eq!(event_narration.text(), "The chime rings again.");
    assert_eq!(event_narration.event_header(), Some("Distant Chime"));
    let retry_call = model
        .calls()
        .into_iter()
        .rfind(|call| call.role == Role::Trigger)
        .expect("event retry made a call");
    assert!(
        retry_call
            .user_prompt()
            .contains("Test Player notices the silver chime.")
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 12
#[tokio::test]
async fn test_event_retry_after_retrigger_adds_a_swipe_http() {
    use chronicler_engine::domain::model::trigger::ComparisonOperator;
    use chronicler_engine::test_support::{TestCharacter, TestTrigger};

    let character = TestCharacter::named("character_1", "Test Character");
    let trigger =
        TestTrigger::times_met("character_1", "Test Character", ComparisonOperator::Eq, 0);
    let model = ScriptedModel::new()
        .narration("You look around.")
        .after_narration(analysis_report(&["character_1"], None))
        .failed(Role::Trigger)
        .event_narration("The event fires again.")
        .after_narration(analysis_report(&["character_1"], None))
        .event_narration("The event fires once more.")
        .after_narration(analysis_report(&["character_1"], None));
    let (app, state) = app_with_a_triggered_character(
        TestMap::two_rooms("room_1", "room2"),
        character,
        trigger,
        model,
    );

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
    let retriggered_event = story_of(&state)
        .into_iter()
        .next_back()
        .expect("retrigger appends the event narration");
    assert!(
        retriggered_event.event_header().is_some(),
        "retrigger should append an event narration"
    );

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "event retry should complete"
    );

    let messages = story_of(&state);
    let event = messages
        .iter()
        .find(|m| m.id == retriggered_event.id)
        .expect("the retriggered event survives the retry");
    assert_eq!(
        event.swipes.len(),
        2,
        "event retry appends exactly one swipe (retriggered + new)"
    );
    assert_eq!(
        event.active_swipe_index, 1,
        "new swipe should be the active swipe"
    );
    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "event retry should finish in the Idle state"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 13
#[tokio::test]
async fn test_event_retry_does_not_carry_the_previous_swipes_encounter_http() {
    let (app, state, event_id) = app_with_an_event_that_meets_gabriella().await;
    assert_eq!(
        encounter_times_met(&state, "gabriella"),
        1,
        "the event's own reconciliation meets Gabriella"
    );

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "event retry should complete"
    );

    assert_eq!(
        encounter_times_met(&state, "gabriella"),
        0,
        "the retry's Swipe must not carry the previous Swipe's encounter"
    );
    let debug = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed");
    assert!(
        debug.characters_present.is_empty(),
        "Gabriella is not in the retry's scene, got {:?}",
        debug.characters_present
    );
    let messages = story_of(&state);
    let event = messages
        .iter()
        .find(|m| m.id == event_id)
        .expect("the event survives the retry");
    assert_eq!(
        event.swipes.len(),
        2,
        "event retry appends exactly one swipe"
    );
    assert_eq!(fetch_status_label(&app).await, "Ready");
}

// [docs/specs/swipe_new.md] SCENARIO: 14
#[tokio::test]
async fn test_event_retry_after_a_deleted_action_keeps_its_own_trigger_http() {
    use chronicler_engine::domain::model::trigger::ComparisonOperator;
    use chronicler_engine::test_support::{TestCharacter, TestTrigger};

    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .characters(vec![
            TestCharacter::named("character_1", "Test Character"),
            TestCharacter::named("gabriella", "Gabriella"),
        ])
        .triggers(vec![
            TestTrigger::times_met("character_1", "Test Character", ComparisonOperator::Eq, 0),
            TestTrigger::room_scoped("gabriella", "Gabriella", ComparisonOperator::Eq, 0, "room2"),
        ])
        .build();
    let model = ScriptedModel::new()
        .narration("You look around.")
        .after_narration(analysis_report(&["character_1"], None))
        .event_narration("The Character steps out.")
        .after_narration(analysis_report(&["character_1"], None))
        .narration("You step into the next room.")
        .after_narration(analysis_report(&["gabriella"], Some("room2")))
        .event_narration("Gabriella steps out.")
        .after_narration(analysis_report(&["gabriella"], None))
        .event_narration("The Character steps out again.")
        .after_narration(analysis_report(&["character_1"], None));
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(model))
        .build_with_state();

    assert!(post_action(&app, "look around").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the first turn should complete"
    );
    let first_event = story_of(&state)
        .into_iter()
        .next_back()
        .expect("the first turn's event narration");
    assert_eq!(
        first_event.event_header().map(str::to_string),
        Some("Test Character Introduction".to_string()),
        "the first turn fires character_1's Trigger"
    );
    let seeded = first_event;
    let seeded_count = story_of(&state).len();
    let seeded_header = seeded
        .event_header()
        .map(str::to_string)
        .expect("the first event has a header");

    let resp = post_action(&app, "walk north").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the later turn should complete"
    );
    let later = story_of(&state)
        .into_iter()
        .next_back()
        .expect("the later turn's event narration");
    assert_eq!(
        later.event_header().map(str::to_string),
        Some("Gabriella Encounter in room2".to_string()),
        "the later turn fires Gabriella's Trigger"
    );

    while story_of(&state).len() > seeded_count {
        let resp = post_on_last_message(&app, "/history/delete").await;
        assert_eq!(resp.status(), StatusCode::OK);
    }

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "event retry should complete"
    );

    let messages = story_of(&state);
    let retried = messages
        .iter()
        .find(|m| m.id == seeded.id)
        .expect("the seeded event survives the retry");
    assert_eq!(
        retried.swipes.len(),
        2,
        "event retry appends exactly one swipe"
    );
    assert_eq!(
        retried.event_header().map(str::to_string),
        Some(seeded_header),
        "the retry reuses the event's own event record"
    );
    assert_eq!(fetch_status_label(&app).await, "Ready");
}

// [docs/specs/swipe_new.md] SCENARIO: 15
#[tokio::test]
async fn test_event_retry_matches_with_a_prior_swipe_switch_http() {
    let (app, state, event_id) = app_with_an_event_that_meets_gabriella().await;

    let resp = post_empty(&app, &format!("/message/{event_id}/swipe/0")).await;
    assert_eq!(resp.status(), StatusCode::OK);

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "event retry should complete"
    );

    assert_eq!(
        encounter_times_met(&state, "gabriella"),
        0,
        "a prior swipe switch must not change what the retry starts from"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 16
#[tokio::test]
async fn test_event_retry_keeps_the_room_name_off_the_event_swipe_http() {
    let (app, state, event_id) = app_with_an_event_that_meets_gabriella().await;

    let messages = story_of(&state);
    let event_narration = messages
        .iter()
        .find(|m| m.id == event_id)
        .expect("the event Message exists");
    assert_eq!(
        room_header_of(&state, event_narration.id),
        None,
        "the event continuation must not repeat the room the main Narration arrived in"
    );
    let main_narration = messages
        .iter()
        .rfind(|m| m.message_type == MessageType::Narration && m.event_header().is_none())
        .expect("the Action's main Narration exists");
    assert_eq!(
        room_header_of(&state, main_narration.id).as_deref(),
        Some("Room room2"),
        "the movement into \"room2\" must show that room's display name"
    );

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "event retry should complete"
    );

    let messages = story_of(&state);
    let event_narration = messages
        .iter()
        .find(|m| m.id == event_id)
        .expect("the event Message survives the retry");
    assert_eq!(
        event_narration.swipes.len(),
        2,
        "event retry appends exactly one swipe"
    );
    assert_eq!(
        room_header_of(&state, event_narration.id),
        None,
        "the redo's Swipe must not invent a room its siblings do not carry"
    );

    let resp = post_empty(&app, &format!("/message/{event_id}/swipe/0")).await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert_eq!(
        room_header_of(&state, event_id),
        None,
        "after a switch to the first Swipe, the event Narration still shows no room"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 18
#[tokio::test]
async fn test_retry_llm_failure_sets_failed_http() {
    let (app, state) = app_with_model(Arc::new(
        ScriptedModel::new()
            .turn("Original narration.")
            .failed(Role::Narrator),
    ));

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should complete"
    );

    let swipes_before = newest_swipes(&state, MessageType::Narration);

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "retry should complete (with error)"
    );

    let status = fetch_busy_status(&app).await;
    let message = status_error_message(&status);
    assert!(!message.is_empty(), "error message should be non-empty");
    assert_eq!(
        newest_swipes(&state, MessageType::Narration),
        swipes_before,
        "failed retry should not append a swipe"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 19
#[tokio::test]
async fn test_retry_empty_narration_sets_failed_http() {
    let (app, state) = app_with_model(Arc::new(
        ScriptedModel::new()
            .turn("Original narration.")
            .empty(Role::Narrator),
    ));

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should complete"
    );

    let swipes_before = newest_swipes(&state, MessageType::Narration);

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "retry should complete (with error)"
    );

    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains("empty"),
        "error message should mention 'empty', got: {status}"
    );
    assert_eq!(
        newest_swipes(&state, MessageType::Narration),
        swipes_before,
        "failed retry should not append a swipe"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 20
#[tokio::test]
async fn test_retry_room_not_found_sets_failed_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .model(Arc::new(ScriptedModel::new().turn("A calm scene.")))
        .build_with_state();

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should complete"
    );
    break_start_room(&storage, active_game_of(&state), "non_existent_room");

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "retry should complete (with error)"
    );

    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains("The room non_existent_room is not on the map."),
        "the failure names the invalid room, got: {status}"
    );

    let messages = story_of(&state);
    let narration = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Narration && m.event_header().is_none())
        .next_back()
        .expect("non-event narration preserved");
    assert_eq!(
        narration.swipes.len(),
        1,
        "original narration's swipes unchanged after room-not-found error"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 21
#[tokio::test]
async fn test_event_retry_trigger_narration_failure_sets_failed_http() {
    use chronicler_engine::domain::model::trigger::ComparisonOperator;
    use chronicler_engine::test_support::{TestCharacter, TestTrigger};

    let character = TestCharacter::named("character_1", "Test Character");
    let trigger =
        TestTrigger::times_met("character_1", "Test Character", ComparisonOperator::Eq, 0);
    let model = ScriptedModel::new()
        .narration("The main narration.")
        .after_narration(analysis_report(&["character_1"], Some("room2")))
        .event_narration("The Character greets you.")
        .after_narration(analysis_report(&["character_1"], None))
        .failed(Role::Trigger);
    let (app, state) = app_with_a_triggered_character(
        TestMap::two_rooms("room_1", "room2"),
        character,
        trigger,
        model,
    );

    assert!(post_action(&app, "walk north").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should complete"
    );
    let messages_before = story_of(&state).len();

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "event retry should complete (with error)"
    );

    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains("The event narration failed."),
        "the failure line of a failed event narration, got: {status}"
    );
    let messages = story_of(&state);
    assert!(
        messages.iter().any(|m| {
            m.message_type == MessageType::Narration
                && m.event_header().is_none()
                && !m.text().is_empty()
        }),
        "main narration should be preserved"
    );
    assert_eq!(
        messages.len(),
        messages_before,
        "a failed trigger must not append a story-log entry: {messages:?}"
    );

    let debug = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed");
    assert_eq!(
        debug.current_room_id, "room2",
        "failed event retry must not roll the turn's movement back"
    );
    assert!(
        debug.fired_triggers.contains("character_1_trigger"),
        "failed event retry must not clear the fired trigger"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 22
#[tokio::test]
async fn test_failed_retry_does_not_roll_the_movement_back_http() {
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .build();
    let model = ScriptedModel::new()
        .narration("You walk north.")
        .after_narration(analysis_report(&[], Some("room2")))
        .failed(Role::Narrator);
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(model))
        .build_with_state();

    assert!(post_action(&app, "walk north").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the moving Action should complete"
    );
    let room_moved = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed")
        .current_room_id;
    assert_eq!(room_moved, "room2", "the Action moved the player");

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "retry should complete (with error)"
    );

    let status = fetch_busy_status(&app).await;
    assert!(
        !status_error_message(&status).is_empty(),
        "failed retry should show an error, got: {status}"
    );
    let debug = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed");
    assert_eq!(
        debug.current_room_id, "room2",
        "a failed retry must not roll the turn's movement back"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 23
#[tokio::test]
async fn test_retry_that_wrote_its_narration_keeps_that_world_http() {
    use chronicler_engine::domain::model::trigger::ComparisonOperator;
    use chronicler_engine::test_support::{TestCharacter, TestTrigger};

    let character = TestCharacter::named("shopkeeper", "Shopkeeper Sarah");
    let trigger = TestTrigger::room_scoped(
        "shopkeeper",
        "Shopkeeper Sarah",
        ComparisonOperator::Eq,
        0,
        "room2",
    );
    let model = ScriptedModel::new()
        .narration("You look around.")
        .after_narration(analysis_report(&[], None))
        .narration("You enter room2.")
        .after_narration(analysis_report(&[], Some("room2")))
        .failed(Role::Trigger);
    let (app, state) = app_with_a_triggered_character(
        TestMap::two_rooms("room_1", "room2"),
        character,
        trigger,
        model,
    );

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should complete"
    );

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "retry should complete (with error)"
    );

    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains("The event narration failed."),
        "the failure line of a failed event narration, got: {status}"
    );
    let debug = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed");
    assert_eq!(
        debug.current_room_id, "room2",
        "the world the failed retry wrote is the one on screen"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 24
#[tokio::test]
async fn test_retry_re_impersonate_generates_input_swipe_http() {
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .build();
    let model = ScriptedModel::new()
        .narration("I look around.")
        .after_narration(analysis_report(&[], None))
        .narration("I look around cautiously.")
        .after_narration(analysis_report(&[], Some("room2")));
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(model))
        .build_with_state();

    assert!(
        post_action(&app, "/impersonate I look around.")
            .await
            .status()
            .is_success()
    );
    assert!(
        wait_settled(&state, 2000).await,
        "the impersonate turn should complete"
    );

    let swipes_before = newest_swipes(&state, MessageType::Input);

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(wait_settled(&state, 2000).await, "retry should complete");

    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "retry should finish in the Idle state"
    );

    let messages = story_of(&state);
    let inputs: Vec<_> = messages
        .into_iter()
        .filter(|m| m.message_type == MessageType::Input)
        .collect();
    assert_eq!(inputs.len(), 1, "exactly one Input message");
    let input = &inputs[0];
    assert_eq!(
        input.swipes.len(),
        swipes_before + 1,
        "retry appended a swipe to the Input"
    );
    assert_eq!(
        input.text(),
        "I look around cautiously.",
        "active swipe is the retried impersonation"
    );
    assert!(input.impersonated(), "new swipe remains an impersonation");

    let room_after = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed")
        .current_room_id;
    assert_eq!(
        room_after, "room2",
        "a re-impersonate runs the analysis, so its movement applies"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 30
#[tokio::test]
async fn test_retry_of_a_bare_impersonate_runs_http() {
    let model = ScriptedModel::new()
        .turn("I say hello.")
        .turn("I greet the room.");
    let (app, state) = app_with_model(Arc::new(model));

    assert!(
        post_action(&app, "/impersonate")
            .await
            .status()
            .is_success()
    );
    assert!(
        wait_settled(&state, 2000).await,
        "the bare impersonate turn should complete"
    );

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(wait_settled(&state, 2000).await, "retry should complete");

    assert_eq!(fetch_status_label(&app).await, "Ready");
    let messages = story_of(&state);
    let inputs: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Input)
        .collect();
    assert_eq!(inputs.len(), 1, "exactly one Input message");
    let input = inputs[0];
    assert_eq!(input.swipes.len(), 2, "retry appended a swipe to the Input");
    assert_eq!(input.text(), "I greet the room.");
    assert!(input.impersonated(), "the new swipe stays an impersonation");
    assert_eq!(
        input.impersonate_direction(),
        None,
        "the new swipe still holds no direction"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 25
#[tokio::test]
async fn test_a_typed_input_has_no_retry_http() {
    let model = Arc::new(ScriptedModel::new().turn("You walk forward."));
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .build_with_state();

    assert!(
        post_action(&app, "I walk forward.")
            .await
            .status()
            .is_success()
    );
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should complete"
    );
    let resp = post_on_last_message(&app, "/history/delete").await;
    assert_eq!(resp.status(), StatusCode::OK, "the delete should accept");
    let story_before = story_of(&state);
    let log = fetch_part(&app, "story-log").await;
    assert!(
        !log.contains("/swipe/new") && !log.contains("swipe-counter"),
        "a typed Input as the last entry shows no Swipe arrows and no Retry: {log}"
    );

    let resp = post_on_last_message(&app, "/swipe/new").await;

    assert_eq!(resp.status(), StatusCode::BAD_REQUEST);
    let body = response_body(resp).await;
    assert!(
        body.contains("The Retry was not started: Only a Message that the model wrote has a Retry"),
        "the refusal speaks in the words of a Retry, got: {body}"
    );
    assert!(
        wait_settled(&state, 2000).await,
        "the refused Retry leaves the Game idle"
    );
    assert_eq!(
        story_of(&state),
        story_before,
        "the refused Retry changes no Message"
    );
    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "the refused Retry leaves the Game Ready"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 27
#[tokio::test]
async fn test_retry_re_impersonate_preserves_record_http() {
    let data = TestDataBuilder::default_test().build();
    let model = ScriptedModel::new()
        .narration("I sneak past.")
        .after_narration(analysis_report(&[], None))
        .narration("I sneak past the guard.")
        .after_narration(analysis_report(&[], None));
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(model))
        .build_with_state();

    assert!(
        post_action(&app, "/impersonate Sneak past the guard.")
            .await
            .status()
            .is_success()
    );
    assert!(
        wait_settled(&state, 2000).await,
        "the impersonate turn should complete"
    );

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(wait_settled(&state, 2000).await, "retry should complete");

    let messages = story_of(&state);
    let input = messages
        .into_iter()
        .find(|m| m.message_type == MessageType::Input)
        .expect("Input message exists");
    assert!(
        input.impersonated(),
        "record still marks the turn as impersonated"
    );
    assert_eq!(
        input.impersonate_direction(),
        Some("Sneak past the guard."),
        "the impersonate direction re-applies on the redo"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 28
#[tokio::test]
async fn test_retry_re_impersonate_uses_current_preset_content_http() {
    let app_storage = Arc::new(empty_sqlite_storage());
    let (app, state, app_storage) = app_with_model_and_storage(
        Arc::clone(&app_storage),
        Arc::new(
            ScriptedModel::new()
                .narration("I look around.")
                .after_narration(analysis_report(&[], None))
                .narration("I look around cautiously.")
                .after_narration(analysis_report(&[], None)),
        ),
        AppSettings::default(),
        configured_runner,
    );

    assert!(
        post_action(&app, "/impersonate I look around.")
            .await
            .status()
            .is_success()
    );
    assert!(
        wait_settled(&state, 2000).await,
        "the impersonate turn should complete"
    );

    let marker = "MARKER-IMPERSONATE-PRESET-V2";
    {
        let mut preset = state
            .prompt_preset_service
            .get_preset("impersonate_default")
            .expect("get impersonate preset")
            .expect("impersonate_default seeded");
        preset.instructions = Some(format!(
            "{}\n{}",
            marker,
            preset.instructions.unwrap_or_default()
        ));
        app_storage
            .save_preset(&preset)
            .expect("update impersonate preset content");
    }

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(wait_settled(&state, 2000).await, "retry should complete");

    let forensics = state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .expect("list llm forensics");
    let narrator_call = forensics
        .iter()
        .rfind(|m| m.agent_name.contains("narrator"))
        .expect("narrator forensics recorded");
    let prompt = format!(
        "{} {}",
        sent_system_text(narrator_call),
        sent_user_text(narrator_call)
    );
    assert!(
        prompt.contains(marker),
        "the redo must generate with the preset's CURRENT content; prompt was: {prompt}"
    );

    let messages = story_of(&state);
    let input = messages
        .into_iter()
        .find(|m| m.message_type == MessageType::Input)
        .expect("Input message exists");
    assert!(
        input.impersonated(),
        "the redo's active swipe stays impersonated"
    );
    assert_eq!(
        input.impersonate_direction(),
        Some("I look around."),
        "the impersonate direction re-applies on the redo"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 29
#[tokio::test]
async fn test_guided_retry_shows_the_room_its_redo_arrives_in_http() {
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .build();
    let model = ScriptedModel::new()
        .narration("You walk north.")
        .after_narration(analysis_report(&[], Some("room2")))
        .narration("You look for the key.")
        .after_narration(analysis_report(&[], None))
        .narration("You look for the key again.")
        .after_narration(analysis_report(&[], Some("room_1")));
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(model))
        .build_with_state();

    assert!(post_action(&app, "walk north").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the moving Action should complete"
    );
    assert!(
        post_action(&app, "/guide look for the key")
            .await
            .status()
            .is_success()
    );
    assert!(
        wait_settled(&state, 2000).await,
        "the guided generation should complete"
    );

    let messages = story_of(&state);
    let guided = messages
        .iter()
        .find(|m| m.is_guided())
        .expect("the guided generation appends a guided Narration");
    assert_eq!(
        room_header_of(&state, guided.id),
        None,
        "a guided Narration that stayed put must not repeat the previous Action's room"
    );

    let resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert!(
        wait_settled(&state, 2000).await,
        "the guided retry should complete"
    );

    let messages = story_of(&state);
    let guided = messages
        .iter()
        .find(|m| m.is_guided())
        .expect("the guided Message survives the retry");
    assert_eq!(
        guided.swipes.len(),
        2,
        "the redo appends one Swipe to the guided Narration"
    );
    assert_eq!(
        room_header_of(&state, guided.id).as_deref(),
        Some("Room room_1"),
        "the redo's Swipe shows the room its own generation arrived in"
    );

    let resp = post_empty(&app, &format!("/message/{}/swipe/0", guided.id)).await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert_eq!(
        room_header_of(&state, guided.id),
        None,
        "after a switch to the first Swipe, the guided Narration shows no room"
    );
}

// [docs/specs/swipe_new.md] SCENARIO: 26
#[tokio::test]
async fn test_an_older_typed_input_with_two_swipes_keeps_its_swipe_controls_and_has_no_retry() {
    let (app, state) = TestAppBuilder::default_test().build_with_state();
    append_typed_input_with_swipes(
        &state.job_deps.storage,
        active_game_of(&state),
        &["I walk forward.", "I run forward."],
    );

    let log = fetch_part(&app, "story-log").await;

    let controls_at = log
        .find(r#"<div class="swipe-controls">"#)
        .unwrap_or_else(|| panic!("the Input keeps its Swipe controls: {log}"));
    let controls = &log[controls_at..];
    let controls = &controls[..controls.find("</div>").expect("the controls close")];
    assert!(
        controls.contains("2 / 2"),
        "the counter shows the active Swipe: {controls}"
    );
    assert!(
        controls.contains(r#"aria-label="Previous swipe""#) && controls.contains("/swipe/0"),
        "Previous switches to the first Swipe: {controls}"
    );
    assert!(
        controls.contains(
            r#"<button class="action-btn swipe-btn" disabled title="Next swipe" aria-label="Next swipe">"#
        ),
        "Next renders disabled on the last Swipe: {controls}"
    );
    assert!(
        !controls.contains("/swipe/new") && !controls.contains("Retry"),
        "a typed Input has no Retry: {controls}"
    );
}
