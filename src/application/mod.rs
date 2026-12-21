//! [DOC: docs/diataxis/reference/architecture_system.md]

pub mod action_check;
pub mod agents;
pub mod autoplay;
pub mod character_catalogue;
pub mod connection_test_service;
#[cfg(test)]
mod connection_test_service_tests;
pub mod debug;
pub mod errors;
pub mod games;
pub mod generation;
pub mod image_catalogue;
pub mod llm_recorder;
pub mod narration;
pub mod persona_catalogue;
pub mod pipeline;
pub mod portrait_upload;
pub mod ports;
pub mod prompt_preset_service;
pub mod prompting;
pub mod settings_service;
pub mod trigger_catalogue;
pub mod utils;
pub mod world_catalogue;

pub use debug::{DebugObjectiveState, DebugObjectiveView, DebugStateView};

#[cfg(test)]
mod llm_recorder_tests;

#[cfg(test)]
mod prompt_preset_service_tests;
