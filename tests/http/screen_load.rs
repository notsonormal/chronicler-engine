use std::sync::Arc;

use axum::body::Body;
use axum::http::{Request, StatusCode};
use tower::util::ServiceExt;

use chronicler_engine::adapters::driven::storage::{StorageCall, TestOverride};
use chronicler_engine::adapters::driving::http::builders::router::build_router;
use chronicler_engine::test_support::{active_game_of, empty_sqlite_storage, TestAppBuilder};

use crate::support::app_wiring::two_game_app;
use crate::support::http_fixtures::{break_start_room, rename_body};
use crate::support::http_requests::{post_form, response_body, templates_of};

async fn get(app: &axum::Router, uri: &str) -> axum::response::Response<Body> {
    let request = Request::builder().uri(uri).body(Body::empty()).unwrap();
    app.clone().oneshot(request).await.unwrap()
}

async fn stamp_of_changes(app: &axum::Router) -> String {
    let answer: serde_json::Value =
        serde_json::from_str(&response_body(get(app, "/changes").await).await).unwrap();
    format!(
        "{}:{}",
        answer["server"].as_str().unwrap(),
        answer["revision"].as_u64().unwrap()
    )
}

fn header_text(response: &axum::response::Response<Body>, name: &str) -> String {
    response
        .headers()
        .get(name)
        .unwrap_or_else(|| panic!("the answer carries {name}"))
        .to_str()
        .unwrap()
        .to_string()
}

fn revision_of(stamp: &str) -> u64 {
    stamp.rsplit_once(':').unwrap().1.parse().unwrap()
}

fn assert_header_names_the_game(header: &str, name: &str) {
    let shown = header
        .split_once(r#"<span class="game-name">"#)
        .and_then(|(_, rest)| rest.split_once("</span>"))
        .map(|(shown, _)| shown)
        .unwrap_or_else(|| panic!("the header names the Game in `.game-name`: {header}"));
    assert_eq!(shown, name, "the header names the Game: {header}");
    for control in ["<button", "<a ", "<select", "<input", "hx-"] {
        assert!(
            !header.contains(control),
            "the header is a plain line, so it holds no `{control}`: {header}"
        );
    }
}

// [docs/specs/screen.md] SCENARIO: 45.8
#[tokio::test]
async fn test_a_screen_load_answers_one_template_for_each_named_part_in_the_order_asked() {
    let (app, state, _storage, _second) = two_game_app();

    let response = get(&app, "/screen?parts=status-display,header,story-log").await;

    assert_eq!(response.status(), StatusCode::OK);
    let stamp = header_text(&response, "x-revision");
    assert!(
        stamp.rsplit_once(':').is_some_and(|(server, revision)| {
            !server.is_empty() && revision.parse::<u64>().is_ok()
        }),
        "X-Revision has the form <server>:<revision>, got {stamp:?}"
    );
    assert_eq!(
        header_text(&response, "x-game"),
        active_game_of(&state).0.to_string()
    );
    let names: Vec<String> = templates_of(&response_body(response).await)
        .into_iter()
        .map(|(name, _)| name)
        .collect();
    assert_eq!(names, ["status-display", "header", "story-log"]);
}

// [docs/specs/screen.md] SCENARIO: 45.10
#[tokio::test]
async fn test_a_missing_unknown_or_repeated_part_name_answers_400_and_renders_nothing() {
    let (app, _state, _storage, _second) = two_game_app();
    let before = stamp_of_changes(&app).await;

    for uri in [
        "/screen",
        "/screen?parts=",
        "/screen?parts=story-log,not-a-part",
        "/screen?parts=header,story-log,header",
    ] {
        let response = get(&app, uri).await;
        assert_eq!(response.status(), StatusCode::BAD_REQUEST, "{uri}");
        let body = response_body(response).await;
        assert!(!body.contains("<template"), "{uri} renders no part: {body}");
    }
    assert_eq!(stamp_of_changes(&app).await, before);
}

// [docs/specs/screen.md] SCENARIO: 45.11
#[tokio::test]
async fn test_one_part_that_fails_to_render_fails_the_whole_screen() {
    let storage = Arc::new(empty_sqlite_storage());
    let app = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build();
    storage.add_failure(
        StorageCall::GetSettings,
        TestOverride::internal("settings read failure"),
    );

    let response = get(&app, "/screen?parts=header,settings").await;

    assert_eq!(response.status(), StatusCode::INTERNAL_SERVER_ERROR);
    assert!(
        response.headers().get("HX-Reswap").is_none(),
        "a failed screen load steers no swap"
    );
    let body = response_body(response).await;
    assert!(
        body.contains("settings read failure"),
        "the body names the failure: {body}"
    );
    assert!(!body.contains("<template"), "no part is answered: {body}");

    let header_only = get(&app, "/screen?parts=header").await;
    assert_eq!(header_only.status(), StatusCode::OK);

    let sidebar_storage = Arc::new(empty_sqlite_storage());
    let sidebar_state = TestAppBuilder::default_test()
        .storage(Arc::clone(&sidebar_storage))
        .build_service();
    break_start_room(
        &sidebar_storage,
        active_game_of(&sidebar_state),
        "non_existent_room",
    );
    let sidebar_app = build_router(sidebar_state);
    let sidebar_resp = get(&sidebar_app, "/screen?parts=visual-sidebar").await;
    assert_eq!(sidebar_resp.status(), StatusCode::INTERNAL_SERVER_ERROR);
    assert!(sidebar_resp.headers().get("HX-Reswap").is_none());
    let sidebar = response_body(sidebar_resp).await;
    assert!(
        sidebar.contains(r#"class="error-message""#) && sidebar.contains("non_existent_room"),
        "visual-sidebar failure renders an error fragment naming the failure: {sidebar}"
    );
    assert!(
        !sidebar.contains(r#"id="visual-sidebar""#) && !sidebar.contains("<template"),
        "failed visual-sidebar renders no panel markup: {sidebar}"
    );

    let (fail_storage, failures) = empty_sqlite_storage().with_test_failures();
    let (fail_app, _fail_state) = TestAppBuilder::default_test()
        .storage(Arc::new(fail_storage))
        .build_with_state();
    for (part, call) in [
        ("settings", StorageCall::GetSettings),
        ("prompt-presets", StorageCall::GetSettings),
        ("worlds", StorageCall::ListWorlds),
        ("games", StorageCall::ListSavedGames),
    ] {
        failures.clear_all();
        failures.set(call, TestOverride::internal("the data is unreadable"));
        let resp = get(&fail_app, &format!("/screen?parts={part}")).await;
        assert_eq!(
            resp.status(),
            StatusCode::INTERNAL_SERVER_ERROR,
            "{part}: failed panel load answers 500"
        );
        assert!(
            resp.headers().get("HX-Reswap").is_none(),
            "{part}: failed panel load steers no swap"
        );
        let panel = response_body(resp).await;
        assert!(
            panel.contains(r#"class="error-message""#) && panel.contains("the data is unreadable"),
            "{part}: body is an error fragment naming the failure: {panel}"
        );
        assert!(
            !panel.contains("<template") && !panel.contains(r#"id="subtab-connections""#),
            "{part}: failed panel renders no panel markup: {panel}"
        );
    }
}

// [docs/specs/screen.md] SCENARIO: 45.16
#[tokio::test]
async fn test_a_part_whose_read_fails_answers_the_failure_of_that_read_not_a_configuration_error() {
    for (part, read) in [
        ("failure-banner", StorageCall::NewestLlmMessageOfRole),
        ("settings", StorageCall::NewestLlmMessageOfRole),
        ("llm-messages", StorageCall::ListLatestLlmMessages),
    ] {
        let storage = Arc::new(empty_sqlite_storage());
        let app = TestAppBuilder::default_test()
            .storage(Arc::clone(&storage))
            .build();
        storage.add_failure(read, TestOverride::internal("messages read failure"));

        let response = get(&app, &format!("/screen?parts={part}")).await;

        assert_eq!(
            response.status(),
            StatusCode::INTERNAL_SERVER_ERROR,
            "{part}"
        );
        let body = response_body(response).await;
        assert!(
            body.contains("messages read failure"),
            "{part}: the body names the failure: {body}"
        );
        assert!(
            !body.contains("Configuration error"),
            "{part}: a read failure is not a configuration error: {body}"
        );
    }
}

// [docs/specs/screen.md] SCENARIO: 45.14
#[tokio::test]
async fn test_the_worlds_part_fails_when_the_games_that_it_counts_cannot_be_read() {
    let storage = Arc::new(empty_sqlite_storage());
    let app = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build();
    storage.add_failure(
        StorageCall::ListGames,
        TestOverride::internal("games read failure"),
    );

    let response = get(&app, "/screen?parts=worlds").await;

    assert_eq!(response.status(), StatusCode::INTERNAL_SERVER_ERROR);
    let body = response_body(response).await;
    assert!(
        body.contains("games read failure"),
        "the body names the failure: {body}"
    );
    assert!(!body.contains("<template"), "no part is answered: {body}");
}

// [docs/specs/screen.md] SCENARIO: 45.12
#[tokio::test]
async fn test_a_screen_carries_the_revision_of_the_changes_route_and_a_write_moves_it() {
    let (app, state) = TestAppBuilder::default_test().build_with_state();
    let active = active_game_of(&state).0;

    let first = get(&app, "/screen?parts=header").await;
    let first_stamp = header_text(&first, "x-revision");
    assert_eq!(first_stamp, stamp_of_changes(&app).await);

    let renamed = post_form(
        &app,
        &format!("/games/{active}/settings"),
        &rename_body(&state, active, "Renamed Realm"),
    )
    .await;
    assert_eq!(renamed.status(), StatusCode::OK);
    let second = get(&app, "/screen?parts=header").await;
    let second_stamp = header_text(&second, "x-revision");
    assert!(
        revision_of(&second_stamp) > revision_of(&first_stamp),
        "a write moves the revision: {first_stamp} then {second_stamp}"
    );
    let header = templates_of(&response_body(second).await);
    assert_header_names_the_game(&header[0].1, "Renamed Realm");
}

// [docs/specs/screen.md] SCENARIO: 45.13
#[tokio::test]
async fn test_with_no_active_game_the_game_parts_render_empty_and_the_others_render() {
    let app = TestAppBuilder::default_test()
        .storage(Arc::new(empty_sqlite_storage()))
        .skip_seeding(true)
        .build();

    let response = get(
        &app,
        "/screen?parts=header,story-log,visual-sidebar,options-dock,status-display,games",
    )
    .await;

    assert_eq!(response.status(), StatusCode::OK);
    assert_eq!(header_text(&response, "x-game"), "");
    let parts = templates_of(&response_body(response).await);
    let content = |name: &str| {
        parts
            .iter()
            .find(|(part, _)| part == name)
            .unwrap_or_else(|| panic!("the screen answers {name}"))
            .1
            .clone()
    };
    assert_header_names_the_game(&content("header"), "No active game");
    for empty in ["story-log", "visual-sidebar", "options-dock"] {
        assert_eq!(content(empty), "", "{empty} renders empty");
    }
    assert!(content("status-display").contains("Ready"));
    assert!(
        content("games").contains("New Game"),
        "the Games panel still offers a new Game: {}",
        content("games")
    );
}
