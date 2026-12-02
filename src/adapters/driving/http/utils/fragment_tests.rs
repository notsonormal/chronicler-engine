use std::fmt;

use askama::Template;
use axum::http::StatusCode;

use crate::adapters::driving::http::utils::fragment::render_response;
use crate::test_support::body_text;

/// A value whose text cannot be written, so the template that shows it fails to render.
struct Unwritable;

impl fmt::Display for Unwritable {
    fn fmt(&self, _formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        Err(fmt::Error)
    }
}

#[derive(Template)]
#[template(source = "<p>{{ value }}</p>", ext = "html")]
struct BrokenTemplate {
    value: Unwritable,
}

#[derive(Template)]
#[template(source = "<p>{{ value }}</p>", ext = "html")]
struct WorkingTemplate {
    value: &'static str,
}

#[tokio::test]
async fn test_a_template_that_fails_to_render_answers_500_with_the_template_error() {
    let response = render_response(&BrokenTemplate { value: Unwritable });

    assert_eq!(response.status(), StatusCode::INTERNAL_SERVER_ERROR);
    let body = body_text(response).await;
    assert!(
        body.starts_with(r#"<div class="error-message">"#) && body.contains("Template error: "),
        "the body is the error fragment that names the template error: {body}"
    );
}

#[tokio::test]
async fn test_a_template_that_renders_answers_200_with_its_html() {
    let response = render_response(&WorkingTemplate { value: "fine" });

    assert_eq!(response.status(), StatusCode::OK);
    assert_eq!(body_text(response).await, "<p>fine</p>");
}
