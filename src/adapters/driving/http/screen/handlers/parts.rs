//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use crate::adapters::driving::http::games::handlers::{render_games_panel, render_header};
use crate::adapters::driving::http::layout::handlers::{
    autoplay_controls_answer, autoplay_start_control_answer, more_actions_control_answer,
    render_status_display, send_control_answer,
};
use crate::adapters::driving::http::prompt_presets::handlers::render_prompt_presets_panel;
use crate::adapters::driving::http::rewrite::handlers::render_rewrite_panel;
use crate::adapters::driving::http::settings::handlers::render_settings_panel;
use crate::adapters::driving::http::worlds::handlers::render_worlds_panel;
use crate::adapters::driving::http::worlds::selection::WorldsSelection;
use crate::adapters::driving::http::AppState;
use crate::application::errors::ApplicationError;
use crate::application::generation::gate::{BusySnapshot, Status};
use crate::domain::model::game::{Game, GameId};
use crate::domain::model::llm_message::LlmMessagesFilter;
use crate::domain::model::state::generation_status::GenerationFailure;

pub struct ScreenView {
    pub game: Option<GameId>,
    pub active_game: Option<Result<Option<Game>, ApplicationError>>,
    pub busy: BusySnapshot,
    pub status: Result<Status, GenerationFailure>,
    pub games_page: u64,
    pub rewrite_message: Option<u64>,
    pub llm_messages_filter: Option<LlmMessagesFilter>,
    pub worlds_selection: Option<WorldsSelection>,
}

pub type PartRenderer = fn(&AppState, &ScreenView) -> Result<String, String>;

pub const SCREEN_PARTS: [(&str, PartRenderer); 16] = [
    ("header", render_header_part as PartRenderer),
    ("failure-banner", render_failure_banner_part as PartRenderer),
    ("story-log", render_story_log_part as PartRenderer),
    ("visual-sidebar", render_visual_sidebar_part as PartRenderer),
    (
        REWRITE_PANEL_PART,
        render_rewrite_panel_part as PartRenderer,
    ),
    ("options-dock", render_options_dock_part as PartRenderer),
    (
        "more-actions-control",
        render_more_actions_control_part as PartRenderer,
    ),
    (
        "autoplay-start-control",
        render_autoplay_start_control_part as PartRenderer,
    ),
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

fn render_header_part(_state: &AppState, view: &ScreenView) -> Result<String, String> {
    render_header(view.game, view.active_game.as_ref()).map_err(|e| e.to_string())
}

fn render_failure_banner_part(state: &AppState, _view: &ScreenView) -> Result<String, String> {
    state.render_failure_banner().map_err(|e| e.to_string())
}

fn render_story_log_part(state: &AppState, view: &ScreenView) -> Result<String, String> {
    view.game.map_or_else(
        || Ok(String::new()),
        |game_id| {
            state
                .render_story_log(game_id, view.busy.of(Some(game_id)))
                .map_err(|e| e.to_string())
        },
    )
}

fn render_visual_sidebar_part(state: &AppState, view: &ScreenView) -> Result<String, String> {
    view.game.map_or_else(
        || Ok(String::new()),
        |game_id| {
            state
                .render_visual_sidebar(game_id)
                .map_err(|e| e.to_string())
        },
    )
}

pub const REWRITE_PANEL_PART: &str = "rewrite-panel";

fn render_rewrite_panel_part(state: &AppState, view: &ScreenView) -> Result<String, String> {
    match (view.game, view.rewrite_message) {
        (Some(game_id), Some(message)) => {
            render_rewrite_panel(state, game_id, message, view.busy.of(Some(game_id)))
                .map_err(|e| e.to_string())
        }
        _ => Ok(String::new()),
    }
}

fn render_options_dock_part(state: &AppState, view: &ScreenView) -> Result<String, String> {
    view.game.map_or_else(
        || Ok(String::new()),
        |game_id| {
            state
                .render_options_dock(game_id, view.busy.is_send_locked(Some(game_id)))
                .map_err(|e| e.to_string())
        },
    )
}

fn render_more_actions_control_part(
    _state: &AppState,
    view: &ScreenView,
) -> Result<String, String> {
    Ok(more_actions_control_answer(view.busy.of(view.game)))
}

fn render_autoplay_start_control_part(
    _state: &AppState,
    view: &ScreenView,
) -> Result<String, String> {
    Ok(autoplay_start_control_answer(view.busy.of(view.game)))
}

fn render_send_control_part(_state: &AppState, view: &ScreenView) -> Result<String, String> {
    Ok(send_control_answer(view.busy.of(view.game)))
}

fn render_autoplay_controls_part(_state: &AppState, view: &ScreenView) -> Result<String, String> {
    Ok(autoplay_controls_answer(view.busy.of(view.game)))
}

fn render_status_display_part(_state: &AppState, view: &ScreenView) -> Result<String, String> {
    Ok(render_status_display(&view.status))
}

fn render_settings_part(state: &AppState, _view: &ScreenView) -> Result<String, String> {
    render_settings_panel(state).map_err(|e| e.to_string())
}

fn render_prompt_presets_part(state: &AppState, view: &ScreenView) -> Result<String, String> {
    render_prompt_presets_panel(state, view.active_game.as_ref())
}

fn render_worlds_part(state: &AppState, view: &ScreenView) -> Result<String, String> {
    render_worlds_panel(state, view.worlds_selection.as_ref()).map_err(|e| e.to_string())
}

fn render_games_part(state: &AppState, view: &ScreenView) -> Result<String, String> {
    render_games_panel(
        state,
        view.game,
        view.active_game.as_ref(),
        view.games_page,
        &view.busy,
    )
}

fn render_llm_messages_part(state: &AppState, view: &ScreenView) -> Result<String, String> {
    state
        .render_llm_messages(view.game, view.llm_messages_filter)
        .map_err(|e| e.to_string())
}
