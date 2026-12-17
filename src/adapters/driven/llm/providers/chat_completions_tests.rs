use crate::domain::model::prompt_part::PromptPart;
use crate::adapters::driven::llm::providers::chat_completions::ChatCompletionsBackend;
use crate::application::ports::llm_provider::{CallPurpose, LlmCallResult, LlmProvider};
use crate::domain::model::agent::Role;
use crate::domain::model::game::GameId;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::settings::LlmConnection;
use crate::error::{EngineError, LlmFailure};
use crate::test_support::chat_completions_mock::{ChatCompletionsMock, STUB_ANSWER};
use crate::test_support::test_connection;

fn connection_to(
    endpoint: &ChatCompletionsMock,
    provider: LlmBackendType,
    model: &str,
) -> LlmConnection {
    LlmConnection {
        model: model.into(),
        api_key: Some("sk-test".into()),
        base_url: Some(endpoint.base_url.clone()),
        ..test_connection("stub-connection", provider)
    }
}

#[test]
fn chat_completions_complete_answers_with_the_completion_and_its_names() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::OpenRouter,
        "gpt-4o",
    ));

    let result = backend
        .complete(
            CallPurpose::Role(Role::Narrator),
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .unwrap();

    assert_eq!(result.text, STUB_ANSWER);
    assert!(!result.stopped_at_limit);
    assert_eq!(result.backend_name, "OpenRouter");
    assert_eq!(result.model_name, "gpt-4o");
    assert_eq!(result.purpose, CallPurpose::Role(Role::Narrator));
    assert_eq!(endpoint.received_body()["model"], "gpt-4o");
}

#[test]
fn chat_completions_openrouter_sends_the_key_and_the_app_title() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::OpenRouter,
        "gpt-4o",
    ));

    backend
        .complete(
            CallPurpose::Role(Role::Narrator),
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .unwrap();

    let headers = endpoint.received_headers();
    assert_eq!(
        headers.get("authorization").map(String::as_str),
        Some("Bearer sk-test")
    );
    assert_eq!(
        headers.get("x-title").map(String::as_str),
        Some("Chronicler Engine")
    );
}

#[test]
fn chat_completions_single_user_message_sends_no_system_message() {
    for provider in LlmBackendType::SELECTABLE {
        let endpoint = ChatCompletionsMock::start();
        let backend = ChatCompletionsBackend::from_config(&LlmConnection {
            single_user_message: true,
            ..connection_to(&endpoint, provider, "llama3")
        });

        backend
            .complete(
                CallPurpose::Role(Role::Narrator),
                &PromptPart::system_and_user("system rules", "user text"),
                &CallSettings::default(),
            )
            .unwrap();

        let body = endpoint.received_body();
        let messages = body["messages"].as_array().unwrap();
        assert_eq!(messages.len(), 1, "{provider:?}: {messages:?}");
        assert_eq!(messages[0]["role"], "user", "{provider:?}");
        assert_eq!(
            messages[0]["content"], "[SYSTEM]\nsystem rules\n\nuser text",
            "{provider:?}"
        );
    }
}

fn opencode_session_sent(purpose: CallPurpose, game: Option<u64>) -> Option<String> {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&LlmConnection {
        id: "conn-1793000000000-a1b2c3d4".into(),
        ..connection_to(&endpoint, LlmBackendType::OpenCodeGo, "deepseek-v4.1-flash")
    });

    backend
        .complete(
            purpose,
            &PromptPart::system_and_user("system", "user"),
            &settings_of_game(game),
        )
        .unwrap();

    endpoint
        .received_headers()
        .get("x-opencode-session")
        .cloned()
}

#[test]
fn chat_completions_opencode_go_sends_the_game_session_with_the_agent_name() {
    assert_eq!(
        opencode_session_sent(CallPurpose::Role(Role::Quantifier), Some(7)).as_deref(),
        Some("7d30fc87-b5d6-50d4-a2a9-4e5d581dfeaf:quantifier")
    );
}

fn answer_to(body: &str) -> Result<LlmCallResult, EngineError> {
    let endpoint = ChatCompletionsMock::answering(body);
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::OpenCodeGo,
        "deepseek-v4.1-flash",
    ));
    backend
        .complete(
            CallPurpose::Role(Role::Narrator),
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .map_err(|failure| failure.error)
}

fn failure_of_answer(body: &str) -> EngineError {
    answer_to(body).expect_err("the body is not a usable answer")
}

#[test]
fn chat_completions_empty_answer_names_its_finish_reason() {
    let failure =
        answer_to(r#"{"choices":[{"message":{"content":""},"finish_reason":"content_filter"}]}"#)
            .expect_err("an empty content is a failure, never an answer");

    assert!(
        matches!(
            failure,
            EngineError::Llm(LlmFailure::EmptyResponse {
                finish_reason: Some(ref reason),
                ..
            }) if reason == "content_filter"
        ),
        "{failure:?}"
    );
    assert_eq!(
        failure.to_string(),
        "LLM error: LLM returned an empty response (finish_reason: content_filter)"
    );
}

#[test]
fn chat_completions_reasoning_text_is_never_the_answer() {
    let reasoning = "Open the gate.";
    for field in ["reasoning", "reasoning_content"] {
        let body = format!(
            r#"{{"choices":[{{"message":{{"content":null,"{field}":"{reasoning}"}},"finish_reason":"stop"}}]}}"#
        );
        let failure = failure_of_answer(&body);
        let rendered = failure.to_string();
        assert!(
            !rendered.contains(reasoning),
            "{field}: the reasoning text must not show in the failure: {rendered}"
        );
        match failure {
            EngineError::Llm(LlmFailure::EmptyResponse {
                raw_response,
                finish_reason,
            }) => {
                assert_eq!(raw_response, body, "{field}");
                assert_eq!(finish_reason.as_deref(), Some("stop"), "{field}");
            }
            other => panic!("expected EmptyResponse for {field}: {other:?}"),
        }
    }
}

#[test]
fn chat_completions_an_error_object_in_a_200_body_is_an_http_failure() {
    for (body, expected_message) in [
        (r#"{"error":{"message":"rate limited"}}"#, "rate limited"),
        (r#"{"error":{}}"#, "Unknown API error"),
    ] {
        let failure = failure_of_answer(body);
        match failure {
            EngineError::Llm(LlmFailure::Http {
                status,
                body: message,
            }) => {
                assert_eq!(status, 200, "{body}");
                assert_eq!(message, expected_message, "{body}");
            }
            other => panic!("expected Http for {body}: {other:?}"),
        }
    }
}

#[test]
fn chat_completions_a_malformed_or_incomplete_body_is_a_parse_error() {
    for (body, expected_format) in [
        (r#"{"id":"gen-1"}"#, "choices[0].message.content"),
        (r#"{}"#, "choices[0].message.content"),
        (r#"{"choices":[]}"#, "choices[0].message.content"),
        (
            r#"{"choices":[{"finish_reason":"stop"}]}"#,
            "choices[0].message.content",
        ),
        (
            r#"{"choices":[{"message":null}]}"#,
            "choices[0].message.content",
        ),
        ("not json", "valid JSON"),
        ("   \n\t  ", "valid JSON"),
    ] {
        let failure = failure_of_answer(body);
        match failure {
            EngineError::Llm(LlmFailure::ParseError {
                raw_response,
                expected_format: actual_format,
                ..
            }) => {
                assert_eq!(raw_response, body, "{body}");
                assert_eq!(actual_format, expected_format, "{body}");
            }
            other => panic!("expected ParseError for {body:?}: {other:?}"),
        }
    }
}

#[test]
fn chat_completions_a_length_finish_reason_with_content_is_stopped_at_the_limit() {
    let result = answer_to(
        r#"{"choices":[{"message":{"content":"the door creaks"},"finish_reason":"length"}]}"#,
    )
    .expect("a cut answer is still returned");

    assert_eq!(result.text, "the door creaks");
    assert!(result.stopped_at_limit);
}

#[test]
fn chat_completions_a_length_finish_reason_with_empty_content_spends_the_token_budget() {
    for body in [
        r#"{"choices":[{"message":{"content":null},"finish_reason":"length"}]}"#,
        r#"{"choices":[{"message":{"content":""},"finish_reason":"length"}]}"#,
    ] {
        let failure = failure_of_answer(body);
        match failure {
            EngineError::Llm(LlmFailure::TokenBudgetSpent { raw_response, .. }) => {
                assert_eq!(raw_response, body);
            }
            other => panic!("expected TokenBudgetSpent for {body}: {other:?}"),
        }
    }
}

fn routed(
    endpoint: &ChatCompletionsMock,
    provider: LlmBackendType,
    provider_order: &[&str],
    pin_provider_order: bool,
) -> LlmConnection {
    LlmConnection {
        provider_order: provider_order.iter().map(|&host| host.into()).collect(),
        pin_provider_order,
        ..connection_to(endpoint, provider, "deepseek/deepseek-v4-flash")
    }
}

#[test]
fn chat_completions_openrouter_sends_the_provider_order() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&routed(
        &endpoint,
        LlmBackendType::OpenRouter,
        &["deepinfra", "novita"],
        false,
    ));

    backend
        .complete(
            CallPurpose::Role(Role::Narrator),
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .unwrap();

    assert_eq!(
        endpoint.received_body()["provider"],
        serde_json::json!({"order": ["deepinfra", "novita"], "allow_fallbacks": true})
    );
}

#[test]
fn chat_completions_pinned_provider_order_allows_no_fallbacks() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&routed(
        &endpoint,
        LlmBackendType::OpenRouter,
        &["deepinfra"],
        true,
    ));

    backend
        .complete(
            CallPurpose::Role(Role::Narrator),
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .unwrap();

    assert_eq!(
        endpoint.received_body()["provider"],
        serde_json::json!({"order": ["deepinfra"], "allow_fallbacks": false})
    );
}

#[test]
fn chat_completions_complete_sends_the_call_settings() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::Ollama,
        "llama3",
    ));
    let settings = CallSettings {
        max_tokens: 321,
        temperature: Some(0.6),
        top_p: Some(0.8),
        custom: serde_json::json!({"top_k": 40})
            .as_object()
            .unwrap()
            .clone(),
        ..CallSettings::default()
    };

    backend
        .complete(
            CallPurpose::Role(Role::Narrator),
            &PromptPart::system_and_user("system", "user"),
            &settings,
        )
        .unwrap();

    let body = endpoint.received_body();
    assert_eq!(body["max_tokens"], 321);
    assert_eq!(body["temperature"], 0.6);
    assert_eq!(body["top_p"], 0.8);
    assert_eq!(body["top_k"], 40);
}

fn settings_of_game(game: Option<u64>) -> CallSettings {
    CallSettings {
        game: game.map(GameId),
        ..CallSettings::default()
    }
}

fn story_prompt() -> Vec<PromptPart> {
    vec![
        PromptPart::system("rules"),
        PromptPart::user("blocks before"),
        PromptPart::assistant("first narration"),
        PromptPart::user("an input"),
    ]
}

#[test]
fn chat_completions_gemma4_close_goes_on_the_last_message() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::Ollama,
        "gemma4:latest",
    ));

    backend
        .complete(
            CallPurpose::Role(Role::Narrator),
            &story_prompt(),
            &CallSettings::default(),
        )
        .unwrap();

    let body = endpoint.received_body();
    let messages = body["messages"].as_array().unwrap();
    assert_eq!(messages[2]["content"], "first narration");
    assert_eq!(
        messages[3]["content"],
        "an input\n<|turn>model\n<|channel>thought\n<channel|>"
    );
}

#[test]
fn chat_completions_a_refused_call_returns_the_payload_it_sent() {
    let endpoint = ChatCompletionsMock::failing("500 Internal Server Error", r#"{"error":"down"}"#);
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::OpenRouter,
        "gpt-4o",
    ));

    let failure = backend
        .complete(
            CallPurpose::Role(Role::Narrator),
            &story_prompt(),
            &CallSettings::default(),
        )
        .unwrap_err();

    assert!(
        matches!(
            failure.error,
            EngineError::Llm(LlmFailure::Http { status: 500, .. })
        ),
        "{failure:?}"
    );
    assert_eq!(
        serde_json::from_str::<serde_json::Value>(&failure.raw_request_json).unwrap(),
        endpoint.received_body(),
        "the failed call still records what it sent"
    );
}

#[test]
fn chat_completions_a_long_refusal_is_cut_before_a_split_character() {
    let head = "a".repeat(499);
    let endpoint =
        ChatCompletionsMock::failing("500 Internal Server Error", &format!("{head}é and more"));
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::OpenRouter,
        "gpt-4o",
    ));

    let failure = backend
        .complete(
            CallPurpose::Role(Role::Narrator),
            &story_prompt(),
            &CallSettings::default(),
        )
        .unwrap_err();

    match failure.error {
        EngineError::Llm(LlmFailure::Http { status: 500, body }) => {
            assert_eq!(body, format!("{head}..."));
        }
        other => panic!("expected the HTTP failure, got {other:?}"),
    }
}
