//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::{
    body::Body,
    extract::{Form, State},
    response::{IntoResponse, Response},
};
use serde::{Deserialize, Serialize};

use crate::domain::model::generation::JobRequest;
use crate::application::pipeline::job::Job;
use crate::domain::model::action::Action;
use crate::domain::model::game::GameId;
use crate::domain::model::settings::TextCheckMode;
use crate::domain::model::template::TemplateVars;
use crate::adapters::driving::http::AppState;
use crate::adapters::driving::http::templates::TextCheckPreviewTemplate;

use crate::adapters::driving::http::utils::current_game::CurrentGame;
use crate::adapters::driving::http::utils::fragment::render_response;
use crate::adapters::driving::http::utils::response::ok;

#[derive(Deserialize, Serialize)]
pub struct ActionForm {
    pub command: String,
}

fn dispatch_action(state: &AppState, game_id: GameId, command: String) -> Response<Body> {
    let request = match Action::parse(&command) {
        Action::FreeAction(text) => JobRequest::Action(text),
        Action::Guide(guide) => JobRequest::Guide(guide),
        Action::Impersonate(direction) => JobRequest::Impersonate(direction),
        Action::Options(direction) => JobRequest::Options(direction),
    };
    match Job::start(&state.game_writer, state.job_deps.clone(), game_id, request) {
        Ok(()) => ok(""),
        Err(not_accepted) => not_accepted.into_response(),
    }
}

pub async fn action_handler(
    State(state): State<AppState>,
    CurrentGame(game_id): CurrentGame,
    Form(form): Form<ActionForm>,
) -> Response<Body> {
    let command = form.command.trim().to_string();
    dispatch_action(&state, game_id, command)
}

pub async fn action_check_handler(
    State(state): State<AppState>,
    CurrentGame(game_id): CurrentGame,
    Form(form): Form<ActionForm>,
) -> Response<Body> {
    let command = form.command.trim().to_string();

    if Action::parse(&command).is_engine_command() {
        return dispatch_action(&state, game_id, command);
    }

    let settings = match state.settings() {
        Ok(s) => s,
        Err(e) => {
            tracing::error!("Failed to read settings for text check: {e}");
            return dispatch_action(&state, game_id, command);
        }
    };

    let text_check = settings.text_check;
    if text_check.mode == TextCheckMode::Disabled {
        return dispatch_action(&state, game_id, command);
    }

    let game_names = match state.game_view_query.game_names(game_id) {
        Ok(names) => names,
        Err(e) => {
            tracing::error!("Failed to read the Game names for text check: {e}");
            Default::default()
        }
    };
    let command = TemplateVars::replace_user_placeholder(&command, &game_names.persona_name);
    let ignored_words = [text_check.ignored_words, game_names.ignored_names].concat();
    let result = state
        .text_checker
        .check(&command, text_check.mode, &ignored_words);

    match result {
        Some(check_result) => {
            render_response(&TextCheckPreviewTemplate::from_check_result(&check_result))
        }
        None => dispatch_action(&state, game_id, command),
    }
}
