//! [DOC: docs/diataxis/reference/narrative/narration_system.md]

use crate::error::{EngineError, LlmFailure};

fn missing_message_error(
    json_response: &serde_json::Value,
    raw_response: &str,
    req_id: u64,
) -> EngineError {
    tracing::error!(
        "[LLM][req:{req_id}] Parse error: Could not find choices[0].message in response structure"
    );
    tracing::error!(
        "[LLM][req:{req_id}] Response had keys: {:?}",
        json_response
            .as_object()
            .map(|m| m.keys().cloned().collect::<Vec<_>>())
            .unwrap_or_default()
    );
    EngineError::Llm(LlmFailure::ParseError {
        raw_response: raw_response.to_string(),
        expected_format: "choices[0].message.content",
        reason: "the response has no choices[0].message".to_string(),
    })
}

fn token_counts(json_response: &serde_json::Value) -> (Option<u64>, Option<u64>) {
    let usage = json_response.get("usage");
    let completion_tokens = usage
        .and_then(|usage| usage.get("completion_tokens"))
        .and_then(serde_json::Value::as_u64);
    let reasoning_tokens = usage
        .and_then(|usage| usage.get("completion_tokens_details"))
        .and_then(|details| details.get("reasoning_tokens"))
        .and_then(serde_json::Value::as_u64);
    (completion_tokens, reasoning_tokens)
}

#[derive(Debug, PartialEq, Eq)]
pub struct ChatAnswer {
    pub text: String,
    /// A non-empty answer cut at the answer limit is still returned; the caller decides whether it serves.
    pub stopped_at_limit: bool,
    /// `None` when the provider reported no `usage`.
    pub completion_tokens: Option<u64>,
    pub reasoning_tokens: Option<u64>,
}

pub fn parse_chat_response(raw_response: &str, req_id: u64) -> crate::error::Result<ChatAnswer> {
    match serde_json::from_str::<serde_json::Value>(raw_response.trim_start()) {
        Ok(json_response) => {
            tracing::debug!("[LLM][req:{req_id}] Response JSON: {json_response:#}");

            if let Some(error) = json_response.get("error") {
                let error_msg = error
                    .get("message")
                    .and_then(|m| m.as_str())
                    .unwrap_or("Unknown API error");
                tracing::error!("[LLM][req:{req_id}] API error: {error_msg}");
                return Err(EngineError::Llm(LlmFailure::Http {
                    status: 200,
                    body: error_msg.to_string(),
                }));
            }

            let Some(choice) = json_response.get("choices").and_then(|c| c.get(0)) else {
                return Err(missing_message_error(&json_response, raw_response, req_id));
            };
            let Some(message) = choice.get("message").filter(|message| message.is_object()) else {
                return Err(missing_message_error(&json_response, raw_response, req_id));
            };

            let finish_reason = choice.get("finish_reason").and_then(|f| f.as_str());

            // `reasoning` and `reasoning_content` are separate channels: only
            // `choices[0].message.content` can become the answer.
            if let Some(content) = message
                .get("content")
                .and_then(|c| c.as_str())
                .filter(|c| !c.trim().is_empty())
            {
                tracing::info!(
                    "[LLM][req:{req_id}] Extracted content ({} chars)",
                    content.len()
                );
                let (completion_tokens, reasoning_tokens) = token_counts(&json_response);
                return Ok(ChatAnswer {
                    text: content.to_string(),
                    stopped_at_limit: finish_reason == Some("length"),
                    completion_tokens,
                    reasoning_tokens,
                });
            }

            // `"length"` is its own failure, because only a larger output budget fixes it.
            if finish_reason == Some("length") {
                let (completion_tokens, reasoning_tokens) = token_counts(&json_response);
                tracing::error!(
                    "[LLM][req:{req_id}] Token budget spent with no answer (completion_tokens: {completion_tokens:?}, reasoning_tokens: {reasoning_tokens:?})"
                );
                return Err(EngineError::Llm(LlmFailure::TokenBudgetSpent {
                    raw_response: raw_response.to_string(),
                    completion_tokens,
                    reasoning_tokens,
                }));
            }

            tracing::error!(
                "[LLM][req:{req_id}] Empty response: choices[0].message carries no answer"
            );
            Err(EngineError::Llm(LlmFailure::EmptyResponse {
                raw_response: raw_response.to_string(),
                finish_reason: finish_reason.map(str::to_string),
            }))
        }
        Err(e) => {
            tracing::error!("[LLM][req:{req_id}] JSON parse error: {e}");
            tracing::error!(
                "[LLM][req:{req_id}] Raw response that failed to parse: {}",
                raw_response.trim_start()
            );
            Err(EngineError::Llm(LlmFailure::ParseError {
                raw_response: raw_response.to_string(),
                expected_format: "valid JSON",
                reason: e.to_string(),
            }))
        }
    }
}

/// Logged with the elapsed time on the success line, so the speed of a model can be read from the logs.
pub(crate) fn usage_suffix(
    completion_tokens: Option<u64>,
    reasoning_tokens: Option<u64>,
) -> String {
    let completion = completion_tokens
        .map(|tokens| format!(", {tokens} completion tokens"))
        .unwrap_or_default();
    let reasoning = reasoning_tokens
        .map(|tokens| format!(", {tokens} reasoning tokens"))
        .unwrap_or_default();
    format!("{completion}{reasoning}")
}

/// A reqwest error that is a timeout becomes `LlmFailure::Timeout`; any other one is a network failure.
pub(super) fn transport_failure(
    error: &reqwest::Error,
    url: &str,
    what: &str,
    timeout_secs: u32,
    elapsed: std::time::Duration,
) -> LlmFailure {
    if error.is_timeout() {
        LlmFailure::Timeout {
            timeout_secs,
            elapsed_secs: elapsed.as_secs(),
        }
    } else {
        LlmFailure::Network {
            url: url.to_string(),
            detail: format!("{what}: {error}"),
        }
    }
}

const FAILURE_BODY_HEAD_BYTES: usize = 500;

/// The start of a failed answer's body, cut at a character boundary so a
/// multi-byte character at the limit cannot split.
fn failure_body_head(body: &str) -> String {
    if body.len() <= FAILURE_BODY_HEAD_BYTES {
        return body.to_string();
    }
    let mut end = FAILURE_BODY_HEAD_BYTES;
    while !body.is_char_boundary(end) {
        end -= 1;
    }
    format!("{}...", &body[..end])
}

pub fn handle_response(
    response: reqwest::blocking::Response,
    req_id: u64,
    start_time: std::time::Instant,
    url: &str,
    timeout_secs: u32,
    raw_request_json: &str,
) -> crate::error::Result<super::request::ChatCompletionResult> {
    let status = response.status();
    let header_time = start_time.elapsed();
    tracing::info!(
        "[LLM][req:{req_id}] Response status: {status} (headers after {:.2}s)",
        header_time.as_secs_f64()
    );
    tracing::debug!(
        "[LLM][req:{req_id}] Response headers: {:?}",
        response.headers()
    );
    if !status.is_success() {
        let error_body = response.text().unwrap_or_default();
        tracing::error!(
            "[LLM][req:{req_id}] Non-success HTTP status: {status}. Body: {error_body}"
        );
        return Err(EngineError::Llm(LlmFailure::Http {
            status: status.as_u16(),
            body: failure_body_head(&error_body),
        }));
    }
    let raw_response = response.text().map_err(|e| {
        let elapsed = start_time.elapsed();
        tracing::error!(
            "[LLM][req:{req_id}] Failed to read response body after {:.2}s: {e}",
            elapsed.as_secs_f64()
        );
        tracing::error!(
            "[LLM][req:{req_id}] This usually means: 1) Overall timeout (body still streaming), 2) Truncated gzip stream, 3) Server closed connection"
        );
        EngineError::Llm(transport_failure(
            &e,
            url,
            "Failed to read response body",
            timeout_secs,
            elapsed,
        ))
    })?;
    let body_time = start_time.elapsed();
    tracing::debug!(
        "[LLM][req:{req_id}] Raw response length: {} bytes (body after {:.2}s)",
        raw_response.len(),
        body_time.as_secs_f64()
    );
    let result = parse_chat_response(&raw_response, req_id);
    let total_time = start_time.elapsed();
    match &result {
        Ok(answer) => {
            tracing::info!(
                "[LLM][req:{req_id}] Success: {} chars in {:.2}s total{}",
                answer.text.len(),
                total_time.as_secs_f64(),
                usage_suffix(answer.completion_tokens, answer.reasoning_tokens)
            );
        }
        Err(e) => {
            tracing::error!(
                "[LLM][req:{req_id}] Failed after {:.2}s: {e}",
                total_time.as_secs_f64()
            );
        }
    }
    let answer = result?;
    Ok(super::request::ChatCompletionResult {
        text: answer.text,
        stopped_at_limit: answer.stopped_at_limit,
        raw_request_json: raw_request_json.to_string(),
        raw_response_json: raw_response,
    })
}
