//! [DOC: docs/diataxis/reference/storage.md]

use crate::domain::model::map::MapDef;
use crate::adapters::driven::storage::utils::json_column::Json;

pub struct DbMap {
    pub id: i64,
    pub world_id: i64,
    pub map_data: Json<MapDef>,
    pub created_at: String,
    pub updated_at: String,
}

impl DbMap {
    pub fn from_row(row: &rusqlite::Row<'_>) -> rusqlite::Result<Self> {
        Ok(DbMap {
            id: row.get(0)?,
            world_id: row.get(1)?,
            map_data: row.get(2)?,
            created_at: row.get(3)?,
            updated_at: row.get(4)?,
        })
    }
}
