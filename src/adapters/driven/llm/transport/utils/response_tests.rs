use proptest::prelude::*;

use crate::adapters::driven::llm::transport::utils::response::{handle_response, parse_chat_response};
use crate::error::{EngineError, LlmFailure};

fn token_budget_spend(error: EngineError) -> (String, Option<u64>, Option<u64>) {
    match error {
        EngineError::Llm(LlmFailure::TokenBudgetSpent {
            raw_response,
            completion_tokens,
            reasoning_tokens,
        }) => (raw_response, completion_tokens, reasoning_tokens),
        other => panic!("expected TokenBudgetSpent, got: {other:?}"),
    }
}

#[test]
fn test_length_finish_reason_with_usage_but_no_reasoning_details() {
    let raw = r#"{
        "choices": [{"message": {"content": ""}, "finish_reason": "length"}],
        "usage": {"completion_tokens": 300}
    }"#;
    let (_, completion_tokens, reasoning_tokens) =
        token_budget_spend(parse_chat_response(raw, 1).unwrap_err());
    assert_eq!(completion_tokens, Some(300));
    assert_eq!(reasoning_tokens, None);
}

/// The body that `handle_response` keeps of a failed answer with this body.
fn kept_of_failed_answer(body: &str) -> String {
    let response = reqwest::blocking::Response::from(
        http::Response::builder()
            .status(500)
            .body(body.to_string())
            .expect("a response"),
    );
    let failure = handle_response(
        response,
        1,
        std::time::Instant::now(),
        "http://provider.test/chat",
        180,
        "{}",
    )
    .expect_err("a 500 answer fails");
    match failure {
        EngineError::Llm(LlmFailure::Http { status: 500, body }) => body,
        other => panic!("expected the HTTP failure, got {other:?}"),
    }
}

#[test]
fn test_a_failed_answer_of_exactly_500_bytes_stays_whole() {
    let body = "b".repeat(500);

    assert_eq!(kept_of_failed_answer(&body), body);
}

#[test]
fn test_a_failed_answer_of_501_bytes_is_cut() {
    let body = "c".repeat(501);

    assert_eq!(
        kept_of_failed_answer(&body),
        format!("{}...", "c".repeat(500))
    );
}

proptest! {
    #[test]
    fn prop_a_failed_answer_keeps_a_head_of_its_body_whatever_the_characters(
        body in "(a|é|日|🦀){0,400}",
    ) {
        let kept = kept_of_failed_answer(&body);

        if body.len() <= 500 {
            prop_assert_eq!(&kept, &body);
        } else {
            let head = kept.strip_suffix("...").expect("a cut body ends with the cut mark");
            prop_assert!(body.starts_with(head));
            prop_assert!(head.len() <= 500);
            prop_assert!(
                head.len() + body[head.len()..].chars().next().expect("a cut leaves text").len_utf8() > 500,
                "the head is the longest one that fits the limit"
            );
        }
    }
}
