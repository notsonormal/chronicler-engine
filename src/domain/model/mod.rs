//! [DOC: docs/diataxis/reference/architecture_system.md]

pub mod action;
pub mod agent;
pub mod card_change;
pub mod change;
pub mod character;
pub mod dock;
pub mod game;
pub mod generation;
pub mod generation_parameters;
pub mod history_cut;
pub mod llm_backend;
pub mod llm_message;
pub mod lorebook;
pub mod map;
pub mod memory_entry;
pub mod message;
pub mod objective;
pub mod prompt_part;
pub mod prompt_preset;
pub mod quantifier;
pub mod rewrite;
pub mod saved_games_page;
pub mod scenario;
pub mod settings;
pub mod state;
pub mod stored_image;
pub mod story_window;
pub mod tail;
pub mod template;
pub mod token_usage;
pub mod trigger;
pub mod utils;
pub mod world;

#[cfg(test)]
mod action_tests;
#[cfg(test)]
mod agent_tests;
#[cfg(test)]
mod card_change_tests;
#[cfg(test)]
mod character_tests;
#[cfg(test)]
mod generation_parameters_tests;
#[cfg(test)]
mod generation_tests;
#[cfg(test)]
mod history_cut_tests;
#[cfg(test)]
mod llm_backend_tests;
#[cfg(test)]
mod lorebook_tests;
#[cfg(test)]
mod map_tests;
#[cfg(test)]
mod memory_entry_tests;
#[cfg(test)]
mod message_tests;
#[cfg(test)]
mod prompt_preset_tests;
#[cfg(test)]
mod rewrite_tests;
#[cfg(test)]
mod scenario_tests;
#[cfg(test)]
mod settings_tests;
#[cfg(test)]
mod tail_tests;
#[cfg(test)]
mod template_tests;
#[cfg(test)]
mod trigger_tests;
#[cfg(test)]
mod world_tests;
