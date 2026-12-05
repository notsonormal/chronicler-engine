//! [DOC: docs/diataxis/reference/narrative/agent_system.md]
pub mod agent;
pub mod parser;
pub mod prompt;

pub use agent::StoryMemoryWriter;

#[cfg(test)]
mod agent_tests;
