//! [DOC: docs/diataxis/reference/storage.md]

use crate::domain::model::message::Maker;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::adapters::driven::storage::utils::json_column::Json;

pub struct DbSwipe {
    pub id: i64,
    pub message_id: i64,
    pub swipe_index: i64,
    pub text: String,
    pub event_header: Option<String>,
    pub impersonated: i64,
    pub guide_text: Option<String>,
    pub impersonate_direction: Option<String>,
    pub state: Json<SwipeState>,
    pub maker: Json<Maker>,
}

impl DbSwipe {
    pub fn from_row(row: &rusqlite::Row<'_>) -> rusqlite::Result<Self> {
        Ok(DbSwipe {
            id: row.get(0)?,
            message_id: row.get(1)?,
            swipe_index: row.get(2)?,
            text: row.get(3)?,
            event_header: row.get(4)?,
            impersonated: row.get(5)?,
            guide_text: row.get(6)?,
            impersonate_direction: row.get(7)?,
            state: row.get(8)?,
            maker: row.get(9)?,
        })
    }
}
