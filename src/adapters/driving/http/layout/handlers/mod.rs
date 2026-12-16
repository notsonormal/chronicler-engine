//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

mod action_controls;
mod endpoints;

pub use action_controls::{
    autoplay_controls_answer, autoplay_start_control_answer, more_actions_control_answer,
    send_control_answer,
};

pub use endpoints::{
    busy_answer, changes_handler, failure_answer, idle_answer, llm_message_record_fragment,
    render_status_display, reset_busy_handler,
};
