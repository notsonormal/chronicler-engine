//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]
//! The memory entries: the written record of the Messages that left the history, and the newest Message they cover

use crate::domain::model::state::message_types::StoryRow;

/// The engine sets `from` and `to`, so the entries of one writer call cover its Messages
/// with no gap and no overlap.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MemoryEntry {
    pub from: u64,
    pub to: u64,
    pub time: String,
    pub place: String,
    pub took_part: Vec<String>,
    pub others: Vec<String>,
    pub what_happened: String,
}

/// Oldest first.
#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub struct MemoryEntries(Vec<MemoryEntry>);

impl MemoryEntries {
    pub fn new(entries: Vec<MemoryEntry>) -> Self {
        Self(entries)
    }

    pub fn none() -> &'static Self {
        static NONE: MemoryEntries = MemoryEntries(Vec::new());
        &NONE
    }

    pub fn entries(&self) -> &[MemoryEntry] {
        &self.0
    }

    pub fn last(&self) -> Option<&MemoryEntry> {
        self.0.last()
    }

    /// Ids only grow, so a delete of a newer Message leaves the mark true.
    pub fn covers_up_to(&self) -> Option<u64> {
        self.0.last().map(|entry| entry.to)
    }

    /// `dropped` must be in story order: `partition_point` is a binary search.
    pub fn first_uncovered(&self, dropped: &[StoryRow]) -> usize {
        match self.covers_up_to() {
            Some(covers_up_to) => dropped.partition_point(|row| row.id <= covers_up_to),
            None => 0,
        }
    }

    /// An entry written ahead of a cut covers Messages that may still be kept: showing it
    /// would repeat them and move the cached prompt prefix one turn early.
    pub fn shown_before(&self, first_kept: Option<u64>) -> Self {
        match first_kept {
            Some(first_kept) => Self(
                self.0
                    .iter()
                    .filter(|entry| entry.from < first_kept)
                    .cloned()
                    .collect(),
            ),
            None => self.clone(),
        }
    }

    pub fn with_written(&self, written: &[MemoryEntry]) -> Self {
        let mut entries = self.0.clone();
        entries.extend_from_slice(written);
        Self(entries)
    }
}
