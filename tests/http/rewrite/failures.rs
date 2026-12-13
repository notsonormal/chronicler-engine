use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::test_support::analysis_report;

use super::{assert_accepted, assert_turn, Rewrite, DRAFT_ONE};
use crate::support::http_assertions::status_error_message;
use crate::support::http_fixtures::{break_start_room, room_header_of};
use crate::support::http_requests::{
    fetch_busy_status, fetch_status_label, post_empty, response_body, wait_for_jobs, wait_idle,
};

async fn assert_no_draft(rewrite: &Rewrite, message: u64, request: &str) {
    let panel = rewrite.panel(message).await;
    assert_turn(&panel, 0, request, None);
    assert!(
        rewrite.chat(message).requests[0].drafts.is_empty(),
        "the chat holds no Draft"
    );
}

async fn stop(rewrite: &Rewrite) {
    let stopped = post_empty(&rewrite.app, "/status/reset-busy").await;
    assert_eq!(
        response_body(stopped).await,
        "reset",
        "the stop answers reset"
    );
    assert!(wait_idle(&rewrite.state, 2000).await, "the Game is idle");
}

// [docs/specs/rewrite.md] SCENARIO: 47.40
#[tokio::test]
async fn test_a_failed_draft_call_writes_no_draft_keeps_the_request_and_shows_the_failure() {
    let rewrite = Rewrite::after_a_narration(|model| model.failed(Role::Narrator)).await;
    let narration = rewrite.last().id;

    rewrite.ask(narration, "Shorter").await;

    let status = fetch_busy_status(&rewrite.app).await;
    assert!(!status_error_message(&status).is_empty(), "{status}");
    assert_no_draft(&rewrite, narration, "Shorter").await;
    assert_eq!(rewrite.message(narration).swipes.len(), 1);
}

// [docs/specs/rewrite.md] SCENARIO: 47.41
#[tokio::test]
async fn test_an_empty_draft_answer_writes_no_draft() {
    let rewrite =
        Rewrite::after_a_narration(|model| model.failed(Role::Narrator).empty(Role::Narrator))
            .await;
    let narration = rewrite.last().id;
    rewrite.ask(narration, "Shorter").await;

    rewrite.ask_again(narration).await;

    let status = fetch_busy_status(&rewrite.app).await;
    assert!(status.contains("empty"), "{status}");
    assert_no_draft(&rewrite, narration, "Shorter").await;
}

// [docs/specs/rewrite.md] SCENARIO: 47.42
#[tokio::test]
async fn test_a_stop_during_a_draft_job_keeps_the_request_and_the_late_answer_writes_no_draft() {
    let rewrite = Rewrite::after_a_narration(|model| model.narration(DRAFT_ONE)).await;
    let narration = rewrite.last().id;
    let hold = rewrite.model.hold(Role::Narrator);
    assert_accepted(rewrite.rewrite(narration, "Shorter").await, "POST /rewrite").await;
    assert!(hold.wait_started(2000), "the Draft call starts");
    assert_eq!(fetch_status_label(&rewrite.app).await, "Writing a Draft…");

    stop(&rewrite).await;

    assert_eq!(fetch_status_label(&rewrite.app).await, "Ready");
    hold.release();
    assert!(hold.wait_taken(2000), "the held Draft answer arrives");
    assert!(
        wait_for_jobs(&rewrite.state, 2000).await,
        "the late Job ends"
    );
    assert_no_draft(&rewrite, narration, "Shorter").await;
}

// [docs/specs/rewrite.md] SCENARIO: 47.43
#[tokio::test]
async fn test_a_stop_during_the_quantifier_of_a_used_draft_keeps_the_new_swipe() {
    let rewrite = Rewrite::after_a_narration(|model| {
        model
            .narration(DRAFT_ONE)
            .after_narration(analysis_report(&[], None))
    })
    .await;
    let narration = rewrite.last().id;
    let draft = rewrite.draft(narration, "Shorter", DRAFT_ONE).await;
    let hold = rewrite.model.hold(Role::Quantifier);
    assert_accepted(
        rewrite.use_draft(narration, draft).await,
        "POST /rewrite/use",
    )
    .await;
    assert!(hold.wait_started(2000), "the Quantifier call starts");

    stop(&rewrite).await;
    hold.release();
    assert!(hold.wait_taken(2000), "the held Quantifier answer arrives");
    assert!(
        wait_for_jobs(&rewrite.state, 2000).await,
        "the late Job ends"
    );

    let last = rewrite.last();
    assert_eq!(last.id, narration);
    assert_eq!(last.swipes.len(), 2);
    assert_eq!(last.text(), DRAFT_ONE);
    assert_eq!(room_header_of(&rewrite.state, narration), None);
    let panel = rewrite.panel(narration).await;
    assert!(
        panel.contains("<div class=\"rewrite-draft rewrite-used\""),
        "{panel}"
    );
}

// [docs/specs/rewrite.md] SCENARIO: 47.44
#[tokio::test]
async fn test_a_use_that_fails_before_its_save_adds_no_swipe_and_leaves_the_draft_unused() {
    let rewrite = Rewrite::after_a_narration(|model| model.narration(DRAFT_ONE)).await;
    let narration = rewrite.last().id;
    let draft = rewrite.draft(narration, "Shorter", DRAFT_ONE).await;
    break_start_room(rewrite.storage(), rewrite.game(), "non_existent_room");

    rewrite.use_and_settle(narration, draft).await;

    let status = fetch_busy_status(&rewrite.app).await;
    assert!(
        status.contains("The room non_existent_room is not on the map."),
        "{status}"
    );
    assert_eq!(rewrite.message(narration).swipes.len(), 1);
    let panel = rewrite.panel(narration).await;
    assert!(!panel.contains("rewrite-draft rewrite-used"), "{panel}");
    assert!(panel.contains("class=\"rewrite-use\""), "{panel}");
}
