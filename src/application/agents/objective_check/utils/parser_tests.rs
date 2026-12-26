use crate::application::agents::objective_check::utils::parser::read_objective_check;
use crate::application::ports::llm_provider::{LlmAnswer, NonEmptyText};
use crate::domain::model::objective::CompletedObjective;
use crate::error::{EngineError, LlmFailure};

fn answer(text: &str) -> LlmAnswer {
    LlmAnswer {
        text: NonEmptyText::new(text.to_string()).expect("non-empty text"),
        stopped_at_limit: false,
        raw_response_json: "{}".to_string(),
        backend_name: "Mock".to_string(),
        model_name: "mock".to_string(),
    }
}

fn asked() -> Vec<String> {
    vec!["free_cassie".to_string(), "find_car".to_string()]
}

#[test]
fn valid_list_reads_done_entries_with_quotes_and_skips_false() {
    let raw = r#"[
        {"key": "free_cassie", "done": true, "quote": "Cassie ran out the side door."},
        {"key": "find_car", "done": false, "quote": null}
    ]"#;
    let parsed = read_objective_check(&answer(raw), &asked()).expect("valid list");
    assert_eq!(
        parsed.done,
        vec![CompletedObjective {
            key: "free_cassie".to_string(),
            quote: Some("Cassie ran out the side door.".to_string()),
        }]
    );
}

#[test]
fn fenced_list_with_missing_or_blank_quote_still_counts_as_done() {
    let raw = "Sure:\n```json\n[\n\
        {\"key\": \"free_cassie\", \"done\": true},\n\
        {\"key\": \"find_car\", \"done\": true, \"quote\": \"   \"}\n\
    ]\n```";
    let parsed = read_objective_check(&answer(raw), &asked()).expect("valid fenced list");
    assert_eq!(
        parsed.done,
        vec![
            CompletedObjective::without_quote("free_cassie"),
            CompletedObjective::without_quote("find_car"),
        ]
    );
}

#[test]
fn non_boolean_done_values_do_not_count_as_done() {
    let raw = r#"[
        {"key": "free_cassie", "done": "true", "quote": "Nope."},
        {"key": "find_car", "done": 1, "quote": "Also nope."}
    ]"#;
    let parsed = read_objective_check(&answer(raw), &asked()).expect("valid array");
    assert!(parsed.done.is_empty());
}

#[test]
fn text_only_answer_is_refused() {
    let err = read_objective_check(&answer("Cassie seems free to me."), &asked())
        .expect_err("text only must be refused");
    assert!(matches!(
        err,
        EngineError::Llm(LlmFailure::ParseError { .. })
    ));
}

#[test]
fn cut_off_answer_is_refused_before_parsing() {
    let cut = LlmAnswer {
        stopped_at_limit: true,
        ..answer(r#"[{"key": "free_cassie", "done": true, "quote": "Cut."}]"#)
    };
    let err = read_objective_check(&cut, &asked()).expect_err("cut off answer must be refused");
    assert!(matches!(
        err,
        EngineError::Llm(LlmFailure::AnswerTooLong { .. })
    ));
}

#[test]
fn unknown_keys_and_duplicates_are_ignored() {
    let raw = r#"[
        {"key": "hallucinated", "done": true, "quote": "Nope."},
        {"key": "free_cassie", "done": true, "quote": "First quote."},
        {"key": "free_cassie", "done": true, "quote": "Second quote."}
    ]"#;
    let parsed = read_objective_check(&answer(raw), &asked()).expect("valid list");
    assert_eq!(
        parsed.done,
        vec![CompletedObjective {
            key: "free_cassie".to_string(),
            quote: Some("First quote.".to_string()),
        }]
    );
}
