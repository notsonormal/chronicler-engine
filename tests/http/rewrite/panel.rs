use std::sync::Arc;

use axum::http::StatusCode;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::test_support::{empty_sqlite_storage, TestAppBuilder};

use super::{assert_accepted, turns, Rewrite, DRAFT_ONE, DRAFT_TWO, NARRATION};
use crate::support::http_requests::{fetch_answer, post_empty, response_body, templates_of, wait_idle};

fn assert_try_again(panel: &str, message: u64) {
    let turn = turns(panel).pop().expect("the panel has a request");
    assert!(
        turn.contains("<div class=\"rewrite-failed\">No Draft was written."),
        "{turn}"
    );
    assert!(
        turn.contains(&format!(
            "class=\"rewrite-try-again\" hx-post=\"/rewrite/new-draft\" \
             hx-vals='{{\"message\": {message}}}'"
        )),
        "the Try again control sends POST /rewrite/new-draft for the Message: {turn}"
    );
}

// [docs/specs/rewrite.md] SCENARIO: 47.60
#[tokio::test]
async fn test_the_panel_part_renders_the_chat_of_the_last_message() {
    let rewrite = Rewrite::after_a_narration(|model| model.narration(DRAFT_ONE)).await;
    let narration = rewrite.last().id;
    rewrite.ask(narration, "Shorter").await;

    let (status, body) = fetch_answer(
        &rewrite.app,
        &format!("/screen?parts=rewrite-panel&rewrite_message={narration}"),
    )
    .await;

    assert_eq!(status, StatusCode::OK);
    let templates = templates_of(&body);
    assert_eq!(templates.len(), 1, "{body}");
    let (name, panel) = &templates[0];
    assert_eq!(name, "rewrite-panel");
    assert!(panel.starts_with("<div class=\"rewrite-body\""), "{panel}");
    assert!(
        panel.contains(&format!("<div class=\"rewrite-current\">{NARRATION}</div>")),
        "{panel}"
    );
    assert_eq!(
        panel.matches("class=\"rewrite-request\"").count(),
        1,
        "{panel}"
    );
    assert_eq!(
        panel.matches("<div class=\"rewrite-draft\"").count(),
        1,
        "{panel}"
    );
    assert!(
        !panel.contains("id=\"rewrite-request\"") && !panel.contains("<textarea"),
        "the part holds no request field: {panel}"
    );
}

// [docs/specs/rewrite.md] SCENARIO: 47.61
#[tokio::test]
async fn test_a_panel_part_with_no_rewrite_message_answers_400() {
    let rewrite = Rewrite::after_a_narration(|model| model).await;

    for uri in [
        "/screen?parts=rewrite-panel",
        "/screen?parts=rewrite-panel&rewrite_message=two",
    ] {
        let (status, body) = fetch_answer(&rewrite.app, uri).await;
        assert_eq!(status, StatusCode::BAD_REQUEST, "{uri}");
        assert!(
            body.contains("class=\"error-message\"") && body.contains("rewrite_message"),
            "{uri}: an error fragment that names rewrite_message: {body}"
        );
        assert!(templates_of(&body).is_empty(), "{uri}: no part: {body}");
    }
}

// [docs/specs/rewrite.md] SCENARIO: 47.62
#[tokio::test]
async fn test_with_no_active_game_the_panel_part_renders_empty() {
    let app = TestAppBuilder::default_test()
        .storage(Arc::new(empty_sqlite_storage()))
        .skip_seeding(true)
        .build();

    let (status, body) = fetch_answer(&app, "/screen?parts=rewrite-panel&rewrite_message=1").await;

    assert_eq!(status, StatusCode::OK);
    assert_eq!(
        templates_of(&body),
        [("rewrite-panel".to_string(), String::new())]
    );
}

// [docs/specs/rewrite.md] SCENARIO: 47.63
#[tokio::test]
async fn test_while_a_draft_job_runs_the_panel_shows_a_pending_line_and_no_control() {
    let rewrite =
        Rewrite::after_a_narration(|model| model.narration(DRAFT_ONE).narration(DRAFT_TWO)).await;
    let narration = rewrite.last().id;
    rewrite.ask(narration, "Shorter").await;
    let hold = rewrite.model.hold(Role::Narrator);
    assert_accepted(
        rewrite.new_draft(narration).await,
        "POST /rewrite/new-draft",
    )
    .await;
    assert!(hold.wait_started(2000), "the Draft call starts");

    let (status, body) = fetch_answer(
        &rewrite.app,
        &format!("/screen?parts=rewrite-panel,status-display&rewrite_message={narration}"),
    )
    .await;
    assert_eq!(status, StatusCode::OK);
    let templates = templates_of(&body);
    let part = |name: &str| {
        templates
            .iter()
            .find(|(part, _)| part == name)
            .map(|(_, html)| html.clone())
            .unwrap_or_else(|| panic!("the answer holds {name}: {body}"))
    };
    let panel = part("rewrite-panel");
    let turn = turns(&panel)[0];
    assert!(
        turn.contains("<div class=\"rewrite-request\">Shorter</div>"),
        "{turn}"
    );
    assert!(
        turn.contains("<div class=\"rewrite-pending\" role=\"status\">Writing a Draft…</div>"),
        "{turn}"
    );
    for control in ["rewrite-draft-new", "rewrite-use"] {
        let tag = panel
            .split(control)
            .nth(1)
            .and_then(|rest| rest.split('>').next())
            .unwrap_or_else(|| panic!("the panel holds {control}: {panel}"));
        assert!(tag.contains(" disabled"), "{control} is disabled: {tag}");
    }
    assert!(part("status-display").contains("Writing a Draft…"));

    hold.release();
    rewrite.settle().await;
    let panel = rewrite.panel(narration).await;
    assert!(!panel.contains("rewrite-pending"), "{panel}");
    assert!(!panel.contains(" disabled"), "{panel}");
}

// [docs/specs/rewrite.md] SCENARIO: 47.64
#[tokio::test]
async fn test_after_a_failed_or_stopped_draft_job_the_panel_offers_to_try_again() {
    let failed = Rewrite::after_a_narration(|model| model.failed(Role::Narrator)).await;
    let narration = failed.last().id;
    failed.ask(narration, "Shorter").await;
    assert_try_again(&failed.panel(narration).await, narration);

    let stopped = Rewrite::after_a_narration(|model| model.narration(DRAFT_ONE).optional()).await;
    let narration = stopped.last().id;
    let hold = stopped.model.hold(Role::Narrator);
    assert_accepted(stopped.rewrite(narration, "Shorter").await, "POST /rewrite").await;
    assert!(hold.wait_started(2000), "the Draft call starts");
    let stop = post_empty(&stopped.app, "/status/reset-busy").await;
    assert_eq!(response_body(stop).await, "reset");
    assert!(wait_idle(&stopped.state, 2000).await, "the Game is idle");
    assert_try_again(&stopped.panel(narration).await, narration);
    hold.release();
}
