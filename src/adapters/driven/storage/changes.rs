//! [DOC: docs/diataxis/reference/storage.md]

use std::sync::{Mutex, MutexGuard};

use crate::domain::model::change::RevisionSnapshot;

/// A restart makes a new server id, so a client that holds an old revision sees the
/// restart and loads everything again.
pub struct ChangeRevision {
    server: String,
    revision: Mutex<u64>,
}

impl ChangeRevision {
    pub fn new() -> Self {
        Self {
            server: uuid::Uuid::new_v4().to_string(),
            revision: Mutex::new(0),
        }
    }

    pub fn snapshot(&self) -> RevisionSnapshot {
        RevisionSnapshot {
            server: self.server.clone(),
            revision: *self.revision(),
        }
    }

    pub fn bump(&self) {
        *self.revision() += 1;
    }

    fn revision(&self) -> MutexGuard<'_, u64> {
        self.revision.lock().unwrap_or_else(|e| e.into_inner())
    }
}

impl Default for ChangeRevision {
    fn default() -> Self {
        Self::new()
    }
}
