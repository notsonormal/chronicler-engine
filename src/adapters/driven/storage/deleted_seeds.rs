//! [DOC: docs/diataxis/reference/storage.md]

use chrono::Utc;
use rusqlite::Connection;

use crate::adapters::driven::storage::{Backend, Storage, StorageCall};
use crate::error::{DatabaseContext, EngineError};

/// Key of a deleted seed record. `Persona` covers both World Personas and free Personas because
/// Persona keys are unique across both.
/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum DeletedSeedKey<'a> {
    World(&'a str),
    Character {
        world_key: &'a str,
        character_key: &'a str,
    },
    Persona(&'a str),
}

impl<'a> DeletedSeedKey<'a> {
    fn parts(self) -> (&'static str, &'a str, &'a str) {
        match self {
            Self::World(key) => ("world", "", key),
            Self::Character {
                world_key,
                character_key,
            } => ("character", world_key, character_key),
            Self::Persona(key) => ("persona", "", key),
        }
    }

    pub(super) fn record_in(self, conn: &Connection) -> Result<(), EngineError> {
        let (kind, world_key, record_key) = self.parts();
        let now = Utc::now().to_rfc3339();
        conn.execute(
            "INSERT OR IGNORE INTO deleted_seeds (kind, world_key, record_key, deleted_at)
             VALUES (?1, ?2, ?3, ?4)",
            rusqlite::params![kind, world_key, record_key, now],
        )
        .db_context("Failed to record the deleted seed key")?;
        Ok(())
    }

    pub(super) fn is_recorded_in(self, conn: &Connection) -> Result<bool, EngineError> {
        let (kind, world_key, record_key) = self.parts();
        let exists: i64 = conn
            .query_row(
                "SELECT EXISTS(
                    SELECT 1 FROM deleted_seeds
                    WHERE kind = ?1 AND world_key = ?2 AND record_key = ?3
                )",
                rusqlite::params![kind, world_key, record_key],
                |row| row.get(0),
            )
            .db_context("Failed to check whether the seed key was deleted")?;
        Ok(exists != 0)
    }
}

impl Storage {
    pub fn record_deleted_seed(&self, key: DeletedSeedKey<'_>) -> Result<(), EngineError> {
        self.with_backend_mut(StorageCall::RecordDeletedSeed, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                key.record_in(&conn)
            }
        })
    }

    pub fn is_seed_deleted(&self, key: DeletedSeedKey<'_>) -> Result<bool, EngineError> {
        self.with_backend_mut(StorageCall::IsSeedDeleted, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                key.is_recorded_in(&conn)
            }
        })
    }
}
