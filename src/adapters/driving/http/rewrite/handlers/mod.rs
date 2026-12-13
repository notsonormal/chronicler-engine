//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

mod panel;
mod rewrite;

pub use panel::render_rewrite_panel;
pub use rewrite::{new_draft_handler, rewrite_handler, show_draft_handler, use_draft_handler};
