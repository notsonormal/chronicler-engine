//! [DOC: docs/diataxis/reference/narrative/narration_system.md]
//! LLM call orchestrator - owns the LLM message save + postprocessing

use std::sync::Arc;

use crate::application::ports::llm_provider::{LlmCallFailure, LlmCallResult, LlmProvider};
use crate::application::prompting::sanitize::sanitize_llm_output;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_message::LlmMessage;
use crate::domain::model::prompt_part::PromptPart;
use crate::error::EngineError;

/// Resolves the provider for one call, so a dashboard change to the narrator or
/// quantifier connection takes effect on the next call without a restart.
pub type ProviderResolver =
    Arc<dyn Fn() -> Result<Arc<dyn LlmProvider>, EngineError> + Send + Sync>;

pub type SaveLlmMessageFn = Arc<dyn Fn(&LlmMessage) -> Result<(), EngineError> + Send + Sync>;

/// An Agent call gets one more try with the same prompt; a third rarely helps and
/// holds the Game longer.
const AGENT_CALL_TRIES: u32 = 2;

pub struct LlmCallRecorder {
    resolve: ProviderResolver,
    save_fn: SaveLlmMessageFn,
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
        }
    }

    /// The production constructor: `resolve` runs inside `complete`, so a
    /// dangling connection id surfaces as a call error.
    pub fn with_resolver(resolve: ProviderResolver, save_fn: SaveLlmMessageFn) -> Self {
        Self { resolve, save_fn }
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
        prompt: &[PromptPart],
        settings: &CallSettings,
    ) -> Result<LlmCallResult, EngineError> {
        self.complete_checked(agent_name, prompt, settings, |_| Ok(()))
    }

    /// `check` judges the sanitized answer before the save. An answer it refuses is
    /// recorded as a failed call, so the role health shows the failure.
    pub fn complete_checked(
        &self,
        agent_name: &str,
        prompt: &[PromptPart],
        settings: &CallSettings,
        check: impl FnOnce(&LlmCallResult) -> Result<(), EngineError>,
    ) -> Result<LlmCallResult, EngineError> {
        self.complete_judged(agent_name, prompt, settings, check)
            .map(|(result, ())| result)
    }

    pub fn complete_read_tried_twice<T>(
        &self,
        agent_name: &str,
        prompt: &[PromptPart],
        settings: &CallSettings,
        read: impl Fn(&LlmCallResult) -> Result<T, EngineError>,
    ) -> Result<T, EngineError> {
        let mut outcome = self.complete_read(agent_name, prompt, settings, &read);
        for attempt in 2..=AGENT_CALL_TRIES {
            let Err(error) = &outcome else { break };
            tracing::warn!(
                "[LLM] {agent_name} try {} of {AGENT_CALL_TRIES} failed: {error}",
                attempt - 1
            );
            outcome = self.complete_read(agent_name, prompt, settings, &read);
        }
        outcome
    }

    fn complete_read<T>(
        &self,
        agent_name: &str,
        prompt: &[PromptPart],
        settings: &CallSettings,
        read: impl FnOnce(&LlmCallResult) -> Result<T, EngineError>,
    ) -> Result<T, EngineError> {
        self.complete_judged(agent_name, prompt, settings, read)
            .map(|(_, value)| value)
    }

    fn complete_judged<T>(
        &self,
        agent_name: &str,
        prompt: &[PromptPart],
        settings: &CallSettings,
        judge: impl FnOnce(&LlmCallResult) -> Result<T, EngineError>,
    ) -> Result<(LlmCallResult, T), EngineError> {
        let provider = self.provider()?;
        let mut result = match provider.complete(agent_name, prompt, settings) {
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
                );
                if let Err(save_error) = (*self.save_fn)(&failure) {
                    tracing::warn!(
                        "[LLM] failed to record the failed attempt for agent '{agent_name}': {save_error}"
                    );
                }
                return Err(error);
            }
        };

        result.text = sanitize_llm_output(&result.text);
        let verdict = judge(&result);

        let mut message = result.to_message();
        message.error_message = verdict.as_ref().err().map(EngineError::llm_error_string);
        (*self.save_fn)(&message)?;

        verdict.map(|value| (result, value))
    }

    fn failed_message(
        agent_name: &str,
        backend_name: &str,
        model_name: &str,
        raw_request_json: String,
        error: &EngineError,
    ) -> LlmMessage {
        let raw_response_json = error.raw_response_body().unwrap_or_default().to_string();
        LlmMessage {
            id: 0,
            agent_name: agent_name.to_string(),
            backend_name: backend_name.to_string(),
            model_name: model_name.to_string(),
            system_prompt: String::new(),
            user_prompt: String::new(),
            raw_request_json,
            raw_response_json,
            parsed_response: String::new(),
            error_message: Some(error.llm_error_string()),
            created_at: chrono::Utc::now(),
        }
    }
}
