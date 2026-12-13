use std::sync::Arc;

use crate::adapters::driven::llm::providers::MockBackend;
use crate::adapters::driven::storage::Storage;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::ports::llm_provider::{LlmCallFailure, LlmCallResult, LlmProvider};
use crate::error::{EngineError, LlmFailure};
use crate::test_support::fixtures::{seed_game_row, test_new_game};
use crate::test_support::make_test_recorder_with_storage;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_message::{CallKind, LlmMessagesFilter};
use crate::domain::model::prompt_part::PromptPart;

struct BodyFailureProvider {
    failure: fn() -> LlmFailure,
}

impl LlmProvider for BodyFailureProvider {
    fn model(&self) -> &str {
        "deepseek-v4-flash"
    }

    fn name(&self) -> &str {
        "OpenRouter"
    }

    fn complete(
        &self,
        _agent_name: &str,
        _prompt: &[PromptPart],
        _settings: &CallSettings,
    ) -> Result<LlmCallResult, LlmCallFailure> {
        Err(EngineError::Llm((self.failure)()).into())
    }
}

const SPENT_BODY: &str = r#"{"choices":[{"message":{"content":null},"finish_reason":"length"}]}"#;

const _: fn() = || {
    fn assert<T: Send + Sync>() {}
    assert::<LlmCallRecorder>();
};

#[test]
fn complete_happy_path_calls_provider_and_persists_llm_message() {
    let provider = Arc::new(MockBackend::new());
    let storage = Arc::new(Storage::new_in_memory());
    let recorder = make_test_recorder_with_storage(provider, Arc::clone(&storage));

    let result = recorder
        .complete(
            "narrator",
            CallKind::Narration,
            &PromptPart::system_and_user("system prompt", "user prompt"),
            &CallSettings::default(),
        )
        .expect("complete should succeed");

    assert!(!result.text.is_empty());

    let saved = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .expect("list should not error")
        .pop()
        .expect("message should be saved");

    assert_eq!(saved.agent_name, "narrator");
    assert_eq!(saved.call_kind, Some(CallKind::Narration));
    assert_eq!(saved.backend_name, "Mock");
    assert_eq!(saved.model_name, "mock");
    assert_eq!(
        saved.sent_parts(),
        PromptPart::system_and_user("system prompt", "user prompt"),
        "the payload holds the messages that were sent"
    );
}

#[test]
fn complete_records_a_spent_token_budget_for_role_health() {
    let provider = Arc::new(BodyFailureProvider {
        failure: || LlmFailure::TokenBudgetSpent {
            raw_response: SPENT_BODY.to_string(),
            completion_tokens: Some(2048),
            reasoning_tokens: Some(2041),
        },
    });
    let storage = Arc::new(Storage::new_in_memory());
    let recorder = make_test_recorder_with_storage(provider, Arc::clone(&storage));

    recorder
        .complete(
            "quantifier",
            CallKind::Quantifier,
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .expect_err("a spent budget with no content is a failure");

    let saved = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .expect("list should not error")
        .pop()
        .expect("a failed attempt must be recorded");

    assert_eq!(saved.call_kind, Some(CallKind::Quantifier));
    assert_eq!(saved.raw_response_json, SPENT_BODY);
    assert_eq!(
        saved.error_message.as_deref(),
        Some(
            "LLM Error: LLM returned no answer after spending its whole token budget (2048 completion tokens, 2041 of them reasoning)"
        ),
        "role health and the banner read this column"
    );
}

fn newest_saved(storage: &Storage) -> crate::domain::model::llm_message::LlmMessage {
    storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 1)
        .expect("list should not error")
        .pop()
        .expect("the attempt must be recorded")
}

#[test]
fn complete_records_the_game_of_the_call() {
    let storage = Arc::new(Storage::new_in_memory());
    let game = seed_game_row(&storage, &test_new_game("W", "w", "p", "P", "G"));
    let recorder =
        make_test_recorder_with_storage(Arc::new(MockBackend::new()), Arc::clone(&storage));

    recorder
        .complete(
            "narrator",
            CallKind::Rewrite,
            &PromptPart::system_and_user("system", "user"),
            &CallSettings {
                game: Some(game),
                ..CallSettings::default()
            },
        )
        .expect("complete should succeed");

    let saved = newest_saved(&storage);
    assert_eq!(saved.game, Some(game));
    assert_eq!(saved.call_kind, Some(CallKind::Rewrite));
}

#[test]
fn complete_records_the_game_of_a_failed_call() {
    let storage = Arc::new(Storage::new_in_memory());
    let game = seed_game_row(&storage, &test_new_game("W", "w", "p", "P", "G"));
    let provider = Arc::new(BodyFailureProvider {
        failure: || LlmFailure::TokenBudgetSpent {
            raw_response: SPENT_BODY.to_string(),
            completion_tokens: None,
            reasoning_tokens: None,
        },
    });
    let recorder = make_test_recorder_with_storage(provider, Arc::clone(&storage));

    recorder
        .complete(
            "quantifier",
            CallKind::Quantifier,
            &PromptPart::system_and_user("system", "user"),
            &CallSettings {
                game: Some(game),
                ..CallSettings::default()
            },
        )
        .expect_err("the provider fails");

    let saved = newest_saved(&storage);
    assert_eq!(saved.game, Some(game));
    assert_eq!(saved.call_kind, Some(CallKind::Quantifier));
}
