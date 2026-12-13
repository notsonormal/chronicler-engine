//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

pub mod answer_words;
pub mod current_game;
pub mod data_files;
pub mod error;
pub mod fragment;
pub mod handler_helpers;
pub mod request_layers;
pub mod response;
pub mod template_helpers;
pub mod view_mappers;
pub mod view_models;

#[cfg(test)]
mod current_game_tests;

#[cfg(test)]
mod fragment_tests;

#[cfg(test)]
mod handler_helpers_tests;

#[cfg(test)]
mod view_models_tests;
