use std::sync::Arc;

use axum::http::StatusCode;
use chronicler_engine::adapters::driven::storage::{StorageCall, TestOverride};
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::rewrite::RewriteChat;
use chronicler_engine::domain::model::settings::AppSettings;
use chronicler_engine::test_support::{
    configured_runner, empty_sqlite_storage, ScriptedModel, TestAppBuilder,
};

use super::{panel_of, turns, Rewrite, DRAFT_ONE, DRAFT_TWO, NARRATION};
use crate::answer_words::error_lines_of;
use crate::support::app_wiring::{app_with_model_and_storage, two_game_app};
use crate::support::http_fixtures::story_of;
use crate::screen::GAME_HEADER;
use crate::support::http_requests::{
    fetch_busy_status, fetch_status_label, post_action, post_form, post_form_with_headers,
    response_body, wait_settled,
};

const STARTED: &str = "the Draft was not started";
const SHOWN: &str = "the Draft was not shown";
const USED: &str = "the Draft was not used";

/// The four routes, each with its words, as `(uri, words, body)` for `message` and `draft`.
fn four_routes(message: &str, draft: u64) -> [(&'static str, &'static str, String); 4] {
    [
        (
            "/rewrite",
            STARTED,
            format!("message={message}&request=Shorter"),
        ),
        ("/rewrite/new-draft", STARTED, format!("message={message}")),
        (
            "/rewrite/show",
            SHOWN,
            format!("message={message}&draft={draft}"),
        ),
        (
            "/rewrite/use",
            USED,
            format!("message={message}&draft={draft}"),
        ),
    ]
}

fn capitalized(words: &str) -> String {
    let mut chars = words.chars();
    chars
        .next()
        .map(|first| first.to_uppercase().chain(chars).collect())
        .unwrap_or_default()
}

fn requests_of(chat: &RewriteChat) -> Vec<(String, usize, Option<usize>)> {
    chat.requests
        .iter()
        .map(|request| (request.text.clone(), request.drafts.len(), request.shown))
        .collect()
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

// [docs/specs/rewrite.md] SCENARIO: 47.31
#[tokio::test]
async fn test_a_request_on_a_message_that_is_not_the_last_one_is_refused_on_each_route() {
    let rewrite =
        Rewrite::after_a_narration(|model| model.narration(DRAFT_ONE).turn("You wait.")).await;
    let old = rewrite.last().id;
    let draft = rewrite.draft(old, "Make it longer", DRAFT_ONE).await;
    rewrite.act("wait").await;
    let newest = rewrite.last().id;
    let deleted = post_form(
        &rewrite.app,
        "/history/delete",
        &format!("message={newest}"),
    )
    .await;
    assert_eq!(deleted.status(), StatusCode::OK, "the delete is accepted");
    let chat_before = requests_of(&rewrite.chat(old));
    let swipes_before = rewrite.message(old).swipes.len();

    for message in [old, newest] {
        for (uri, words, body) in four_routes(&message.to_string(), draft) {
            let refused = post_form(&rewrite.app, uri, &body).await;
            assert_eq!(
                refused.status(),
                StatusCode::CONFLICT,
                "POST {uri} on {message}"
            );
            assert_eq!(
                error_lines_of(uri, &response_body(refused).await),
                [
                    format!("The last Message changed, so {words}."),
                    "The page showed a Message that is no longer the last one.".to_string()
                ],
                "POST {uri} on {message}"
            );
        }
    }
    assert_eq!(requests_of(&rewrite.chat(old)), chat_before);
    assert_eq!(rewrite.message(old).swipes.len(), swipes_before);
}

// [docs/specs/rewrite.md] SCENARIO: 47.32
#[tokio::test]
async fn test_each_route_is_refused_while_the_game_is_busy_before_its_other_checks() {
    let rewrite =
        Rewrite::after_a_narration(|model| model.narration(DRAFT_ONE).turn("You wait.")).await;
    let narration = rewrite.last().id;
    let draft = rewrite.draft(narration, "Make it longer", DRAFT_ONE).await;
    let chat_before = requests_of(&rewrite.chat(narration));
    let opening = rewrite.story()[0].id;
    let hold = rewrite.model.hold(Role::Narrator);
    assert!(
        post_action(&rewrite.app, "wait")
            .await
            .status()
            .is_success()
    );
    assert!(hold.wait_started(2000), "the Job reaches its narrator call");

    for message in [narration, opening] {
        for (uri, words, body) in four_routes(&message.to_string(), draft) {
            let refused = post_form(&rewrite.app, uri, &body).await;
            assert_eq!(
                refused.status(),
                StatusCode::CONFLICT,
                "POST {uri} on {message}"
            );
            assert_eq!(
                error_lines_of(uri, &response_body(refused).await),
                [
                    format!("The Game is busy, so {words}."),
                    "Still thinking...".to_string()
                ],
                "POST {uri} on {message}"
            );
        }
    }
    hold.release();
    rewrite.settle().await;
    assert_eq!(requests_of(&rewrite.chat(narration)), chat_before);
}

// [docs/specs/rewrite.md] SCENARIO: 47.33
#[tokio::test]
async fn test_a_request_that_names_no_message_or_no_number_is_refused() {
    let rewrite = Rewrite::after_a_narration(|model| model).await;

    for (uri, words, body) in [
        ("/rewrite", STARTED, "request=Shorter"),
        ("/rewrite/new-draft", STARTED, ""),
        ("/rewrite/show", SHOWN, "draft=1"),
        ("/rewrite/use", USED, "draft=1"),
    ] {
        let refused = post_form(&rewrite.app, uri, body).await;
        assert_eq!(refused.status(), StatusCode::BAD_REQUEST, "POST {uri}");
        assert_eq!(
            error_lines_of(uri, &response_body(refused).await),
            [format!(
                "{}: The request names no Message.",
                capitalized(words)
            )],
            "POST {uri}"
        );
    }
    for (uri, words, body) in four_routes("latest", 1) {
        let refused = post_form(&rewrite.app, uri, &body).await;
        assert_eq!(
            refused.status(),
            StatusCode::UNPROCESSABLE_ENTITY,
            "POST {uri}"
        );
        let lines = error_lines_of(uri, &response_body(refused).await);
        assert_eq!(lines[0], format!("{}.", capitalized(words)), "POST {uri}");
    }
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

// [docs/specs/rewrite.md] SCENARIO: 47.37
#[tokio::test]
async fn test_a_request_with_no_active_game_answers_400() {
    let app = TestAppBuilder::default_test()
        .storage(Arc::new(empty_sqlite_storage()))
        .skip_seeding(true)
        .build();

    for (uri, _words, body) in four_routes("1", 1) {
        let refused = post_form(&app, uri, &body).await;
        assert_eq!(refused.status(), StatusCode::BAD_REQUEST, "POST {uri}");
        let body = response_body(refused).await;
        assert!(body.contains("No active game"), "POST {uri}: {body}");
    }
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

// [docs/specs/rewrite.md] SCENARIO: 47.39
#[tokio::test]
async fn test_a_request_with_a_stale_game_header_is_refused_on_each_route() {
    let (app, state, _storage, second) = two_game_app();
    let message = story_of(&state).last().expect("a story").id;
    let stale = second.to_string();

    for (uri, words, body) in four_routes(&message.to_string(), 1) {
        let refused =
            post_form_with_headers(&app, uri, &body, &[(GAME_HEADER, stale.as_str())]).await;
        assert_eq!(refused.status(), StatusCode::CONFLICT, "POST {uri}");
        assert_eq!(
            error_lines_of(uri, &response_body(refused).await),
            [
                format!("The active Game changed, so {words}."),
                "The request named a Game that is no longer active.".to_string()
            ],
            "POST {uri}"
        );
    }
}
