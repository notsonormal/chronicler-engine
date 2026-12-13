//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::{
    body::Body,
    extract::{Form, State},
    response::{IntoResponse, Response},
};
use serde::Deserialize;

use crate::adapters::driving::http::utils::current_game::CurrentGame;
use crate::adapters::driving::http::utils::error::invalid_answer;
use crate::adapters::driving::http::utils::handler_helpers::{names_no_message, start_job};
use crate::adapters::driving::http::utils::response::ok;
use crate::adapters::driving::http::AppState;
use crate::domain::model::game::GameId;
use crate::domain::model::generation::JobRequest;

#[derive(Deserialize)]
pub struct RequestForm {
    #[serde(default)]
    message: Option<u64>,
    #[serde(default)]
    request: Option<String>,
}

#[derive(Deserialize)]
pub struct DraftForm {
    #[serde(default)]
    message: Option<u64>,
    #[serde(default)]
    draft: Option<u64>,
}

/// The first field that a `DraftForm` leaves out.
/// [TRIVIAL_ENUM]
enum MissingField {
    Message,
    Draft,
}

impl MissingField {
    fn answer(self) -> Response<Body> {
        match self {
            Self::Message => names_no_message(),
            Self::Draft => invalid_answer("The request names no Draft"),
        }
    }
}

impl DraftForm {
    fn named(self) -> std::result::Result<(u64, u64), MissingField> {
        let message = self.message.ok_or(MissingField::Message)?;
        let draft = self.draft.ok_or(MissingField::Draft)?;
        Ok((message, draft))
    }
}

/// A missing `request` is an empty one, which the engine refuses with its own line.
pub async fn rewrite_handler(
    State(state): State<AppState>,
    CurrentGame(game_id): CurrentGame,
    Form(form): Form<RequestForm>,
) -> Response<Body> {
    let request = Some(form.request.unwrap_or_default());
    start_draft_job(&state, game_id, form.message, request)
}

pub async fn new_draft_handler(
    State(state): State<AppState>,
    CurrentGame(game_id): CurrentGame,
    Form(form): Form<RequestForm>,
) -> Response<Body> {
    start_draft_job(&state, game_id, form.message, None)
}

/// `request` is `None` for another Draft of the last request.
fn start_draft_job(
    state: &AppState,
    game_id: GameId,
    message: Option<u64>,
    request: Option<String>,
) -> Response<Body> {
    match message {
        Some(message) => start_job(state, game_id, JobRequest::Rewrite { message, request }),
        None => names_no_message(),
    }
}

pub async fn show_draft_handler(
    State(state): State<AppState>,
    CurrentGame(game_id): CurrentGame,
    Form(form): Form<DraftForm>,
) -> Response<Body> {
    let (message, draft) = match form.named() {
        Ok(named) => named,
        Err(missing) => return missing.answer(),
    };
    match state.game_writer.show_draft(game_id, message, draft) {
        Ok(()) => ok(""),
        Err(not_accepted) => not_accepted.into_response(),
    }
}

pub async fn use_draft_handler(
    State(state): State<AppState>,
    CurrentGame(game_id): CurrentGame,
    Form(form): Form<DraftForm>,
) -> Response<Body> {
    match form.named() {
        Ok((message, draft)) => start_job(&state, game_id, JobRequest::UseDraft { message, draft }),
        Err(missing) => missing.answer(),
    }
}
