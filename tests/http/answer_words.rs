use std::collections::BTreeSet;
use std::sync::Arc;

use axum::body::Body;
use axum::http::{Method, Request, StatusCode};
use tower::util::ServiceExt;

use chronicler_engine::adapters::driven::storage::{StorageCall, TestOverride};
use chronicler_engine::adapters::driving::http::utils::answer_words::ANSWER_WORDS;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::settings::TextCheckMode;
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::error::{EngineError, InternalError};
use chronicler_engine::test_support::{
    active_game_of, empty_sqlite_storage, ScriptedModel, TestAppBuilder, TestMap, TestPromptPreset,
};

use crate::screen::{
    assert_busy_routes_match_router, game_bound_rows, job_busy_rows, run_under_paused_autoplay,
    GAME_BOUND_READS, GAME_HEADER, STALE_GAME_LINE,
};
use crate::support::app_wiring::{app_with_model, two_game_app};
use crate::support::http_fixtures::{rename_body, story_of, world_form_body};
use crate::support::http_requests::{
    fetch_answer, fetch_part, get_with_headers, post_action, post_form, post_form_with_headers,
    response_body, wait_settled,
};
use crate::support::router_routes::is_dialog_get_route;

fn missing_item_post_rows() -> Vec<(&'static str, String, &'static str)> {
    vec![
        (
            "/worlds/no_such_world",
            world_form("Typed World"),
            "The World &quot;Typed World&quot; was not saved: World &#x27;no_such_world&#x27; not found.",
        ),
        (
            "/connections/no-such/edit",
            "conn_name=Typed&conn_provider=mock&conn_model=m&conn_api_key=&conn_base_url="
                .to_string(),
            "The Connection &quot;Typed&quot; was not saved: Connection not found.",
        ),
        (
            "/connections/no-such/delete",
            String::new(),
            "The Connection was not deleted: Connection not found.",
        ),
        (
            "/prompt-presets/does-not-exist",
            "name=Updated&instructions=Updated.&preset_type=system".to_string(),
            "The preset &quot;Updated&quot; was not saved: Preset not found.",
        ),
        (
            "/prompt-presets/does-not-exist/delete",
            String::new(),
            "The preset was not deleted: Preset not found.",
        ),
        (
            "/prompt-presets/does-not-exist/duplicate",
            String::new(),
            "The preset was not duplicated: Preset not found.",
        ),
        (
            "/prompt-presets/does-not-exist/mode-default",
            String::new(),
            "The preset was not made Mode default: Preset not found.",
        ),
    ]
}

const MISSING_OPENER_ROWS: &[(&str, &str)] = &[
    (
        "/fragment/games/999999/settings",
        "The form was not opened: Game not found.",
    ),
    (
        "/fragment/prompt-presets/no-such-preset/edit",
        "The form was not opened: Preset not found.",
    ),
    (
        "/fragment/prompt-presets/no-such-preset/view",
        "The form was not opened: Preset not found.",
    ),
    (
        "/worlds/no-such-world/edit",
        "The form was not opened: World &#x27;no-such-world&#x27; not found.",
    ),
    (
        "/fragment/connections/no-such-conn/edit",
        "The form was not opened: Connection not found.",
    ),
    (
        "/fragment/llm-messages/999999",
        "The form was not opened: LLM message not found.",
    ),
];

const LAST_MESSAGE_FORM_CASES: &[(&str, &str, &str)] = &[
    ("/history/delete", "", "The Message was not deleted."),
    ("/swipe/new", "", "The Retry was not started."),
    ("/retrigger", "", "The retrigger was not started."),
    ("/rewrite", "request=Shorter", "The Draft was not started."),
    ("/rewrite/new-draft", "", "The Draft was not started."),
    ("/rewrite/show", "draft=1", "The Draft was not shown."),
    ("/rewrite/use", "draft=1", "The Draft was not used."),
];

async fn send(
    app: &axum::Router,
    method: Method,
    uri: &str,
    form: &str,
) -> axum::response::Response<Body> {
    let request = Request::builder()
        .uri(uri)
        .method(method)
        .header("content-type", "application/x-www-form-urlencoded")
        .body(Body::from(form.to_string()))
        .unwrap();
    app.clone().oneshot(request).await.unwrap()
}

fn error_text_of(label: &str, body: &str) -> String {
    const OPEN: &str = "<div class=\"error-message\">";
    let text = body
        .strip_prefix(OPEN)
        .and_then(|rest| rest.strip_suffix("</div>"))
        .unwrap_or_else(|| panic!("{label}: the body is one error-message element: {body}"));
    assert!(
        !text.starts_with("Error: "),
        "{label}: the text carries no prefix: {text}"
    );
    text.to_string()
}

// [docs/specs/screen.md] SCENARIO: 16
#[tokio::test]
async fn test_each_kind_of_failed_request_answers_its_status_and_one_body() {
    let (app, state, _storage, second) = two_game_app();
    let active = active_game_of(&state).0;

    let invalid_value = post_form(
        &app,
        &format!("/games/{active}/settings"),
        &rename_body(&state, active, ""),
    )
    .await;
    assert_eq!(
        invalid_value.status(),
        StatusCode::BAD_REQUEST,
        "an invalid value"
    );
    assert!(invalid_value.headers().get("HX-Reswap").is_none());
    error_text_of("an invalid value", &response_body(invalid_value).await);

    let missing_posts = [("/history/999999", "text=Changed.".to_string())]
        .into_iter()
        .chain(
            missing_item_post_rows()
                .into_iter()
                .map(|(uri, body, _)| (uri, body)),
        );
    for (uri, body) in missing_posts {
        let missing_target = post_form(&app, uri, &body).await;
        assert_eq!(
            missing_target.status(),
            StatusCode::BAD_REQUEST,
            "POST {uri}: missing target"
        );
        assert!(missing_target.headers().get("HX-Reswap").is_none());
        error_text_of(uri, &response_body(missing_target).await);
    }

    for (uri, _) in MISSING_OPENER_ROWS {
        let request = Request::builder().uri(*uri).body(Body::empty()).unwrap();
        let response = app.clone().oneshot(request).await.unwrap();
        assert_eq!(
            response.status(),
            StatusCode::NOT_FOUND,
            "GET {uri}: an opener for a gone record"
        );
        assert!(response.headers().get("HX-Reswap").is_none());
        let body = response_body(response).await;
        assert!(
            !body.contains("<form"),
            "GET {uri}: a missing record renders no form: {body}"
        );
        error_text_of(uri, &body);
    }

    let stale = second.to_string();
    let refused =
        post_form_with_headers(&app, "/reset", "", &[(GAME_HEADER, stale.as_str())]).await;
    assert_eq!(refused.status(), StatusCode::CONFLICT, "a refusal");
    assert!(refused.headers().get("HX-Reswap").is_none());
    let text = error_text_of("a refusal", &response_body(refused).await);
    assert!(text.contains("The active Game changed"), "{text}");

    let (world_app, _state) = TestAppBuilder::default_test().build_with_state();
    let state_refusal = post_form(&world_app, "/worlds/test/delete", "").await;
    assert_eq!(
        state_refusal.status(),
        StatusCode::BAD_REQUEST,
        "a World that still has Games"
    );
    assert!(state_refusal.headers().get("HX-Reswap").is_none());
    let text = error_text_of("a World with Games", &response_body(state_refusal).await);
    assert!(text.contains("Cannot delete world with 1 game"), "{text}");

    let (failing_storage, failures) =
        chronicler_engine::test_support::empty_sqlite_storage().with_test_failures();
    let (failing_app, _state) = TestAppBuilder::default_test()
        .storage(Arc::new(failing_storage))
        .build_with_state();
    failures.set(
        StorageCall::SavePreset,
        TestOverride::internal("preset save failure"),
    );
    let failed = post_form(
        &failing_app,
        "/prompt-presets",
        "name=Fail+Preset&instructions=Will+fail.&preset_type=system",
    )
    .await;
    assert_eq!(
        failed.status(),
        StatusCode::INTERNAL_SERVER_ERROR,
        "an engine failure"
    );
    assert!(failed.headers().get("HX-Reswap").is_none());
    let text = error_text_of("an engine failure", &response_body(failed).await);
    assert!(text.contains("preset save failure"), "{text}");
}

pub(crate) fn error_lines_of(label: &str, body: &str) -> Vec<String> {
    error_text_of(label, body)
        .split('\n')
        .map(str::to_string)
        .collect()
}

pub(crate) fn words_of(route: &str) -> String {
    let row = ANSWER_WORDS
        .iter()
        .find(|row| row.route == route)
        .unwrap_or_else(|| panic!("the words table has a row for {route}"));
    format!("the {} {}", row.noun, row.predicate)
}

// [docs/specs/screen.md] SCENARIO: 17
#[tokio::test]
async fn test_a_refusal_names_what_was_not_done() {
    assert_a_stale_game_refusal_names_what_was_not_done_on_each_game_bound_route().await;
    assert_a_busy_refusal_names_what_was_not_done_on_each_route_that_a_job_refuses().await;
    assert_a_busy_refusal_names_what_was_not_done_during_an_autoplay_run().await;
}

async fn assert_a_stale_game_refusal_names_what_was_not_done_on_each_game_bound_route() {
    let (app, state, _storage, second) = two_game_app();
    let message = story_of(&state).last().expect("a story").id;
    let stale = second.to_string();
    for (route, uri, body) in game_bound_rows(message) {
        let response =
            post_form_with_headers(&app, &uri, &body, &[(GAME_HEADER, stale.as_str())]).await;
        assert_eq!(response.status(), StatusCode::CONFLICT, "stale {route}");
        assert_eq!(
            error_lines_of(route, &response_body(response).await),
            [
                format!("The active Game changed, so {}.", words_of(route)),
                STALE_GAME_LINE.to_string()
            ],
            "stale {route}"
        );
    }
    for route in GAME_BOUND_READS {
        let response = get_with_headers(&app, route, &[(GAME_HEADER, stale.as_str())]).await;
        assert_eq!(response.status(), StatusCode::CONFLICT, "stale GET {route}");
        assert_eq!(
            error_lines_of(route, &response_body(response).await),
            [
                format!("The active Game changed, so {}.", words_of(route)),
                STALE_GAME_LINE.to_string()
            ],
            "stale GET {route}"
        );
    }
}

async fn assert_a_busy_refusal_names_what_was_not_done_on_each_route_that_a_job_refuses() {
    assert_busy_routes_match_router();
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let hold = model.hold(Role::Narrator);
    let (busy_app, busy_state) = app_with_model(Arc::clone(&model));
    assert!(post_action(&busy_app, "look").await.status().is_success());
    assert!(hold.wait_started(1000), "the Job reaches its narrator call");
    let busy_message = story_of(&busy_state).last().expect("a story").id;
    let missing_message = busy_message + 999;
    for (route, uri, body) in job_busy_rows(busy_message, missing_message) {
        let response = post_form(&busy_app, &uri, &body).await;
        assert_eq!(response.status(), StatusCode::CONFLICT, "busy {route}");
        assert_eq!(
            error_lines_of(route, &response_body(response).await),
            [
                format!("The Game is busy, so {}.", words_of(route)),
                "Still thinking...".to_string()
            ],
            "busy {route}"
        );
    }
    hold.release();
    assert!(wait_settled(&busy_state, 2000).await, "the held Job ends");
}

async fn assert_a_busy_refusal_names_what_was_not_done_during_an_autoplay_run() {
    run_under_paused_autoplay(|run_app, rows| async move {
        for (route, uri, body) in rows {
            let save = post_form(&run_app, &uri, &body).await;
            assert_eq!(
                save.status(),
                StatusCode::CONFLICT,
                "{route} while the run holds the Game"
            );
            assert_eq!(
                error_lines_of(route, &response_body(save).await),
                [
                    format!("The Game is busy, so {}.", words_of(route)),
                    "Still thinking...".to_string()
                ],
                "{route} while the run holds the Game"
            );
        }
    })
    .await;
}

// [docs/specs/screen.md] SCENARIO: 18
#[tokio::test]
async fn test_the_first_line_of_a_failed_answer_says_what_was_not_done() {
    let (app, state, _storage, _second) = two_game_app();
    let active = active_game_of(&state).0;

    let invalid_value = post_form(
        &app,
        &format!("/games/{active}/settings"),
        &rename_body(&state, active, ""),
    )
    .await;
    assert_eq!(invalid_value.status(), StatusCode::BAD_REQUEST);
    assert_eq!(
        error_lines_of("an invalid value", &response_body(invalid_value).await),
        ["The Game settings were not saved: The Display name cannot be empty."],
        "an invalid answer keeps the engine's message in its one line"
    );

    let active_game = state
        .game_catalogue
        .game(chronicler_engine::domain::model::game::GameId(active))
        .expect("read the Game")
        .expect("the active Game exists");
    let row_button = post_form(&app, &format!("/games/{active}/delete"), "").await;
    assert_eq!(row_button.status(), StatusCode::BAD_REQUEST);
    assert_eq!(
        error_lines_of("a row button", &response_body(row_button).await),
        [format!(
            "The Game &quot;{}&quot; was not deleted: Cannot delete the active game.",
            active_game.display_name
        )],
        "a row button handler reads the name of its item on its failure path"
    );

    let message_request = post_form(&app, "/history/999999", "text=Changed.").await;
    assert_eq!(message_request.status(), StatusCode::BAD_REQUEST);
    assert_eq!(
        error_lines_of("a Message request", &response_body(message_request).await),
        ["The edit was not saved: Message not found."],
        "a Message request names no item"
    );

    for (uri, body, expected) in missing_item_post_rows() {
        let missing = post_form(&app, uri, &body).await;
        assert_eq!(missing.status(), StatusCode::BAD_REQUEST, "POST {uri}");
        let lines = error_lines_of(uri, &response_body(missing).await);
        assert_eq!(lines, [expected], "POST {uri}");
    }

    for (uri, expected) in MISSING_OPENER_ROWS {
        let (status, body) = fetch_answer(&app, uri).await;
        assert_eq!(status, StatusCode::NOT_FOUND, "GET {uri}");
        assert_eq!(error_lines_of(uri, &body), [*expected], "GET {uri}");
    }

    let (failing_storage, failures) =
        chronicler_engine::test_support::empty_sqlite_storage().with_test_failures();
    let failing_storage = Arc::new(failing_storage);
    let (failing_app, _state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&failing_storage))
        .build_with_state();
    failing_storage
        .save_preset(&TestPromptPreset::system("stored_preset", "Stored Preset"))
        .expect("seed preset");
    failing_storage
        .seed_world(
            &WorldCard {
                key: "stored_world".to_string(),
                name: "Stored World".to_string(),
                ..WorldCard::default()
            },
            &TestMap::single_room("start"),
        )
        .expect("seed world");
    assert!(
        post_form(
            &failing_app,
            "/connections/add",
            "conn_name=Stored+Conn&conn_provider=mock&conn_model=m&conn_api_key=&conn_base_url=",
        )
        .await
        .status()
        .is_success()
    );
    let settings_panel = fetch_part(&failing_app, "settings").await;
    let stored_conn_id = settings_panel
        .split(r#"hx-get="/fragment/connections/"#)
        .filter_map(|rest| rest.split("/edit").next())
        .find(|id| id.starts_with("conn-"))
        .expect("seeded Stored Conn id");

    failures.set(
        StorageCall::SavePreset,
        TestOverride::internal("preset save failure"),
    );
    for (uri, body, expected_line, stored_name) in [
        (
            "/prompt-presets",
            "name=Fail+%3Cb%3E&instructions=Will+fail.&preset_type=system".to_string(),
            "The preset &quot;Fail &lt;b&gt;&quot; was not saved.",
            None,
        ),
        (
            "/prompt-presets/stored_preset",
            "name=Fail+%3Cb%3E&instructions=Updated.&preset_type=system".to_string(),
            "The preset &quot;Fail &lt;b&gt;&quot; was not saved.",
            Some("Stored Preset"),
        ),
    ] {
        let failed = post_form(&failing_app, uri, &body).await;
        assert_eq!(
            failed.status(),
            StatusCode::INTERNAL_SERVER_ERROR,
            "POST {uri}"
        );
        let lines = error_lines_of(uri, &response_body(failed).await);
        assert_eq!(lines[0], expected_line, "POST {uri}");
        if let Some(stored) = stored_name {
            assert!(!lines[0].contains(stored), "POST {uri}: {lines:?}");
        }
        assert!(
            lines[1].contains("preset save failure"),
            "POST {uri}: {lines:?}"
        );
    }
    failures.clear_all();

    failures.set(
        StorageCall::CreateWorld,
        TestOverride::internal("world create failure"),
    );
    let created_world = world_form_with_key("fresh_key", "Fail <b>");
    let failed_world_create = post_form(&failing_app, "/worlds", &created_world).await;
    assert_eq!(
        failed_world_create.status(),
        StatusCode::INTERNAL_SERVER_ERROR
    );
    let lines = error_lines_of("/worlds", &response_body(failed_world_create).await);
    assert_eq!(
        lines[0],
        "The World &quot;Fail &lt;b&gt;&quot; was not created."
    );
    failures.clear_all();

    failures.set(
        StorageCall::UpdateWorld,
        TestOverride::internal("world save failure"),
    );
    let updated_world = world_form_with_key("stored_world", "Fail <b>");
    let failed_world_update = post_form(&failing_app, "/worlds/stored_world", &updated_world).await;
    assert_eq!(
        failed_world_update.status(),
        StatusCode::INTERNAL_SERVER_ERROR
    );
    let lines = error_lines_of("/worlds/:key", &response_body(failed_world_update).await);
    assert_eq!(
        lines[0],
        "The World &quot;Fail &lt;b&gt;&quot; was not saved."
    );
    assert!(!lines[0].contains("Stored World"), "{lines:?}");
    failures.clear_all();

    for (uri, stored_name) in [
        ("/connections/add".to_string(), None),
        (
            format!("/connections/{stored_conn_id}/edit"),
            Some("Stored Conn"),
        ),
    ] {
        let failed_conn = post_form(
            &failing_app,
            &uri,
            "conn_name=Fail+%3Cb%3E&conn_provider=bogus_provider&conn_model=m&conn_api_key=&conn_base_url=",
        )
        .await;
        assert_eq!(failed_conn.status(), StatusCode::BAD_REQUEST, "POST {uri}");
        let lines = error_lines_of(&uri, &response_body(failed_conn).await);
        assert!(
            lines[0].starts_with("The Connection &quot;Fail &lt;b&gt;&quot; was not saved:"),
            "POST {uri}: {lines:?}"
        );
        if let Some(stored) = stored_name {
            assert!(!lines[0].contains(stored), "POST {uri}: {lines:?}");
        }
    }

    let rejected = post_form(&app, "/games/abc/settings", "display_name=Renamed").await;
    assert_eq!(rejected.status(), StatusCode::BAD_REQUEST);
    let lines = error_lines_of("a rejection", &response_body(rejected).await);
    assert_eq!(
        lines[0], "The Game settings were not saved.",
        "an answer that no constructor built also gets the words of its route"
    );
    assert!(
        lines[1].contains("abc"),
        "the text of the rejection is the second line: {lines:?}"
    );
}

// [docs/specs/screen.md] SCENARIO: 19
#[tokio::test]
async fn test_a_request_that_names_no_last_message_is_invalid_on_each_route_that_needs_one() {
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let (app, state) = app_with_model(Arc::clone(&model));
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "the Job settles");
    let before = story_of(&state).len();

    for (uri, body, sentence) in LAST_MESSAGE_FORM_CASES {
        let prefix = sentence
            .strip_suffix('.')
            .expect("pinned route sentence ends with a period");
        let expected = format!("{prefix}: The request names no Message.");
        let response = post_form(&app, uri, body).await;
        assert_eq!(response.status(), StatusCode::BAD_REQUEST, "POST {uri}");
        let body = response_body(response).await;
        assert_eq!(error_lines_of(uri, &body), [expected], "POST {uri}");
    }
    assert_eq!(story_of(&state).len(), before, "the refusals wrote nothing");
}

const PINNED_WORDS: &[(&str, &str, &str)] = &[
    ("/action", "/action", "The Action was not sent."),
    ("/action/check", "/action/check", "The Action was not sent."),
    ("/autoplay", "/autoplay", "The Autoplay run did not start."),
    ("/swipe/new", "/swipe/new", "The Retry was not started."),
    ("/retrigger", "/retrigger", "The retrigger was not started."),
    ("/rewrite", "/rewrite", "The Draft was not started."),
    (
        "/rewrite/new-draft",
        "/rewrite/new-draft",
        "The Draft was not started.",
    ),
    ("/rewrite/show", "/rewrite/show", "The Draft was not shown."),
    ("/rewrite/use", "/rewrite/use", "The Draft was not used."),
    ("/reset", "/reset", "The Game was not reset."),
    (
        "/message/:id/swipe/:index",
        "/message/1/swipe/0",
        "The Swipe was not switched.",
    ),
    (
        "/message/:id/room",
        "/message/1/room",
        "The Room was not changed.",
    ),
    ("/history/:id", "/history/1", "The edit was not saved."),
    (
        "/history/delete",
        "/history/delete",
        "The Message was not deleted.",
    ),
    (
        "/status/reset-busy",
        "/status/reset-busy",
        "The Generation was not stopped.",
    ),
    ("/games", "/games", "The Game was not started."),
    (
        "/games/:id/switch",
        "/games/1/switch",
        "The Game was not switched.",
    ),
    (
        "/games/:id/delete",
        "/games/1/delete",
        "The Game was not deleted.",
    ),
    (
        "/games/:id/settings",
        "/games/1/settings",
        "The Game settings were not saved.",
    ),
    ("/worlds", "/worlds", "The World was not created."),
    ("/worlds/:key", "/worlds/test", "The World was not saved."),
    (
        "/worlds/:key/delete",
        "/worlds/test/delete",
        "The World was not deleted.",
    ),
    (
        "/worlds/:key/triggers",
        "/worlds/test/triggers",
        "The Trigger was not created.",
    ),
    (
        "/worlds/:key/triggers/:trigger_key",
        "/worlds/test/triggers/shopkeeper_greeting",
        "The Trigger was not saved.",
    ),
    (
        "/worlds/:key/triggers/:trigger_key/delete",
        "/worlds/test/triggers/shopkeeper_greeting/delete",
        "The Trigger was not deleted.",
    ),
    (
        "/worlds/:key/triggers/:trigger_key/move",
        "/worlds/test/triggers/shopkeeper_greeting/move",
        "The Trigger was not moved.",
    ),
    (
        "/worlds/:world_key/characters",
        "/worlds/test/characters",
        "The Character was not created.",
    ),
    (
        "/worlds/:world_key/characters/:key",
        "/worlds/test/characters/character_1",
        "The Character was not saved.",
    ),
    (
        "/worlds/:world_key/characters/:key/delete",
        "/worlds/test/characters/character_1/delete",
        "The Character was not deleted.",
    ),
    (
        "/worlds/:world_key/characters/:key/copy",
        "/worlds/test/characters/character_1/copy",
        "The Character was not copied.",
    ),
    (
        "/worlds/:world_key/personas",
        "/worlds/test/personas",
        "The Persona was not created.",
    ),
    (
        "/worlds/:world_key/personas/:key",
        "/worlds/test/personas/test_resident",
        "The Persona was not saved.",
    ),
    (
        "/worlds/:world_key/personas/:key/delete",
        "/worlds/test/personas/test_resident/delete",
        "The Persona was not deleted.",
    ),
    ("/personas", "/personas", "The Persona was not created."),
    (
        "/personas/:key",
        "/personas/test_player",
        "The Persona was not saved.",
    ),
    (
        "/personas/:key/delete",
        "/personas/test_player/delete",
        "The Persona was not deleted.",
    ),
    (
        "/worlds/:world_key/personas/:key/copy",
        "/worlds/test/personas/test_resident/copy",
        "The Persona was not copied.",
    ),
    (
        "/personas/:key/copy",
        "/personas/test_player/copy",
        "The Persona was not copied.",
    ),
    (
        "/connections/add",
        "/connections/add",
        "The Connection was not saved.",
    ),
    (
        "/connections/:id/edit",
        "/connections/c1/edit",
        "The Connection was not saved.",
    ),
    (
        "/connections/test",
        "/connections/test",
        "The Connection was not tested.",
    ),
    (
        "/connections/:id/test",
        "/connections/c1/test",
        "The Connection was not tested.",
    ),
    (
        "/connections/:id/delete",
        "/connections/c1/delete",
        "The Connection was not deleted.",
    ),
    (
        "/connections/set-narrator",
        "/connections/set-narrator",
        "The Narrator was not changed.",
    ),
    (
        "/connections/set-quantifier",
        "/connections/set-quantifier",
        "The Quantifier was not changed.",
    ),
    (
        "/connections/set-objective-check",
        "/connections/set-objective-check",
        "The Objective check was not changed.",
    ),
    (
        "/settings/text-check",
        "/settings/text-check",
        "The text-check setting was not saved.",
    ),
    (
        "/prompt-presets",
        "/prompt-presets",
        "The preset was not saved.",
    ),
    (
        "/prompt-presets/:id",
        "/prompt-presets/p1",
        "The preset was not saved.",
    ),
    (
        "/prompt-presets/:id/delete",
        "/prompt-presets/p1/delete",
        "The preset was not deleted.",
    ),
    (
        "/prompt-presets/:id/duplicate",
        "/prompt-presets/p1/duplicate",
        "The preset was not duplicated.",
    ),
    (
        "/prompt-presets/:id/mode-default",
        "/prompt-presets/p1/mode-default",
        "The preset was not made Mode default.",
    ),
    (
        "/fragment/games/new",
        "/fragment/games/new",
        "The form was not opened.",
    ),
    (
        "/fragment/games/:id/settings",
        "/fragment/games/1/settings",
        "The form was not opened.",
    ),
    (
        "/fragment/worlds/new",
        "/fragment/worlds/new",
        "The form was not opened.",
    ),
    (
        "/worlds/:key/edit",
        "/worlds/test/edit",
        "The form was not opened.",
    ),
    (
        "/fragment/worlds/:key/triggers/new",
        "/fragment/worlds/test/triggers/new",
        "The form was not opened.",
    ),
    (
        "/fragment/worlds/:key/triggers/:trigger_key/edit",
        "/fragment/worlds/test/triggers/shopkeeper_greeting/edit",
        "The form was not opened.",
    ),
    (
        "/fragment/worlds/:world_key/characters/new",
        "/fragment/worlds/test/characters/new",
        "The form was not opened.",
    ),
    (
        "/fragment/worlds/:world_key/characters/:key/edit",
        "/fragment/worlds/test/characters/character_1/edit",
        "The form was not opened.",
    ),
    (
        "/fragment/worlds/:world_key/characters/:key/delete",
        "/fragment/worlds/test/characters/character_1/delete",
        "The form was not opened.",
    ),
    (
        "/fragment/worlds/:world_key/characters/:key/copy",
        "/fragment/worlds/test/characters/character_1/copy",
        "The form was not opened.",
    ),
    (
        "/fragment/worlds/:world_key/personas/new",
        "/fragment/worlds/test/personas/new",
        "The form was not opened.",
    ),
    (
        "/fragment/worlds/:world_key/personas/:key/edit",
        "/fragment/worlds/test/personas/test_resident/edit",
        "The form was not opened.",
    ),
    (
        "/fragment/worlds/:world_key/personas/:key/copy",
        "/fragment/worlds/test/personas/test_resident/copy",
        "The form was not opened.",
    ),
    (
        "/fragment/personas/new",
        "/fragment/personas/new",
        "The form was not opened.",
    ),
    (
        "/fragment/personas/:key/copy",
        "/fragment/personas/test_player/copy",
        "The form was not opened.",
    ),
    (
        "/fragment/personas/:key/edit",
        "/fragment/personas/test_player/edit",
        "The form was not opened.",
    ),
    (
        "/fragment/connections/new",
        "/fragment/connections/new",
        "The form was not opened.",
    ),
    (
        "/fragment/connections/:id/edit",
        "/fragment/connections/c1/edit",
        "The form was not opened.",
    ),
    (
        "/fragment/prompt-presets/new",
        "/fragment/prompt-presets/new",
        "The form was not opened.",
    ),
    (
        "/fragment/prompt-presets/:id/edit",
        "/fragment/prompt-presets/p1/edit",
        "The form was not opened.",
    ),
    (
        "/fragment/prompt-presets/:id/view",
        "/fragment/prompt-presets/p1/view",
        "The form was not opened.",
    ),
    (
        "/fragment/llm-messages/:id",
        "/fragment/llm-messages/1",
        "The form was not opened.",
    ),
    (
        "/fragment/message/:id/room",
        "/fragment/message/1/room",
        "The form was not opened.",
    ),
    (
        "/debug/is_busy",
        "/debug/is_busy",
        "The busy state was not read.",
    ),
];

fn takes_get(route: &str) -> bool {
    is_dialog_get_route(route) || route == "/debug/is_busy"
}

// [docs/specs/screen.md] SCENARIO: 20
#[tokio::test]
async fn test_each_row_of_the_words_table_words_its_route() {
    assert_eq!(
        PINNED_WORDS
            .iter()
            .map(|(route, _, _)| *route)
            .collect::<BTreeSet<_>>(),
        ANSWER_WORDS
            .iter()
            .map(|row| row.route)
            .collect::<BTreeSet<_>>(),
        "the pinned list holds one sentence for each row of the words table, and no other"
    );
    assert_eq!(
        PINNED_WORDS.len(),
        ANSWER_WORDS.len(),
        "no route is pinned twice"
    );

    let (app, _state, _storage, _second) = two_game_app();
    for (route, uri, sentence) in PINNED_WORDS {
        let method = if takes_get(route) {
            Method::POST
        } else {
            Method::GET
        };
        let response = send(&app, method.clone(), uri, "").await;
        assert_eq!(
            response.status(),
            StatusCode::METHOD_NOT_ALLOWED,
            "{method} {uri} is a request that the route does not take"
        );
        assert_eq!(
            error_lines_of(route, &response_body(response).await),
            [*sentence],
            "the words of {route}"
        );
    }
}

fn planted_text(message: &str) -> String {
    EngineError::Internal(InternalError::new(message)).to_string()
}

struct HoldCase<'a> {
    label: &'static str,
    method: Method,
    uri: &'static str,
    form: &'a str,
    call: StorageCall,
}

fn world_form_with_key(key: &str, name: &str) -> String {
    let world = WorldCard {
        key: key.to_string(),
        name: name.to_string(),
        ..WorldCard::default()
    };
    world_form_body(&world, &TestMap::single_room("start"))
}

fn world_form(name: &str) -> String {
    world_form_with_key("test", name)
}

// [docs/specs/screen.md] SCENARIO: 21
#[tokio::test]
async fn test_the_second_line_of_a_failed_answer_holds_only_the_engine_text() {
    let world_create = world_form_with_key("fresh_world", "Typed");
    let world_update = world_form("Typed");
    let cases = [
        HoldCase {
            label: "the text-check save",
            method: Method::POST,
            uri: "/settings/text-check",
            form: "check_mode=spell",
            call: StorageCall::UpdateSettings,
        },
        HoldCase {
            label: "the LLM record opener",
            method: Method::GET,
            uri: "/fragment/llm-messages/1",
            form: "",
            call: StorageCall::GetLlmMessage,
        },
        HoldCase {
            label: "the preset View opener",
            method: Method::GET,
            uri: "/fragment/prompt-presets/seed_ref/view",
            form: "",
            call: StorageCall::GetPreset,
        },
        HoldCase {
            label: "the preset edit",
            method: Method::POST,
            uri: "/prompt-presets/seed_ref",
            form: "name=Changed&instructions=Updated.&preset_type=system",
            call: StorageCall::SavePreset,
        },
        HoldCase {
            label: "the preset Delete",
            method: Method::POST,
            uri: "/prompt-presets/seed_ref/delete",
            form: "",
            call: StorageCall::DeletePreset,
        },
        HoldCase {
            label: "the preset Duplicate",
            method: Method::POST,
            uri: "/prompt-presets/seed_ref/duplicate",
            form: "",
            call: StorageCall::GetPreset,
        },
        HoldCase {
            label: "the preset Mode default",
            method: Method::POST,
            uri: "/prompt-presets/seed_ref/mode-default",
            form: "",
            call: StorageCall::UpdateSettings,
        },
        HoldCase {
            label: "the reset, read",
            method: Method::POST,
            uri: "/reset",
            form: "",
            call: StorageCall::GetGame,
        },
        HoldCase {
            label: "the Game settings opener, game",
            method: Method::GET,
            uri: "/fragment/games/1/settings",
            form: "",
            call: StorageCall::GetGame,
        },
        HoldCase {
            label: "the Game settings opener, presets",
            method: Method::GET,
            uri: "/fragment/games/1/settings",
            form: "",
            call: StorageCall::ListPresets,
        },
        HoldCase {
            label: "the New Game opener, worlds",
            method: Method::GET,
            uri: "/fragment/games/new",
            form: "",
            call: StorageCall::ListWorlds,
        },
        HoldCase {
            label: "the New Game opener, presets",
            method: Method::GET,
            uri: "/fragment/games/new",
            form: "",
            call: StorageCall::ListPresets,
        },
        HoldCase {
            label: "the New Game opener, personas",
            method: Method::GET,
            uri: "/fragment/games/new",
            form: "",
            call: StorageCall::ListPersonas,
        },
        HoldCase {
            label: "the World create",
            method: Method::POST,
            uri: "/worlds",
            form: &world_create,
            call: StorageCall::CreateWorld,
        },
        HoldCase {
            label: "the World Edit opener",
            method: Method::GET,
            uri: "/worlds/test/edit",
            form: "",
            call: StorageCall::GetWorld,
        },
        HoldCase {
            label: "the World update, read",
            method: Method::POST,
            uri: "/worlds/test",
            form: &world_update,
            call: StorageCall::GetWorld,
        },
        HoldCase {
            label: "the World update, write",
            method: Method::POST,
            uri: "/worlds/test",
            form: &world_update,
            call: StorageCall::UpdateWorld,
        },
        HoldCase {
            label: "the World delete",
            method: Method::POST,
            uri: "/worlds/test/delete",
            form: "",
            call: StorageCall::DeleteWorld,
        },
        HoldCase {
            label: "the connection delete",
            method: Method::POST,
            uri: "/connections/openrouter-euryale/delete",
            form: "",
            call: StorageCall::UpdateSettings,
        },
    ];

    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let storage = Arc::new(storage);
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    storage
        .save_preset(&TestPromptPreset::system("seed_ref", "Seed"))
        .expect("seed a preset");

    for case in cases {
        failures.clear_all();
        failures.set(case.call, TestOverride::internal("planted failure"));

        let response = send(&app, case.method.clone(), case.uri, case.form).await;
        assert_eq!(
            response.status(),
            StatusCode::INTERNAL_SERVER_ERROR,
            "{}: the engine failed",
            case.label
        );
        assert!(
            response.headers().get("HX-Reswap").is_none(),
            "{}: no HX-Reswap on failure",
            case.label
        );
        let raw_body = response_body(response).await;
        assert!(
            !raw_body.contains("text-check-card") && !raw_body.contains("preset-card"),
            "{}: no card markup on failure: {raw_body}",
            case.label
        );
        let lines = error_lines_of(case.label, &raw_body);
        assert_eq!(
            lines.get(1).map(String::as_str),
            Some(planted_text("planted failure").as_str()),
            "{}: the second line is the engine's text and no more: {lines:?}",
            case.label
        );
    }

    failures.clear_all();
    assert_eq!(
        state.settings().expect("read settings").text_check.mode,
        TextCheckMode::Disabled,
        "a failed text-check save keeps the stored mode unchanged"
    );
    let presets = fetch_part(&app, "prompt-presets").await;
    assert!(
        presets.contains("Seed") && !presets.contains("Changed"),
        "failed edit and delete kept the Seed preset untouched: {presets}"
    );
}

// [docs/specs/screen.md] SCENARIO: 22
#[tokio::test]
async fn test_a_message_that_is_not_a_number_answers_422_with_the_words_of_its_route() {
    let (app, state, _storage, _second) = two_game_app();
    let before = story_of(&state).len();

    for (uri, extra, sentence) in LAST_MESSAGE_FORM_CASES {
        let body = if extra.is_empty() {
            "message=latest".to_string()
        } else {
            format!("message=latest&{extra}")
        };
        let response = post_form(&app, uri, &body).await;
        assert_eq!(
            response.status(),
            StatusCode::UNPROCESSABLE_ENTITY,
            "POST {uri} with a message that is not a number"
        );
        let lines = error_lines_of(uri, &response_body(response).await);
        assert_eq!(lines[0], *sentence, "the words of {uri}");
        assert!(
            lines.len() == 2 && lines[1].contains("form body"),
            "the second line holds the text of the rejection: {lines:?}"
        );
    }
    assert_eq!(story_of(&state).len(), before, "the answers wrote nothing");
}

// [docs/specs/screen.md] SCENARIO: 23
#[tokio::test]
async fn test_a_form_post_with_no_content_type_answers_415_with_the_words_of_its_route() {
    let (app, state, _storage, _second) = two_game_app();
    let active = active_game_of(&state).0;
    let before = story_of(&state).len();

    for (uri, sentence) in [
        (
            "/history/delete".to_string(),
            "The Message was not deleted.",
        ),
        (
            format!("/games/{active}/settings"),
            "The Game settings were not saved.",
        ),
    ] {
        let request = Request::builder()
            .uri(&uri)
            .method(Method::POST)
            .body(Body::from("message=1"))
            .unwrap();
        let response = app.clone().oneshot(request).await.unwrap();
        assert_eq!(
            response.status(),
            StatusCode::UNSUPPORTED_MEDIA_TYPE,
            "POST {uri} with no form Content-Type"
        );
        let lines = error_lines_of(&uri, &response_body(response).await);
        assert_eq!(lines[0], sentence, "the words of {uri}");
        assert!(
            lines.len() == 2 && lines[1].contains("Content-Type"),
            "the second line holds the text of the rejection: {lines:?}"
        );
    }
    assert_eq!(story_of(&state).len(), before, "the answers wrote nothing");
}

// [docs/specs/screen.md] SCENARIO: 24
#[tokio::test]
async fn test_a_long_rejection_reaches_the_second_line_whole() {
    let (app, _state, _storage, _second) = two_game_app();
    let letters = "x".repeat(2000);

    let response = post_form(&app, &format!("/history/{letters}"), "text=Changed.").await;
    assert_eq!(
        response.status(),
        StatusCode::BAD_REQUEST,
        "POST /history/{{id}} with an id that is no number"
    );
    let lines = error_lines_of("/history/:id", &response_body(response).await);
    assert_eq!(lines[0], "The edit was not saved.");
    assert!(
        lines.len() == 2 && lines[1].contains(&letters),
        "the second line holds the whole text of the rejection: {lines:?}"
    );
}

// [docs/specs/screen.md] SCENARIO: 26
#[tokio::test]
async fn test_a_stale_or_deleted_message_is_refused_on_each_last_message_route() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn("First narration.")
            .narration("Draft one.")
            .turn("Second narration."),
    );
    let (app, state) = app_with_model(Arc::clone(&model));
    let game = active_game_of(&state);

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "first Job settles");
    let old = story_of(&state).last().expect("first narration").id;
    assert!(
        post_form(
            &app,
            "/rewrite",
            &format!("message={old}&request=Make+it+longer"),
        )
        .await
        .status()
        .is_success()
    );
    assert!(wait_settled(&state, 2000).await, "draft Job settles");
    let draft = state
        .game_view_query
        .rewrite_panel(game, old)
        .expect("panel reads")
        .expect("Message exists")
        .chat
        .requests[0]
        .drafts[0]
        .id;

    assert!(post_action(&app, "wait").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "second Job settles");
    let deleted = story_of(&state).last().expect("second narration").id;
    assert_eq!(
        post_form(&app, "/history/delete", &format!("message={deleted}"))
            .await
            .status(),
        StatusCode::OK
    );

    let story_before = story_of(&state);
    let chat_before = state
        .game_view_query
        .rewrite_panel(game, old)
        .expect("panel reads")
        .expect("Message exists")
        .chat
        .requests
        .len();

    for message in [old, deleted] {
        for (route, uri, body) in [
            (
                "/history/delete",
                "/history/delete".to_string(),
                format!("message={message}"),
            ),
            (
                "/swipe/new",
                "/swipe/new".to_string(),
                format!("message={message}"),
            ),
            (
                "/retrigger",
                "/retrigger".to_string(),
                format!("message={message}"),
            ),
            (
                "/message/:id/swipe/:index",
                format!("/message/{message}/swipe/0"),
                String::new(),
            ),
            (
                "/message/:id/room",
                format!("/message/{message}/room"),
                "room_id=room_1".to_string(),
            ),
            (
                "/rewrite",
                "/rewrite".to_string(),
                format!("message={message}&request=Shorter"),
            ),
            (
                "/rewrite/new-draft",
                "/rewrite/new-draft".to_string(),
                format!("message={message}"),
            ),
            (
                "/rewrite/show",
                "/rewrite/show".to_string(),
                format!("message={message}&draft={draft}"),
            ),
            (
                "/rewrite/use",
                "/rewrite/use".to_string(),
                format!("message={message}&draft={draft}"),
            ),
        ] {
            let refused = post_form(&app, &uri, &body).await;
            assert_eq!(
                refused.status(),
                StatusCode::CONFLICT,
                "POST {uri} on {message}"
            );
            assert_eq!(
                error_lines_of(route, &response_body(refused).await),
                [
                    format!("The last Message changed, so {}.", words_of(route)),
                    "The page showed a Message that is no longer the last one.".to_string(),
                ],
                "POST {uri} on {message}"
            );
        }
    }
    assert_eq!(
        story_of(&state),
        story_before,
        "stale or deleted Message refusals keep the story log unchanged"
    );
    assert_eq!(
        state
            .game_view_query
            .rewrite_panel(game, old)
            .expect("panel reads")
            .expect("Message exists")
            .chat
            .requests
            .len(),
        chat_before,
        "stale or deleted Message refusals add no rewrite request"
    );
}
