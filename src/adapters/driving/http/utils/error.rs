//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::body::Body;
use axum::response::Response;

use crate::adapters::driving::http::utils::answer_words::{ErrorAnswer, RefusalKind, answer_response};
use crate::adapters::driving::http::utils::response::html_escape;
use crate::application::errors::{ApplicationError, MissingRecord, Refusal};
use crate::application::generation::gate::NotAccepted;

pub fn error_fragment(message: impl std::fmt::Display) -> String {
    format!(
        "<div class=\"error-message\">{}</div>",
        html_escape(&message.to_string())
    )
}

/// Nested `error-disclosure-text` inside `error-disclosure-message` keeps the two-line clamp box separate from the flex item.
pub fn error_disclosure(popover_id: &str, message: &str, detail_html: &str) -> String {
    format!(
        "<div class=\"error-disclosure\"><span class=\"error-disclosure-message\"><span class=\"error-disclosure-text\">{message}</span></span><button type=\"button\" class=\"error-details-toggle\" aria-expanded=\"false\" aria-controls=\"{popover_id}\" data-keep=\"aria-expanded\">Details</button><div class=\"error-detail-popover\" id=\"{popover_id}\" hidden data-keep=\"hidden style\">{detail_html}</div></div>",
        message = html_escape(message),
        popover_id = html_escape(popover_id),
        detail_html = detail_html,
    )
}

pub fn raw_error_detail(raw: &str) -> String {
    format!("<pre class=\"error-detail-raw\">{}</pre>", html_escape(raw))
}

pub fn invalid_answer(message: impl std::fmt::Display) -> Response<Body> {
    answer_response(ErrorAnswer::invalid(message))
}

pub fn not_found_answer(record: MissingRecord) -> Response<Body> {
    answer_response(ErrorAnswer::not_found(record))
}

pub fn failed_answer(detail: impl std::fmt::Display) -> Response<Body> {
    answer_response(ErrorAnswer::failed(detail))
}

pub fn forbidden_answer(message: impl std::fmt::Display) -> Response<Body> {
    answer_response(ErrorAnswer::forbidden(message))
}

fn map_error_answer(error: ApplicationError, not_found_as_404: bool) -> ErrorAnswer {
    match error {
        ApplicationError::Refused(refusal) => match refusal {
            Refusal::NotFound(record) if not_found_as_404 => ErrorAnswer::not_found(record),
            Refusal::NotFound(record) => ErrorAnswer::invalid(record),
            Refusal::AlreadyExists(message)
            | Refusal::InUse(message)
            | Refusal::Invalid(message) => ErrorAnswer::invalid(message),
        },
        ApplicationError::NotAccepted(not_accepted) => match not_accepted {
            NotAccepted::StillThinking => ErrorAnswer::refused(RefusalKind::Busy),
            NotAccepted::LastMessageChanged => {
                ErrorAnswer::refused(RefusalKind::LastMessageChanged)
            }
            NotAccepted::GameChanged => ErrorAnswer::refused(RefusalKind::GameChanged),
            NotAccepted::NotFound(record) => ErrorAnswer::invalid(record),
            NotAccepted::BadRequest(message) => ErrorAnswer::invalid(message),
            NotAccepted::Failed(failure) => ErrorAnswer::failed(failure.line()),
        },
        ApplicationError::Engine(engine) => ErrorAnswer::failed(engine),
    }
}

pub(crate) fn answer_for_error(error: ApplicationError, item: Option<String>) -> Response<Body> {
    answer_response(map_error_answer(error, false).with_item(item))
}

/// Maps `Refusal::NotFound` to HTTP `404` for editor writes whose path names a gone record.
pub(crate) fn answer_for_editor_error(
    error: ApplicationError,
    item: Option<String>,
) -> Response<Body> {
    answer_response(map_error_answer(error, true).with_item(item))
}

pub(crate) fn dialog_open_error(error: ApplicationError) -> Response<Body> {
    match error {
        ApplicationError::Refused(Refusal::NotFound(record)) => not_found_answer(record),
        other => answer_for_error(other, None),
    }
}
