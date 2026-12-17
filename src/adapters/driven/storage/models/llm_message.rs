//! [DOC: docs/diataxis/reference/storage.md]

use crate::adapters::driven::storage::utils::json_column::Json;
use crate::domain::model::lorebook::UnpromptedEntry;

pub struct DbLlmMessage {
    pub id: i64,
    pub agent_name: String,
    pub backend_name: String,
    pub model_name: String,
    pub raw_request_json: String,
    pub raw_response_json: String,
    pub parsed_response: String,
    pub error_message: Option<String>,
    pub created_at: String,
    pub game_id: Option<i64>,
    pub call_kind: Option<String>,
    pub unprompted_entries: Json<Vec<UnpromptedEntry>>,
}

impl DbLlmMessage {
    pub fn from_row(row: &rusqlite::Row<'_>) -> rusqlite::Result<Self> {
        Ok(DbLlmMessage {
            id: row.get(0)?,
            agent_name: row.get(1)?,
            backend_name: row.get(2)?,
            model_name: row.get(3)?,
            raw_request_json: row.get(4)?,
            raw_response_json: row.get(5)?,
            parsed_response: row.get(6)?,
            error_message: row.get(7)?,
            created_at: row.get(8)?,
            game_id: row.get(9)?,
            call_kind: row.get(10)?,
            unprompted_entries: row.get(11)?,
        })
    }
}
