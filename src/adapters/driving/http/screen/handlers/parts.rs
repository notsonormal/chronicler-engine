//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use crate::adapters::driving::http::games::handlers::{render_games_panel, render_header};
use crate::adapters::driving::http::layout::handlers::{
    render_autoplay_controls, render_send_control, render_status_display,
};
use crate::adapters::driving::http::prompt_presets::handlers::render_prompt_presets_panel;
use crate::adapters::driving::http::rewrite::handlers::render_rewrite_panel;
use crate::adapters::driving::http::settings::handlers::render_settings_panel;
use crate::adapters::driving::http::worlds::handlers::render_worlds_panel;
use crate::adapters::driving::http::AppState;
use crate::domain::model::game::GameId;
use crate::error::Result;

pub struct ScreenView {
    pub game: Option<GameId>,
    pub games_page: u64,
    /// The Message of the Rewrite panel. The screen handler refuses a request for the
    /// panel that names none.
    pub rewrite_message: Option<u64>,
}

pub type PartRenderer = fn(&AppState, &ScreenView) -> Result<String>;

/// In the order of the shell. A part has one name and one renderer, so a name with no
/// renderer cannot exist.
pub const SCREEN_PARTS: [(&str, PartRenderer); 14] = [
    ("header", render_header_part as PartRenderer),
    ("failure-banner", render_failure_banner_part as PartRenderer),
    ("story-log", render_story_log_part as PartRenderer),
    ("visual-sidebar", render_visual_sidebar_part as PartRenderer),
    (
        REWRITE_PANEL_PART,
        render_rewrite_panel_part as PartRenderer,
    ),
    ("options-dock", render_options_dock_part as PartRenderer),
    ("send-control", render_send_control_part as PartRenderer),
    (
        "autoplay-controls",
        render_autoplay_controls_part as PartRenderer,
    ),
    ("status-display", render_status_display_part as PartRenderer),
    ("settings", render_settings_part as PartRenderer),
    ("prompt-presets", render_prompt_presets_part as PartRenderer),
    ("worlds", render_worlds_part as PartRenderer),
    ("games", render_games_part as PartRenderer),
    ("llm-messages", render_llm_messages_part as PartRenderer),
];

pub fn screen_part_names() -> impl Iterator<Item = &'static str> {
    SCREEN_PARTS.iter().map(|(name, _)| *name)
}

fn render_header_part(state: &AppState, view: &ScreenView) -> Result<String> {
    render_header(state, view.game)
}

fn render_failure_banner_part(state: &AppState, _view: &ScreenView) -> Result<String> {
    state.render_failure_banner()
}

fn render_story_log_part(state: &AppState, view: &ScreenView) -> Result<String> {
    view.game.map_or_else(
        || Ok(String::new()),
        |game_id| state.render_story_log(game_id),
    )
}

fn render_visual_sidebar_part(state: &AppState, view: &ScreenView) -> Result<String> {
    view.game.map_or_else(
        || Ok(String::new()),
        |game_id| state.render_visual_sidebar(game_id),
    )
}

pub const REWRITE_PANEL_PART: &str = "rewrite-panel";

fn render_rewrite_panel_part(state: &AppState, view: &ScreenView) -> Result<String> {
    match (view.game, view.rewrite_message) {
        (Some(game_id), Some(message)) => render_rewrite_panel(state, game_id, message),
        _ => Ok(String::new()),
    }
}

fn render_options_dock_part(state: &AppState, view: &ScreenView) -> Result<String> {
    view.game.map_or_else(
        || Ok(String::new()),
        |game_id| state.render_options_dock(game_id),
    )
}

fn render_send_control_part(state: &AppState, view: &ScreenView) -> Result<String> {
    Ok(render_send_control(state, view.game))
}

fn render_autoplay_controls_part(state: &AppState, view: &ScreenView) -> Result<String> {
    Ok(render_autoplay_controls(state, view.game))
}

fn render_status_display_part(state: &AppState, view: &ScreenView) -> Result<String> {
    Ok(render_status_display(state, view.game))
}

fn render_settings_part(state: &AppState, _view: &ScreenView) -> Result<String> {
    render_settings_panel(state)
}

fn render_prompt_presets_part(state: &AppState, _view: &ScreenView) -> Result<String> {
    render_prompt_presets_panel(state)
}

fn render_worlds_part(state: &AppState, _view: &ScreenView) -> Result<String> {
    render_worlds_panel(state)
}

fn render_games_part(state: &AppState, view: &ScreenView) -> Result<String> {
    render_games_panel(state, view.game, view.games_page)
}

fn render_llm_messages_part(state: &AppState, _view: &ScreenView) -> Result<String> {
    state.render_llm_messages()
}
