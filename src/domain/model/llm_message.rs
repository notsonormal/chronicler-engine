//! [DOC: docs/diataxis/reference/narrative/narration_system.md]

use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};

use crate::domain::model::game::GameId;
use crate::domain::model::prompt_part::{PromptPart, PromptRole};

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
