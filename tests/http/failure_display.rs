use std::sync::Arc;

use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::test_support::active_game_of;
use axum::http::StatusCode;
use chronicler_engine::adapters::driven::storage::{StorageCall, TestOverride, TxWrite};
use chronicler_engine::adapters::driving::http::builders::router::build_router;
use chronicler_engine::application::generation::gate::Status;
use chronicler_engine::domain::model::llm_backend::LlmBackendType;
use chronicler_engine::domain::model::settings::{AppSettings, LlmConnection};
use chronicler_engine::domain::model::state::generation_status::{
    GenerationFailure, GenerationFailureKind, Record,
};
use chronicler_engine::error::EngineError;
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::test_support::env_guard::ApiKeyEnvGuard;
use chronicler_engine::test_support::fixtures::llm_message;
use chronicler_engine::test_support::{
    analysis_report, configured_runner, test_connection, ScriptedModel, TestAppBuilder,
    TestDataBuilder,
};
use chronicler_engine::test_support::{empty_sqlite_storage, set_game_settings_row};

use crate::support::app_wiring::{
    app_with_model, app_with_model_and_storage, production_graph_with_a_game, story_near_a_cut_app,
    NEAR_A_CUT_NARRATION,
};
use crate::support::http_assertions::{llm_call_count, status_error_message};
use crate::support::http_fixtures::{
    corrupt_start_state, create_game_from, keyless_connection, mock_connection, story_of,
};
use crate::support::http_requests::{
    fetch_busy_status, fetch_part, fetch_status_label, post_action, post_empty, post_form,
    wait_for_jobs, wait_settled,
};
// [docs/specs/failure_display.md] SCENARIO: 1
#[tokio::test]
async fn test_degraded_role_raises_header_banner_and_clears_on_recovery() {
    let (state, storage) = TestAppBuilder::default_test().build_service_with_storage();
    let app = build_router(state.clone());

    storage
        .save_llm_message(&llm_message(
            "quantifier",
            "mock",
            Some("Characters present kept"),
            -10,
        ))
        .unwrap();
    storage
        .save_llm_message(&llm_message("narrator", "mock", None, -20))
        .unwrap();

    let failed_id = state
        .game_view_query
        .role_health()
        .expect("role_health succeeds")
        .into_iter()
        .find(|health| health.role == Role::Quantifier)
        .and_then(|health| health.id)
        .expect("failed Quantifier row id exists");

    let body = fetch_part(&app, "failure-banner").await;
    assert!(
        body.contains("failure-banner"),
        "a degraded Quantifier must raise the banner: {body}"
    );
    assert!(
        body.contains("Quantifier failed")
            && body.contains("keeping the Room and the Characters present"),
        "the banner must name the role and what the engine did instead: {body}"
    );
    assert!(
        body.contains(r#"data-dismiss-role="quantifier""#)
            && body.contains(&format!(r#"data-dismiss-id="{failed_id}""#))
            && body.contains("failure-banner-dismiss"),
        "the banner line must carry a dismiss control identifying the Role and failed call id: {body}"
    );
    assert!(
        body.contains("(engine-wide role health)"),
        "the banner must state that role health covers every game: {body}"
    );
    assert!(
        body.contains("error-details-toggle"),
        "the banner must offer the Details disclosure: {body}"
    );
    assert!(
        body.contains("Mock mock"),
        "the disclosure must list per-role backend/model: {body}"
    );
    assert!(
        body.contains(r#"<span class="error-role-ok">last call succeeded</span>"#),
        "the disclosure must report the Narrator's successful newest attempt as such: {body}"
    );
    assert_eq!(
        body.matches("last call succeeded").count(),
        1,
        "only the role with a successful attempt may read as a success: {body}"
    );
    assert_eq!(
        body.matches("No calls yet").count(),
        3,
        "the three roles with no recorded attempt must read as no calls: {body}"
    );
    assert!(
        body.contains(r#"<pre class="error-detail-raw">Characters present kept</pre>"#),
        "the raw failure text must be reachable inside the disclosure: {body}"
    );

    storage
        .save_llm_message(&llm_message("quantifier", "mock", None, 0))
        .unwrap();
    let body = fetch_part(&app, "failure-banner").await;
    assert!(
        !body.contains("error-disclosure"),
        "a later success must clear the banner: {body}"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 3
#[tokio::test]
async fn test_failure_banner_marks_only_the_failed_role_as_degraded() {
    let (state, storage) = TestAppBuilder::default_test().build_service_with_storage();
    let app = build_router(state);

    storage
        .save_llm_message(&llm_message(
            "quantifier",
            "mock",
            Some("Characters present kept"),
            -10,
        ))
        .unwrap();
    storage
        .save_llm_message(&llm_message("narrator", "mock", None, -20))
        .unwrap();

    let body = fetch_part(&app, "failure-banner").await;
    assert!(
        body.contains(r#"data-role="quantifier""#) && !body.contains(r#"data-role="narrator""#),
        "only the failed Role gets a dismissible banner line: {body}"
    );
    let degraded_open = r#"<div class="error-role degraded">"#;
    assert_eq!(
        body.matches(degraded_open).count(),
        1,
        "exactly one role row is marked degraded: {body}"
    );
    assert_eq!(
        body.matches(r#"<div class="error-role">"#).count(),
        4,
        "the other four role rows carry no degraded mark: {body}"
    );
    let from_degraded = &body[body.find(degraded_open).unwrap()..];
    let degraded_row = &from_degraded[..from_degraded
        .find(r#"<div class="error-role">"#)
        .unwrap_or(from_degraded.len())];
    assert!(
        degraded_row.contains("Quantifier") && degraded_row.contains("Characters present kept"),
        "the degraded row is the Quantifier row: {degraded_row}"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 2
#[tokio::test]
async fn test_degraded_trigger_role_raises_the_banner() {
    let (state, storage) = TestAppBuilder::default_test().build_service_with_storage();
    let app = build_router(state);

    storage
        .save_llm_message(&llm_message(
            "trigger",
            "mock",
            Some("trigger call timed out"),
            -10,
        ))
        .unwrap();

    let body = fetch_part(&app, "failure-banner").await;
    assert!(
        body.contains("failure-banner"),
        "a degraded Trigger must raise the banner: {body}"
    );
    assert!(
        body.contains("Trigger failed") && body.contains("skipping the trigger"),
        "the banner must name the Trigger role and what the engine did instead: {body}"
    );
    assert!(
        body.contains(r#"<span class="error-role-name">Trigger</span>"#),
        "the disclosure must list the Trigger role: {body}"
    );
    assert!(
        body.contains(r#"<pre class="error-detail-raw">trigger call timed out</pre>"#),
        "the raw failure text must be reachable inside the disclosure: {body}"
    );
    let settings = fetch_part(&app, "settings").await;
    assert!(
        settings
            .contains(r#"<span class="subtab-marker-slot" id="subtab-connections-marker"></span>"#),
        "a Trigger failure has no Settings row to mark: {settings}"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 4
#[tokio::test]
async fn test_header_carries_the_game_name_only_and_settings_renders_its_own_role_health() {
    let (state, storage) = TestAppBuilder::default_test().build_service_with_storage();
    let app = build_router(state);

    storage
        .save_llm_message(&llm_message(
            "quantifier",
            "mock",
            Some("Characters present kept"),
            -10,
        ))
        .unwrap();
    storage
        .save_llm_message(&llm_message("narrator", "mock", None, -20))
        .unwrap();

    let header = fetch_part(&app, "header").await;
    assert!(
        header.contains("game-title"),
        "the header carries the game name: {header}"
    );
    for forbidden in [
        "failure-banner",
        "role-health",
        "subtab-connections-marker",
        "hx-swap-oob",
    ] {
        assert!(
            !header.contains(forbidden),
            "the header carries no '{forbidden}': {header}"
        );
    }

    let settings = fetch_part(&app, "settings").await;
    assert!(
        !settings.contains("hx-swap-oob"),
        "the panel's own cells are not out-of-band swaps: {settings}"
    );
    for cell_id in ["role-health-narrator", "role-health-quantifier"] {
        assert!(
            settings.contains(&format!(r#"id="{cell_id}""#)),
            "the Settings panel must render the cell '{cell_id}': {settings}"
        );
    }
    assert!(
        settings.contains(r#"<span class="role-health-slot" id="role-health-quantifier"><span class="role-health degraded">Degraded</span>"#),
        "the degraded role's cell must read Degraded: {settings}"
    );
    assert!(
        settings.contains("Last call failed at ") && settings.contains(" — Mock mock"),
        "the degraded Settings row must show failed timestamp, backend and model: {settings}"
    );
    assert!(
        !settings.contains("keeping the Room") && !settings.contains("Clear"),
        "the Settings role row must have no story effect and no Clear control: {settings}"
    );
    assert!(
        settings.contains(r#"<span class="role-health-slot" id="role-health-narrator"><span class="role-health healthy">Healthy</span>"#),
        "a role whose newest attempt succeeded must read Healthy: {settings}"
    );
    assert!(
        settings.contains(r#"<span class="subtab-marker-slot" id="subtab-connections-marker"><span class="subtab-degraded-marker""#),
        "the Connections sub-tab's warning marker must be present: {settings}"
    );

    storage
        .save_llm_message(&llm_message("quantifier", "mock", None, 0))
        .unwrap();
    let settings = fetch_part(&app, "settings").await;
    assert!(
        settings.contains(r#"<span class="role-health-slot" id="role-health-quantifier"><span class="role-health healthy">Healthy</span>"#),
        "a later success must read Healthy: {settings}"
    );
    assert!(
        settings
            .contains(r#"<span class="subtab-marker-slot" id="subtab-connections-marker"></span>"#),
        "a recovered role must clear the marker: {settings}"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 5
#[tokio::test]
async fn test_generation_error_clamps_with_raw_text_in_disclosure() {
    let state = TestAppBuilder::default_test()
        .failure(GenerationFailure::new(
            GenerationFailureKind::Unreachable,
            "LLM Error: connection refused",
        ))
        .build_service();
    let app = build_router(state);

    let body = fetch_busy_status(&app).await;
    assert!(
        body.contains("The language model could not be reached."),
        "the clamped line carries a short user-facing message: {body}"
    );
    assert!(
        body.contains(r#"<pre class="error-detail-raw">LLM Error: connection refused</pre>"#),
        "the raw transport message must be reachable in the disclosure: {body}"
    );
    assert!(
        !body.contains(r#"<span class="status error">Error: LLM Error"#),
        "the raw transport message must never be rendered inline: {body}"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 6
#[tokio::test]
async fn test_missing_preset_failure_clamps_with_the_missing_data_line() {
    let state = TestAppBuilder::default_test()
        .failure(GenerationFailure::unreadable(
            Record::Preset,
            &EngineError::PresetNotFound("system_default".to_string()),
        ))
        .build_service();
    let app = build_router(state);

    let body = fetch_busy_status(&app).await;
    assert!(
        body.contains("The data for this request is missing: the preset."),
        "a missing preset keeps its own line, not the general one: {body}"
    );
    assert!(
        !body.contains("The engine failed with an internal error."),
        "the general line belongs to failures no kind names: {body}"
    );
    assert!(
        body.contains(
            r#"<pre class="error-detail-raw">Prompt preset not found: system_default</pre>"#
        ),
        "the missing preset id must be reachable in the disclosure: {body}"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 7
#[tokio::test]
async fn test_spent_token_budget_clamps_with_its_own_line() {
    let raw = "LLM returned no answer after spending its whole token budget (2048 completion tokens, 2041 of them reasoning)";
    let state = TestAppBuilder::default_test()
        .failure(GenerationFailure::new(
            GenerationFailureKind::TokenBudgetSpent,
            raw,
        ))
        .build_service();
    let app = build_router(state);

    let body = fetch_busy_status(&app).await;
    assert!(
        body.contains("The model spent its whole token budget on reasoning and wrote no answer."),
        "a spent token budget must keep its own line: {body}"
    );
    for order in ["Lower the", "Max Tokens", "Raise", "Increase", "Try "] {
        assert!(
            !body.contains(order),
            "the line says what happened and gives no instruction ({order:?}): {body}"
        );
    }
    assert!(
        !body.contains("Max output tokens"),
        "the line must not name a field of the Connection form: {body}"
    );
    assert!(
        !body.contains("The engine failed with an internal error."),
        "the general line belongs to failures no kind names: {body}"
    );
    assert!(
        !body.contains("The language model's answer could not be read."),
        "a spent budget is not an unreadable answer: {body}"
    );
    assert_eq!(
        body.matches("spending its whole token budget").count(),
        1,
        "the raw text with the token counts belongs in the disclosure only: {body}"
    );
    assert!(
        body.contains(&format!(r#"<pre class="error-detail-raw">{raw}</pre>"#)),
        "the token counts must be reachable in the disclosure: {body}"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 8
#[tokio::test]
async fn test_empty_answer_keeps_its_own_line_clamps() {
    let (app, state) = app_with_model(Arc::new(ScriptedModel::new().empty(Role::Narrator)));

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "the failing Job should end"
    );
    assert!(
        wait_for_jobs(&state, 1000).await,
        "the Job should end before the status reads"
    );

    let body = fetch_busy_status(&app).await;
    assert!(
        body.contains("The language model gave an empty answer."),
        "an empty answer keeps its own line: {body}"
    );
    assert!(
        !body.contains("answer could not be read"),
        "an empty answer is not an unreadable answer: {body}"
    );
    let narrations = story_of(&state)
        .into_iter()
        .filter(|message| message.message_type == MessageType::Narration)
        .count();
    assert_eq!(
        narrations, 1,
        "the empty answer saves no Narration, so the opening is the only one"
    );
    let settings = fetch_part(&app, "settings").await;
    assert!(
        settings.contains(r#"<span class="role-health-slot" id="role-health-narrator"><span class="role-health degraded">Degraded</span>"#),
        "an empty Narration must mark Narrator Degraded in Settings: {settings}"
    );
    assert!(
        settings.contains("LLM returned an empty response"),
        "role-health-narrator must carry the recorded empty-answer error in its Details popover: {settings}"
    );
    let banner = fetch_part(&app, "failure-banner").await;
    assert!(
        banner.contains("Narrator failed"),
        "an empty Narration must raise the failure banner naming Narrator: {banner}"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 9
#[tokio::test]
async fn test_contradiction_clamps_with_its_own_line_and_keeps_the_text() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .model(Arc::new(
            ScriptedModel::new()
                .narration("The room waits.")
                .after_narration("{\"characters_present\": [], \"movement\": null}"),
        ))
        .build_with_state();
    corrupt_start_state(&storage, active_game_of(&state), |broken| {
        broken
            .encounters
            .set_currently_meeting("a_ghost_the_world_lacks", true);
    });

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "the failing Job should end"
    );
    assert!(
        wait_for_jobs(&state, 1000).await,
        "the Job should end before the status reads"
    );

    let body = fetch_busy_status(&app).await;
    assert!(
        body.contains("The text was saved, but the game state could not be updated."),
        "a contradiction keeps its own line: {body}"
    );
    let raw = "encounters references unknown Character";
    assert!(
        status_error_message(&body).contains(raw),
        "the disclosure holds the raw internal message: {body}"
    );
    assert_eq!(
        body.matches(raw).count(),
        1,
        "the raw internal message appears once, inside the disclosure: {body}"
    );
    let narrations: Vec<_> = story_of(&state)
        .into_iter()
        .filter(|message| message.message_type == MessageType::Narration)
        .collect();
    assert_eq!(
        narrations.len(),
        2,
        "the opening Narration and the Action's"
    );
    assert_eq!(
        narrations.last().map(|message| message.text().to_string()),
        Some("The room waits.".to_string()),
        "the text the Job saved stays when the state update is refused"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 10
#[tokio::test]
async fn test_save_failure_clamps_with_the_save_line_and_saves_no_narration() {
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let model = Arc::new(ScriptedModel::new().narration("You look around."));
    let hold = model.hold(Role::Narrator);
    let (app, state, _storage) = app_with_model_and_storage(
        Arc::new(storage),
        Arc::clone(&model),
        AppSettings::default(),
        configured_runner,
    );

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold.wait_started(1000),
        "the held narration call should reach the model"
    );
    failures.set_write(
        TxWrite::InsertSwipe,
        TestOverride::internal("the swipe write failed"),
    );
    hold.release();
    assert!(
        wait_settled(&state, 2000).await,
        "the failing Job should end"
    );
    assert!(
        wait_for_jobs(&state, 2000).await,
        "the Job should end before the status reads"
    );

    let body = fetch_busy_status(&app).await;
    assert!(
        body.contains("The new text could not be saved."),
        "a refused save keeps the save-failed line: {body}"
    );
    assert_eq!(
        body.matches("The new text could not be saved.").count(),
        1,
        "the line appears once: {body}"
    );
    assert!(
        status_error_message(&body).contains("the swipe write failed"),
        "the storage error behind the line is reachable in the disclosure: {body}"
    );

    let messages = story_of(&state);
    let narrations = messages
        .iter()
        .filter(|message| message.message_type == MessageType::Narration)
        .count();
    assert_eq!(
        narrations, 1,
        "the opening is the only Narration: the refused save landed no text"
    );
    let inputs = messages
        .iter()
        .filter(|message| message.message_type == MessageType::Input)
        .count();
    assert_eq!(
        inputs, 0,
        "the refused save rolled back the Input with its Narration"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 11
#[tokio::test]
async fn test_context_overflow_clamps_with_the_prompt_too_long_line() {
    let connection = LlmConnection {
        max_context_tokens: Some(512),
        ..test_connection("narration-conn", LlmBackendType::Mock)
    };
    let settings = AppSettings {
        connections: vec![connection],
        narration_connection_id: "narration-conn".into(),
        quantifier_connection_id: "narration-conn".into(),
        ..AppSettings::default()
    };
    let (app, state, _storage) = app_with_model_and_storage(
        Arc::new(empty_sqlite_storage()),
        Arc::new(ScriptedModel::new()),
        settings,
        configured_runner,
    );

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the failing Job should end"
    );
    assert!(
        wait_for_jobs(&state, 2000).await,
        "the Job should end before the status reads"
    );

    let body = fetch_busy_status(&app).await;
    assert!(
        body.contains("The story was too long for the language model."),
        "a prompt that cannot fit keeps the prompt-too-long line: {body}"
    );
    assert!(
        !body.contains("The engine failed with an internal error."),
        "the general line belongs to failures no kind names: {body}"
    );
    assert!(
        status_error_message(&body).contains("Context overflow"),
        "the budget the prompt missed is reachable in the disclosure: {body}"
    );

    let narrations = story_of(&state)
        .iter()
        .filter(|message| message.message_type == MessageType::Narration)
        .count();
    assert_eq!(
        narrations, 1,
        "the model was never asked, so the opening is the only Narration"
    );
}

async fn run_keyless_action_and_fetch_status(connection: LlmConnection) -> String {
    let settings = AppSettings {
        narration_connection_id: connection.id.clone(),
        quantifier_connection_id: "mock-conn".into(),
        connections: vec![connection, mock_connection("mock-conn", "mock-model")],
        ..AppSettings::default()
    };
    let (app, state) = production_graph_with_a_game(settings).await;

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the failing Job should end"
    );
    assert!(
        wait_for_jobs(&state, 2000).await,
        "the Job should end before the status reads"
    );

    fetch_busy_status(&app).await
}

// [docs/specs/failure_display.md] SCENARIO: 12
#[tokio::test]
async fn test_a_narration_connection_with_no_api_key_shows_the_missing_key_line() {
    assert_a_keyless_connection_at_a_custom_address_names_settings().await;
    assert_a_keyless_connection_at_the_default_address_names_its_environment_variable().await;
}

async fn assert_a_keyless_connection_at_a_custom_address_names_settings() {
    let body =
        run_keyless_action_and_fetch_status(keyless_connection("keyless-go", "Keyless Go")).await;

    assert!(
        body.contains("No key: Keyless Go (set in Settings)."),
        "a keyless Connection at a custom address names the Connection and Settings: {body}"
    );
    assert!(
        !body.contains("The engine failed with an internal error."),
        "the general line belongs to failures no kind names: {body}"
    );
    let raw = status_error_message(&body);
    assert!(
        raw.contains("Keyless Go") && raw.contains("OPENCODE_GO_API_KEY"),
        "the disclosure names the Connection and the environment variable: {body}"
    );
}

async fn assert_a_keyless_connection_at_the_default_address_names_its_environment_variable() {
    let mut env_guard = ApiKeyEnvGuard::new();
    env_guard.set("OPENCODE_GO_API_KEY", "");
    let default_url_keyless = LlmConnection {
        name: "Keyless Default".into(),
        model: "keyless-model".into(),
        base_url: None,
        ..test_connection("keyless-default", LlmBackendType::OpenCodeGo)
    };
    let body = run_keyless_action_and_fetch_status(default_url_keyless).await;

    assert!(
        body.contains("No key: Keyless Default (export OPENCODE_GO_API_KEY)."),
        "a keyless Connection at its default address surfaces its name and export env var: {body}"
    );
    let raw = status_error_message(&body);
    assert!(
        raw.contains("Keyless Default") && raw.contains("OPENCODE_GO_API_KEY"),
        "the structured Details disclosure stays intact: {body}"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 13
#[tokio::test]
async fn an_unreadable_game_record_during_a_narration_call_ends_the_job_with_the_world_line() {
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let model = Arc::new(ScriptedModel::new().narration("You look around."));
    let hold = model.hold(Role::Narrator);
    let (app, state, _storage) = app_with_model_and_storage(
        Arc::new(storage),
        Arc::clone(&model),
        AppSettings::default(),
        configured_runner,
    );

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold.wait_started(1000),
        "the held narration call should reach the model"
    );
    failures.set(
        StorageCall::GetGame,
        TestOverride::internal("the game row is unreadable"),
    );
    hold.release();
    assert!(
        wait_settled(&state, 2000).await,
        "the failing Job should end"
    );
    assert!(
        wait_for_jobs(&state, 2000).await,
        "the Job should end before the status reads"
    );

    failures.clear(StorageCall::GetGame);
    let body = fetch_busy_status(&app).await;
    assert!(
        body.contains("The data for this request is missing: the world."),
        "the Job finds its World through the Game record, so the line names the world: {body}"
    );
    assert!(
        status_error_message(&body).contains("the game row is unreadable"),
        "the storage error behind the line is reachable in the disclosure: {body}"
    );
    assert!(
        model
            .calls()
            .iter()
            .all(|call| call.role != Role::Quantifier),
        "the Quantifier is not asked after the read failed"
    );
    let narrations = story_of(&state)
        .iter()
        .filter(|message| message.message_type == MessageType::Narration)
        .count();
    assert_eq!(
        narrations, 2,
        "the Narration saved before the failure stays beside the opening"
    );
}

async fn status_after_a_read_fails_behind_a_call(call: StorageCall, held: Role) -> (String, usize) {
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let script = ScriptedModel::new().narration("You look around.");
    let model = Arc::new(if held == Role::Quantifier {
        script.after_narration(analysis_report(&[], None))
    } else {
        script
    });
    let hold = model.hold(held);
    let (app, state, _storage) = app_with_model_and_storage(
        Arc::new(storage),
        Arc::clone(&model),
        AppSettings::default(),
        configured_runner,
    );

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold.wait_started(1000),
        "the held call should reach the model"
    );
    failures.set(call, TestOverride::internal("the read is refused"));
    hold.release();
    assert!(wait_settled(&state, 2000).await, "the Job should end");
    assert!(
        wait_for_jobs(&state, 2000).await,
        "the Job should end before the status reads"
    );

    failures.clear_all();
    let body = fetch_busy_status(&app).await;
    let narrations = story_of(&state)
        .iter()
        .filter(|message| message.message_type == MessageType::Narration)
        .count();
    (body, narrations)
}

// [docs/specs/failure_display.md] SCENARIO: 14
#[tokio::test]
async fn job_read_that_fails_names_its_record() {
    assert_a_failed_read_names_the_story_the_start_state_and_the_saved_state().await;
    assert_a_failed_read_names_the_world().await;
}

async fn assert_a_failed_read_names_the_story_the_start_state_and_the_saved_state() {
    let rows = [
        (StorageCall::StoriesEntries, Role::Narrator, "the story", 2),
        (
            StorageCall::StoriesSwipeState,
            Role::Narrator,
            "the start state",
            1,
        ),
        (
            StorageCall::StoriesSwipeState,
            Role::Quantifier,
            "the saved state",
            2,
        ),
    ];
    for (call, held, record, expected_narrations) in rows {
        let (body, narrations) = status_after_a_read_fails_behind_a_call(call, held).await;
        let line = format!("The data for this request is missing: {record}.");
        assert!(
            body.contains(&line),
            "{call:?}: the line names {record}, not the save line: {body}"
        );
        assert!(
            !body.contains("The new text could not be saved."),
            "{call:?}: a failed read is not a failed write: {body}"
        );
        assert!(
            status_error_message(&body).contains("the read is refused"),
            "{call:?}: the storage error is reachable in the disclosure: {body}"
        );
        assert_eq!(
            narrations, expected_narrations,
            "{call:?} behind the {held:?} call: the Narrations in the story log"
        );
    }
}

async fn assert_a_failed_read_names_the_world() {
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let (app, state, _storage) = app_with_model_and_storage(
        Arc::new(storage),
        Arc::new(ScriptedModel::new()),
        AppSettings::default(),
        configured_runner,
    );
    failures.set(
        StorageCall::GetWorld,
        TestOverride::internal("the world is unreadable"),
    );

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "the Job should end");
    assert!(
        wait_for_jobs(&state, 2000).await,
        "the Job should end before the status reads"
    );

    failures.clear_all();
    let body = fetch_busy_status(&app).await;
    assert!(
        body.contains("The data for this request is missing: the world."),
        "the line names the World: {body}"
    );
    assert!(
        status_error_message(&body).contains("the world is unreadable"),
        "the storage error is reachable in the disclosure: {body}"
    );
    let inputs = story_of(&state)
        .iter()
        .filter(|message| message.message_type == MessageType::Input)
        .count();
    assert_eq!(
        inputs, 0,
        "the room check is the first step, so no Input is saved"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 15
#[tokio::test]
async fn job_read_names_record_accept_start_state() {
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let (app, state, _storage) = app_with_model_and_storage(
        Arc::new(storage),
        Arc::new(ScriptedModel::new()),
        AppSettings::default(),
        configured_runner,
    );
    failures.set(
        StorageCall::StoriesSwipeState,
        TestOverride::internal("the start state is unreadable"),
    );
    let before = story_of(&state).len();

    let response = post_action(&app, "look").await;
    assert_eq!(response.status(), StatusCode::INTERNAL_SERVER_ERROR);
    let answer = axum::body::to_bytes(response.into_body(), 65536)
        .await
        .unwrap();
    let answer = String::from_utf8_lossy(&answer);
    let line = "The data for this request is missing: the start state.";
    assert!(
        answer.contains(line),
        "the answer names the start state: {answer}"
    );
    assert!(
        !answer.contains("the start state is unreadable"),
        "the storage error stays out of the answer: {answer}"
    );

    failures.clear_all();
    let body = fetch_busy_status(&app).await;
    assert!(
        body.contains(line),
        "the status carries the line of the answer: {body}"
    );
    assert!(
        status_error_message(&body).contains("the start state is unreadable"),
        "the storage error is reachable in the disclosure: {body}"
    );
    assert_eq!(
        story_of(&state).len(),
        before,
        "a request that cannot run saves nothing"
    );
}

fn game_picks_a_missing_preset(
    storage: &chronicler_engine::adapters::driven::storage::Storage,
    state: &chronicler_engine::adapters::driving::http::AppState,
    preset_type: chronicler_engine::domain::model::prompt_preset::PresetType,
) {
    let mut game = storage
        .get_game(active_game_of(state).0)
        .expect("the Game row reads back")
        .expect("the Game exists");
    game.settings
        .presets
        .set_preset_id(preset_type, "preset_that_is_gone".to_string());
    set_game_settings_row(storage, &game);
}

// [docs/specs/failure_display.md] SCENARIO: 16
#[tokio::test]
async fn job_read_names_record_preset() {
    use chronicler_engine::domain::model::prompt_preset::PresetType;

    for (preset_type, narrations, quantifier_asked) in [
        (PresetType::System, 1, false),
        (PresetType::Quantifier, 2, false),
    ] {
        let storage = Arc::new(empty_sqlite_storage());
        let script = ScriptedModel::new();
        let model = Arc::new(if preset_type == PresetType::System {
            script
        } else {
            script.narration("You look around.")
        });
        let (app, state, storage) = app_with_model_and_storage(
            storage,
            Arc::clone(&model),
            AppSettings::default(),
            configured_runner,
        );
        game_picks_a_missing_preset(&storage, &state, preset_type);

        assert!(post_action(&app, "look").await.status().is_success());
        assert!(wait_settled(&state, 2000).await, "the Job should end");
        assert!(
            wait_for_jobs(&state, 2000).await,
            "the Job should end before the status reads"
        );

        let body = fetch_busy_status(&app).await;
        assert!(
            body.contains("The data for this request is missing: the preset."),
            "{preset_type:?}: the line names the preset: {body}"
        );
        assert!(
            status_error_message(&body).contains("preset_that_is_gone"),
            "{preset_type:?}: the missing preset id is reachable in the disclosure: {body}"
        );
        let saved = story_of(&state)
            .iter()
            .filter(|message| message.message_type == MessageType::Narration)
            .count();
        assert_eq!(
            saved, narrations,
            "{preset_type:?}: the Narrations of the story"
        );
        assert_eq!(
            model
                .calls()
                .iter()
                .any(|call| call.role == Role::Quantifier),
            quantifier_asked,
            "{preset_type:?}: the Quantifier is never asked with a preset the Job could not choose"
        );
    }
}

// [docs/specs/failure_display.md] SCENARIO: 17
#[tokio::test]
async fn state_update_refused() {
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let (app, state, _storage) = app_with_model_and_storage(
        Arc::new(storage),
        Arc::new(ScriptedModel::new().turn("You look around.")),
        AppSettings::default(),
        configured_runner,
    );
    failures.set_write(
        TxWrite::SetSwipeState,
        TestOverride::internal("the state write failed"),
    );

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "the Job should end");
    assert!(
        wait_for_jobs(&state, 2000).await,
        "the Job should end before the status reads"
    );

    let body = fetch_busy_status(&app).await;
    assert!(
        body.contains("The text was saved, but the game state could not be updated."),
        "a refused state update shows the contradiction line: {body}"
    );
    assert!(
        !body.contains("The new text could not be saved."),
        "the text is saved, so the save line would be wrong: {body}"
    );
    assert!(
        status_error_message(&body).contains("the state write failed"),
        "the storage error is reachable in the disclosure: {body}"
    );
    let narrations: Vec<_> = story_of(&state)
        .into_iter()
        .filter(|message| message.message_type == MessageType::Narration)
        .collect();
    assert_eq!(
        narrations.last().map(|message| message.text().to_string()),
        Some("You look around.".to_string()),
        "the Narration stays beside the opening"
    );
    assert_eq!(narrations.len(), 2);
}

// [docs/specs/failure_display.md] SCENARIO: 18
#[tokio::test]
async fn test_a_failure_line_that_cannot_be_saved_leaves_the_game_idle_with_no_failure_line() {
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let model = Arc::new(ScriptedModel::new().failed(Role::Narrator));
    let hold = model.hold(Role::Narrator);
    let (app, state, _storage) = app_with_model_and_storage(
        Arc::new(storage),
        Arc::clone(&model),
        AppSettings::default(),
        configured_runner,
    );

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold.wait_started(1000),
        "the held narration call should reach the model"
    );
    failures.set_write(
        TxWrite::SetGameFailure,
        TestOverride::internal("the failure line write failed"),
    );
    hold.release();
    assert!(
        wait_settled(&state, 2000).await,
        "the failing Job should end"
    );
    assert!(
        wait_for_jobs(&state, 2000).await,
        "the Job should end before the status reads"
    );

    let body = fetch_busy_status(&app).await;
    assert!(
        !body.contains("status-error-popover"),
        "no failure line was saved, so the status shows none: {body}"
    );
    assert_eq!(
        fetch_status_label(&app).await.trim(),
        "Ready",
        "the Game reads Idle: {body}"
    );
    let messages = story_of(&state);
    assert_eq!(
        messages
            .iter()
            .filter(|message| message.message_type == MessageType::Input)
            .count(),
        0,
        "a failed narrator call saves no Input of the Action"
    );
    assert_eq!(
        messages
            .iter()
            .filter(|message| message.message_type == MessageType::Narration)
            .count(),
        1,
        "the opening is the only Narration"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 19
#[tokio::test]
async fn test_job_panic_writes_other_failure_line_frees_game_and_stores_nothing() {
    assert_plain_job_panic_writes_other_failure_line_frees_game_and_stores_nothing().await;
    assert_autoplay_job_panic_ends_run_writes_other_failure_line_and_frees_game().await;
}

async fn assert_plain_job_panic_writes_other_failure_line_frees_game_and_stores_nothing() {
    let model = Arc::new(
        ScriptedModel::new()
            .fail_with_panic(Role::Narrator, "unexpected narrator panic")
            .turn("The room settles again."),
    );
    let (app, state) = app_with_model(Arc::clone(&model));
    let game = active_game_of(&state);

    assert!(
        post_action(&app, "look around the study")
            .await
            .status()
            .is_success()
    );
    assert!(
        wait_settled(&state, 2000).await,
        "the panicked Job should end"
    );
    assert!(
        wait_for_jobs(&state, 2000).await,
        "the Job task should exit before status reads"
    );
    assert!(
        state.game_view_query.busy(game).is_none(),
        "a panicked Job must leave the Game idle"
    );

    let body = fetch_busy_status(&app).await;
    assert!(
        body.contains(r#"data-status="failed""#),
        "the status display reports a failed generation: {body}"
    );
    assert!(
        body.contains("The engine failed with an internal error."),
        "the panic saves the internal-error failure line: {body}"
    );
    assert!(
        !body.contains("look around the study"),
        "the failure line must not name the lost Action: {body}"
    );
    assert!(
        status_error_message(&body).contains("unexpected narrator panic"),
        "the panic payload belongs in the disclosure: {body}"
    );
    assert_eq!(
        body.matches("unexpected narrator panic").count(),
        1,
        "the panic payload appears once, inside the disclosure: {body}"
    );

    let messages = story_of(&state);
    assert_eq!(
        messages
            .iter()
            .filter(|message| message.message_type == MessageType::Input)
            .count(),
        0,
        "a panicked Job saves no Input of the Action"
    );
    assert_eq!(
        messages
            .iter()
            .filter(|message| message.message_type == MessageType::Narration)
            .count(),
        1,
        "the opening is the only Narration"
    );

    assert!(
        post_action(&app, "look around the study")
            .await
            .status()
            .is_success(),
        "the Game must accept a new Action after recovering from a Job panic"
    );
    assert!(
        wait_settled(&state, 2000).await,
        "the recovery Job should end"
    );
    assert!(wait_for_jobs(&state, 2000).await);
}

async fn assert_autoplay_job_panic_ends_run_writes_other_failure_line_and_frees_game() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn("I examine the doorway.")
            .fail_with_panic(Role::Narrator, "autoplay narrator panic"),
    );
    let (app, state) = app_with_model(Arc::clone(&model));
    let game = active_game_of(&state);

    assert!(
        post_form(&app, "/autoplay", "cycles=2")
            .await
            .status()
            .is_success(),
        "the Autoplay run should start"
    );
    assert!(
        wait_settled(&state, 5000).await,
        "the Autoplay run should settle after a Job panic"
    );
    assert!(
        wait_for_jobs(&state, 5000).await,
        "the Autoplay task should exit"
    );
    assert!(
        state.game_view_query.busy(game).is_none(),
        "a panicked Autoplay Job must leave the Game idle"
    );

    let body = fetch_busy_status(&app).await;
    assert!(
        body.contains(r#"data-status="failed""#)
            && body.contains("The engine failed with an internal error."),
        "the Autoplay Job panic shows the internal-error failure line: {body}"
    );
    assert!(
        status_error_message(&body).contains("autoplay narrator panic"),
        "the panic payload belongs in the disclosure: {body}"
    );
    assert_eq!(
        body.matches("autoplay narrator panic").count(),
        1,
        "the panic payload appears once, inside the disclosure: {body}"
    );

    let messages = story_of(&state);
    assert_eq!(
        messages
            .iter()
            .skip(1)
            .map(|message| (message.message_type.clone(), message.text().to_string()))
            .collect::<Vec<_>>(),
        vec![(MessageType::Input, "I examine the doorway.".to_string())],
        "the completed Impersonate Input stays, and the panicked Continue Job stored nothing"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 20
#[tokio::test]
async fn test_http_status_failures_show_their_own_sentences() {
    for (status, expected_sentence, detail) in [
        (
            401,
            "The API key was refused. Check it in Settings.",
            "HTTP 401 unauthorized key",
        ),
        (
            403,
            "The API key was refused. Check it in Settings.",
            "HTTP 403 forbidden key",
        ),
        (
            402,
            "The provider reports no credit left.",
            "HTTP 402 insufficient balance",
        ),
        (
            429,
            "Too many requests. Wait a moment and try again.",
            "HTTP 429 rate limit reached",
        ),
    ] {
        let model = Arc::new(ScriptedModel::new().http_failure(Role::Narrator, status, detail));
        let (app, state) = app_with_model(Arc::clone(&model));

        assert!(post_action(&app, "look").await.status().is_success());
        assert!(
            wait_settled(&state, 2000).await,
            "status {status}: the failing Job should end"
        );
        assert!(
            wait_for_jobs(&state, 2000).await,
            "status {status}: the Job should end before status reads"
        );

        let body = fetch_busy_status(&app).await;
        assert!(
            body.contains(r#"data-status="failed""#),
            "status {status}: status display should show failed: {body}"
        );
        assert!(
            body.contains(expected_sentence),
            "status {status}: expected {expected_sentence:?}, got {body}"
        );
        assert!(
            !body.contains("not sent"),
            "status {status}: the line must not say not sent: {body}"
        );
        assert!(
            !body.contains("The language model could not be reached."),
            "status {status}: must not fall back to Unreachable: {body}"
        );
        assert!(
            status_error_message(&body).contains(detail),
            "status {status}: provider detail belongs in the disclosure: {body}"
        );
        assert_eq!(
            body.matches(detail).count(),
            1,
            "status {status}: provider detail appears once, inside the disclosure: {body}"
        );

        let messages = story_of(&state);
        assert_eq!(
            messages
                .iter()
                .filter(|message| message.message_type == MessageType::Input)
                .count(),
            0,
            "status {status}: a failed call saves no Input"
        );
        assert_eq!(
            messages
                .iter()
                .filter(|message| message.message_type == MessageType::Narration)
                .count(),
            1,
            "status {status}: the opening is the only Narration"
        );
    }
}

// [docs/specs/failure_display.md] SCENARIO: 21
#[tokio::test]
async fn test_unusable_or_cut_quantifier_answers_mark_quantifier_degraded_until_usable_reading() {
    let model = Arc::new(
        ScriptedModel::new()
            .narration("Look across the room.")
            .cut_off(Role::Quantifier, r#"{"characters_present": ["character_1""#)
            .after_narration("Plain prose naming no known character.")
            .narration("Listen quietly.")
            .cut_off(Role::Quantifier, r#"{"characters_present": ["char"#)
            .cut_off(Role::Quantifier, r#"{"characters_present": ["char"#)
            .narration("The crowd disperses.")
            .after_narration(r#"{"characters_present": []}"#),
    );
    let (app, state) = app_with_model(Arc::clone(&model));
    let game = active_game_of(&state);
    let initial_state = state.game_view_query.get_debug_state(game).expect("state");
    assert!(
        !initial_state.characters_present.is_empty(),
        "setup must begin with at least one present Character"
    );

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);
    assert_eq!(fetch_status_label(&app).await.trim(), "Ready");
    assert_eq!(llm_call_count(&state, "quantifier"), 2);
    let after_first = state.game_view_query.get_debug_state(game).expect("state");
    assert_eq!(after_first.current_room_id, initial_state.current_room_id);
    assert_eq!(
        after_first.characters_present,
        initial_state.characters_present
    );
    assert!(
        fetch_part(&app, "failure-banner")
            .await
            .contains("Quantifier failed")
    );
    assert!(fetch_part(&app, "settings")
        .await
        .contains(r#"<span class="role-health-slot" id="role-health-quantifier"><span class="role-health degraded">Degraded</span>"#));

    assert!(post_action(&app, "listen").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);
    assert_eq!(fetch_status_label(&app).await.trim(), "Ready");
    assert_eq!(llm_call_count(&state, "quantifier"), 4);
    let after_second = state.game_view_query.get_debug_state(game).expect("state");
    assert_eq!(
        after_second.characters_present,
        initial_state.characters_present
    );
    assert!(
        fetch_part(&app, "failure-banner")
            .await
            .contains("Quantifier failed")
    );

    assert!(post_action(&app, "wait").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);
    let after_recovery = state.game_view_query.get_debug_state(game).expect("state");
    assert!(
        after_recovery.characters_present.is_empty(),
        "valid JSON empty list updates Characters present cleanly"
    );
    assert!(
        fetch_part(&app, "failure-banner").await.trim().is_empty(),
        "usable Quantifier reading clears the banner"
    );
    assert!(fetch_part(&app, "settings")
        .await
        .contains(r#"<span class="role-health-slot" id="role-health-quantifier"><span class="role-health healthy">Healthy</span>"#));
}

// [docs/specs/failure_display.md] SCENARIO: 22
#[tokio::test]
async fn test_stopped_reset_deleted_job_late_answer_does_not_move_role_health_while_tail_job_does()
{
    for action_kind in ["stop", "reset", "delete"] {
        let storage = Arc::new(empty_sqlite_storage());
        storage
            .save_llm_message(&llm_message("narrator", "mock", None, -10))
            .expect("seed healthy narrator baseline");
        let model = Arc::new(ScriptedModel::new().failed(Role::Narrator));
        let hold = model.hold(Role::Narrator);
        let (app, state, storage) = app_with_model_and_storage(
            Arc::clone(&storage),
            Arc::clone(&model),
            AppSettings::default(),
            configured_runner,
        );
        let game = active_game_of(&state);
        let world_key = state
            .game_catalogue
            .game(game)
            .expect("game reads")
            .expect("game exists")
            .world_key;

        assert!(post_action(&app, "look").await.status().is_success());
        assert!(hold.wait_started(1000), "{action_kind}: Narrator starts");

        match action_kind {
            "stop" => {
                assert!(
                    post_empty(&app, "/status/reset-busy")
                        .await
                        .status()
                        .is_success()
                );
            }
            "reset" => {
                assert!(post_empty(&app, "/reset").await.status().is_success());
            }
            "delete" => {
                create_game_from(&app, &state, &storage, game, &world_key).await;
                assert!(
                    post_empty(&app, &format!("/games/{}/delete", game.0))
                        .await
                        .status()
                        .is_success()
                );
            }
            _ => unreachable!(),
        }

        hold.release();
        assert!(
            wait_for_jobs(&state, 2000).await,
            "{action_kind}: late Job finishes"
        );

        let narrator = state
            .game_view_query
            .role_health()
            .expect("role_health succeeds")
            .into_iter()
            .find(|health| health.role == Role::Narrator)
            .expect("Narrator role health row exists");
        assert!(
            narrator.last_error.is_none(),
            "{action_kind}: late failure after {action_kind} must not flip Role health: {narrator:?}"
        );
        assert!(
            fetch_part(&app, "settings").await.contains(
                r#"<span class="role-health-slot" id="role-health-narrator"><span class="role-health healthy">Healthy</span>"#
            ),
            "{action_kind}: Settings Narrator row stays Healthy"
        );
        assert!(
            fetch_part(&app, "failure-banner").await.trim().is_empty(),
            "{action_kind}: banner must stay down"
        );
    }

    let tail_model = Arc::new(
        ScriptedModel::new()
            .turn("First.")
            .failed(Role::Options)
            .failed(Role::Options)
            .turn("Second.")
            .options("<Suggestion>Step forward</Suggestion>"),
    );
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state, storage) = app_with_model_and_storage(
        Arc::clone(&storage),
        Arc::clone(&tail_model),
        AppSettings::default(),
        configured_runner,
    );
    let game = active_game_of(&state);
    let mut game_row = state
        .game_catalogue
        .game(game)
        .expect("game reads")
        .expect("game exists");
    game_row.settings.options_always_on = true;
    set_game_settings_row(&storage, &game_row);

    let hold_first_options = tail_model.hold(Role::Options);
    assert!(post_action(&app, "first").await.status().is_success());
    assert!(
        hold_first_options.wait_started(1000),
        "first Job moves to send-free Options"
    );

    let hold_second_narrator = tail_model.hold(Role::Narrator);
    assert_eq!(
        post_action(&app, "second").await.status(),
        StatusCode::OK,
        "early second Send moves first Job into tail"
    );
    assert!(
        hold_second_narrator.wait_started(1000),
        "second Job holds active while first sits in tail"
    );

    hold_first_options.release();
    let options_recorded = crate::test_utils::wait_for_condition_async(
        std::time::Duration::from_secs(2),
        std::time::Duration::from_millis(15),
        || async {
            storage
                .newest_llm_message_of_role(Role::Options)
                .ok()
                .flatten()
                .is_some_and(|m| m.error_message.is_some())
        },
    )
    .await;
    assert!(
        options_recorded,
        "a live tail Job finishing its call must record Role health"
    );
    assert!(
        fetch_part(&app, "failure-banner")
            .await
            .contains("Options failed"),
        "tail Job's Options failure raises the banner"
    );

    hold_second_narrator.release();
    assert!(wait_settled(&state, 2000).await);
    assert!(wait_for_jobs(&state, 2000).await);
    assert!(matches!(
        state.game_view_query.status(game),
        Ok(Status::Idle)
    ));
}

// [docs/specs/failure_display.md] SCENARIO: 23
#[tokio::test]
async fn test_pruning_keeps_rare_roles_newest_row_so_role_health_stays_visible() {
    let (state, storage) = TestAppBuilder::default_test().build_service_with_storage();
    let app = build_router(state);

    storage
        .save_llm_message(&llm_message("quantifier", "mock", None, -2_500))
        .expect("older healthy quantifier row saves");
    storage
        .save_llm_message(&llm_message(
            "quantifier",
            "mock",
            Some("quantifier timed out"),
            -2_000,
        ))
        .expect("newer failed quantifier row saves");
    for offset in 0..1_005 {
        storage
            .save_llm_message(&llm_message("narrator", "mock", None, offset - 1_500))
            .expect("busy narrator rows save");
    }

    let banner = fetch_part(&app, "failure-banner").await;
    assert!(
        banner.contains("Quantifier failed"),
        "rare Role's newest failed row must survive 1,000-row pruning: {banner}"
    );
    let settings = fetch_part(&app, "settings").await;
    assert!(
        settings.contains(r#"<span class="role-health-slot" id="role-health-quantifier"><span class="role-health degraded">Degraded</span>"#)
            && settings.contains("quantifier timed out"),
        "Settings must keep reporting the rare Role's newest failed row as Degraded: {settings}"
    );

    storage
        .save_llm_message(&llm_message("quantifier", "mock", None, 0))
        .expect("later quantifier success saves");
    assert!(
        fetch_part(&app, "failure-banner").await.trim().is_empty(),
        "a succeeding Quantifier call clears the banner"
    );
    let settings = fetch_part(&app, "settings").await;
    assert!(
        settings.contains(r#"<span class="role-health-slot" id="role-health-quantifier"><span class="role-health healthy">Healthy</span>"#),
        "a succeeding Quantifier call restores Healthy in Settings: {settings}"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 24
#[tokio::test]
async fn test_failed_llm_message_write_preserves_original_job_failure_line() {
    for (script, expected_line) in [
        (
            ScriptedModel::new().empty(Role::Narrator),
            "The language model gave an empty answer.",
        ),
        (
            ScriptedModel::new().failed(Role::Narrator),
            "answer could not be read.",
        ),
    ] {
        let (storage, failures) = empty_sqlite_storage().with_test_failures();
        let model = Arc::new(script);
        let hold = model.hold(Role::Narrator);
        let (app, state, _storage) = app_with_model_and_storage(
            Arc::new(storage),
            Arc::clone(&model),
            AppSettings::default(),
            configured_runner,
        );

        assert!(post_action(&app, "look").await.status().is_success());
        assert!(hold.wait_started(1000));
        failures.set(
            StorageCall::SaveLlmMessage,
            TestOverride::internal("llm_messages disk full"),
        );
        hold.release();
        assert!(wait_settled(&state, 2000).await);
        assert!(wait_for_jobs(&state, 2000).await);

        let status = fetch_busy_status(&app).await;
        assert!(
            status.contains(expected_line),
            "expected '{expected_line}', not a save-record failure: {status}"
        );
        assert!(
            !status.contains("llm_messages disk full"),
            "SaveLlmMessage failure must not replace the original Job failure line: {status}"
        );
    }
}

// [docs/specs/failure_display.md] SCENARIO: 25
#[tokio::test]
async fn test_a_call_past_its_timeout_clamps_with_its_own_line() {
    let model = Arc::new(ScriptedModel::new().timed_out(Role::Narrator, 180, 181));
    let (app, state) = app_with_model(Arc::clone(&model));

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the failing Job should end"
    );
    assert!(
        wait_for_jobs(&state, 2000).await,
        "the Job should end before the status reads"
    );

    let body = fetch_busy_status(&app).await;
    assert!(
        body.contains(r#"data-status="failed""#),
        "the status display should show failed: {body}"
    );
    assert!(
        body.contains("The language model took too long to answer."),
        "a timeout keeps its own line: {body}"
    );
    assert!(
        !body.contains("The language model could not be reached."),
        "a timeout is not an unreachable model: {body}"
    );
    let detail = status_error_message(&body);
    assert!(
        detail.contains("181 s") && detail.contains("180 s"),
        "the disclosure names the elapsed time and the timeout: {detail}"
    );
}

fn app_with_options_always_on(
    model: &Arc<ScriptedModel>,
) -> (
    axum::Router,
    chronicler_engine::adapters::driving::http::AppState,
) {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state, storage) = app_with_model_and_storage(
        Arc::clone(&storage),
        Arc::clone(model),
        AppSettings::default(),
        configured_runner,
    );
    let mut game_row = state
        .game_catalogue
        .game(active_game_of(&state))
        .expect("game reads")
        .expect("game exists");
    game_row.settings.options_always_on = true;
    set_game_settings_row(&storage, &game_row);
    (app, state)
}

fn input_and_narration_texts(
    state: &chronicler_engine::adapters::driving::http::AppState,
) -> Vec<(MessageType, String)> {
    story_of(state)
        .into_iter()
        .map(|message| (message.message_type.clone(), message.text().to_string()))
        .collect()
}

// [docs/specs/failure_display.md] SCENARIO: 26
#[tokio::test]
async fn test_a_failure_line_from_an_earlier_jobs_tail_shows_after_a_newer_job_ends() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn("First.")
            .fail_with_panic(Role::Options, "the first Options call panics")
            .turn("Second.")
            .options("<Suggestion>Step forward</Suggestion>"),
    );
    let (app, state) = app_with_options_always_on(&model);
    let game = active_game_of(&state);

    let hold_first_options = model.hold(Role::Options);
    assert!(post_action(&app, "first").await.status().is_success());
    assert!(
        hold_first_options.wait_started(1000),
        "the first Job holds its Options call after its Narration and Quantifier"
    );
    let hold_second_narrator = model.hold(Role::Narrator);
    assert_eq!(
        post_action(&app, "listen").await.status(),
        StatusCode::OK,
        "the second Action accepts while the first Job is in its tail"
    );
    assert!(
        hold_second_narrator.wait_started(1000),
        "the second Job holds its narrator call"
    );

    hold_first_options.release();
    let line_written = crate::test_utils::wait_for_condition_async(
        std::time::Duration::from_secs(2),
        std::time::Duration::from_millis(10),
        || async {
            state
                .game_catalogue
                .game(game)
                .ok()
                .flatten()
                .is_some_and(|row| row.failure.is_some())
        },
    )
    .await;
    assert!(
        line_written,
        "the panic in the tail of the first Job writes its failure line"
    );
    assert_eq!(
        fetch_status_label(&app).await,
        "Generating narration…",
        "the status display shows the step of the second Job, not the line"
    );

    hold_second_narrator.release();
    assert!(wait_settled(&state, 2000).await);
    assert!(wait_for_jobs(&state, 2000).await);

    let body = fetch_busy_status(&app).await;
    assert!(
        body.contains(r#"data-status="failed""#)
            && body.contains("The engine failed with an internal error."),
        "the end of the second Job does not clear the line of the first: {body}"
    );
    assert_eq!(
        input_and_narration_texts(&state)[1..],
        [
            (MessageType::Input, "first".to_string()),
            (MessageType::Narration, "First.".to_string()),
            (MessageType::Input, "listen".to_string()),
            (MessageType::Narration, "Second.".to_string()),
        ],
        "the story log holds the Input and the Narration of both Jobs"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 27
#[tokio::test]
async fn test_a_panic_after_the_text_save_keeps_the_text_and_saves_the_internal_error_line() {
    let model = Arc::new(
        ScriptedModel::new()
            .narration("The door opens.")
            .fail_with_panic(Role::Quantifier, "the Quantifier panics"),
    );
    let (app, state) = app_with_model(Arc::clone(&model));
    let game = active_game_of(&state);

    assert!(
        post_action(&app, "look around the study")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await);
    assert!(wait_for_jobs(&state, 2000).await);

    let body = fetch_busy_status(&app).await;
    assert!(
        body.contains(r#"data-status="failed""#)
            && body.contains("The engine failed with an internal error."),
        "a panic after the text save saves the internal-error line: {body}"
    );
    assert!(
        !body.contains("look around the study"),
        "the line does not name the Action: {body}"
    );
    assert!(
        status_error_message(&body).contains("the Quantifier panics"),
        "the panic message is in the disclosure: {body}"
    );
    assert!(
        state.game_view_query.busy(game).is_none(),
        "the Game is idle"
    );
    assert_eq!(
        input_and_narration_texts(&state)[1..],
        [
            (MessageType::Input, "look around the study".to_string()),
            (MessageType::Narration, "The door opens.".to_string()),
        ],
        "the story log keeps the Input and the Narration"
    );

    let model = Arc::new(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .fail_with_panic(Role::Options, "the Options call panics"),
    );
    let (app, state, storage, game) = story_near_a_cut_app(
        Arc::clone(&model),
        TestDataBuilder::default_test().build(),
        empty_sqlite_storage(),
    );
    let mut game_row = state
        .game_catalogue
        .game(game)
        .expect("game reads")
        .expect("game exists");
    game_row.settings.options_always_on = true;
    set_game_settings_row(&storage, &game_row);

    assert!(
        post_action(&app, "look around the study")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await);
    assert!(wait_for_jobs(&state, 2000).await);

    let body = fetch_busy_status(&app).await;
    assert!(
        body.contains(r#"data-status="failed""#)
            && body.contains("The engine failed with an internal error."),
        "a panic in the Options call saves the internal-error line: {body}"
    );
    let texts = input_and_narration_texts(&state);
    assert!(
        texts.ends_with(&[
            (MessageType::Input, "look around the study".to_string()),
            (MessageType::Narration, NEAR_A_CUT_NARRATION.to_string()),
        ]),
        "the story log keeps the Input and the Narration"
    );
    assert!(
        model
            .calls()
            .iter()
            .all(|call| call.role != Role::StoryMemory),
        "the Job wrote no memory entries after its failure"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 28
#[tokio::test]
async fn test_role_health_survives_a_server_restart() {
    let model = Arc::new(ScriptedModel::new().failed(Role::Narrator));
    let (app, state) = app_with_model(model);
    let game = active_game_of(&state);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);
    assert!(wait_for_jobs(&state, 2000).await);
    let banner = fetch_part(&app, "failure-banner").await;
    assert!(
        banner.contains("Narrator failed"),
        "the Narrator is Degraded before the restart: {banner}"
    );

    let restarted = TestAppBuilder::default_test()
        .storage(Arc::clone(&state.job_deps.storage))
        .skip_seeding(true)
        .active_game(game)
        .build();

    assert_eq!(
        fetch_part(&restarted, "failure-banner").await,
        banner,
        "the new server shows the banner of the old one"
    );
    let settings = fetch_part(&restarted, "settings").await;
    assert!(
        settings.contains("Degraded"),
        "the Narrator row reports Degraded: {settings}"
    );
}

// [docs/specs/failure_display.md] SCENARIO: 29
#[tokio::test]
async fn test_a_failed_save_of_the_event_text_moves_no_role_health() {
    use chronicler_engine::domain::model::trigger::ComparisonOperator;
    use chronicler_engine::test_support::{TestCharacter, TestMap, TestTrigger};

    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let model = Arc::new(
        ScriptedModel::new()
            .narration("You examine the guard.")
            .after_narration(analysis_report(&["character_1"], None))
            .event_narration("The guard greets you."),
    );
    let hold = model.hold(Role::Trigger);
    let data = TestDataBuilder::default_test()
        .map(TestMap::single_room("room_1"))
        .characters(vec![TestCharacter::named("character_1", "Test Character")])
        .trigger(TestTrigger::times_met(
            "character_1",
            "Test Character",
            ComparisonOperator::Eq,
            0,
        ))
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .storage(Arc::new(storage))
        .model(Arc::clone(&model))
        .build_with_state();

    assert!(
        post_action(&app, "examine the character")
            .await
            .status()
            .is_success()
    );
    assert!(
        hold.wait_started(2000),
        "the held event narration call should reach the model"
    );
    failures.set_write(
        TxWrite::InsertMessage,
        TestOverride::internal("the message write failed"),
    );
    hold.release();
    assert!(wait_settled(&state, 2000).await);
    assert!(wait_for_jobs(&state, 2000).await);

    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains("The event narration failed."),
        "the status names the failed event narration: {status}"
    );
    assert_eq!(
        input_and_narration_texts(&state)
            .iter()
            .filter(|(kind, _)| *kind == MessageType::Narration)
            .count(),
        2,
        "the opening and the main Narration stay, and no event Narration is added"
    );
    let health = state
        .game_view_query
        .role_health()
        .expect("role health reads");
    for role in [Role::Narrator, Role::Quantifier, Role::Trigger] {
        let of_role = health
            .iter()
            .find(|entry| entry.role == role)
            .expect("the Role has a health entry");
        assert!(of_role.id.is_some(), "{role:?} recorded a call");
        assert_eq!(of_role.last_error, None, "{role:?} is not Degraded");
    }
    let banner = fetch_part(&app, "failure-banner").await;
    assert!(
        !banner.contains("error-disclosure"),
        "no failure banner: {banner}"
    );
}
