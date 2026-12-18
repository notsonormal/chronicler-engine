use serde_json::{json, Value};

use crate::adapters::driven::llm::transport::{
    call_chat_completions, ChatCompletionFailure, ChatCompletionRequest, ChatCompletionResult,
    ChatCompletionsEndpoint,
};
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::prompt_part::PromptPart;
use crate::domain::model::settings::{LlmConnection, ReasoningEffort};
use crate::domain::model::llm_backend::LlmBackendType;
use crate::error::{EngineError, LlmFailure};
use crate::test_support::capture_info_logs;
use crate::test_support::chat_completions_mock::ChatCompletionsMock;

fn plain_call() -> CallSettings {
    CallSettings {
        max_tokens: 1024,
        ..CallSettings::default()
    }
}

fn plain(mock: &ChatCompletionsMock) -> ChatCompletionsEndpoint<'_> {
    ChatCompletionsEndpoint {
        base_url: &mock.base_url,
        api_key: None,
        title: None,
        session: None,
    }
}

fn request<'a>(
    call: &'a CallSettings,
    parts: &'a [PromptPart],
    reasoning_effort: Option<ReasoningEffort>,
) -> ChatCompletionRequest<'a> {
    ChatCompletionRequest {
        model: "test-model",
        parts,
        call,
        session_id: None,
        reasoning_effort,
        provider_routing: None,
    }
}

#[test]
fn transport_empty_system_prompt_omits_the_system_message() {
    let call = plain_call();
    let endpoint = ChatCompletionsMock::start();

    call_chat_completions(
        &plain(&endpoint),
        &request(
            &call,
            &PromptPart::system_and_user("", "user question"),
            None,
        ),
    )
    .unwrap();

    let body = endpoint.received_body();
    let messages = body["messages"].as_array().unwrap();
    assert_eq!(messages.len(), 1, "only the user message");
    assert_eq!(messages[0]["role"], "user");
    assert_eq!(messages[0]["content"], "user question");
    assert_eq!(body["model"], "test-model");
    assert_eq!(body["stream"], false);
}

#[test]
fn transport_sends_max_tokens_as_an_integer() {
    let call = CallSettings {
        max_tokens: 512,
        ..plain_call()
    };
    let endpoint = ChatCompletionsMock::start();

    let result = call_chat_completions(
        &plain(&endpoint),
        &request(
            &call,
            &PromptPart::system_and_user("be helpful", "what is 2+2?"),
            None,
        ),
    )
    .unwrap();

    assert_eq!(endpoint.received_body()["max_tokens"], 512);
    let recorded_request: serde_json::Value =
        serde_json::from_str(&result.raw_request_json).unwrap();
    assert_eq!(recorded_request["max_tokens"], 512);
}

#[test]
fn transport_sends_the_temperature_and_the_top_p() {
    let call = CallSettings {
        temperature: Some(0.7),
        top_p: Some(0.9),
        ..plain_call()
    };
    let endpoint = ChatCompletionsMock::start();

    let result = call_chat_completions(
        &plain(&endpoint),
        &request(
            &call,
            &PromptPart::system_and_user("be helpful", "question"),
            None,
        ),
    )
    .unwrap();

    let body = endpoint.received_body();
    assert_eq!(body["temperature"], 0.7);
    assert_eq!(body["top_p"], 0.9);
    let recorded: Value = serde_json::from_str(&result.raw_request_json).unwrap();
    assert_eq!(recorded["temperature"], 0.7);
    assert_eq!(recorded["top_p"], 0.9);
}

#[test]
fn transport_sends_the_custom_parameters() {
    let call = CallSettings {
        custom: json!({"top_k": 40, "min_p": 0.05, "stop": ["END"]})
            .as_object()
            .unwrap()
            .clone(),
        ..plain_call()
    };
    let endpoint = ChatCompletionsMock::start();

    call_chat_completions(
        &plain(&endpoint),
        &request(
            &call,
            &PromptPart::system_and_user("be helpful", "question"),
            None,
        ),
    )
    .unwrap();

    let body = endpoint.received_body();
    assert_eq!(body["top_k"], 40);
    assert_eq!(body["min_p"], 0.05);
    assert_eq!(body["stop"], json!(["END"]));
}

#[test]
fn transport_engine_keys_win_over_the_custom_parameters() {
    let call = CallSettings {
        temperature: Some(0.3),
        custom: json!({
            "model": "other-model",
            "messages": [],
            "stream": true,
            "max_tokens": 1,
            "temperature": 2.0,
            "reasoning_effort": "low",
        })
        .as_object()
        .unwrap()
        .clone(),
        ..plain_call()
    };
    let endpoint = ChatCompletionsMock::start();

    call_chat_completions(
        &plain(&endpoint),
        &request(
            &call,
            &PromptPart::system_and_user("be helpful", "question"),
            Some(ReasoningEffort::High),
        ),
    )
    .unwrap();

    let body = endpoint.received_body();
    assert_eq!(body["model"], "test-model");
    assert_eq!(body["messages"].as_array().unwrap().len(), 2);
    assert_eq!(body["stream"], false);
    assert_eq!(body["max_tokens"], 1024);
    assert_eq!(body["temperature"], 0.3);
    assert_eq!(body["reasoning_effort"], "high");
}

fn call_with_timeout(secs: u32) -> CallSettings {
    let mut connection = LlmConnection::new("timeout-conn", "Timeout", LlmBackendType::Mock);
    connection.call_timeout_secs = Some(secs);
    CallSettings::new(connection, 1024)
}

fn timeout_of(result: Result<ChatCompletionResult, ChatCompletionFailure>) -> (u32, u64) {
    match result.map(|_| ()).expect_err("the call must fail").error {
        EngineError::Llm(LlmFailure::Timeout {
            timeout_secs,
            elapsed_secs,
        }) => (timeout_secs, elapsed_secs),
        other => panic!("expected a Timeout, got: {other:?}"),
    }
}

#[test]
fn transport_a_silent_endpoint_times_out_while_waiting_for_the_headers() {
    let call = call_with_timeout(1);
    let endpoint = ChatCompletionsMock::silent();

    let result = call_chat_completions(
        &plain(&endpoint),
        &request(&call, &PromptPart::system_and_user("s", "u"), None),
    );

    let (timeout_secs, elapsed_secs) = timeout_of(result);
    assert_eq!(timeout_secs, 1, "the timeout of the Connection decides");
    assert!(elapsed_secs >= 1, "the failure names the time spent");
}

#[test]
fn transport_a_body_that_stalls_times_out_while_reading_the_body() {
    let call = call_with_timeout(1);
    let endpoint = ChatCompletionsMock::stalling_in_the_body();

    let result = call_chat_completions(
        &plain(&endpoint),
        &request(&call, &PromptPart::system_and_user("s", "u"), None),
    );

    let (timeout_secs, _) = timeout_of(result);
    assert_eq!(timeout_secs, 1);
}

#[test]
fn transport_a_successful_call_logs_its_elapsed_time_and_token_usage() {
    let call = plain_call();
    let endpoint = ChatCompletionsMock::answering(
        r#"{"choices":[{"message":{"content":"hi"},"finish_reason":"stop"}],
            "usage":{"completion_tokens":120,"completion_tokens_details":{"reasoning_tokens":80}}}"#,
    );

    let logs = capture_info_logs(|| {
        call_chat_completions(
            &plain(&endpoint),
            &request(&call, &PromptPart::system_and_user("s", "u"), None),
        )
        .unwrap();
    });

    assert!(
        logs.contains("Success: 2 chars in")
            && logs.contains("(120 completion tokens, 80 of them reasoning)"),
        "the success line carries the time and the usage: {logs}"
    );
}
