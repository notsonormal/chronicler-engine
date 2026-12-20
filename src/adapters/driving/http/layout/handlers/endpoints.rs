//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::body::Body;
use axum::{
    extract::{Path, State},
    response::{Html, IntoResponse, Response},
    Json,
};

use crate::adapters::driving::http::utils::current_game::CurrentGame;
use crate::adapters::driving::http::utils::error::{
    answer_for_error, error_disclosure, not_found_answer, raw_error_detail,
};
use crate::adapters::driving::http::utils::response::{html_escape, ok};
use crate::adapters::driving::http::AppState;
use crate::application::errors::MissingRecord;
use crate::application::generation::gate::{Busy, Status};
use crate::domain::model::change::RevisionSnapshot;
use crate::domain::model::state::generation_status::{GenerationFailure, Step};

pub async fn llm_message_record_fragment(
    State(state): State<AppState>,
    Path(id): Path<i64>,
) -> Response<Body> {
    match state.render_llm_message_record(id) {
        Ok(Some(html)) => Html(html).into_response(),
        Ok(None) => not_found_answer(MissingRecord::LlmMessage),
        Err(e) => answer_for_error(e, None),
    }
}

pub async fn changes_handler(State(state): State<AppState>) -> Json<RevisionSnapshot> {
    Json(state.game_view_query.revision_snapshot())
}

pub fn render_status_display(status: &Result<Status, GenerationFailure>) -> String {
    match status {
        Ok(Status::Busy(busy)) => busy_answer(busy),
        Ok(Status::Failed(failure)) => failure_answer(failure),
        Ok(Status::Idle) => idle_answer(),
        Err(failure) => failure_answer(failure),
    }
}

pub fn idle_answer() -> String {
    status_element("idle", "ready", "Ready")
}

fn status_element(state: &str, class: &str, label: &str) -> String {
    format!(
        "<span class=\"status {class}\" data-status=\"{state}\">{}</span>",
        html_escape(label)
    )
}

fn step_label(step: &Step) -> &'static str {
    match step {
        Step::Narrating => "Generating narration…",
        Step::WritingImpersonateInput => "Writing an Impersonate Input…",
        Step::WritingStoryMemory | Step::WritingAhead => "Writing the story memory…",
        Step::Quantifying => "Quantifying…",
        Step::CheckingObjectives => "Checking objectives…",
        Step::GeneratingEvent => "Generating event…",
        Step::Options => "Generating options…",
        Step::WritingDraft => "Writing a Draft…",
    }
}

pub fn busy_answer(busy: &Busy) -> String {
    match busy {
        Busy::Job(job) => status_element("thinking", "thinking", step_label(&job.step)),
        Busy::Draft(step) => status_element("thinking", "thinking", step_label(step)),
        Busy::Autoplay { progress, job } => {
            let mut label = format!("Autoplay: cycle {}/{}", progress.cycle(), progress.budget);
            if let Some(job) = job {
                label.push(' ');
                label.push_str(step_label(&job.step));
            }
            status_element("autoplay", "thinking autoplay", &label)
        }
    }
}

pub fn failure_answer(failure: &GenerationFailure) -> String {
    let disclosure = error_disclosure(
        "status-error-popover",
        &failure.line(),
        &raw_error_detail(&failure.raw),
    );
    format!("<div data-status=\"failed\">{disclosure}</div>")
}

pub async fn reset_busy_handler(
    State(state): State<AppState>,
    CurrentGame(game_id): CurrentGame,
) -> Response<Body> {
    match state.game_writer.stop(game_id) {
        Ok(()) => ok("reset"),
        Err(e) => answer_for_error(e.into(), None),
    }
}
