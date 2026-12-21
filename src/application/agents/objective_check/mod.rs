//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

pub mod agent;
pub mod utils;

pub use agent::ObjectiveCheckRunnerAgent;
pub use utils::prompt::{askable_objectives, build_objective_check_question};

#[cfg(test)]
mod agent_tests;
