//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

pub mod action;
pub mod app_state;
pub mod autoplay;
pub mod bootstrap;
pub mod builders;
pub mod characters;
pub mod chat_window;
pub mod debug;
pub mod error;
pub mod games;
pub mod history;
pub mod images;
pub mod layout;
pub mod personas;
pub mod prompt_presets;
pub mod rewrite;
pub mod screen;
pub mod settings;
pub mod templates;
pub mod triggers;
pub mod utils;
pub mod view_models;
pub mod worlds;

pub use app_state::AppState;
pub use bootstrap::{run_server_with_config, ServerConfig};

#[cfg(test)]
mod templates_tests;
