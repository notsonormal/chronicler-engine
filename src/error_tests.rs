use crate::domain::model::token_usage::TokenUsage;
use crate::error::{EngineError, LlmFailure, NarrationFailure};

#[test]
fn test_llm_failure_display_maps_user_facing_messages() {
    let cases = [
        (
            EngineError::Llm(LlmFailure::Timeout {
                timeout_secs: 180,
                elapsed_secs: 181,
            }),
            "LLM error: LLM request timed out after 181 s (call timeout: 180 s)",
        ),
        (
            EngineError::Llm(LlmFailure::Network {
                url: "http://localhost:11434".to_string(),
                detail: "connection refused".to_string(),
            }),
            "LLM error: LLM network error contacting http://localhost:11434: connection refused",
        ),
        (
            EngineError::Llm(LlmFailure::ParseError {
                raw_response: "invalid".to_string(),
                expected_format: "JSON",
                reason: "expected value at line 1 column 1".to_string(),
            }),
            "LLM error: Failed to parse LLM response as JSON: expected value at line 1 column 1",
        ),
        (
            EngineError::Llm(LlmFailure::EmptyResponse {
                raw_response: "{}".to_string(),
                finish_reason: None,
            }),
            "LLM error: LLM returned an empty response",
        ),
        (
            EngineError::Llm(LlmFailure::TokenBudgetSpent {
                raw_response: "{}".to_string(),
                usage: TokenUsage {
                    completion: Some(2048),
                    reasoning: Some(2041),
                },
            }),
            "LLM error: LLM returned no answer after spending its whole token budget (2048 completion tokens, 2041 of them reasoning)",
        ),
        (
            EngineError::Llm(LlmFailure::TokenBudgetSpent {
                raw_response: "{}".to_string(),
                usage: TokenUsage {
                    completion: None,
                    reasoning: None,
                },
            }),
            "LLM error: LLM returned no answer after spending its whole token budget",
        ),
        (
            EngineError::Llm(LlmFailure::AnswerTooLong {
                raw_response: "{}".to_string(),
            }),
            "LLM error: LLM answer is longer than its size limit (finish_reason: length)",
        ),
        (
            EngineError::Llm(LlmFailure::Http {
                status: 503,
                body: "unavailable".to_string(),
            }),
            "LLM error: LLM API returned HTTP 503: unavailable",
        ),
        (
            EngineError::Narration(NarrationFailure::PromptBuild {
                stage: "assembly",
                reason: "budget",
            }),
            "Narration generation error: Prompt build failed at stage 'assembly': budget",
        ),
        (
            EngineError::Config("missing preset".to_string()),
            "Configuration error: missing preset",
        ),
    ];

    for (error, expected) in cases {
        assert_eq!(error.to_string(), expected);
    }
}

#[test]
fn test_token_budget_spent_display_counts_the_spend() {
    let err = LlmFailure::TokenBudgetSpent {
        raw_response: "{}".to_string(),
        usage: TokenUsage {
            completion: Some(2048),
            reasoning: Some(2041),
        },
    };
    assert_eq!(
        err.to_string(),
        "LLM returned no answer after spending its whole token budget (2048 completion tokens, 2041 of them reasoning)"
    );

    let completion_only = LlmFailure::TokenBudgetSpent {
        raw_response: "{}".to_string(),
        usage: TokenUsage {
            completion: Some(300),
            reasoning: None,
        },
    };
    assert_eq!(
        completion_only.to_string(),
        "LLM returned no answer after spending its whole token budget (300 completion tokens)"
    );

    let unreported = LlmFailure::TokenBudgetSpent {
        raw_response: "{}".to_string(),
        usage: TokenUsage {
            completion: None,
            reasoning: Some(12),
        },
    };
    assert_eq!(
        unreported.to_string(),
        "LLM returned no answer after spending its whole token budget"
    );
}
