//! [DOC: docs/diataxis/reference/game_flow.md]
//!
//! `GameWriter` opens every hold and makes every `JobWriter`.

mod accept_outcome;
mod busy;
mod game_writer;
mod holder;
mod job_writer;
mod registry;

#[cfg(test)]
mod game_writer_tests;

pub use crate::domain::model::generation::PendingRow;
pub use accept_outcome::{AcceptedJob, AutoplayAccept, Decision, NotAccepted};
pub use busy::{Busy, BusySnapshot, JobProgress, ScreenSnapshot, Status};
pub use game_writer::GameWriter;
pub use holder::{AutoplayProgress, AutoplayRunId};
pub use job_writer::{JobFailure, JobWriter, NarratedText, OptionsResult, SavedText};
