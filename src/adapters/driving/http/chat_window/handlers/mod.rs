//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

pub mod chat_window;
pub mod room;

pub use self::chat_window::{
    index_handler, reset_handler, retrigger_handler, retry_handler, switch_swipe_handler,
};
pub use self::room::{room_form_handler, set_room_handler};

#[cfg(test)]
mod chat_window_tests;
