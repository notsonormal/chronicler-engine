//! [DOC: docs/diataxis/reference/architecture_system.md]

pub(crate) mod added_rooms;
pub mod card_validation;
pub mod game_name;
pub mod game_rules;
pub(crate) mod name_uniqueness;
mod nudge_rules;
mod objective_rules;
pub mod opening;
pub mod scenario_defaults;
pub mod settings_defaults;
pub mod world_defaults;
pub mod xml;

pub(crate) use name_uniqueness::{name_is_available, sort_by_name_then_key};

#[cfg(test)]
mod added_rooms_tests;
#[cfg(test)]
mod card_validation_tests;
#[cfg(test)]
mod game_rules_tests;
#[cfg(test)]
mod nudge_rules_tests;
#[cfg(test)]
mod objective_rules_tests;
#[cfg(test)]
mod opening_tests;
