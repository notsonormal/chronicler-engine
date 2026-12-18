//! [DOC: docs/diataxis/reference/narrative/narration_system.md]

use std::sync::Arc;

use crate::domain::model::agent::Role;
use crate::domain::model::game::GameId;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_message::{CallKind, LlmMessage};
use crate::domain::model::prompt_part::PromptPart;
use crate::domain::model::settings::LlmConnection;
use crate::error::{EngineError, LlmFailure};

/// What a model call is for. The connection probe is no Role: it has no health, and its label
/// keeps its session cache apart from every Role's.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum CallPurpose {
    /// A call of the engine that Role health counts.
    Role(Role),
    /// The probe of `ConnectionTestService`, which no row of `llm_messages` records.
    ConnectionTest,
}

impl CallPurpose {
    /// The string that a provider sends as a session label and that `llm_messages.agent_name` stores.
    pub const fn label(self) -> &'static str {
        match self {
            Self::Role(role) => role.agent_name(),
            Self::ConnectionTest => "connection_test",
        }
    }
}

#[derive(Debug)]
pub struct LlmCallResult {
    /// Clean when the application reads it: the wiring wraps every transport in
    /// `ProviderWithWorkarounds`, which takes the chat-template markers of the model out.
    /// A transport gives it raw. `raw_response_json` keeps what the wire carried.
    pub text: String,
    pub stopped_at_limit: bool,
    pub raw_request_json: String,
    pub raw_response_json: String,
    pub backend_name: String,
    pub model_name: String,
    pub purpose: CallPurpose,
}

/// Text with more in it than white space.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct NonEmptyText(String);

impl NonEmptyText {
    pub fn new(text: String) -> Option<Self> {
        (!text.trim().is_empty()).then_some(Self(text))
    }

    pub fn into_string(self) -> String {
        self.0
    }
}

impl std::ops::Deref for NonEmptyText {
    type Target = str;

    fn deref(&self) -> &str {
        &self.0
    }
}

#[derive(Debug)]
pub struct LlmAnswer {
    pub text: NonEmptyText,
    pub stopped_at_limit: bool,
    pub raw_response_json: String,
    pub backend_name: String,
    pub model_name: String,
}

impl LlmAnswer {
    /// An Agent that reads a structured answer refuses a cut one whole, because the cut loses its end.
    pub fn refuse_if_cut_off(&self) -> Result<(), EngineError> {
        if self.stopped_at_limit {
            return Err(LlmFailure::AnswerTooLong {
                raw_response: self.raw_response_json.clone(),
            }
            .into());
        }
        Ok(())
    }

    pub fn refused(&self, expected_format: &'static str, reason: impl Into<String>) -> EngineError {
        LlmFailure::ParseError {
            raw_response: self.raw_response_json.clone(),
            expected_format,
            reason: reason.into(),
        }
        .into()
    }
}

#[derive(Debug)]
pub struct LlmCallFailure {
    pub error: EngineError,
    pub raw_request_json: String,
}

impl std::fmt::Display for LlmCallFailure {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        self.error.fmt(f)
    }
}

impl From<EngineError> for LlmCallFailure {
    fn from(error: EngineError) -> Self {
        Self {
            error,
            raw_request_json: String::new(),
        }
    }
}

impl LlmCallResult {
    /// Reads `text` as it is, already clean. An answer that is blank then is the failure
    /// `LlmFailure::EmptyResponse`, as an answer that is blank on the wire.
    pub fn into_answer(self) -> Result<LlmAnswer, EngineError> {
        let Some(text) = NonEmptyText::new(self.text) else {
            return Err(LlmFailure::EmptyResponse {
                raw_response: self.raw_response_json,
                finish_reason: None,
            }
            .into());
        };
        Ok(LlmAnswer {
            text,
            stopped_at_limit: self.stopped_at_limit,
            raw_response_json: self.raw_response_json,
            backend_name: self.backend_name,
            model_name: self.model_name,
        })
    }

    pub fn to_message(&self, game: Option<GameId>, call_kind: CallKind) -> LlmMessage {
        LlmMessage {
            id: 0,
            agent_name: self.purpose.label().to_string(),
            backend_name: self.backend_name.clone(),
            model_name: self.model_name.clone(),
            raw_request_json: self.raw_request_json.clone(),
            raw_response_json: self.raw_response_json.clone(),
            parsed_response: self.text.clone(),
            error_message: None,
            created_at: chrono::Utc::now(),
            game,
            call_kind: Some(call_kind),
            unprompted_entries: Vec::new(),
        }
    }
}

/// Builds a provider for the Connection that one call names. Nothing keeps a provider, so a
/// Connection edit needs no restart.
pub type ProviderFactory =
    Arc<dyn Fn(&LlmConnection) -> Result<Arc<dyn LlmProvider>, EngineError> + Send + Sync>;

pub trait LlmProvider: Send + Sync {
    fn model(&self) -> &str;
    fn name(&self) -> &str;

    fn complete(
        &self,
        purpose: CallPurpose,
        prompt: &[PromptPart],
        settings: &CallSettings,
    ) -> Result<LlmCallResult, LlmCallFailure>;
}
