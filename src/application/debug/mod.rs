//! [DOC: docs/diataxis/reference/frontend/http_routes.md]

pub mod dto;
#[cfg(test)]
mod dto_tests;

pub use dto::{DebugObjectiveState, DebugObjectiveView, DebugStateView, DebugStatus};
