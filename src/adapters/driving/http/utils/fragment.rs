//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;
use axum::body::Body;
use axum::response::Response;

use crate::adapters::driving::http::utils::error::failed_answer;
use crate::adapters::driving::http::utils::response::ok;

pub fn render_failure_response(error: &askama::Error) -> Response<Body> {
    tracing::error!("template render failed: {error}");
    failed_answer(format!("Template error: {error}"))
}

pub fn render_response(template: &impl Template) -> Response<Body> {
    rendered_response(template.render())
}

pub fn rendered_response(rendered: Result<String, askama::Error>) -> Response<Body> {
    match rendered {
        Ok(html) => ok(html),
        Err(e) => render_failure_response(&e),
    }
}
