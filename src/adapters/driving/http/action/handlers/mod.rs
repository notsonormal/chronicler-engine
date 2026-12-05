//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

mod actions;

pub use actions::{action_check_handler, action_handler, ActionForm};

#[cfg(test)]
mod actions_tests;
