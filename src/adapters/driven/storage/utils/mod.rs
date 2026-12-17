//! [DOC: docs/diataxis/reference/storage.md]

pub(crate) mod built_in_default_seeds;
pub(crate) mod interactive_fiction_impersonate_migration;
pub(crate) mod json_column;
pub(crate) mod options_mode_split_migration;
pub(crate) mod plumbing;
pub(crate) mod records;
pub(crate) mod refresh_quantifier_default_migration;
pub(crate) mod refresh_system_default_presets_migration;
pub(crate) mod swipe_shape_and_triggers_migration;

#[cfg(test)]
mod interactive_fiction_impersonate_migration_tests;
#[cfg(test)]
mod options_mode_split_migration_tests;
#[cfg(test)]
mod plumbing_tests;
#[cfg(test)]
mod refresh_quantifier_default_migration_tests;
#[cfg(test)]
mod refresh_system_default_presets_migration_tests;

pub(crate) use plumbing::{parse_datetime, run_migrations};
pub(crate) use records::{require_draft_of_game, require_message_of_game};
