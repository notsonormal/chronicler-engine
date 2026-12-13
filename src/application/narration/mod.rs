//! [DOC: docs/diataxis/reference/narrative/narration_system.md]

pub mod narrator;

pub use narrator::{NarrationValues, Narrated, Narrator, Writing};

#[cfg(test)]
mod narrator_tests;
