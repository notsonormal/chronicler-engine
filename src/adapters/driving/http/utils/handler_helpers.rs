//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::body::Body;
use axum::response::{IntoResponse, Response};
use uuid::Uuid;

use super::error::invalid_answer;
use super::response::ok;
use crate::adapters::driving::http::AppState;
use crate::application::pipeline::job::Job;
use crate::domain::model::game::GameId;
use crate::domain::model::generation::JobRequest;

/// An omitted id is an invalid answer, not a form rejection: the field is optional here.
#[derive(serde::Deserialize)]
pub struct LastMessageForm {
    #[serde(default)]
    message: Option<u64>,
}

impl LastMessageForm {
    pub fn named(self) -> Option<u64> {
        self.message
    }
}

pub fn names_no_message() -> Response<Body> {
    invalid_answer("The request names no Message")
}

pub fn start_job(state: &AppState, game_id: GameId, request: JobRequest) -> Response<Body> {
    match Job::start(&state.game_writer, state.job_deps.clone(), game_id, request) {
        Ok(()) => ok(""),
        Err(not_accepted) => not_accepted.into_response(),
    }
}

pub(crate) fn opt_string(value: &str) -> Option<String> {
    if value.is_empty() {
        None
    } else {
        Some(value.to_string())
    }
}

/// Storage-key ids: a bare wall-clock id collides when two entries are created
/// in the same millisecond, and the loser is silently overwritten (create →
/// duplicate is the exact flow the UI offers). The uuid-v4 suffix makes
/// same-millisecond creations distinct (residual ~2⁻³² per pair).
pub(crate) fn generate_storage_id(prefix: &str) -> String {
    let millis = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .unwrap_or_default()
        .as_millis();
    format!(
        "{prefix}-{millis}-{}",
        &Uuid::new_v4().simple().to_string()[..8]
    )
}
