#![allow(dead_code)]

pub mod browser;
pub mod convergence;
pub mod fake_model;
pub mod html;
pub mod htmx_settle;
pub mod screen;
pub mod screen_part_table;
pub mod server;
pub mod settings_guard;
pub mod stub_request_layers;
pub mod stub_server;
pub mod wait;

#[allow(unused_imports)]
pub use browser::*;
#[allow(unused_imports)]
pub use convergence::*;
#[allow(unused_imports)]
pub use fake_model::*;
#[allow(unused_imports)]
pub use html::*;
#[allow(unused_imports)]
pub use screen::*;
#[allow(unused_imports)]
pub use server::*;
#[allow(unused_imports)]
pub use htmx_settle::*;
#[allow(unused_imports)]
pub use stub_server::*;
#[allow(unused_imports)]
pub use wait::*;
#[allow(unused_imports)]
pub use chronicler_engine::test_support::{make_test_recorder, make_test_recorder_with_storage};

pub const TEST_WORLD: &str = "test";
pub const TEST_PERSONA: &str = "test_player";
/// The test World and the test Persona live here, out of `data/`, so a normal run never seeds them.
pub const TEST_SEED_DIR: &str = "tests/data";
pub const CONFIG_PATH: &str = "tests/test_config.json";

/// Duplicated from the templates on purpose, so a test fails when the sentence changes.
pub const RESET_CONFIRMATION: &str = "Reset this Game? The story so far is deleted, and the story starts again from the opening. The Display name and the Game settings are kept.";
