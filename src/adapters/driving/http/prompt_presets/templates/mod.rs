//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

pub mod prompt_presets;

pub use self::prompt_presets::{PresetAddFormTemplate, PromptPresetsTemplate};

#[cfg(test)]
mod prompt_presets_tests;
