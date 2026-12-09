use chronicler_engine::test_support::active_game_of;
use chronicler_engine::test_support::STRAY_CALL_MARKER;
use axum::body::Body;
use axum::http::{self, Method, Request, StatusCode};
use regex::Regex;
use tower::util::ServiceExt;

use chronicler_engine::adapters::driving::http::AppState;

use crate::test_utils::wait_for_condition_async;

/// One cap covers every fragment and page this suite reads; a body over it
/// fails the read.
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

/// The templates of a screen body: each part name with its content, in order.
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

/// The content of one part, as the client gets it: the template of
/// `GET /screen?parts=<name>`.
pub async fn fetch_part(app: &axum::Router, name: &str) -> String {
    let screen = fetch_body(app, &format!("/screen?parts={name}")).await;
    let mut templates = templates_of(&screen);
    assert_eq!(templates.len(), 1, "{name}: one template in {screen}");
    templates.remove(0).1
}

/// The status and the raw body of one read. A failed screen read carries no
/// template, so the body is the failure answer. A page of 50 saved Games is
/// larger than the cap of `response_body`, so this reads up to 4 MB.
pub async fn fetch_answer(app: &axum::Router, uri: &str) -> (StatusCode, String) {
    let request = Request::builder().uri(uri).body(Body::empty()).unwrap();
    let response = app.clone().oneshot(request).await.unwrap();
    let status = response.status();
    let bytes = axum::body::to_bytes(response.into_body(), 4 * 1024 * 1024)
        .await
        .expect("read the response body");
    (status, String::from_utf8_lossy(&bytes).to_string())
}

/// The status display answers `idle`, a step label, or the failure disclosure.
pub async fn fetch_busy_status(app: &axum::Router) -> String {
    fetch_part(app, "status-display").await
}

/// The label the status display shows: the text of the status-display part.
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

pub async fn post_form(
    app: &axum::Router,
    uri: &str,
    body: &str,
) -> axum::response::Response<Body> {
    post_form_with_headers(app, uri, body, &[]).await
}

/// A GET that also carries the given request headers, such as the Game header
/// of a page.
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

/// A form POST that also carries the given request headers, such as the Game
/// header of a page.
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

pub async fn post_action(app: &axum::Router, command: &str) -> axum::response::Response<Body> {
    post_form(
        app,
        "/action",
        &format!("command={}", command.replace(' ', "+")),
    )
    .await
}

/// Sends the Action and waits for its Job to settle.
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

/// Sent as the page sends it: `message` names the Message the control was rendered on.
pub async fn post_on_message(
    app: &axum::Router,
    uri: &str,
    message: u64,
) -> axum::response::Response<Body> {
    post_form(app, uri, &format!("message={message}")).await
}

/// Names the last Message that the story log shows now; with no entry it names the
/// Message 0, which no story holds.
pub async fn post_on_last_message(app: &axum::Router, uri: &str) -> axum::response::Response<Body> {
    let story_log = fetch_part(app, "story-log").await;
    let last = Regex::new(r#"data-id="(\d+)""#)
        .expect("entry id")
        .captures_iter(&story_log)
        .last()
        .map_or(0, |entry| entry[1].parse().expect("entry id is a number"));
    post_on_message(app, uri, last).await
}

pub async fn post_form_with_hx(
    app: &axum::Router,
    uri: &str,
    body: &str,
) -> axum::response::Response<Body> {
    let req = Request::builder()
        .uri(uri)
        .method(Method::POST)
        .header(
            http::header::CONTENT_TYPE,
            "application/x-www-form-urlencoded",
        )
        .header("HX-Request", "true")
        .body(Body::from(body.to_string()))
        .unwrap();
    app.clone().oneshot(req).await.unwrap()
}

/// Waits for the Game's holder to go. It observes nothing but the wait itself,
/// so a test that also reads the Job's outcome calls `wait_settled`.
pub async fn wait_idle(state: &AppState, timeout_ms: u64) -> bool {
    let game_id = active_game_of(state);
    wait_for_condition_async(
        std::time::Duration::from_millis(timeout_ms),
        std::time::Duration::from_millis(15),
        || async {
            // The holder is the one busy truth: nothing holds the Game.
            !state.game_view_query.is_busy(game_id)
        },
    )
    .await
}

/// Waits for the Job to settle, then checks that no model call went unscripted.
/// Every tier-1 test whose Job runs an analysis ends here.
pub async fn wait_settled(state: &AppState, timeout_ms: u64) -> bool {
    let idle = wait_idle(state, timeout_ms).await;
    if idle {
        assert_no_unscripted_model_call(state);
    }
    idle
}

/// A model call the test did not script is recorded as a failed attempt whose
/// error names the stray call. This spots one in a test that cannot reach the
/// fake; the fake's own drop fails the test that still holds it.
pub fn assert_no_unscripted_model_call(state: &AppState) {
    let strays: Vec<String> = state
        .game_view_query
        .list_latest_llm_messages(50)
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

/// A stop and a reset end a Game's job entry at once, while the Job's thread lives
/// on until its refusals return. A test that asserts what a Job's late answer
/// wrote waits here before it reads, so it observes the Job's end and not a
/// moment before it.
pub async fn wait_for_jobs(state: &AppState, timeout_ms: u64) -> bool {
    state
        .job_deps
        .tasks
        .wait(std::time::Duration::from_millis(timeout_ms))
        .await
}

/// Waits until at most `limit` tasks of the app still run: the Job or run that a
/// test holds stays, and every other one has ended.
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
