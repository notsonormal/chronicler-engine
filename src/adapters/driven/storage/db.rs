//! [DOC: docs/diataxis/reference/storage.md]

use std::sync::{Arc, Mutex};
use std::time::Duration;

use rusqlite::Connection;

use crate::adapters::driven::storage::utils::run_migrations;
use crate::error::{DatabaseContext, EngineError};

const BUSY_TIMEOUT: Duration = Duration::from_millis(5000);

#[derive(Clone)]
pub struct DbPool {
    conn: Arc<Mutex<Connection>>,
}

impl DbPool {
    pub fn new(path: &str) -> Result<Self, crate::error::EngineError> {
        let conn = Connection::open(path).db_context("Failed to open DB")?;
        conn.busy_timeout(BUSY_TIMEOUT)
            .db_context("Failed to set the busy timeout")?;
        let journal_mode: String = conn
            .pragma_update_and_check(None, "journal_mode", "WAL", |row| row.get(0))
            .db_context("Failed to enable WAL mode")?;
        if !journal_mode.eq_ignore_ascii_case("wal") && !journal_mode.eq_ignore_ascii_case("memory")
        {
            return Err(EngineError::Config(format!(
                "database path {path}: SQLite reports {journal_mode} journal mode; the folder must support WAL"
            )));
        }
        run_migrations(&conn)?;
        conn.pragma_update(None, "foreign_keys", true)
            .db_context("Failed to enable foreign keys")?;
        Ok(Self {
            conn: Arc::new(Mutex::new(conn)),
        })
    }

    pub fn conn(&self) -> std::sync::MutexGuard<Connection> {
        match self.conn.lock() {
            Ok(guard) => guard,
            Err(poisoned) => poisoned.into_inner(),
        }
    }
}
