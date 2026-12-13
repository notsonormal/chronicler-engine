//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::{body::Body, response::Response};

use super::answer_words::{ErrorAnswer, RefusalKind, answer_response};

pub fn ok(body: impl Into<String>) -> Response<Body> {
    Response::new(Body::from(body.into()))
}

pub fn refused(kind: RefusalKind) -> Response<Body> {
    answer_response(ErrorAnswer::refused(kind))
}

pub fn html_escape(s: &str) -> String {
    s.replace('&', "&amp;")
        .replace('<', "&lt;")
        .replace('>', "&gt;")
        .replace('"', "&quot;")
        .replace('\'', "&#x27;")
}
