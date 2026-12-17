//! [DOC: docs/diataxis/reference/storage.md]

use crate::domain::model::state::message_types::{MessageKind, MessageType};
use crate::adapters::driven::storage::utils::json_column::Json;

pub struct DbMessage {
    pub id: i64,
    pub game_id: i64,
    pub message_type: Json<MessageType>,
    pub kind: Json<MessageKind>,
    pub timestamp: String,
    pub active_swipe_index: i64,
}

impl DbMessage {
    pub fn from_row(row: &rusqlite::Row<'_>) -> rusqlite::Result<Self> {
        Ok(DbMessage {
            id: row.get(0)?,
            game_id: row.get(1)?,
            message_type: row.get(2)?,
            kind: row.get(3)?,
            timestamp: row.get(4)?,
            active_swipe_index: row.get(5)?,
        })
    }
}
