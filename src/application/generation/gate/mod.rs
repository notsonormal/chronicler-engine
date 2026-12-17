//! [DOC: docs/diataxis/reference/game_flow.md]
//!
//! `GameWriter` is the one public door. The lock of the busy state sits behind a private field
//! in `registry.rs`, so only that file reaches it.

mod busy;
mod game_writer;
mod holder;
mod job_writer;
mod refusal;
mod registry;

#[cfg(test)]
mod game_writer_tests;

pub use crate::domain::model::generation::PendingRow;
pub use busy::{Busy, BusySnapshot, JobProgress, ScreenSnapshot, Status};
pub use game_writer::GameWriter;
pub use holder::{AutoplayProgress, AutoplayRunId};
pub use job_writer::{JobWriter, NarratedText, SavedText};
pub use refusal::{AcceptedJob, AutoplayAccept, Decision, JobFailure, NotAccepted, OptionsResult};
