use std::sync::Arc;

use crate::adapters::driven::llm::providers::MockBackend;
use crate::adapters::driven::storage::Storage;
use crate::application::generation::gate::GameWriter;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::ports::llm_provider::{
    CallPurpose, LlmCallFailure, LlmCallResult, LlmProvider, ProviderFactory,
};
use crate::domain::model::agent::Role;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::settings::LlmConnection;
use crate::domain::model::token_usage::TokenUsage;
use crate::error::{EngineError, LlmFailure, NarrationFailure};
use crate::test_support::env_guard::ApiKeyEnvGuard;
use crate::test_support::fixtures::{
    capture_info_logs, fixed_provider, make_noop_save_fn, seed_game_row, test_connection,
    test_new_game,
};
use crate::test_support::{make_test_recorder, make_test_recorder_with_storage, ScriptedModel};
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_message::{CallKind, LlmMessage, LlmMessagesFilter};
use crate::domain::model::lorebook::{UnpromptedEntry, UnpromptedEntryKind};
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
        _purpose: CallPurpose,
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
            Role::Narrator,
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
            usage: TokenUsage {
                completion: Some(2048),
                reasoning: Some(2041),
            },
        },
    });
    let storage = Arc::new(Storage::new_in_memory());
    let recorder = make_test_recorder_with_storage(provider, Arc::clone(&storage));

    recorder
        .complete(
            Role::Quantifier,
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
    let game = seed_game_row(&storage, &test_new_game("W", "w", "p", "G"));
    let recorder =
        make_test_recorder_with_storage(Arc::new(MockBackend::new()), Arc::clone(&storage));

    recorder
        .complete(
            Role::Narrator,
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
    let game = seed_game_row(&storage, &test_new_game("W", "w", "p", "G"));
    let provider = Arc::new(BodyFailureProvider {
        failure: || LlmFailure::TokenBudgetSpent {
            raw_response: SPENT_BODY.to_string(),
            usage: TokenUsage {
                completion: None,
                reasoning: None,
            },
        },
    });
    let recorder = make_test_recorder_with_storage(provider, Arc::clone(&storage));

    recorder
        .complete(
            Role::Quantifier,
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

#[test]
fn complete_and_read_skips_save_and_retry_when_job_is_not_live() {
    let storage = Arc::new(Storage::new_in_memory());
    let game = seed_game_row(&storage, &test_new_game("W", "w", "p", "Stopped"));
    let game_writer = GameWriter::new(Arc::clone(&storage));
    let model = Arc::new(
        ScriptedModel::new()
            .failed(Role::Quantifier)
            .after_narration("{\"characters_present\": []}")
            .optional(),
    );
    let save_storage = Arc::clone(&storage);
    let save_fn = Arc::new(move |msg: &LlmMessage| save_storage.save_llm_message(msg));
    let recorder = LlmCallRecorder::new(
        fixed_provider(Arc::clone(&model) as Arc<dyn LlmProvider>),
        save_fn,
    )
    .with_game_writer(game_writer);

    let err = recorder
        .complete_and_read(
            Role::Quantifier,
            CallKind::Quantifier,
            &PromptPart::system_and_user("system", "user"),
            &CallSettings {
                game: Some(game),
                job: Some(999),
                ..CallSettings::default()
            },
            |_| -> Result<(), EngineError> { Ok(()) },
        )
        .expect_err("attempt 1 fails without retrying a stopped Job");

    assert!(matches!(
        err,
        EngineError::Narration(NarrationFailure::Generation {
            stage: "scripted",
            reason: "configured_failure",
        })
    ));
    assert_eq!(
        model.calls().len(),
        1,
        "a non-live Job must not run a retry attempt"
    );
    assert!(
        storage
            .list_latest_llm_messages(LlmMessagesFilter::All, 10)
            .expect("list reads")
            .is_empty(),
        "a non-live Job must not record Role health or LLM messages"
    );
}

#[test]
fn complete_judged_with_records_unprompted_entries_and_emits_tracing_only_when_saved_and_valid() {
    let storage = Arc::new(Storage::new_in_memory());
    let game = seed_game_row(&storage, &test_new_game("W", "w", "p", "Log"));
    let recorder =
        make_test_recorder_with_storage(Arc::new(MockBackend::new()), Arc::clone(&storage));

    let logs = capture_info_logs(|| {
        recorder
            .complete_judged_with(
                Role::Narrator,
                CallKind::Narration,
                &PromptPart::system_and_user("system", "user"),
                &CallSettings {
                    game: Some(game),
                    ..CallSettings::default()
                },
                |_| Ok(()),
                |_, message| {
                    message.unprompted_entries.push(UnpromptedEntry {
                        kind: UnpromptedEntryKind::Lore,
                        key: "vault".to_string(),
                        name: "Obsidian Vault".to_string(),
                    });
                },
            )
            .expect("annotated narration succeeds");
    });

    let saved = newest_saved(&storage);
    assert_eq!(
        saved.unprompted_entries,
        vec![UnpromptedEntry {
            kind: UnpromptedEntryKind::Lore,
            key: "vault".to_string(),
            name: "Obsidian Vault".to_string(),
        }]
    );
    assert_eq!(saved.error_message, None);
    assert!(
        logs.contains("Narration named unprompted keyed entries") && logs.contains("vault"),
        "expected structured tracing event: {logs}"
    );

    let failed_logs = capture_info_logs(|| {
        let _ = recorder.complete_judged_with(
            Role::Narrator,
            CallKind::Narration,
            &PromptPart::system_and_user("system", "user"),
            &CallSettings {
                game: Some(game),
                ..CallSettings::default()
            },
            |_| Err::<(), EngineError>(EngineError::Parse("empty".to_string())),
            |_, message| {
                message.unprompted_entries.push(UnpromptedEntry {
                    kind: UnpromptedEntryKind::Lore,
                    key: "vault".to_string(),
                    name: "Obsidian Vault".to_string(),
                });
            },
        );
    });
    let failed = newest_saved(&storage);
    assert!(failed.unprompted_entries.is_empty());
    assert!(failed.error_message.is_some());
    assert!(!failed_logs.contains("Narration named unprompted keyed entries"));

    let stopped_storage = Arc::new(Storage::new_in_memory());
    let stopped_game = seed_game_row(&stopped_storage, &test_new_game("W", "w", "p", "Stopped"));
    let game_writer = GameWriter::new(Arc::clone(&stopped_storage));
    let save_storage = Arc::clone(&stopped_storage);
    let save_fn = Arc::new(move |msg: &LlmMessage| save_storage.save_llm_message(msg));
    let gated_recorder =
        LlmCallRecorder::new(fixed_provider(Arc::new(MockBackend::new())), save_fn)
            .with_game_writer(game_writer);
    let dropped_logs = capture_info_logs(|| {
        gated_recorder
            .complete_judged_with(
                Role::Narrator,
                CallKind::Narration,
                &PromptPart::system_and_user("system", "user"),
                &CallSettings {
                    game: Some(stopped_game),
                    job: Some(999),
                    ..CallSettings::default()
                },
                |_| Ok(()),
                |_, message| {
                    message.unprompted_entries.push(UnpromptedEntry {
                        kind: UnpromptedEntryKind::Character,
                        key: "katryn".to_string(),
                        name: "Katryn".to_string(),
                    });
                },
            )
            .expect("call itself succeeded before gated save skipped");
    });
    assert!(
        stopped_storage
            .list_latest_llm_messages(LlmMessagesFilter::All, 10)
            .expect("list reads")
            .is_empty()
    );
    assert!(!dropped_logs.contains("Narration named unprompted keyed entries"));
}

#[test]
fn every_role_is_recorded_under_the_name_that_role_health_reads() {
    for role in Role::ALL {
        let storage = Arc::new(Storage::new_in_memory());
        let recorder =
            make_test_recorder_with_storage(Arc::new(MockBackend::new()), Arc::clone(&storage));

        recorder
            .complete(
                role,
                CallKind::Narration,
                &PromptPart::system_and_user("system", "user"),
                &CallSettings::default(),
            )
            .expect("the call succeeds");

        assert_eq!(
            Role::from_agent_name(&newest_saved(&storage).agent_name),
            Some(role),
            "the row of a {role:?} call must be one that role health matches to that Role"
        );
    }
}

#[test]
fn the_connection_probe_label_is_no_role_name() {
    assert_eq!(
        Role::from_agent_name(CallPurpose::ConnectionTest.label()),
        None,
        "a probe under a Role's label would share that Role's provider session cache"
    );
}

#[test]
fn fixed_provider_succeeds_for_keyless_openrouter_connection_without_env_var() {
    let mut env_guard = ApiKeyEnvGuard::new();
    env_guard.remove("OPENROUTER_API_KEY");
    let connection = LlmConnection {
        api_key: None,
        ..test_connection("openrouter-keyless", LlmBackendType::OpenRouter)
    };
    let recorder = make_test_recorder(Arc::new(MockBackend::new()));

    let result = recorder
        .complete(
            Role::Narrator,
            CallKind::Narration,
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::new(connection, 64),
        )
        .expect("fixed_provider must succeed without OPENROUTER_API_KEY");

    assert!(!result.text.is_empty());
}

#[test]
fn provider_for_propagates_missing_api_key_from_factory() {
    let mut env_guard = ApiKeyEnvGuard::new();
    env_guard.remove("OPENROUTER_API_KEY");
    let connection = LlmConnection {
        name: "Keyless OpenRouter".to_string(),
        api_key: None,
        ..test_connection("openrouter-keyless", LlmBackendType::OpenRouter)
    };
    let factory: ProviderFactory = Arc::new(|conn: &LlmConnection| {
        conn.check_api_key_available()?;
        Ok(Arc::new(MockBackend::new()) as Arc<dyn LlmProvider>)
    });
    let recorder = LlmCallRecorder::new(factory, make_noop_save_fn());

    let error = recorder
        .complete(
            Role::Narrator,
            CallKind::Narration,
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::new(connection, 64),
        )
        .expect_err("a factory checking the API key must propagate MissingApiKey");

    assert!(
        matches!(
            error,
            EngineError::MissingApiKey {
                ref connection,
                env_var: Some(ref env_var),
                ..
            } if connection == "Keyless OpenRouter" && env_var == "OPENROUTER_API_KEY"
        ),
        "expected MissingApiKey for Keyless OpenRouter, got: {error:?}"
    );
}

#[test]
fn a_blank_answer_fails_before_its_reader_and_is_recorded_as_failed() {
    let storage = Arc::new(Storage::new_in_memory());
    let model = Arc::new(
        ScriptedModel::new()
            .reply(Role::StoryMemory, "<thought>nothing to write</thought>")
            .reply(Role::StoryMemory, "  \n"),
    );
    let recorder = make_test_recorder_with_storage(model, Arc::clone(&storage));
    let reads = std::cell::Cell::new(0);

    let error = recorder
        .complete_and_read(
            Role::StoryMemory,
            CallKind::StoryMemory,
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
            |_| -> Result<(), EngineError> {
                reads.set(reads.get() + 1);
                Ok(())
            },
        )
        .expect_err("an answer with no text is a failed call");

    assert!(
        matches!(error, EngineError::Llm(LlmFailure::EmptyResponse { .. })),
        "{error:?}"
    );
    assert_eq!(reads.get(), 0, "no reader sees an answer with no text");
    let rows = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .expect("list should not error");
    assert_eq!(rows.len(), 2, "each try leaves its own row");
    for row in rows {
        assert!(
            row.error_message
                .as_deref()
                .is_some_and(|message| message.contains("empty response")),
            "the row is a failure, so role health reads it: {:?}",
            row.error_message
        );
    }
}
