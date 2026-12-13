//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

pub mod assembler;
pub mod builders;
pub mod prompt_merge;
pub mod sanitize;
pub mod token_budget;
pub mod types;

pub use assembler::{AssembledPrompt, PromptAssembler, PromptContext, ReservedCut};
pub use types::{CharacterContext, RewriteBlock};

#[cfg(test)]
mod assembler_tests;
#[cfg(test)]
mod sanitize_tests;
#[cfg(test)]
mod token_budget_tests;
