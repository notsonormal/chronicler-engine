//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::{
    body::Body,
    extract::{Form, State},
    response::Response,
};
use serde::{Deserialize, Serialize};

use crate::adapters::driving::http::templates::TextCheckPreviewTemplate;
use crate::adapters::driving::http::AppState;
use crate::application::action_check::SendDecision;
use crate::domain::model::action::Action;

use crate::adapters::driving::http::utils::current_game::CurrentGame;
use crate::adapters::driving::http::utils::fragment::render_response;
use crate::adapters::driving::http::utils::handler_helpers::start_job;

#[derive(Deserialize, Serialize)]
pub struct ActionForm {
    pub command: String,
}

pub async fn action_handler(
    State(state): State<AppState>,
    CurrentGame(game_id): CurrentGame,
    Form(form): Form<ActionForm>,
) -> Response<Body> {
    let request = Action::parse(form.command.trim()).into();
    start_job(&state, game_id, request)
}

pub async fn action_check_handler(
    State(state): State<AppState>,
    CurrentGame(game_id): CurrentGame,
    Form(form): Form<ActionForm>,
) -> Response<Body> {
    match state.action_check.before_send(game_id, form.command.trim()) {
        SendDecision::Preview(check_result) => {
            render_response(&TextCheckPreviewTemplate::from_check_result(&check_result))
        }
        SendDecision::Send(request) => start_job(&state, game_id, request),
    }
}
