//! [DOC: docs/diataxis/reference/game_flow.md]

use serde::{Deserialize, Serialize};

use crate::domain::model::agent::Kind;
use crate::error::{EngineError, LlmFailure, NarrationFailure};

#[derive(Debug, Default, Clone, PartialEq, Serialize, Deserialize)]
pub enum GenerationStatus {
    /// No Job holds the Game, and no run.
    #[default]
    Idle,
    /// A Job or an Autoplay run holds the Game; the Job's `Step` names the sub-stage.
    Busy,
    /// Generation failed; the payload classifies the failure.
    Failed(GenerationFailure),
}

impl GenerationFailureKind {
    /// Clamped to two lines in a 300px column; any remedy named here must be actionable in the dashboard.
    pub fn line(self, named: &str) -> String {
        let named = named.trim_end_matches('.');
        match self {
            Self::Unreachable => "The language model could not be reached.".to_string(),
            Self::AuthRefused => "The API key was refused. Check it in Settings.".to_string(),
            Self::NoCredit => "The provider reports no credit left.".to_string(),
            Self::RateLimited => "Too many requests. Wait a moment and try again.".to_string(),
            Self::PromptTooLong => "The story was too long for the language model.".to_string(),
            Self::UnreadableAnswer => "The language model's answer could not be read.".to_string(),
            Self::TokenBudgetSpent => {
                "Reasoning used the budget. Lower the reasoning effort.".to_string()
            }
            Self::EmptyText => "The language model gave an empty answer.".to_string(),
            Self::SaveFailed => "The new text could not be saved.".to_string(),
            Self::InvalidRoom => format!("The room {named} is not on the map."),
            Self::MissingData => {
                format!("The data for this request is missing: {named}.")
            }
            Self::Contradiction => {
                "The text was saved, but the game state could not be updated.".to_string()
            }
            Self::EventNarrationFailed => "The event narration failed.".to_string(),
            Self::MissingApiKey => format!("No key: {named}."),
            Self::Other => "The engine failed with an internal error.".to_string(),
        }
    }
}

macro_rules! failure_kinds {
    ($($(#[$doc:meta])* $variant:ident),+ $(,)?) => {
        #[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
        pub enum GenerationFailureKind {
            $($(#[$doc])* $variant),+
        }

        impl GenerationFailureKind {
            pub const ALL: &'static [Self] = &[$(Self::$variant),+];
        }
    };
}

failure_kinds! {
    /// No answer arrived: a timeout, a transport failure, or an unclassified non-2xx response.
    Unreachable,
    /// The provider refused the API key (`401` or `403`).
    AuthRefused,
    /// The provider reported no credit left (`402`).
    NoCredit,
    /// The provider rejected the call for too many requests (`429`).
    RateLimited,
    /// The assembled prompt exceeded the active connection's context budget.
    PromptTooLong,
    /// An answer arrived but could not be used: unparseable, empty, or rejected
    /// by narration post-processing.
    UnreadableAnswer,
    /// The model spent its whole output budget before writing an answer.
    TokenBudgetSpent,
    /// The new text could not be saved.
    SaveFailed,
    /// The room the request ran in is gone from the map.
    InvalidRoom,
    /// A request needed a record the engine cannot read.
    MissingData,
    /// The model answered, and the answer was empty or only whitespace.
    EmptyText,
    /// The text was saved, and the game state could not be updated: the game rules
    /// refused it, or the write of the update failed.
    Contradiction,
    /// The event Narration of a Trigger failed; the raw text holds the failure
    /// under it.
    EventNarrationFailed,
    /// The Connection of the call needs an API key and has none.
    MissingApiKey,
    /// Anything the other kinds do not name.
    Other,
}

/// One list of records gives the variants, `ALL` and the names, so a new record cannot
/// miss one of them.
macro_rules! records {
    ($($variant:ident => $name:literal),+ $(,)?) => {
        /// [TRIVIAL_ENUM]
        #[derive(Debug, Clone, Copy, PartialEq, Eq)]
        pub enum Record {
            $($variant),+
        }

        impl Record {
            pub const ALL: &'static [Self] = &[$(Self::$variant),+];

            pub fn name(self) -> &'static str {
                match self {
                    $(Self::$variant => $name),+
                }
            }
        }
    };
}

records! {
    Game => "the game",
    Persona => "the persona",
    Story => "the story",
    Message => "the message",
    StartState => "the start state",
    SavedState => "the saved state",
    CurrentState => "the current state",
    World => "the world",
    Settings => "the settings",
    Preset => "the preset",
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct GenerationFailure {
    pub kind: GenerationFailureKind,
    #[serde(default)]
    pub named: String,
    pub raw: String,
}

impl GenerationFailure {
    pub fn new(kind: GenerationFailureKind, raw: impl Into<String>) -> Self {
        Self {
            kind,
            named: String::new(),
            raw: raw.into(),
        }
    }

    pub fn invalid_room(room: impl Into<String>) -> Self {
        let room = room.into();
        Self {
            kind: GenerationFailureKind::InvalidRoom,
            raw: room.clone(),
            named: room,
        }
    }

    pub fn missing(record: Record) -> Self {
        Self {
            kind: GenerationFailureKind::MissingData,
            named: record.name().to_string(),
            raw: record.name().to_string(),
        }
    }

    pub fn unreadable(record: Record, error: &EngineError) -> Self {
        Self {
            raw: error.to_string(),
            ..Self::missing(record)
        }
    }

    pub fn save_failed(error: &EngineError) -> Self {
        Self::new(GenerationFailureKind::SaveFailed, error.to_string())
    }

    pub fn contradiction(raw: impl Into<String>) -> Self {
        Self::new(GenerationFailureKind::Contradiction, raw)
    }

    pub fn of_generation(self, kind: Kind) -> Self {
        match kind {
            Kind::Event => Self::new(GenerationFailureKind::EventNarrationFailed, self.line()),
            _ => self,
        }
    }

    pub fn line(&self) -> String {
        self.kind.line(&self.named)
    }

    /// Model-call and prompt-assembly errors only: a read or a write names its own
    /// line where it fails.
    pub fn from_engine_error(error: &EngineError) -> Self {
        if let EngineError::MissingApiKey {
            connection,
            env_var,
            detail,
        } = error
        {
            let named = match env_var {
                Some(var) => format!("{connection} (export {var})"),
                None => format!("{connection} (set in Settings)"),
            };
            return Self {
                kind: GenerationFailureKind::MissingApiKey,
                named,
                raw: detail.clone(),
            };
        }
        let kind = match error {
            EngineError::Llm(LlmFailure::Http {
                status: 401 | 403, ..
            }) => GenerationFailureKind::AuthRefused,
            EngineError::Llm(LlmFailure::Http { status: 402, .. }) => {
                GenerationFailureKind::NoCredit
            }
            EngineError::Llm(LlmFailure::Http { status: 429, .. }) => {
                GenerationFailureKind::RateLimited
            }
            EngineError::Llm(
                LlmFailure::Timeout | LlmFailure::Network { .. } | LlmFailure::Http { .. },
            ) => GenerationFailureKind::Unreachable,
            EngineError::ContextOverflow { .. }
            | EngineError::Narration(NarrationFailure::PromptBuild { .. }) => {
                GenerationFailureKind::PromptTooLong
            }
            EngineError::Llm(LlmFailure::ParseError { .. } | LlmFailure::EmptyResponse { .. })
            | EngineError::Narration(NarrationFailure::Generation { .. }) => {
                GenerationFailureKind::UnreadableAnswer
            }
            EngineError::Llm(LlmFailure::TokenBudgetSpent { .. }) => {
                GenerationFailureKind::TokenBudgetSpent
            }
            _ => GenerationFailureKind::Other,
        };
        Self::new(kind, error.to_string())
    }
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub enum Step {
    /// Narrator LLM writing the Narration.
    Narrating,
    /// The story memory writer writing the memory entries of the Messages that leave,
    /// before the narrator call.
    WritingStoryMemory,
    /// The write ahead: the story memory writer writing the memory entries of the next
    /// planned history cut, after the Job saved its text.
    WritingAhead,
    /// Quantifier LLM evaluating which Characters are present, and movement.
    Quantifying,
    /// Event-generation LLM producing derived side effects.
    GeneratingEvent,
    /// Options LLM producing the Options to pick from.
    Options,
    /// The narrator writing a Draft of the last Message.
    WritingDraft,
}
