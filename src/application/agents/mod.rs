//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

pub mod memory;
pub mod objective_check;
pub mod options;
pub mod quantifier;
pub mod room_context;
pub mod runner;
pub mod trait_def;
pub(crate) mod utils;

pub use runner::AgentRunner;
pub use trait_def::{AfterNarrationAgent, BeforeNarrationAgent, EndOfJobAgent, ObjectiveCheckAgent};

#[cfg(test)]
mod runner_tests;
