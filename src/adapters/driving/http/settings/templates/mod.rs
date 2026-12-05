//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

pub mod settings;

pub use self::settings::{
    ConnectionFormTemplate, ConnectionTestDialogTemplate, ConnectionTestResultTemplate,
    SettingsTemplate, TextCheckCardTemplate,
};

#[cfg(test)]
mod settings_tests;
