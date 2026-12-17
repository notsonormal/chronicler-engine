//! [DOC: docs/diataxis/reference/narrative/narration_system.md]

use std::sync::Arc;

use crate::application::generation::gate::GameWriter;
use crate::application::ports::llm_provider::{LlmCallFailure, LlmCallResult, LlmProvider};
use crate::application::prompting::sanitize::{sanitize_llm_output, sanitize_prompt};
use crate::domain::model::game::GameId;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_message::{CallKind, LlmMessage};
use crate::domain::model::prompt_part::PromptPart;
use crate::error::EngineError;

/// A dashboard change to the narrator or quantifier connection takes effect on the next call without a restart.
pub type ProviderResolver =
    Arc<dyn Fn() -> Result<Arc<dyn LlmProvider>, EngineError> + Send + Sync>;

pub type SaveLlmMessageFn = Arc<dyn Fn(&LlmMessage) -> Result<(), EngineError> + Send + Sync>;

const AGENT_CALL_TRIES: u32 = 2;

pub struct LlmCallRecorder {
    resolve: ProviderResolver,
    save_fn: SaveLlmMessageFn,
    game_writer: Option<GameWriter>,
}

impl std::fmt::Debug for LlmCallRecorder {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.debug_struct("LlmCallRecorder").finish_non_exhaustive()
    }
}

impl LlmCallRecorder {
    pub fn new(provider: Arc<dyn LlmProvider>, save_fn: SaveLlmMessageFn) -> Self {
        Self {
            resolve: Arc::new(move || Ok(Arc::clone(&provider))),
            save_fn,
            game_writer: None,
        }
    }

    pub fn with_resolver(resolve: ProviderResolver, save_fn: SaveLlmMessageFn) -> Self {
        Self {
            resolve,
            save_fn,
            game_writer: None,
        }
    }

    pub fn with_game_writer(mut self, game_writer: GameWriter) -> Self {
        self.game_writer = Some(game_writer);
        self
    }

    pub fn provider(&self) -> Result<Arc<dyn LlmProvider>, EngineError> {
        (self.resolve)()
    }

    pub fn provider_label(&self) -> String {
        match self.provider() {
            Ok(provider) => format!("{} {}", provider.name(), provider.model()),
            Err(e) => format!("<unresolved: {e}>"),
        }
    }

    pub fn complete(
        &self,
        agent_name: &str,
        call_kind: CallKind,
        prompt: &[PromptPart],
        settings: &CallSettings,
    ) -> Result<LlmCallResult, EngineError> {
        self.complete_judged(agent_name, call_kind, prompt, settings, |_| Ok(()))
            .map(|(result, ())| result)
    }

    pub fn complete_and_read<T>(
        &self,
        agent_name: &str,
        call_kind: CallKind,
        prompt: &[PromptPart],
        settings: &CallSettings,
        read: impl Fn(&LlmCallResult) -> Result<T, EngineError>,
    ) -> Result<T, EngineError> {
        let mut outcome = self.complete_judged(agent_name, call_kind, prompt, settings, &read);
        for attempt in 2..=AGENT_CALL_TRIES {
            let Err(error) = &outcome else { break };
            if !self.is_job_live(settings) {
                break;
            }
            tracing::warn!(
                "[LLM] {agent_name} try {} of {AGENT_CALL_TRIES} failed: {error}",
                attempt - 1
            );
            outcome = self.complete_judged(agent_name, call_kind, prompt, settings, &read);
        }
        outcome.map(|(_, value)| value)
    }

    pub fn complete_judged<T>(
        &self,
        agent_name: &str,
        call_kind: CallKind,
        prompt: &[PromptPart],
        settings: &CallSettings,
        judge: impl FnOnce(&LlmCallResult) -> Result<T, EngineError>,
    ) -> Result<(LlmCallResult, T), EngineError> {
        self.complete_judged_with(agent_name, call_kind, prompt, settings, judge, |_, _| {})
    }

    pub fn complete_judged_with<T>(
        &self,
        agent_name: &str,
        call_kind: CallKind,
        prompt: &[PromptPart],
        settings: &CallSettings,
        judge: impl FnOnce(&LlmCallResult) -> Result<T, EngineError>,
        annotate: impl FnOnce(&LlmCallResult, &mut LlmMessage),
    ) -> Result<(LlmCallResult, T), EngineError> {
        let provider = self.provider()?;
        let prompt = sanitize_prompt(prompt);
        let mut result = match provider.complete(agent_name, &prompt, settings) {
            Ok(result) => result,
            Err(LlmCallFailure {
                error,
                raw_request_json,
            }) => {
                let failure = Self::failed_message(
                    agent_name,
                    provider.name(),
                    provider.model(),
                    raw_request_json,
                    &error,
                    settings.game,
                    call_kind,
                );
                if let Err(save_error) = self.record_message(settings, || (*self.save_fn)(&failure))
                {
                    tracing::warn!(
                        "[LLM] failed to record the failed attempt for agent '{agent_name}': {save_error}"
                    );
                }
                return Err(error);
            }
        };

        result.text = sanitize_llm_output(&result.text);
        let verdict = judge(&result);

        let mut message = result.to_message(settings.game, call_kind);
        message.error_message = verdict.as_ref().err().map(Self::recorded_error_message);
        if verdict.is_ok() {
            annotate(&result, &mut message);
        }
        let mut saved = false;
        if let Err(save_error) = self.record_message(settings, || {
            saved = true;
            (*self.save_fn)(&message)
        }) {
            if let Err(verdict_error) = verdict {
                tracing::warn!(
                    "[LLM] failed to record the failed attempt for agent '{agent_name}': {save_error}"
                );
                return Err(verdict_error);
            }
            return Err(save_error);
        }
        if saved && verdict.is_ok() && !message.unprompted_entries.is_empty() {
            let entries: Vec<&str> = message
                .unprompted_entries
                .iter()
                .map(|entry| entry.key.as_str())
                .collect();
            tracing::info!(
                game = ?settings.game,
                call_kind = call_kind.as_str(),
                count = message.unprompted_entries.len(),
                entries = ?entries,
                "Narration named unprompted keyed entries"
            );
        }

        verdict.map(|value| (result, value))
    }

    fn is_job_live(&self, settings: &CallSettings) -> bool {
        match (&self.game_writer, settings.game, settings.job) {
            (Some(writer), Some(game), Some(job_id)) => writer.is_job_live(game, job_id),
            _ => true,
        }
    }

    fn record_message(
        &self,
        settings: &CallSettings,
        save: impl FnOnce() -> Result<(), EngineError>,
    ) -> Result<(), EngineError> {
        match (&self.game_writer, settings.game, settings.job) {
            (Some(writer), Some(game), Some(job_id)) => {
                writer.record_if_job_live(game, job_id, save)
            }
            _ => save(),
        }
    }

    fn failed_message(
        agent_name: &str,
        backend_name: &str,
        model_name: &str,
        raw_request_json: String,
        error: &EngineError,
        game: Option<GameId>,
        call_kind: CallKind,
    ) -> LlmMessage {
        let raw_response_json = error.raw_response_body().unwrap_or_default().to_string();
        LlmMessage {
            id: 0,
            agent_name: agent_name.to_string(),
            backend_name: backend_name.to_string(),
            model_name: model_name.to_string(),
            raw_request_json,
            raw_response_json,
            parsed_response: String::new(),
            error_message: Some(Self::recorded_error_message(error)),
            created_at: chrono::Utc::now(),
            game,
            call_kind: Some(call_kind),
            unprompted_entries: Vec::new(),
        }
    }

    fn recorded_error_message(error: &EngineError) -> String {
        match error {
            EngineError::Llm(failure) => format!("LLM Error: {failure}"),
            other => format!("LLM Error: {other}"),
        }
    }
}
