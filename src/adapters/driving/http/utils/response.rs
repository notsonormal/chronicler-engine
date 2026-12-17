//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::{
    body::Body,
    http::{HeaderName, HeaderValue},
    response::Response,
};

use super::answer_words::{ErrorAnswer, RefusalKind, answer_response};

pub const COPY_SELECTION_HEADER: &str = "x-chronicler-copy-selection";
pub const COPY_EDIT_HEADER: &str = "x-chronicler-copy-edit";

pub fn ok(body: impl Into<String>) -> Response<Body> {
    Response::new(Body::from(body.into()))
}

fn insert_header_str(response: &mut Response<Body>, name: &'static str, value: &str) {
    if let Ok(value) = HeaderValue::from_str(value) {
        response
            .headers_mut()
            .insert(HeaderName::from_static(name), value);
    }
}

pub fn ok_with_copy(selection: &str, edit_url: &str) -> Response<Body> {
    let mut response = ok("");
    insert_header_str(&mut response, COPY_SELECTION_HEADER, selection);
    insert_header_str(&mut response, COPY_EDIT_HEADER, edit_url);
    response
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
