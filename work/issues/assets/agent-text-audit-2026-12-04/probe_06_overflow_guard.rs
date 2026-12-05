//! The overflow guard: a prompt that still overflows fails before the model call.

use std::sync::Arc;

use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::llm_backend::LlmBackendType;
use chronicler_engine::domain::model::settings::{AppSettings, LlmConnection};
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::test_support::{
    analysis_report, configured_runner, empty_sqlite_storage, test_connection, ScriptedModel,
};

use crate::SettingsTestGuard;
use crate::support::app_wiring::app_with_model_and_storage;
use crate::support::http_assertions::status_error_message;
use crate::support::http_fixtures::story_of;
use crate::support::http_requests::{fetch_busy_status, post_action, wait_for_jobs, wait_settled};

/// The Mock default: an input limit of 1792 tokens beside the 2048-token answer.
const SMALL_WINDOW: u32 = 4_096;
const LARGE_WINDOW: u32 = 16_384;

fn memory_answer() -> String {
    r#"{"entries": [{"from": 1, "to": 1, "time": "Day 1", "place": "The inn", "took_part": ["Mara"], "others": [], "what_happened": "Mara waited."}]}"#.to_string()
}

fn settings_with_window(window: Option<u32>) -> AppSettings {
    let connection = LlmConnection {
        max_context_tokens: window,
        ..test_connection("narration-conn", LlmBackendType::Mock)
    };
    AppSettings {
        connections: vec![connection],
        narration_connection_id: "narration-conn".into(),
        quantifier_connection_id: "narration-conn".into(),
        ..AppSettings::default()
    }
}

fn narrating_model() -> Arc<ScriptedModel> {
    let model = (0..4).fold(ScriptedModel::new(), |model, _| model.story_memory(memory_answer()).optional());
    Arc::new(
        model
            .narration("You look around.")
            .optional()
            .after_narration(analysis_report(&[], None))
            .optional(),
    )
}

struct Outcome {
    narrator_calls: usize,
    narrations: usize,
    status_body: String,
}

async fn play(window: Option<u32>, input: &str) -> Outcome {
    let model = narrating_model();
    let (app, state, _storage) = app_with_model_and_storage(
        Arc::new(empty_sqlite_storage()),
        Arc::clone(&model),
        settings_with_window(window),
        configured_runner,
    );
    assert!(post_action(&app, input).await.status().is_success(), "the Action is accepted");
    assert!(wait_settled(&state, 5000).await, "the Job should end");
    assert!(wait_for_jobs(&state, 5000).await, "the Job should end before the status reads");
    Outcome {
        narrator_calls: model.calls().iter().filter(|call| call.role == Role::Narrator).count(),
        narrations: story_of(&state)
            .iter()
            .filter(|message| message.message_type == MessageType::Narration)
            .count(),
        status_body: fetch_busy_status(&app).await,
    }
}

fn long_input() -> String {
    "i ".repeat(7_750).trim_end().to_string()
}

#[tokio::test]
async fn test_an_overflowing_input_fails_before_the_model_call() {
    let _guard = SettingsTestGuard::new();
    let outcome = play(Some(SMALL_WINDOW), &long_input()).await;

    assert_eq!(outcome.narrator_calls, 0, "the narrator model is never asked");
    assert_eq!(outcome.narrations, 1, "the opening stays the only Narration");
    assert!(
        !outcome.status_body.contains("The engine failed with an internal error."),
        "the failure is not the general internal-error line: {}",
        outcome.status_body
    );
    assert!(
        !status_error_message(&outcome.status_body).trim().is_empty(),
        "a failure is shown: {}",
        outcome.status_body
    );
}

#[tokio::test]
async fn test_the_failure_names_the_overflow() {
    let _guard = SettingsTestGuard::new();
    let outcome = play(Some(SMALL_WINDOW), &long_input()).await;

    let body = outcome.status_body.to_lowercase();
    let detail = status_error_message(&outcome.status_body).to_lowercase();
    assert!(
        body.contains("too long") || detail.contains("overflow") || detail.contains("too long"),
        "the failure names the prompt that does not fit: {}",
        outcome.status_body
    );
}

#[tokio::test]
async fn test_a_short_input_in_the_small_window_still_narrates() {
    let _guard = SettingsTestGuard::new();
    let outcome = play(Some(SMALL_WINDOW), "look").await;

    assert_eq!(outcome.narrator_calls, 1, "a prompt that fits is sent");
    assert_eq!(outcome.narrations, 2, "the Narration lands");
}

#[tokio::test]
async fn test_the_long_input_in_a_large_window_still_narrates() {
    let _guard = SettingsTestGuard::new();
    let outcome = play(Some(LARGE_WINDOW), &long_input()).await;

    assert_eq!(outcome.narrator_calls, 1, "a long Input that fits is sent");
    assert_eq!(outcome.narrations, 2, "the Narration lands");
}
