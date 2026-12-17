//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

pub mod triggers;

pub use triggers::{
    create_trigger_handler, delete_trigger_handler, edit_trigger_form_handler,
    move_trigger_handler, new_trigger_form_handler, update_trigger_handler,
};
