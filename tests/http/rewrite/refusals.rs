use std::sync::Arc;

use axum::http::StatusCode;
use chronicler_engine::adapters::driven::storage::{StorageCall, TestOverride};
use chronicler_engine::domain::model::settings::AppSettings;
use chronicler_engine::test_support::{configured_runner, empty_sqlite_storage, ScriptedModel};

use super::{panel_of, turns, Rewrite, DRAFT_ONE, DRAFT_TWO, NARRATION};
use crate::answer_words::error_lines_of;
use crate::support::app_wiring::app_with_model_and_storage;
use crate::support::http_fixtures::story_of;
use crate::support::http_requests::{
    fetch_busy_status, fetch_status_label, post_action, post_form, response_body, wait_settled,
};

const SHOWN: &str = "the Draft was not shown";
const USED: &str = "the Draft was not used";

fn capitalized(words: &str) -> String {
    let mut chars = words.chars();
    chars
        .next()
        .map(|first| first.to_uppercase().chain(chars).collect())
        .unwrap_or_default()
}

// [docs/specs/rewrite.md] SCENARIO: 47.30
#[tokio::test]
async fn test_an_empty_request_is_refused_and_nothing_is_written() {
    let rewrite = Rewrite::after_a_narration(|model| model).await;
    let narration = rewrite.last().id;

    for request in ["", "   "] {
        let refused = rewrite.rewrite(narration, request).await;
        assert_eq!(refused.status(), StatusCode::BAD_REQUEST, "{request:?}");
        assert_eq!(
            error_lines_of("POST /rewrite", &response_body(refused).await),
            ["The Draft was not started: The request is empty."]
        );
    }
    assert_eq!(fetch_status_label(&rewrite.app).await, "Ready");
    assert!(turns(&rewrite.panel(narration).await).is_empty());
}

// [docs/specs/rewrite.md] SCENARIO: 47.34
#[tokio::test]
async fn test_another_draft_with_no_request_in_the_chat_is_refused() {
    let rewrite = Rewrite::after_a_narration(|model| model).await;
    let narration = rewrite.last().id;

    let refused = rewrite.new_draft(narration).await;

    assert_eq!(refused.status(), StatusCode::BAD_REQUEST);
    assert_eq!(
        error_lines_of("POST /rewrite/new-draft", &response_body(refused).await),
        ["The Draft was not started: The chat has no request yet."]
    );
    assert_eq!(fetch_status_label(&rewrite.app).await, "Ready");
}

// [docs/specs/rewrite.md] SCENARIO: 47.35
#[tokio::test]
async fn test_a_show_or_a_use_of_a_draft_that_the_chat_does_not_hold_is_refused() {
    let rewrite = Rewrite::after_a_narration(|model| model.narration(DRAFT_ONE)).await;
    let narration = rewrite.last().id;
    let draft = rewrite.draft(narration, "Make it longer", DRAFT_ONE).await;
    let unknown = draft + 100;

    for (uri, words) in [("/rewrite/show", SHOWN), ("/rewrite/use", USED)] {
        let refused = post_form(
            &rewrite.app,
            uri,
            &format!("message={narration}&draft={unknown}"),
        )
        .await;
        assert_eq!(refused.status(), StatusCode::BAD_REQUEST, "POST {uri}");
        assert_eq!(
            error_lines_of(uri, &response_body(refused).await),
            [format!("{}: Draft not found.", capitalized(words))]
        );
        let refused = post_form(&rewrite.app, uri, &format!("message={narration}")).await;
        assert_eq!(refused.status(), StatusCode::BAD_REQUEST, "POST {uri}");
        let lines = error_lines_of(uri, &response_body(refused).await);
        assert!(
            lines
                .last()
                .is_some_and(|line| line.ends_with("The request names no Draft.")),
            "POST {uri}: {lines:?}"
        );
    }
}

// [docs/specs/rewrite.md] SCENARIO: 47.36
#[tokio::test]
async fn test_a_show_of_a_draft_of_an_earlier_request_is_refused() {
    let rewrite = Rewrite::after_a_narration(|model| {
        model
            .narration(DRAFT_ONE)
            .narration(DRAFT_TWO)
            .narration("Draft three.")
    })
    .await;
    let narration = rewrite.last().id;
    let first = rewrite.draft(narration, "Make it longer", DRAFT_ONE).await;
    rewrite.ask_again(narration).await;
    rewrite.ask(narration, "Shorter").await;

    let refused = rewrite.show(narration, first).await;

    assert_eq!(refused.status(), StatusCode::BAD_REQUEST);
    assert_eq!(
        error_lines_of("POST /rewrite/show", &response_body(refused).await),
        ["The Draft was not shown: Only a Draft of the last request can be shown."]
    );
    let chat = rewrite.chat(narration);
    assert_eq!(
        chat.requests[0]
            .shown_draft()
            .map(|draft| draft.text.as_str()),
        Some(DRAFT_TWO)
    );
}

// [docs/specs/rewrite.md] SCENARIO: 47.38
#[tokio::test]
async fn test_a_request_whose_start_state_is_missing_answers_500_and_shows_the_failure_line() {
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let (app, state, _storage) = app_with_model_and_storage(
        Arc::new(storage),
        Arc::new(ScriptedModel::new().turn(NARRATION)),
        AppSettings::default(),
        configured_runner,
    );
    assert!(
        post_action(&app, "open the door")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await, "the Action settles");
    let narration = story_of(&state).pop().expect("a story").id;
    failures.set(
        StorageCall::StoriesSwipeState,
        TestOverride::internal("the start state is unreadable"),
    );

    let refused = post_form(
        &app,
        "/rewrite",
        &format!("message={narration}&request=Shorter"),
    )
    .await;

    assert_eq!(refused.status(), StatusCode::INTERNAL_SERVER_ERROR);
    let line = "The data for this request is missing: the start state.";
    let lines = error_lines_of("POST /rewrite", &response_body(refused).await);
    assert_eq!(lines.get(1).map(String::as_str), Some(line), "{lines:?}");
    failures.clear_all();
    assert!(
        fetch_busy_status(&app).await.contains(line),
        "the status display shows the failure line"
    );
    assert!(wait_settled(&state, 2000).await, "the Game is idle");
    let game = chronicler_engine::test_support::active_game_of(&state);
    let chat = state
        .game_view_query
        .rewrite_panel(game, narration)
        .expect("the panel reads")
        .expect("the Narration is in the story")
        .chat;
    assert!(chat.requests.is_empty(), "no request is saved");
    assert!(turns(&panel_of(&app, narration).await).is_empty());
}
