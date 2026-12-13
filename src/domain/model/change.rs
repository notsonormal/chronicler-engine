//! [DOC: docs/diataxis/reference/storage.md]

use serde::Serialize;

/// The answer of `GET /changes`. A client compares two snapshots by value.
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct RevisionSnapshot {
    /// One id for each server process: a restart changes it.
    pub server: String,
    /// One number for the whole engine. Every committed write and every busy-state
    /// change raises it.
    pub revision: u64,
}

impl RevisionSnapshot {
    /// `<server>:<revision>`: the stamp that a request answer carries and a client
    /// compares by value.
    pub fn stamp(&self) -> String {
        format!("{}:{}", self.server, self.revision)
    }
}
