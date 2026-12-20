//! [DOC: docs/diataxis/reference/narrative/agent_system.md]
pub mod agent;
pub(crate) mod utils;

pub use agent::OptionsGeneratorAgent;

#[cfg(test)]
mod agent_tests;
