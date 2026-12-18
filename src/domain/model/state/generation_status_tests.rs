use crate::domain::model::state::generation_status::{GenerationFailure, GenerationFailureKind};
use crate::domain::model::token_usage::TokenUsage;
use crate::error::{EngineError, LlmFailure};

fn kind_of(error: EngineError) -> GenerationFailureKind {
    GenerationFailure::from_engine_error(&error).kind
}

#[test]
fn test_network_failure_is_unreachable() {
    assert_eq!(
        kind_of(EngineError::Llm(LlmFailure::Network {
            url: "http://localhost:11434".to_string(),
            detail: "connection refused".to_string(),
        })),
        GenerationFailureKind::Unreachable
    );
}

#[test]
fn test_spent_token_budget_is_its_own_kind() {
    assert_eq!(
        kind_of(EngineError::Llm(LlmFailure::TokenBudgetSpent {
            raw_response: "{}".to_string(),
            usage: TokenUsage {
                completion: Some(2048),
                reasoning: Some(2041)
            },
        })),
        GenerationFailureKind::TokenBudgetSpent
    );
}

#[test]
fn test_an_answer_empty_on_the_wire_gives_the_empty_answer_line() {
    let failure =
        GenerationFailure::from_engine_error(&EngineError::Llm(LlmFailure::EmptyResponse {
            raw_response: "{}".to_string(),
            finish_reason: Some("stop".to_string()),
        }));
    assert_eq!(failure.kind, GenerationFailureKind::EmptyText);
    assert_eq!(failure.line(), "The language model gave an empty answer.");
}

#[test]
fn test_other_http_status_codes_map_to_unreachable() {
    let failure = GenerationFailure::from_engine_error(&EngineError::Llm(LlmFailure::Http {
        status: 500,
        body: "HTTP 500 error".to_string(),
    }));
    assert_eq!(failure.kind, GenerationFailureKind::Unreachable);
    assert_eq!(failure.line(), "The language model could not be reached.");
}
