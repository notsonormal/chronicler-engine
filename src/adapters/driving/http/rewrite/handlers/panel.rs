//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;

use crate::adapters::driving::http::rewrite::templates::{RewritePanelTemplate, RewritePanelView};
use crate::adapters::driving::http::AppState;
use crate::application::errors::ApplicationError;
use crate::application::generation::gate::Busy;
use crate::domain::model::game::GameId;
use crate::error::EngineError;

pub fn render_rewrite_panel(
    state: &AppState,
    game: GameId,
    message: u64,
    busy: Option<&Busy>,
) -> Result<String, ApplicationError> {
    let panel = state
        .game_view_query
        .rewrite_panel_with_busy(game, message, busy)?;
    RewritePanelTemplate {
        view: panel.map(|panel| RewritePanelView::new(message, panel)),
    }
    .render()
    .map_err(|e| EngineError::Template(format!("Failed to render rewrite panel: {e}")).into())
}
