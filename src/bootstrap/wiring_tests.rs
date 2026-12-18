use std::sync::Arc;

use crate::adapters::driven::storage::Storage;
use crate::application::ports::llm_provider::CallPurpose;
use crate::bootstrap::wiring::{WiredApp, build_app_graph};
use crate::domain::model::agent::Role;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::prompt_part::PromptPart;
use crate::domain::model::settings::{AppSettings, LlmConnection};
use crate::test_support::chat_completions_mock::ChatCompletionsMock;
use crate::test_support::env_guard::ApiKeyEnvGuard;
use crate::test_support::test_connection;

fn settings_with(connection: LlmConnection) -> AppSettings {
    let mut settings = AppSettings::default();
    settings.connections = vec![connection];
    settings.narration_connection_id = settings.connections[0].id.clone();
    // The default quantifier id is absent from this list, and resolution errors
    // on a dangling reference rather than falling back to Mock.
    settings.quantifier_connection_id = settings.connections[0].id.clone();
    settings
}

fn wired_app(connection: LlmConnection, storage: Arc<Storage>) -> WiredApp {
    storage
        .save_settings(&settings_with(connection))
        .expect("save_settings should succeed");
    build_app_graph(storage, None, Vec::new()).expect("build_app_graph should succeed")
}

#[test]
fn openrouter_connection_without_key_reports_missing_api_key() {
    // A keyless OpenRouter connection must fail locally with a message naming the
    // connection rather than the provider's opaque 401 "Missing Authentication header".
    let _guard = ApiKeyEnvGuard::new();
    unsafe {
        std::env::remove_var("OPENROUTER_API_KEY");
    }
    let connection = LlmConnection {
        name: "Keyless OpenRouter".to_string(),
        model: "openrouter-model".to_string(),
        ..test_connection("test-openrouter-keyless", LlmBackendType::OpenRouter)
    };
    let storage = Arc::new(Storage::new_in_memory());

    let wired = wired_app(connection.clone(), storage);
    // `dyn LlmProvider` is not `Debug`, so `expect_err` is unavailable here.
    let error = match wired.job_deps.narrator.recorder().provider_for(&connection) {
        Ok(_) => panic!("a keyless OpenRouter connection must not resolve"),
        Err(e) => e,
    };

    let message = error.to_string();
    assert!(
        message.contains("Keyless OpenRouter"),
        "the error must name the connection, got: {message}"
    );
    assert!(
        message.contains("OPENROUTER_API_KEY"),
        "the error must name the environment fallback, got: {message}"
    );
}

/// The application reads `LlmCallResult::text` as it comes, so the provider that the wiring builds
/// for a Connection must hand it text with no chat-template marker and no line-break tag.
#[test]
fn the_provider_of_a_connection_answers_with_clean_text_and_keeps_the_raw_body() {
    let endpoint = ChatCompletionsMock::answering(
        r#"{"choices":[{"message":{"content":"<|channel>thought\nA quiet plan.\n<channel|>The door swings wide.<br>"},"finish_reason":"stop"}]}"#,
    );
    let connection = endpoint.connection(LlmBackendType::Ollama, "gemma4:latest");
    let wired = wired_app(connection.clone(), Arc::new(Storage::new_in_memory()));
    let Ok(provider) = wired.job_deps.narrator.recorder().provider_for(&connection) else {
        panic!("a Connection with a key must resolve");
    };

    let result = provider
        .complete(
            CallPurpose::Role(Role::Narrator),
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .expect("the endpoint answers");

    assert_eq!(result.text, "The door swings wide.");
    let body = endpoint.received_body();
    let sent_last = body["messages"][1]["content"].as_str().unwrap_or_default();
    assert!(
        sent_last.ends_with("<|turn>model\n<|channel>thought\n<channel|>"),
        "the call to a Gemma 4 model on Ollama closes its thinking channel: {sent_last}"
    );
    assert!(
        result.raw_response_json.contains("<|channel>thought"),
        "the raw body keeps the markers: {}",
        result.raw_response_json
    );
}
