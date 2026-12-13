//! [DOC: docs/diataxis/reference/storage.md]

pub(crate) mod plumbing;
pub(crate) mod records;

#[cfg(test)]
mod plumbing_tests;

pub(crate) use plumbing::{parse_datetime, run_migrations};
pub(crate) use records::{require_draft_of_game, require_message_of_game};
