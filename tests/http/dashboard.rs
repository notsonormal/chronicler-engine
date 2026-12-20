use std::sync::Arc;

use axum::body::Body;
use axum::http::{Request, StatusCode, header};
use tower::util::ServiceExt;

use chronicler_engine::adapters::driven::storage::{StorageCall, TestOverride, TxWrite};
use chronicler_engine::adapters::driving::http::AppState;

use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::test_support::{
    active_game_of, analysis_report, empty_sqlite_storage, set_game_settings_row, ModelHold,
    ScriptedModel, TestAppBuilder, TestDataBuilder,
};

use crate::support::app_wiring::{
    story_at_a_cut_app, story_near_a_cut_app, NEAR_A_CUT_NARRATION, TALE_OF_THE_INN_ENTRIES,
};
use crate::support::html_structure::{element_text, parse_document, select_all};
use crate::support::http_assertions::{
    assert_action_controls, assert_still_thinking, defined_icons, fetch_action_controls,
    pending_row_of, referenced_icons, story_memory_line_of, ActionControlExpectations, StopShown,
};
use crate::support::http_fixtures::{append_typed_input, seed_offered_set, story_of};
use crate::support::http_requests::{
    fetch_status_label, fetch_body, fetch_busy_status, fetch_part, get_with_headers, post_action,
    post_empty, response_body, wait_for_jobs, wait_settled,
};

// [docs/specs/dashboard.md] SCENARIO: 1
#[tokio::test]
async fn test_busy_status_answers_from_live_registry() {
    assert_eq!(
        fetch_busy_status(&TestAppBuilder::default_app()).await,
        r#"<span class="status ready" data-status="idle">Ready</span>"#,
        "a Game with no Job and no failure line answers the idle status"
    );

    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let hold = model.hold(Role::Narrator);
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .build_with_state();
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold.wait_started(1000),
        "the held narrator call should reach the model"
    );
    assert_eq!(
        fetch_busy_status(&app).await,
        r#"<span class="status thinking" data-status="thinking">Generating narration…</span>"#,
        "a Job at its narrator call answers the label of its step"
    );
    hold.release();
    assert!(
        wait_settled(&state, 1000).await,
        "the released Job should complete"
    );

    let model = Arc::new(
        ScriptedModel::new()
            .narration("I look around.")
            .after_narration(analysis_report(&[], None)),
    );
    let hold = model.hold(Role::Narrator);
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .build_with_state();
    assert!(
        post_action(&app, "/impersonate")
            .await
            .status()
            .is_success()
    );
    assert!(
        hold.wait_started(1000),
        "the held narrator call should reach the model"
    );
    assert_eq!(
        fetch_busy_status(&app).await,
        r#"<span class="status thinking" data-status="thinking">Writing an Impersonate Input…</span>"#,
        "an Impersonate Job at its narrator call names the Impersonate Input"
    );
    hold.release();
    assert!(
        wait_settled(&state, 1000).await,
        "the released Job should complete"
    );

    let model = Arc::new(
        ScriptedModel::new()
            .narration("You look around.")
            .after_narration(analysis_report(&[], None)),
    );
    let hold = model.hold(Role::Quantifier);
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .build_with_state();
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold.wait_started(1000),
        "the held analysis call should reach the model"
    );
    assert_eq!(
        fetch_busy_status(&app).await,
        r#"<span class="status thinking" data-status="thinking">Quantifying…</span>"#,
        "a Job at its analysis answers the label of its step"
    );
    hold.release();
    assert!(
        wait_settled(&state, 1000).await,
        "the released Job should complete"
    );

    let held = HeldAtTheStoryMemoryWriter::start().await;
    assert_eq!(
        fetch_busy_status(&held.app).await,
        r#"<span class="status thinking" data-status="thinking">Writing the story memory…</span>"#,
        "a Job at a story memory writer call answers the label of its step"
    );
    held.stop().await;

    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::new(ScriptedModel::new().failed(Role::Narrator)))
        .build_with_state();
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "the failing Job should end"
    );
    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains(r#"data-status="failed""#),
        "a Game with a failure line answers the failed status, got: {status}"
    );
    assert!(
        status.contains("answer could not be read"),
        "a Game with no Job and a failure line answers that line, got: {status}"
    );
}

// [docs/specs/dashboard.md] SCENARIO: 2
#[tokio::test]
async fn test_every_referenced_icon_is_defined_once_by_the_shell() {
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::new(ScriptedModel::new().turn("You look around.")))
        .build_with_state();
    assert!(post_action(&app, "look around").await.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "the Action should complete"
    );

    let shell = fetch_body(&app, "/").await;
    let defined = defined_icons(&shell);
    let mut distinct = defined.clone();
    distinct.sort();
    distinct.dedup();
    assert!(!defined.is_empty(), "the shell must define the icon sprite");
    assert!(
        defined.iter().any(|icon| icon == "pencil"),
        "the sprite's ids read as bare names, not `i-` prefixed ids: {defined:?}"
    );
    assert_eq!(
        distinct.len(),
        defined.len(),
        "the shell must define each icon once: {defined:?}"
    );
    for icon in referenced_icons(&shell) {
        assert!(
            defined.contains(&icon),
            "the shell references icon {icon}, which it does not define"
        );
    }

    for part in ["story-log", "games"] {
        let icons = referenced_icons(&fetch_part(&app, part).await);
        assert!(!icons.is_empty(), "{part} should show at least one icon");
        for icon in icons {
            assert!(
                defined.contains(&icon),
                "{part} references icon {icon}, which the shell does not define"
            );
        }
    }
}

// [docs/specs/dashboard.md] SCENARIO: 3
#[tokio::test]
async fn test_the_dock_and_the_debug_endpoint_answer_from_the_live_registry() {
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let hold = model.hold(Role::Narrator);
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .build_with_state();
    seed_offered_set(&state, &["Ask the bartender"]);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold.wait_started(1000),
        "the held narrator call should reach the model"
    );

    assert_eq!(
        fetch_body(&app, "/debug/is_busy").await,
        "true",
        "a Game with a Job reports true"
    );
    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        dock.contains("disabled"),
        "a Game with a Job disables the dock controls: {dock}"
    );

    hold.release();
    assert!(
        wait_settled(&state, 1000).await,
        "the released Job should complete"
    );

    let (app, state) = TestAppBuilder::default_test().build_with_state();
    seed_offered_set(&state, &["Ask the bartender"]);

    assert_eq!(
        fetch_body(&app, "/debug/is_busy").await,
        "false",
        "a Game with no Job reports false"
    );
    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        !dock.contains("disabled"),
        "a Game with no Job leaves the dock controls enabled: {dock}"
    );
}

async fn debug_state_json(app: &axum::Router) -> serde_json::Value {
    serde_json::from_str(&fetch_body(app, "/debug/state").await).expect("/debug/state answers JSON")
}

// [docs/specs/dashboard.md] SCENARIO: 6
#[tokio::test]
async fn test_the_debug_state_names_a_step_only_while_a_job_runs() {
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let hold = model.hold(Role::Narrator);
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .build_with_state();
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold.wait_started(1000),
        "the held narrator call should reach the model"
    );
    let json = debug_state_json(&app).await;
    assert_eq!(json["generation_status"], "Busy", "{json}");
    assert_eq!(
        json["step"], "Narrating",
        "a Job at its narrator call names its step: {json}"
    );
    hold.release();
    assert!(
        wait_settled(&state, 1000).await,
        "the released Job should complete"
    );

    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::new(ScriptedModel::new().failed(Role::Narrator)))
        .build_with_state();
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "the failing Job should end"
    );
    let json = debug_state_json(&app).await;
    assert_eq!(
        json["generation_status"]["Failed"]["kind"], "UnreadableAnswer",
        "a Game with a failure line reports the kind of that line: {json}"
    );
    assert!(
        json["step"].is_null(),
        "a failed Game names no step: {json}"
    );

    let json = debug_state_json(&TestAppBuilder::default_app()).await;
    assert_eq!(json["generation_status"], "Idle", "{json}");
    assert!(json["step"].is_null(), "an idle Game names no step: {json}");
}

// [docs/specs/dashboard.md] SCENARIO: 7
#[tokio::test]
async fn test_the_debug_state_answers_500_on_a_storage_failure() {
    let storage = Arc::new(empty_sqlite_storage().with_failure(
        StorageCall::StoriesEntries,
        TestOverride::internal("stories_entries failure"),
    ));
    let (app, _state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();

    let req = Request::builder()
        .uri("/debug/state")
        .body(Body::empty())
        .unwrap();
    let response = app.oneshot(req).await.unwrap();
    assert_eq!(response.status(), StatusCode::INTERNAL_SERVER_ERROR);
}

// [docs/specs/dashboard.md] SCENARIO: 8
#[tokio::test]
async fn stop_dock_read_fails() {
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let hold = model.hold(Role::Narrator);
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .storage(Arc::new(storage))
        .build_with_state();
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold.wait_started(1000),
        "the held narrator call should reach the model"
    );

    failures.set(
        StorageCall::DocksGet,
        TestOverride::internal("the dock is unreadable"),
    );
    let stop = post_empty(&app, "/status/reset-busy").await;
    failures.clear_all();

    assert_eq!(
        stop.status(),
        StatusCode::INTERNAL_SERVER_ERROR,
        "a stop that cannot read the dock answers 500"
    );
    let stop_body = response_body(stop).await;
    assert!(
        stop_body.contains("The Generation was not stopped."),
        "the first line of the answer is the sentence of the stop, got: {stop_body}"
    );
    assert_eq!(
        fetch_status_label(&app).await,
        "Generating narration…",
        "the Job keeps running: the status still names its step"
    );

    hold.release();
    assert!(wait_for_jobs(&state, 2000).await, "the Job should end");
    assert!(wait_settled(&state, 2000).await, "the Game should end idle");
    let narrations = story_of(&state)
        .into_iter()
        .filter(|message| message.message_type == MessageType::Narration)
        .count();
    assert_eq!(
        narrations, 2,
        "the running Job saved its Narration after the opening"
    );
}

// [docs/specs/dashboard.md] SCENARIO: 9
#[tokio::test]
async fn status_read_fails() {
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let app = TestAppBuilder::default_test()
        .storage(Arc::new(storage))
        .build();

    failures.set(
        StorageCall::GetGame,
        TestOverride::internal("the Game is unreadable"),
    );
    let status = fetch_busy_status(&app).await;

    assert!(
        status.contains("The data for this request is missing: the game."),
        "a status read that fails answers with a failure line, got: {status}"
    );
    assert!(
        !status.contains(r#"data-status="idle""#),
        "a status read that fails is not the idle status, got: {status}"
    );
}

// [docs/specs/dashboard.md] SCENARIO: 10
#[tokio::test]
async fn status_with_no_active_game() {
    let app = TestAppBuilder::default_test()
        .storage(Arc::new(empty_sqlite_storage()))
        .skip_seeding(true)
        .build();

    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "a status display with no active Game answers Ready"
    );
}

// [docs/specs/dashboard.md] SCENARIO: 11
#[tokio::test]
async fn test_the_action_controls_render_send_and_autoplay_enabled_while_the_game_is_idle() {
    let app = TestAppBuilder::default_app();

    let controls = fetch_action_controls(&app).await;

    assert_action_controls(
        &controls,
        ActionControlExpectations::default(),
        StopShown::Nowhere,
        "idle",
    );
    assert!(
        controls.send.contains(r##"href="#i-send""##)
            && controls.send.contains(r##"href="#i-chevrons-right""##)
            && !controls.send.contains("Generating"),
        "an idle Game renders Send/Continue icons without Generating text: {}",
        controls.send
    );
}

// [docs/specs/dashboard.md] SCENARIO: 12
#[tokio::test]
async fn test_while_a_job_runs_send_renders_as_a_generating_indicator_and_autoplay_renders_disabled()
 {
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let hold = model.hold(Role::Narrator);
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .build_with_state();
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold.wait_started(1000),
        "the held narrator call should reach the model"
    );

    let during = fetch_action_controls(&app).await;

    assert_action_controls(
        &during,
        ActionControlExpectations {
            send_disabled: false,
            more_actions_disabled: true,
            autoplay_disabled: true,
        },
        StopShown::ReplacesSend,
        "a Job runs",
    );
    assert!(
        during.send.contains(r##"href="#i-square""##),
        "Stop renders as a square icon in Send's place: {}",
        during.send
    );
    assert!(
        during
            .more_actions
            .contains("unavailable while the narrator is writing"),
        "More actions explains why it is disabled: {}",
        during.more_actions
    );

    hold.release();
    assert!(
        wait_settled(&state, 1000).await,
        "the released Job should complete"
    );
    let after = fetch_action_controls(&app).await;
    assert_action_controls(
        &after,
        ActionControlExpectations::default(),
        StopShown::Nowhere,
        "the Job ended",
    );
    assert!(
        after.send.contains(r##"href="#i-send""##) && !after.send.contains("Generating"),
        "the Send icon returns when the Job ends: {}",
        after.send
    );
}

// [docs/specs/dashboard.md] SCENARIO: 13
#[tokio::test]
async fn test_a_game_with_a_failure_line_is_not_busy_so_its_action_controls_render_enabled() {
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::new(ScriptedModel::new().failed(Role::Narrator)))
        .build_with_state();
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "the failing Job should end"
    );
    assert!(
        fetch_busy_status(&app)
            .await
            .contains(r#"data-status="failed""#),
        "the Game shows a failure line"
    );

    let controls = fetch_action_controls(&app).await;

    assert_action_controls(
        &controls,
        ActionControlExpectations::default(),
        StopShown::Nowhere,
        "a failure line",
    );
}

// [docs/specs/dashboard.md] SCENARIO: 14
#[tokio::test]
async fn test_with_no_active_game_the_action_controls_render_as_for_an_idle_game() {
    let app = TestAppBuilder::default_test()
        .storage(Arc::new(empty_sqlite_storage()))
        .skip_seeding(true)
        .build();

    let controls = fetch_action_controls(&app).await;

    assert_action_controls(
        &controls,
        ActionControlExpectations::default(),
        StopShown::Nowhere,
        "no active Game",
    );
}

// [docs/specs/dashboard.md] SCENARIO: 15
#[tokio::test]
async fn test_a_status_that_cannot_be_read_does_not_fail_the_action_controls() {
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let app = TestAppBuilder::default_test()
        .storage(Arc::new(storage))
        .build();
    failures.set(
        StorageCall::GetGame,
        TestOverride::internal("the Game is unreadable"),
    );

    let controls = fetch_action_controls(&app).await;

    assert_action_controls(
        &controls,
        ActionControlExpectations::default(),
        StopShown::Nowhere,
        "an unreadable Game",
    );
}

// [docs/specs/dashboard.md] SCENARIO: 16
#[tokio::test]
async fn test_a_stop_of_an_idle_game_clears_its_failure_line() {
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::new(ScriptedModel::new().failed(Role::Narrator)))
        .build_with_state();
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "the failing Job should end"
    );
    assert!(
        fetch_busy_status(&app)
            .await
            .contains(r#"data-status="failed""#),
        "the idle Game shows a failure line before the stop"
    );

    let stop = post_empty(&app, "/status/reset-busy").await;

    assert_eq!(
        response_body(stop).await,
        "reset",
        "a stop of an idle Game answers reset"
    );
    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "the stop cleared the failure line"
    );
}

struct HeldAtTheStoryMemoryWriter {
    app: axum::Router,
    state: AppState,
    hold: ModelHold,
}

impl HeldAtTheStoryMemoryWriter {
    async fn start() -> Self {
        let model = Arc::new(ScriptedModel::new().story_memory(TALE_OF_THE_INN_ENTRIES));
        let hold = model.hold(Role::StoryMemory);
        let (app, state, _storage, _game) = story_at_a_cut_app(model);
        assert!(post_action(&app, "look").await.status().is_success());
        assert!(
            hold.wait_started(2000),
            "the Job reaches the story memory writer call"
        );
        Self { app, state, hold }
    }

    async fn stop(&self) {
        let stop = post_empty(&self.app, "/status/reset-busy").await;
        assert_eq!(response_body(stop).await, "reset", "the stop answers reset");
        self.hold.release();
        assert!(
            wait_for_jobs(&self.state, 2000).await,
            "the stopped Job ends"
        );
        assert!(
            wait_settled(&self.state, 1000).await,
            "the stopped Game is idle"
        );
    }
}

const STORY_MEMORY_LINE: &str = "Writing the story memory…";

// [docs/specs/dashboard.md] SCENARIO: 17
#[tokio::test]
async fn test_while_the_writer_before_the_narrator_call_runs_send_renders_generating() {
    let held = HeldAtTheStoryMemoryWriter::start().await;

    let during = fetch_action_controls(&held.app).await;

    assert_action_controls(
        &during,
        ActionControlExpectations {
            send_disabled: false,
            more_actions_disabled: true,
            autoplay_disabled: true,
        },
        StopShown::ReplacesSend,
        "a writer call runs",
    );

    held.stop().await;
    let after = fetch_action_controls(&held.app).await;
    assert_action_controls(
        &after,
        ActionControlExpectations::default(),
        StopShown::Nowhere,
        "the Job was stopped",
    );
}

// [docs/specs/dashboard.md] SCENARIO: 18
#[tokio::test]
async fn test_while_a_story_memory_writer_call_runs_the_story_log_ends_with_the_line() {
    let held = HeldAtTheStoryMemoryWriter::start().await;

    let log = fetch_part(&held.app, "story-log").await;

    assert_eq!(
        story_memory_line_of(&log).as_deref(),
        Some(STORY_MEMORY_LINE),
        "the story log ends with the story memory line: {log}"
    );
    let pending = pending_row_of(&log).expect("the line follows the pending Input row of the Job");
    assert_eq!(
        pending.text, "look",
        "the pending Input row above the line shows the Action of the Job: {log}"
    );

    held.stop().await;
    let log = fetch_part(&held.app, "story-log").await;
    assert_eq!(
        story_memory_line_of(&log),
        None,
        "a stopped Job leaves no story memory line: {log}"
    );
    assert!(
        !log.contains("story-memory-line"),
        "the story log holds no story memory line anywhere: {log}"
    );

    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let hold = model.hold(Role::Narrator);
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .build_with_state();
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold.wait_started(1000),
        "the held narrator call should reach the model"
    );
    let log = fetch_part(&app, "story-log").await;
    assert!(
        !log.contains("story-memory-line"),
        "a Job at its narrator call shows no story memory line: {log}"
    );
    hold.release();
    assert!(
        wait_settled(&state, 1000).await,
        "the released Job should complete"
    );
}

// [docs/specs/dashboard.md] SCENARIO: 19
#[tokio::test]
async fn test_while_a_job_has_not_saved_its_text_the_story_log_ends_with_its_pending_row() {
    assert_a_pending_row_ends_the_story_log_until_the_text_is_saved().await;
    assert_an_impersonate_job_renders_no_pending_row().await;
    assert_a_stopped_action_job_drops_its_pending_input_row().await;
}

async fn assert_a_pending_row_ends_the_story_log_until_the_text_is_saved() {
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let narrator = model.hold(Role::Narrator);
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .build_with_state();
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        narrator.wait_started(1000),
        "the Job reaches its narrator call"
    );

    let log = fetch_part(&app, "story-log").await;
    let pending = pending_row_of(&log).expect("the story log ends with the pending Input row");
    assert_eq!(
        pending.text, "look",
        "the pending Input row shows the Action: {log}"
    );
    assert!(
        pending.edit_disabled,
        "the pending Input row shows a disabled Edit control: {log}"
    );
    assert!(
        story_of(&state)
            .iter()
            .all(|message| message.message_type != MessageType::Input),
        "the story holds no Input of the Action while it is pending"
    );

    let analysis = model.hold(Role::Quantifier);
    narrator.release();
    assert!(
        analysis.wait_started(1000),
        "the Job reaches its analysis call"
    );
    let log = fetch_part(&app, "story-log").await;
    assert_eq!(
        pending_row_of(&log),
        None,
        "the saved Messages replace the pending Input row: {log}"
    );
    assert!(
        !log.contains("data-pending"),
        "no pending row anywhere: {log}"
    );
    let saved_messages = story_of(&state);
    let texts: Vec<String> = saved_messages
        .iter()
        .rev()
        .take(2)
        .map(|message| message.text().to_string())
        .collect();
    assert_eq!(
        texts,
        vec!["You look around.".to_string(), "look".to_string()],
        "the story ends with the Input and its Narration"
    );
    let saved_input = saved_messages
        .iter()
        .rev()
        .nth(1)
        .expect("saved Input message");
    assert_eq!(
        saved_input.timestamp.format("%H:%M").to_string(),
        pending.timestamp,
        "the saved Input keeps the timestamp shown while pending"
    );
    analysis.release();
    assert!(wait_settled(&state, 2000).await, "the Job settles");
}

async fn assert_an_impersonate_job_renders_no_pending_row() {
    let model = Arc::new(ScriptedModel::new().narration("I look around."));
    let narrator = model.hold(Role::Narrator);
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .build_with_state();
    assert!(
        post_action(&app, "/impersonate")
            .await
            .status()
            .is_success()
    );
    assert!(
        narrator.wait_started(1000),
        "the Job reaches its narrator call"
    );

    let log = fetch_part(&app, "story-log").await;
    assert_eq!(
        pending_row_of(&log),
        None,
        "an Impersonate Job has no typed Action, so it renders no pending row: {log}"
    );

    let stop = post_empty(&app, "/status/reset-busy").await;
    assert_eq!(response_body(stop).await, "reset", "the stop answers reset");
    narrator.release();
    assert!(wait_for_jobs(&state, 2000).await, "the stopped Job ends");
}

async fn assert_a_stopped_action_job_drops_its_pending_input_row() {
    let model = Arc::new(ScriptedModel::new().narration("You look around."));
    let narrator = model.hold(Role::Narrator);
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .build_with_state();
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        narrator.wait_started(1000),
        "the typed Action Job reaches its narrator call"
    );
    assert!(
        pending_row_of(&fetch_part(&app, "story-log").await).is_some(),
        "the typed Action shows a pending Input row before Stop"
    );
    let stop = post_empty(&app, "/status/reset-busy").await;
    assert_eq!(response_body(stop).await, "reset", "the stop answers reset");
    let log = fetch_part(&app, "story-log").await;
    assert!(
        !log.contains("data-pending"),
        "the stop drops the pending Input row: {log}"
    );
    narrator.release();
    assert!(wait_for_jobs(&state, 2000).await, "the stopped Job ends");
}

// [docs/specs/dashboard.md] SCENARIO: 20
#[tokio::test]
async fn test_a_failed_narrator_call_of_an_action_stores_nothing_of_the_action() {
    let model = Arc::new(ScriptedModel::new().failed(Role::Narrator));
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .build_with_state();
    seed_offered_set(&state, &["Ask the bartender"]);
    let story_before = story_of(&state);
    let dock_before = fetch_part(&app, "options-dock").await;

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "the failing Job ends");

    assert!(
        fetch_busy_status(&app)
            .await
            .contains("status-error-popover"),
        "the failed Job leaves a failure line"
    );
    assert_eq!(
        story_of(&state),
        story_before,
        "the failed Job stores no Input and no Narration"
    );
    assert_eq!(
        fetch_part(&app, "options-dock").await,
        dock_before,
        "the dock keeps the Options it offered before the Action"
    );
}

// [docs/specs/dashboard.md] SCENARIO: 21
#[tokio::test]
async fn test_the_narrator_prompt_of_an_action_is_the_prompt_of_the_same_action_saved() {
    let pending_model = Arc::new(ScriptedModel::new().turn("You look around."));
    let (pending_app, pending_state) = TestAppBuilder::default_test()
        .model(Arc::clone(&pending_model))
        .build_with_state();
    assert!(
        post_action(&pending_app, "look")
            .await
            .status()
            .is_success()
    );
    assert!(
        wait_settled(&pending_state, 2000).await,
        "the Action settles"
    );

    let saved_model = Arc::new(ScriptedModel::new().turn("You look around."));
    let (saved_app, saved_state) = TestAppBuilder::default_test()
        .model(Arc::clone(&saved_model))
        .build_with_state();
    append_typed_input(
        &saved_state.job_deps.storage,
        active_game_of(&saved_state),
        "look",
    );
    assert!(post_action(&saved_app, "").await.status().is_success());
    assert!(
        wait_settled(&saved_state, 2000).await,
        "the Continue settles"
    );

    let narrator_call = |model: &ScriptedModel| {
        model
            .calls()
            .into_iter()
            .find(|call| call.role == Role::Narrator)
            .expect("the Job made a narrator call")
    };
    let pending = narrator_call(&pending_model);
    let saved = narrator_call(&saved_model);
    assert_eq!(
        pending.system_prompt(),
        saved.system_prompt(),
        "the system prompt does not depend on the save of the Action"
    );
    assert_eq!(
        pending.parts, saved.parts,
        "every prompt part is the one a saved Action gives"
    );
    assert_eq!(
        pending.settings, saved.settings,
        "the call settings, max_tokens among them, are the ones a saved Action gives"
    );
}

// [docs/specs/dashboard.md] SCENARIO: 22
#[tokio::test]
async fn test_while_a_draft_job_runs_send_renders_disabled_beside_stop() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn("You look around.")
            .narration("A shorter look."),
    );
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .build_with_state();
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "the opening Narration should complete"
    );
    let narration_id = story_of(&state)
        .last()
        .expect("the story holds the Narration")
        .id
        .to_string();

    let hold = model.hold(Role::Narrator);
    let started = crate::support::http_requests::post_form(
        &app,
        "/rewrite",
        &format!("message={narration_id}&request=Shorter"),
    )
    .await;
    assert!(started.status().is_success(), "the Draft Job starts");
    assert!(
        hold.wait_started(1000),
        "the held Draft call should reach the model"
    );

    let during = fetch_action_controls(&app).await;
    assert_action_controls(
        &during,
        ActionControlExpectations {
            send_disabled: false,
            more_actions_disabled: true,
            autoplay_disabled: true,
        },
        StopShown::ReplacesSend,
        "a Draft Job runs",
    );

    hold.release();
    assert!(
        wait_settled(&state, 1000).await,
        "the released Draft Job should complete"
    );
    let after = fetch_action_controls(&app).await;
    assert_action_controls(
        &after,
        ActionControlExpectations::default(),
        StopShown::Nowhere,
        "the Draft Job ended",
    );
}

// [docs/specs/dashboard.md] SCENARIO: 23
#[tokio::test]
async fn test_send_is_enabled_beside_stop_during_end_of_job_options_and_stop_clears_it() {
    use chronicler_engine::domain::model::game::GameSettings;
    use crate::support::http_fixtures::{game_settings_body, OFFERED_SET};

    let model = Arc::new(
        ScriptedModel::new()
            .turn("You peer down the alley.")
            .options(OFFERED_SET)
            .optional(),
    );
    let (app, state, storage) = crate::support::app_wiring::app_with_script(Arc::clone(&model));
    let game = active_game_of(&state);
    let row = storage.require_game(game.0).expect("game reads");
    let resp = crate::support::http_requests::post_form(
        &app,
        &format!("/games/{}/settings", game.0),
        &game_settings_body(
            &row.display_name,
            &GameSettings {
                options_always_on: true,
                ..row.settings.clone()
            },
        ),
    )
    .await;
    assert_eq!(resp.status(), StatusCode::OK);

    let hold_options = model.hold(Role::Options);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold_options.wait_started(1000),
        "Job reaches end-of-Job Options call after Quantifier"
    );

    let during = fetch_action_controls(&app).await;
    assert_action_controls(
        &during,
        ActionControlExpectations {
            send_disabled: false,
            more_actions_disabled: false,
            autoplay_disabled: true,
        },
        StopShown::BesideSend,
        "end-of-Job Options runs after Quantifier",
    );
    assert!(
        during.send.contains(r##"href="#i-send""##) && !during.send.contains("Generating"),
        "Send renders without Generating during send_free Options: {}",
        during.send
    );
    assert_eq!(
        fetch_status_label(&app).await,
        "Generating options…",
        "status display names Options during send_free"
    );

    let stop = post_empty(&app, "/status/reset-busy").await;
    assert_eq!(response_body(stop).await, "reset");
    hold_options.release();
    assert!(wait_for_jobs(&state, 2000).await);

    let after = fetch_action_controls(&app).await;
    assert_action_controls(
        &after,
        ActionControlExpectations::default(),
        StopShown::Nowhere,
        "Job was stopped",
    );
}

// [docs/specs/dashboard.md] SCENARIO: 26
#[tokio::test]
async fn test_the_shell_exposes_a_main_landmark_and_a_labelled_command_input() {
    let app = TestAppBuilder::default_app();
    let shell = fetch_body(&app, "/").await;
    let doc = parse_document(&shell);

    let skip_links = select_all(&doc, "a.skip-link");
    assert_eq!(skip_links.len(), 1, "the shell renders one skip link");
    assert_eq!(
        skip_links[0].attr("href"),
        Some("#main-content"),
        "the skip link targets #main-content"
    );
    let mains = select_all(&doc, "main#main-content");
    assert_eq!(
        mains.len(),
        1,
        "the shell exposes a <main id=\"main-content\"> landmark"
    );

    let inputs = select_all(&doc, "input#command-input");
    assert_eq!(inputs.len(), 1, "the shell renders #command-input");
    let placeholder = inputs[0].attr("placeholder").unwrap_or_default().trim();
    let labels = select_all(&doc, r#"label[for="command-input"]"#);
    assert_eq!(
        labels.len(),
        1,
        "the command input has one <label for=\"command-input\">"
    );
    let label_text = element_text(labels[0]);
    assert_eq!(label_text, "Action");
    assert_ne!(
        label_text, placeholder,
        "the command input label must differ from its placeholder"
    );
}

fn assert_asset_asks_the_browser_to_revalidate(
    response: &axum::response::Response<Body>,
    label: &str,
) {
    let cache_control = response
        .headers()
        .get(header::CACHE_CONTROL)
        .unwrap_or_else(|| panic!("{label}: the answer carries Cache-Control"))
        .to_str()
        .unwrap();
    assert_eq!(
        cache_control, "no-cache",
        "{label}: the answer asks the browser to revalidate"
    );
}

// [docs/specs/dashboard.md] SCENARIO: 27
#[tokio::test]
async fn test_each_asset_answer_asks_the_browser_to_revalidate_and_an_unchanged_asset_answers_304()
{
    let app = TestAppBuilder::default_app();

    for uri in ["/assets/styles.css", "/styles.css"] {
        let response = get_with_headers(&app, uri, &[]).await;
        assert_eq!(response.status(), StatusCode::OK, "GET {uri}");
        assert_asset_asks_the_browser_to_revalidate(&response, uri);
        let last_modified = response
            .headers()
            .get(header::LAST_MODIFIED)
            .unwrap_or_else(|| panic!("{uri}: the answer carries Last-Modified"))
            .to_str()
            .unwrap()
            .to_string();

        let unchanged = get_with_headers(
            &app,
            uri,
            &[(header::IF_MODIFIED_SINCE.as_str(), last_modified.as_str())],
        )
        .await;
        assert_eq!(
            unchanged.status(),
            StatusCode::NOT_MODIFIED,
            "GET {uri} with If-Modified-Since of its Last-Modified"
        );
        assert_asset_asks_the_browser_to_revalidate(&unchanged, uri);
    }

    for uri in ["/assets/not-a-file.css", "/not-a-file.css"] {
        let response = get_with_headers(&app, uri, &[]).await;
        assert_eq!(response.status(), StatusCode::NOT_FOUND, "GET {uri}");
        assert_asset_asks_the_browser_to_revalidate(&response, uri);
    }
}

// [docs/specs/dashboard.md] SCENARIO: 28
#[tokio::test]
async fn test_a_job_that_fails_after_its_text_save_keeps_send_held_until_its_options_call_ends() {
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let model = Arc::new(ScriptedModel::new().turn(NEAR_A_CUT_NARRATION).options(
        "<suggestion>Search the desk</suggestion><suggestion>Leave the hall</suggestion>",
    ));
    let (app, state, storage, game) = story_near_a_cut_app(
        Arc::clone(&model),
        TestDataBuilder::default_test().build(),
        storage,
    );
    let mut game_row = state
        .game_catalogue
        .game(game)
        .expect("game reads")
        .expect("game exists");
    game_row.settings.options_always_on = true;
    set_game_settings_row(&storage, &game_row);
    failures.set_write(
        TxWrite::SetSwipeState,
        TestOverride::internal("the state write failed"),
    );

    let hold_options = model.hold(Role::Options);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold_options.wait_started(2000),
        "the Job reaches its Options call although its state update failed"
    );

    let refused = post_action(&app, "second").await;
    assert_eq!(
        refused.status(),
        StatusCode::CONFLICT,
        "the failed Job still holds Send during its Options call"
    );
    assert_still_thinking(&response_body(refused).await);

    hold_options.release();
    assert!(wait_for_jobs(&state, 2000).await, "the Job ends");

    assert_eq!(
        state
            .game_view_query
            .dock(game)
            .expect("dock reads")
            .offered,
        ["Search the desk", "Leave the hall"],
        "the dock renders set A"
    );
    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains("The text was saved, but the game state could not be updated."),
        "the status display carries the contradiction line: {status}"
    );
    assert!(
        model
            .calls()
            .iter()
            .all(|call| call.role != Role::StoryMemory),
        "the failed Job wrote no memory entries"
    );
}
