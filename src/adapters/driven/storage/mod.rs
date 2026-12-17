//! [DOC: docs/diataxis/reference/storage.md]

pub mod changes;
pub mod characters;
pub mod core;
pub mod db;
pub mod deleted_seeds;
pub mod docks;
pub mod games;
pub mod images;
pub mod llm_messages;
pub mod mappers;
pub mod models;
pub mod personas;
pub mod presets;
pub mod rewrite;
pub mod settings;
pub mod stories;
pub mod transaction;
pub mod utils;
pub mod worlds;
mod write_guard;

pub use core::*;
pub use deleted_seeds::DeletedSeedKey;
pub use transaction::{Tx, TxToken, TxWrite};

#[cfg(feature = "testing")]
pub use test_support::{CallPause, TestFailureHandle, TestOverride};

#[cfg(feature = "testing")]
mod test_support;

#[cfg(test)]
mod characters_tests;
#[cfg(test)]
mod db_tests;
#[cfg(test)]
mod rewrite_tests;
#[cfg(test)]
mod settings_tests;
