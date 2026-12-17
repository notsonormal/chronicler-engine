use chronicler_engine::test_support::active_game_of;
use chronicler_engine::test_support::STRAY_CALL_MARKER;
use axum::body::Body;
use axum::http::{self, Method, Request, StatusCode};
use regex::Regex;
use tower::util::ServiceExt;

use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::llm_message::LlmMessagesFilter;

use crate::test_utils::wait_for_condition_async;

pub async fn response_body(resp: axum::response::Response<Body>) -> String {
    let bytes = axum::body::to_bytes(resp.into_body(), 65536)
        .await
        .expect("read response body");
    String::from_utf8_lossy(&bytes).to_string()
}

pub use chronicler_engine::test_support::assert_answers_nothing;

pub async fn fetch_body(app: &axum::Router, uri: &str) -> String {
    let req = Request::builder().uri(uri).body(Body::empty()).unwrap();
    let response = app.clone().oneshot(req).await.unwrap();
    assert!(response.status().is_success(), "Expected success for {uri}");
    response_body(response).await
}

pub fn templates_of(body: &str) -> Vec<(String, String)> {
    const OPEN: &str = "<template data-part=\"";
    let mut found = Vec::new();
    let mut rest = body;
    while let Some(at) = rest.find(OPEN) {
        let after = &rest[at + OPEN.len()..];
        let name_end = after.find("\">").expect("the template tag closes");
        let content_start = name_end + 2;
        let content_end = after.find("</template>").expect("the template closes");
        found.push((
            after[..name_end].to_string(),
            after[content_start..content_end].to_string(),
        ));
        rest = &after[content_end + "</template>".len()..];
    }
    found
}

pub async fn fetch_part(app: &axum::Router, name: &str) -> String {
    let screen = fetch_body(app, &format!("/screen?parts={name}")).await;
    let mut templates = templates_of(&screen);
    assert_eq!(templates.len(), 1, "{name}: one template in {screen}");
    templates.remove(0).1
}

/// Reads up to 4 MB because a 50-game page exceeds `response_body`'s 64 KB cap.
pub async fn fetch_answer(app: &axum::Router, uri: &str) -> (StatusCode, String) {
    let request = Request::builder().uri(uri).body(Body::empty()).unwrap();
    let response = app.clone().oneshot(request).await.unwrap();
    let status = response.status();
    let bytes = axum::body::to_bytes(response.into_body(), 4 * 1024 * 1024)
        .await
        .expect("read the response body");
    (status, String::from_utf8_lossy(&bytes).to_string())
}

pub async fn fetch_busy_status(app: &axum::Router) -> String {
    fetch_part(app, "status-display").await
}

pub async fn fetch_status_label(app: &axum::Router) -> String {
    let body = fetch_busy_status(app).await;
    let mut label = String::new();
    let mut in_tag = false;
    for ch in body.chars() {
        match ch {
            '<' => in_tag = true,
            '>' => in_tag = false,
            _ if !in_tag => label.push(ch),
            _ => {}
        }
    }
    label.trim().to_string()
}

/// The urlencoded body of a form with these fields.
pub fn form_encode(fields: &[(&str, &str)]) -> String {
    serde_urlencoded::to_string(fields).expect("encode form fields")
}

pub async fn post_form(
    app: &axum::Router,
    uri: &str,
    body: &str,
) -> axum::response::Response<Body> {
    post_form_with_headers(app, uri, body, &[]).await
}

pub async fn get_with_headers(
    app: &axum::Router,
    uri: &str,
    headers: &[(&str, &str)],
) -> axum::response::Response<Body> {
    let mut request = Request::builder().uri(uri);
    for (name, value) in headers {
        request = request.header(*name, *value);
    }
    app.clone()
        .oneshot(request.body(Body::empty()).unwrap())
        .await
        .unwrap()
}

pub async fn post_form_with_headers(
    app: &axum::Router,
    uri: &str,
    body: &str,
    headers: &[(&str, &str)],
) -> axum::response::Response<Body> {
    let mut request = Request::builder().uri(uri).method(Method::POST).header(
        http::header::CONTENT_TYPE,
        "application/x-www-form-urlencoded",
    );
    for (name, value) in headers {
        request = request.header(*name, *value);
    }
    app.clone()
        .oneshot(request.body(Body::from(body.to_string())).unwrap())
        .await
        .unwrap()
}

const MULTIPART_BOUNDARY: &str = "chronicler-test-boundary";

/// One part of a multipart body: a text field, or a file part with a file name.
pub enum Part<'a> {
    Text(&'a str, &'a str),
    File {
        field: &'a str,
        file_name: &'a str,
        bytes: &'a [u8],
    },
}

pub fn multipart_body(parts: &[Part<'_>]) -> Vec<u8> {
    let mut body = Vec::new();
    for part in parts {
        body.extend_from_slice(format!("--{MULTIPART_BOUNDARY}\r\n").as_bytes());
        match part {
            Part::Text(name, value) => {
                body.extend_from_slice(
                    format!("Content-Disposition: form-data; name=\"{name}\"\r\n\r\n{value}\r\n")
                        .as_bytes(),
                );
            }
            Part::File {
                field,
                file_name,
                bytes,
            } => {
                body.extend_from_slice(
                    format!(
                        "Content-Disposition: form-data; name=\"{field}\"; filename=\"{file_name}\"\r\n\
                         Content-Type: application/octet-stream\r\n\r\n"
                    )
                    .as_bytes(),
                );
                body.extend_from_slice(bytes);
                body.extend_from_slice(b"\r\n");
            }
        }
    }
    body.extend_from_slice(format!("--{MULTIPART_BOUNDARY}--\r\n").as_bytes());
    body
}

pub async fn post_multipart(
    app: &axum::Router,
    uri: &str,
    parts: &[Part<'_>],
) -> axum::response::Response<Body> {
    let request = Request::builder()
        .uri(uri)
        .method(Method::POST)
        .header(
            http::header::CONTENT_TYPE,
            format!("multipart/form-data; boundary={MULTIPART_BOUNDARY}"),
        )
        .body(Body::from(multipart_body(parts)))
        .unwrap();
    app.clone().oneshot(request).await.unwrap()
}

/// A card save takes `multipart/form-data`. The body is the text fields in the encoding of
/// `form_encode`, sent as text parts.
pub async fn post_card_form(
    app: &axum::Router,
    uri: &str,
    encoded_body: &str,
) -> axum::response::Response<Body> {
    let fields: Vec<(String, String)> =
        serde_urlencoded::from_str(encoded_body).expect("decode the card form body");
    let parts: Vec<Part<'_>> = fields
        .iter()
        .map(|(name, value)| Part::Text(name, value))
        .collect();
    post_multipart(app, uri, &parts).await
}

pub async fn post_action(app: &axum::Router, command: &str) -> axum::response::Response<Body> {
    post_form(
        app,
        "/action",
        &format!("command={}", command.replace(' ', "+")),
    )
    .await
}

pub async fn act(app: &axum::Router, state: &AppState, command: &str) {
    assert!(post_action(app, command).await.status().is_success());
    assert!(
        wait_settled(state, 5000).await,
        "the Job of {command} should settle"
    );
}

pub async fn post_action_check(
    app: &axum::Router,
    command: &str,
) -> axum::response::Response<Body> {
    post_form(
        app,
        "/action/check",
        &format!("command={}", command.replace(' ', "+")),
    )
    .await
}

pub async fn post_empty(app: &axum::Router, uri: &str) -> axum::response::Response<Body> {
    let req = Request::builder()
        .uri(uri)
        .method(Method::POST)
        .body(Body::empty())
        .unwrap();
    app.clone().oneshot(req).await.unwrap()
}

pub async fn post_on_message(
    app: &axum::Router,
    uri: &str,
    message: u64,
) -> axum::response::Response<Body> {
    post_form(app, uri, &format!("message={message}")).await
}

pub async fn post_on_last_message(app: &axum::Router, uri: &str) -> axum::response::Response<Body> {
    let story_log = fetch_part(app, "story-log").await;
    let last = Regex::new(r#"data-id="(\d+)""#)
        .expect("entry id")
        .captures_iter(&story_log)
        .last()
        .map_or(0, |entry| entry[1].parse().expect("entry id is a number"));
    post_on_message(app, uri, last).await
}

pub async fn wait_idle(state: &AppState, timeout_ms: u64) -> bool {
    let game_id = active_game_of(state);
    wait_for_condition_async(
        std::time::Duration::from_millis(timeout_ms),
        std::time::Duration::from_millis(15),
        || async { state.game_view_query.busy(game_id).is_none() },
    )
    .await
}

pub async fn wait_settled(state: &AppState, timeout_ms: u64) -> bool {
    let idle = wait_idle(state, timeout_ms).await;
    if idle {
        assert_no_unscripted_model_call(state);
    }
    idle
}

pub fn assert_no_unscripted_model_call(state: &AppState) {
    let strays: Vec<String> = state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 50)
        .expect("list_latest_llm_messages should succeed")
        .into_iter()
        .filter_map(|message| message.error_message)
        .filter(|error| error.contains(STRAY_CALL_MARKER))
        .collect();
    assert!(
        strays.is_empty(),
        "a model call reached the fake without a scripted answer: {strays:?}"
    );
}

/// Unlike `wait_idle`, waits for background Job threads to exit after a stop or reset already cleared the busy holder.
pub async fn wait_for_jobs(state: &AppState, timeout_ms: u64) -> bool {
    state
        .job_deps
        .tasks
        .wait(std::time::Duration::from_millis(timeout_ms))
        .await
}

pub async fn wait_for_jobs_running_at_most(
    state: &AppState,
    limit: usize,
    timeout_ms: u64,
) -> bool {
    wait_for_condition_async(
        std::time::Duration::from_millis(timeout_ms),
        std::time::Duration::from_millis(10),
        || async { state.job_deps.tasks.running() <= limit },
    )
    .await
}
