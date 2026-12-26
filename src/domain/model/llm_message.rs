//! [DOC: docs/diataxis/reference/narrative/narration_system.md]

use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};

use crate::domain::model::agent::Kind;
use crate::domain::model::game::GameId;
use crate::domain::model::lorebook::UnpromptedEntry;
use crate::domain::model::prompt_part::{PromptPart, PromptRole};
use crate::error::EngineError;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum CallKind {
    /// A Narration of a player Action or a Retry of one.
    Narration,
    /// An Impersonate Input written as the Persona.
    Impersonate,
    /// An event Narration of a fired Trigger.
    Event,
    /// A Quantifier check of Characters present and movement.
    Quantifier,
    /// An Objective check reading the narrator's story for ended Objectives.
    ObjectiveCheck,
    /// An Options generation call.
    Options,
    /// A story memory writer call.
    StoryMemory,
    /// A Rewrite Draft generation call.
    Rewrite,
}

impl CallKind {
    pub const fn as_str(self) -> &'static str {
        match self {
            Self::Narration => "narration",
            Self::Impersonate => "impersonate",
            Self::Event => "event",
            Self::Quantifier => "quantifier",
            Self::ObjectiveCheck => "objective_check",
            Self::Options => "options",
            Self::StoryMemory => "story_memory",
            Self::Rewrite => "rewrite",
        }
    }

    pub const fn label(self) -> &'static str {
        match self {
            Self::Narration => "Narration",
            Self::Impersonate => "Impersonate",
            Self::Event => "Event",
            Self::Quantifier => "Quantifier",
            Self::ObjectiveCheck => "Objective check",
            Self::Options => "Options",
            Self::StoryMemory => "Story memory",
            Self::Rewrite => "Rewrite",
        }
    }

    pub fn parse(value: &str) -> Result<Self, EngineError> {
        match value {
            "narration" => Ok(Self::Narration),
            "impersonate" => Ok(Self::Impersonate),
            "event" => Ok(Self::Event),
            "quantifier" => Ok(Self::Quantifier),
            "objective_check" => Ok(Self::ObjectiveCheck),
            "options" => Ok(Self::Options),
            "story_memory" => Ok(Self::StoryMemory),
            "rewrite" => Ok(Self::Rewrite),
            other => Err(EngineError::Parse(format!("Unknown call kind: {other}"))),
        }
    }
}

impl From<Kind> for CallKind {
    fn from(kind: Kind) -> Self {
        match kind {
            Kind::Narration => Self::Narration,
            Kind::Impersonate => Self::Impersonate,
            Kind::Event => Self::Event,
            Kind::Draft => Self::Rewrite,
        }
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum LlmMessagesFilter {
    /// Every retained row across all Games, including rows with no Game.
    All,
    /// Only rows recorded for this Game.
    Game(GameId),
}

impl LlmMessagesFilter {
    pub fn resolve(
        requested: Option<Self>,
        active_game: Option<GameId>,
        knows_game: impl FnOnce(GameId) -> bool,
    ) -> Self {
        let default = active_game.map_or(Self::All, Self::Game);
        match requested {
            Some(Self::All) => Self::All,
            Some(Self::Game(id)) if knows_game(id) => Self::Game(id),
            Some(Self::Game(_)) | None => default,
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct LlmMessage {
    pub id: i64,
    pub agent_name: String,
    pub backend_name: String,
    pub model_name: String,
    pub raw_request_json: String,
    pub raw_response_json: String,
    pub parsed_response: String,
    pub error_message: Option<String>,
    pub created_at: DateTime<Utc>,
    /// `None` for a call made outside a Game, for a call that ended after its Game was
    /// deleted, and for a row older than the Game column.
    pub game: Option<GameId>,
    /// `None` for a row saved before the call kind column existed.
    pub call_kind: Option<CallKind>,
    /// Keyed entries named by a completed Narration or Event that were absent from its prompt.
    #[serde(default)]
    pub unprompted_entries: Vec<UnpromptedEntry>,
}

impl LlmMessage {
    pub fn sent_parts(&self) -> Vec<PromptPart> {
        serde_json::from_str::<serde_json::Value>(&self.raw_request_json)
            .ok()
            .and_then(|payload| payload.get("messages")?.as_array().cloned())
            .map(|messages| {
                messages
                    .iter()
                    .filter_map(|message| {
                        Some(PromptPart {
                            role: PromptRole::from_wire_name(message.get("role")?.as_str()?)?,
                            text: message.get("content")?.as_str()?.to_string(),
                        })
                    })
                    .collect()
            })
            .unwrap_or_default()
    }
}
