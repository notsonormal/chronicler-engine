//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;

use crate::adapters::driving::http::rewrite::templates::{RewritePanelTemplate, RewritePanelView};
use crate::adapters::driving::http::AppState;
use crate::application::errors::ApplicationError;
use crate::domain::model::game::GameId;
use crate::error::{EngineError, Result};

/// The panel of `message` in `game`, or the gone line when the story no longer holds it.
pub fn render_rewrite_panel(state: &AppState, game: GameId, message: u64) -> Result<String> {
    let panel = state
        .game_view_query
        .rewrite_panel(game, message)
        .map_err(ApplicationError::into_engine_error)?;
    RewritePanelTemplate {
        view: panel.map(|panel| RewritePanelView::new(message, panel)),
    }
    .render()
    .map_err(|e| EngineError::Template(format!("Failed to render rewrite panel: {e}")))
}
