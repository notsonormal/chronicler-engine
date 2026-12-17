//! [DOC: docs/diataxis/reference/storage.md]

use chrono::{DateTime, Utc};

use crate::error::EngineError;
use crate::domain::model::game::GameId;
use crate::domain::model::llm_message::{CallKind, LlmMessage};
use crate::domain::model::lorebook::UnpromptedEntry;
use crate::adapters::driven::storage::models::llm_message::DbLlmMessage;

impl TryFrom<&DbLlmMessage> for LlmMessage {
    type Error = EngineError;

    fn try_from(db: &DbLlmMessage) -> Result<Self, Self::Error> {
        let created_at = DateTime::parse_from_rfc3339(&db.created_at)
            .map_err(|e| {
                EngineError::Parse(format!("Failed to parse llm_message created_at: {e}"))
            })?
            .with_timezone(&Utc);
        let call_kind = db.call_kind.as_deref().map(CallKind::parse).transpose()?;
        let unprompted_entries: Vec<UnpromptedEntry> = serde_json::from_str(&db.unprompted_entries)
            .map_err(|e| {
                EngineError::Parse(format!(
                    "Failed to parse llm_message unprompted_entries: {e}"
                ))
            })?;

        Ok(LlmMessage {
            id: db.id,
            agent_name: db.agent_name.clone(),
            backend_name: db.backend_name.clone(),
            model_name: db.model_name.clone(),
            raw_request_json: db.raw_request_json.clone(),
            raw_response_json: db.raw_response_json.clone(),
            parsed_response: db.parsed_response.clone(),
            error_message: db.error_message.clone(),
            created_at,
            game: db.game_id.map(|id| GameId(id as u64)),
            call_kind,
            unprompted_entries,
        })
    }
}

impl From<&LlmMessage> for DbLlmMessage {
    fn from(msg: &LlmMessage) -> Self {
        Self {
            id: msg.id,
            agent_name: msg.agent_name.clone(),
            backend_name: msg.backend_name.clone(),
            model_name: msg.model_name.clone(),
            raw_request_json: msg.raw_request_json.clone(),
            raw_response_json: msg.raw_response_json.clone(),
            parsed_response: msg.parsed_response.clone(),
            error_message: msg.error_message.clone(),
            created_at: msg.created_at.to_rfc3339(),
            game_id: msg.game.map(|game| game.0 as i64),
            call_kind: msg.call_kind.map(|kind| kind.as_str().to_string()),
            unprompted_entries: serde_json::to_string(&msg.unprompted_entries)
                .unwrap_or_else(|_| "[]".to_string()),
        }
    }
}
