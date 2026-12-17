//! [DOC: docs/diataxis/reference/storage.md]

use crate::adapters::driven::storage::utils::json_column::Json;
use crate::adapters::driven::storage::{Storage, StorageCall};
use crate::domain::model::dock::DockRecord;
use crate::domain::model::game::GameId;
use crate::error::{DatabaseContext, EngineError};

pub struct DockReads<'a> {
    storage: &'a Storage,
}

impl Storage {
    pub fn docks(&self) -> DockReads<'_> {
        DockReads { storage: self }
    }
}

impl DockReads<'_> {
    pub fn get(&self, game: GameId) -> Result<Option<DockRecord>, EngineError> {
        self.storage.with_conn(StorageCall::DocksGet, |conn| {
            let row = match conn.query_row(
                "SELECT offered, notice FROM game_docks WHERE game_id = ?1",
                rusqlite::params![game.0 as i64],
                |row| Ok((row.get::<_, Json<_>>(0)?, row.get::<_, Option<Json<_>>>(1)?)),
            ) {
                Ok(row) => row,
                Err(rusqlite::Error::QueryReturnedNoRows) => return Ok(None),
                Err(other) => {
                    return Err(other).db_context("Failed to read the dock record");
                }
            };

            Ok(Some(DockRecord {
                offered: row.0.0,
                failure: row.1.map(|failure| failure.0),
            }))
        })
    }
}
