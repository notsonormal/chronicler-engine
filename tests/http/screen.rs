use std::collections::BTreeSet;
use std::sync::Arc;

use axum::body::Body;
use axum::http::{Request, StatusCode};
use serde_json::Value;
use tower::util::ServiceExt;

use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::test_support::{
    active_game_of, empty_sqlite_storage, ScriptedModel, TestAppBuilder, TestDataBuilder, TestMap,
    TestWorld,
};

use crate::answer_words::{error_lines_of, words_of};
use crate::support::app_wiring::{app_with_model, two_game_app};
use crate::support::http_assertions::assert_still_thinking;
use crate::support::http_fixtures::{game_settings_body, rename_body, story_of};
use crate::support::http_requests::{
    post_action, post_form, post_form_with_headers, response_body, wait_for_jobs, wait_settled,
    get_with_headers,
};
use crate::support::router_routes::router_routes_of_method;

pub(crate) const GAME_HEADER: &str = "x-chronicler-game";
const REVISION_HEADER: &str = "x-revision";
pub(crate) const STALE_GAME_LINE: &str = "The request named a Game that is no longer active.";

async fn stamp_of_changes(app: &axum::Router) -> String {
    let request = Request::builder()
        .uri("/changes")
        .body(Body::empty())
        .unwrap();
    let response = app.clone().oneshot(request).await.unwrap();
    let answer: Value = serde_json::from_str(&response_body(response).await)
        .expect("GET /changes answers a JSON object");
    format!(
        "{}:{}",
        answer["server"]
            .as_str()
            .expect("the answer names the server"),
        answer["revision"]
            .as_u64()
            .expect("the answer holds the revision"),
    )
}

fn revision_header_of(response: &axum::response::Response<Body>, label: &str) -> String {
    let stamp = response
        .headers()
        .get(REVISION_HEADER)
        .unwrap_or_else(|| panic!("{label}: the answer carries X-Revision"))
        .to_str()
        .expect("X-Revision is text")
        .to_string();
    let (server, revision) = stamp
        .rsplit_once(':')
        .unwrap_or_else(|| panic!("{label}: the stamp is <server>:<revision>, got {stamp:?}"));
    assert!(
        !server.is_empty(),
        "{label}: the stamp names the server: {stamp:?}"
    );
    revision
        .parse::<u64>()
        .unwrap_or_else(|_| panic!("{label}: the revision is a whole number: {stamp:?}"));
    stamp
}

fn game_bound_routes_of_router() -> BTreeSet<&'static str> {
    let source = include_str!("../../src/adapters/driving/http/builders/router.rs");
    let start = source
        .find("fn game_bound_routes")
        .expect("the router builds its Game-bound routes in one function");
    let body = &source[start..];
    let end = body
        .find(".route_layer(")
        .expect("the Game layer follows the routes");
    body[..end]
        .split(".route(")
        .skip(1)
        .filter_map(|call| call.split('"').nth(1))
        .collect()
}

// [docs/specs/screen.md] SCENARIO: 1
#[tokio::test]
async fn test_every_post_route_answers_with_the_revision_stamp() {
    let (app, state, _storage, second) = two_game_app();
    let active = active_game_of(&state).0;
    let message = story_of(&state).last().expect("a story").id;
    let idle_rows: Vec<(&str, String, String)> = vec![
        (
            "/action/check",
            "/action/check".into(),
            "command=look".into(),
        ),
        (
            "/message/:id/swipe/:index",
            format!("/message/{message}/swipe/0"),
            String::new(),
        ),
        (
            "/message/:id/room",
            format!("/message/{message}/room"),
            "room_id=room_1".into(),
        ),
        (
            "/history/:id",
            format!("/history/{message}"),
            "text=Edited".into(),
        ),
        (
            "/games/:id/settings",
            format!("/games/{active}/settings"),
            String::new(),
        ),
        ("/worlds", "/worlds".into(), String::new()),
        (
            "/worlds/:key",
            "/worlds/no-such-world".into(),
            String::new(),
        ),
        (
            "/worlds/:key/delete",
            "/worlds/no-such-world/delete".into(),
            String::new(),
        ),
        (
            "/worlds/:key/triggers",
            "/worlds/no-such-world/triggers".into(),
            String::new(),
        ),
        (
            "/worlds/:key/triggers/:trigger_key",
            "/worlds/no-such-world/triggers/no-such".into(),
            String::new(),
        ),
        (
            "/worlds/:key/triggers/:trigger_key/delete",
            "/worlds/no-such-world/triggers/no-such/delete".into(),
            String::new(),
        ),
        (
            "/worlds/:key/triggers/:trigger_key/move",
            "/worlds/no-such-world/triggers/no-such/move".into(),
            String::new(),
        ),
        (
            "/worlds/:world_key/characters",
            "/worlds/no-such-world/characters".into(),
            String::new(),
        ),
        (
            "/worlds/:world_key/characters/:key",
            "/worlds/no-such-world/characters/no-such".into(),
            String::new(),
        ),
        (
            "/worlds/:world_key/characters/:key/delete",
            "/worlds/no-such-world/characters/no-such/delete".into(),
            String::new(),
        ),
        (
            "/worlds/:world_key/characters/:key/copy",
            "/worlds/no-such-world/characters/no-such/copy".into(),
            String::new(),
        ),
        (
            "/worlds/:world_key/personas",
            "/worlds/no-such-world/personas".into(),
            String::new(),
        ),
        (
            "/worlds/:world_key/personas/:key",
            "/worlds/no-such-world/personas/no-such".into(),
            String::new(),
        ),
        (
            "/worlds/:world_key/personas/:key/delete",
            "/worlds/no-such-world/personas/no-such/delete".into(),
            String::new(),
        ),
        ("/personas", "/personas".into(), String::new()),
        ("/personas/:key", "/personas/no-such".into(), String::new()),
        (
            "/personas/:key/delete",
            "/personas/no-such/delete".into(),
            String::new(),
        ),
        (
            "/worlds/:world_key/personas/:key/copy",
            "/worlds/no-such-world/personas/no-such/copy".into(),
            String::new(),
        ),
        (
            "/personas/:key/copy",
            "/personas/no-such/copy".into(),
            String::new(),
        ),
        (
            "/connections/add",
            "/connections/add".into(),
            "conn_name=Alpha&conn_provider=mock&conn_model=m&conn_api_key=&conn_base_url=".into(),
        ),
        (
            "/connections/test",
            "/connections/test".into(),
            "conn_name=Alpha&conn_provider=mock&conn_model=m&conn_api_key=&conn_base_url=".into(),
        ),
        (
            "/connections/:id/test",
            "/connections/no-such/test".into(),
            String::new(),
        ),
        (
            "/connections/:id/edit",
            "/connections/no-such/edit".into(),
            String::new(),
        ),
        (
            "/connections/:id/delete",
            "/connections/no-such/delete".into(),
            String::new(),
        ),
        (
            "/connections/set-narrator",
            "/connections/set-narrator".into(),
            String::new(),
        ),
        (
            "/connections/set-quantifier",
            "/connections/set-quantifier".into(),
            String::new(),
        ),
        (
            "/connections/set-objective-check",
            "/connections/set-objective-check".into(),
            String::new(),
        ),
        (
            "/settings/text-check",
            "/settings/text-check".into(),
            String::new(),
        ),
        ("/prompt-presets", "/prompt-presets".into(), String::new()),
        (
            "/prompt-presets/:id",
            "/prompt-presets/no-such".into(),
            String::new(),
        ),
        (
            "/prompt-presets/:id/delete",
            "/prompt-presets/no-such/delete".into(),
            String::new(),
        ),
        (
            "/prompt-presets/:id/duplicate",
            "/prompt-presets/no-such/duplicate".into(),
            String::new(),
        ),
        (
            "/prompt-presets/:id/mode-default",
            "/prompt-presets/no-such/mode-default".into(),
            String::new(),
        ),
        (
            "/history/delete",
            "/history/delete".into(),
            format!("message={message}"),
        ),
        (
            "/rewrite",
            "/rewrite".into(),
            format!("message={message}&request="),
        ),
        (
            "/rewrite/new-draft",
            "/rewrite/new-draft".into(),
            format!("message={message}"),
        ),
        (
            "/rewrite/show",
            "/rewrite/show".into(),
            format!("message={message}&draft=999"),
        ),
        (
            "/rewrite/use",
            "/rewrite/use".into(),
            format!("message={message}&draft=999"),
        ),
        (
            "/games/:id/switch",
            format!("/games/{second}/switch"),
            String::new(),
        ),
        (
            "/games/:id/delete",
            format!("/games/{second}/delete"),
            String::new(),
        ),
        (
            "/status/reset-busy",
            "/status/reset-busy".into(),
            String::new(),
        ),
        ("/reset", "/reset".into(), String::new()),
        ("/games", "/games".into(), String::new()),
    ];
    let mut covered: BTreeSet<String> = BTreeSet::new();
    for (route, uri, body) in &idle_rows {
        let response = post_form(&app, uri, body).await;
        revision_header_of(&response, uri);
        covered.insert((*route).to_string());
    }

    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let hold = model.hold(Role::Narrator);
    let (busy_app, busy_state) = app_with_model(Arc::clone(&model));
    let started = post_action(&busy_app, "look").await;
    assert!(
        started.status().is_success(),
        "the first Action is accepted"
    );
    revision_header_of(&started, "POST /action that starts a Job");
    assert!(hold.wait_started(1000), "the Job reaches its narrator call");
    let busy_named = format!(
        "message={}",
        story_of(&busy_state).last().expect("a story").id
    );
    for (route, uri, body) in [
        ("/action", "/action", "command=listen"),
        ("/autoplay", "/autoplay", "cycles=1"),
        ("/swipe/new", "/swipe/new", busy_named.as_str()),
        ("/retrigger", "/retrigger", busy_named.as_str()),
    ] {
        let response = post_form(&busy_app, uri, body).await;
        assert_eq!(
            response.status(),
            StatusCode::CONFLICT,
            "POST {uri} is refused while the Job runs"
        );
        revision_header_of(&response, uri);
        covered.insert(route.to_string());
    }
    hold.release();
    assert!(wait_settled(&busy_state, 2000).await, "the held Job ends");

    let every_post_route = router_routes_of_method("post(");
    assert!(
        every_post_route.len() > 30,
        "the router scan finds the POST routes: {every_post_route:?}"
    );
    let missing: Vec<_> = every_post_route.difference(&covered).collect();
    assert!(
        missing.is_empty(),
        "every POST route is in the table; missing {missing:?}"
    );
}

// [docs/specs/screen.md] SCENARIO: 2
#[tokio::test]
async fn test_the_revision_stamp_of_an_answer_is_the_stamp_after_its_write() {
    let (app, state, _storage, second) = two_game_app();
    let active = active_game_of(&state).0;

    let response = post_form(
        &app,
        &format!("/games/{active}/settings"),
        &rename_body(&state, active, "Renamed"),
    )
    .await;
    assert!(response.status().is_success());
    let stamp = revision_header_of(&response, "rename");
    assert_eq!(
        stamp,
        stamp_of_changes(&app).await,
        "a write answers the stamp that GET /changes reads right after it"
    );

    let before = stamp_of_changes(&app).await;
    let nothing_written = post_form(&app, &format!("/games/{active}/switch"), "").await;
    assert!(nothing_written.status().is_success());
    assert_eq!(
        revision_header_of(&nothing_written, "switch to the active Game"),
        before,
        "a request that wrote nothing answers the current stamp"
    );

    let invalid = post_form(
        &app,
        &format!("/games/{second}/settings"),
        &rename_body(&state, second, ""),
    )
    .await;
    assert!(!invalid.status().is_success(), "an empty name answers 400");
    assert_eq!(
        revision_header_of(&invalid, "an invalid rename"),
        stamp_of_changes(&app).await,
        "a 400 also answers the current stamp"
    );
}

const JOB_BUSY_ROUTES: [&str; 13] = [
    "/action",
    "/action/check",
    "/autoplay",
    "/swipe/new",
    "/retrigger",
    "/history/:id",
    "/history/delete",
    "/message/:id/swipe/:index",
    "/message/:id/room",
    "/rewrite",
    "/rewrite/new-draft",
    "/rewrite/show",
    "/rewrite/use",
];

const SEND_LOCKED_SETTINGS_ROUTES: [&str; 1] = ["/games/:id/settings"];

const NON_BUSY_POST_ROUTES: [&str; 38] = [
    "/reset",
    "/status/reset-busy",
    "/games",
    "/games/:id/switch",
    "/games/:id/delete",
    "/worlds",
    "/worlds/:key",
    "/worlds/:key/delete",
    "/worlds/:key/triggers",
    "/worlds/:key/triggers/:trigger_key",
    "/worlds/:key/triggers/:trigger_key/delete",
    "/worlds/:key/triggers/:trigger_key/move",
    "/worlds/:world_key/characters",
    "/worlds/:world_key/characters/:key",
    "/worlds/:world_key/characters/:key/delete",
    "/worlds/:world_key/characters/:key/copy",
    "/worlds/:world_key/personas",
    "/worlds/:world_key/personas/:key",
    "/worlds/:world_key/personas/:key/delete",
    "/personas",
    "/personas/:key",
    "/personas/:key/delete",
    "/worlds/:world_key/personas/:key/copy",
    "/personas/:key/copy",
    "/connections/add",
    "/connections/test",
    "/connections/:id/test",
    "/connections/:id/edit",
    "/connections/:id/delete",
    "/connections/set-narrator",
    "/connections/set-quantifier",
    "/connections/set-objective-check",
    "/settings/text-check",
    "/prompt-presets",
    "/prompt-presets/:id",
    "/prompt-presets/:id/delete",
    "/prompt-presets/:id/duplicate",
    "/prompt-presets/:id/mode-default",
];

pub(crate) fn assert_busy_routes_match_router() {
    let mut classified = BTreeSet::new();
    for route in JOB_BUSY_ROUTES
        .into_iter()
        .chain(SEND_LOCKED_SETTINGS_ROUTES)
        .chain(NON_BUSY_POST_ROUTES)
    {
        assert!(
            classified.insert(route.to_string()),
            "POST {route} appears more than once in the busy classification table"
        );
    }
    assert_eq!(
        classified,
        router_routes_of_method("post("),
        "every POST route in the router must be classified as Job-busy, Send-locked settings, or non-busy"
    );
}

pub(crate) fn job_busy_rows(opening: u64, missing: u64) -> Vec<(&'static str, String, String)> {
    let opening_named = format!("message={opening}");
    let missing_named = format!("message={missing}");
    let rows = vec![
        (
            "/action",
            "/action".to_string(),
            "command=/options".to_string(),
        ),
        (
            "/action/check",
            "/action/check".to_string(),
            "command=/options".to_string(),
        ),
        ("/autoplay", "/autoplay".to_string(), "cycles=1".to_string()),
        (
            "/swipe/new",
            "/swipe/new".to_string(),
            missing_named.clone(),
        ),
        (
            "/retrigger",
            "/retrigger".to_string(),
            opening_named.clone(),
        ),
        (
            "/history/:id",
            format!("/history/{missing}"),
            "text=Edited".to_string(),
        ),
        (
            "/history/delete",
            "/history/delete".to_string(),
            missing_named,
        ),
        (
            "/message/:id/swipe/:index",
            format!("/message/{opening}/swipe/2"),
            String::new(),
        ),
        (
            "/message/:id/room",
            format!("/message/{opening}/room"),
            "room_id=no_such_room".to_string(),
        ),
        (
            "/rewrite",
            "/rewrite".to_string(),
            format!("{opening_named}&request="),
        ),
        (
            "/rewrite/new-draft",
            "/rewrite/new-draft".to_string(),
            opening_named.clone(),
        ),
        (
            "/rewrite/show",
            "/rewrite/show".to_string(),
            format!("{opening_named}&draft=1"),
        ),
        (
            "/rewrite/use",
            "/rewrite/use".to_string(),
            format!("{opening_named}&draft=1"),
        ),
    ];
    let table_routes: BTreeSet<&str> = rows.iter().map(|(route, _, _)| *route).collect();
    assert_eq!(
        table_routes,
        JOB_BUSY_ROUTES.into_iter().collect::<BTreeSet<_>>(),
        "job_busy_rows covers every Job-refused write route"
    );
    rows
}

pub(crate) async fn run_under_paused_autoplay<F, Fut>(check: F)
where
    F: FnOnce(axum::Router, Vec<(&'static str, String, String)>) -> Fut,
    Fut: std::future::Future<Output = ()>,
{
    let (run_app, run_state, _storage, _second) = two_game_app();
    let game = active_game_of(&run_state);
    let pause = run_state.job_deps.pause.hold(game);
    assert!(
        post_form(&run_app, "/autoplay", "cycles=2")
            .await
            .status()
            .is_success()
    );
    assert!(
        pause.wait_paused(5000),
        "the run pauses before its first Job"
    );
    let game_before = run_state
        .game_catalogue
        .active_game()
        .expect("the Game reads back")
        .expect("the active Game exists");
    let rows = vec![
        ("/autoplay", "/autoplay".to_string(), "cycles=1".to_string()),
        (
            "/games/:id/settings",
            format!("/games/{}/settings", game.0),
            game_settings_body("Renamed", &game_before.settings),
        ),
    ];
    let expected_extra: BTreeSet<&str> = SEND_LOCKED_SETTINGS_ROUTES.into_iter().collect();
    let actual_extra: BTreeSet<&str> = rows
        .iter()
        .map(|(route, _, _)| *route)
        .filter(|route| *route != "/autoplay")
        .collect();
    assert_eq!(actual_extra, expected_extra);

    check(run_app.clone(), rows).await;
    post_form(&run_app, "/status/reset-busy", "").await;
    pause.release();
    assert!(wait_for_jobs(&run_state, 5000).await, "the run ends");
}

fn minimal_world_data() -> chronicler_engine::test_support::TestData {
    TestDataBuilder::default_test()
        .world(TestWorld::minimal())
        .map(TestMap::single_room("start"))
        .build()
}

// [docs/specs/screen.md] SCENARIO: 3
#[tokio::test]
async fn test_a_busy_refusal_answers_409_with_the_wait_line_and_writes_nothing() {
    assert_busy_routes_match_router();

    let (idle_app, idle_state) = TestAppBuilder::default_test()
        .data(minimal_world_data())
        .model(Arc::new(ScriptedModel::new()))
        .build_with_state();
    let idle_opening = story_of(&idle_state)[0].id;
    let idle_missing = idle_opening + 999;
    for (route, uri, body) in job_busy_rows(idle_opening, idle_missing) {
        if route == "/autoplay" {
            continue;
        }
        let response = post_form(&idle_app, &uri, &body).await;
        assert!(
            !response.status().is_success(),
            "idle POST {route} must fail a later check with this body"
        );
        let text = response_body(response).await;
        assert!(
            !text.contains("Still thinking..."),
            "idle POST {route} must fail a non-busy check, got: {text}"
        );
    }

    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let hold = model.hold(Role::Narrator);
    let (app, state) = TestAppBuilder::default_test()
        .data(minimal_world_data())
        .model(Arc::clone(&model))
        .build_with_state();
    let opening = story_of(&state)[0].id;
    let missing = opening + 999;

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(hold.wait_started(1000), "the Job reaches its narrator call");
    let before = stamp_of_changes(&app).await;
    let story_before = story_of(&state);

    for (route, uri, body) in job_busy_rows(opening, missing) {
        let refused = post_form(&app, &uri, &body).await;
        assert_eq!(refused.status(), StatusCode::CONFLICT, "busy {route}");
        assert_eq!(
            revision_header_of(&refused, route),
            before,
            "busy {route}: X-Revision stays at the current stamp"
        );
        let text = response_body(refused).await;
        assert_still_thinking(&text);
        assert_eq!(
            error_lines_of(route, &text),
            [
                format!("The Game is busy, so {}.", words_of(route)),
                "Still thinking...".to_string()
            ],
            "busy {route}: the first line says what was not done, the second is the engine's line"
        );
        assert!(
            !text.contains("<span"),
            "busy {route}: the refusal carries no status markup: {text}"
        );
        assert_eq!(
            stamp_of_changes(&app).await,
            before,
            "busy {route}: the refusal wrote nothing"
        );
        assert_eq!(
            story_of(&state),
            story_before,
            "busy {route}: the story stayed untouched"
        );
    }

    hold.release();
    assert!(wait_settled(&state, 2000).await, "the held Job ends");
    assert_eq!(
        story_of(&state).len(),
        story_before.len() + 2,
        "only the held Job's Input and Narration landed"
    );
    assert!(
        model.calls().iter().all(|call| call.role != Role::Options),
        "no refused /options generated a call"
    );

    run_under_paused_autoplay(|run_app, rows| async move {
        let run_before = stamp_of_changes(&run_app).await;
        for (route, uri, body) in rows {
            let refused = post_form(&run_app, &uri, &body).await;
            assert_eq!(
                refused.status(),
                StatusCode::CONFLICT,
                "autoplay busy {route}"
            );
            assert_eq!(
                revision_header_of(&refused, route),
                run_before,
                "autoplay busy {route}: X-Revision"
            );
            let text = response_body(refused).await;
            assert_still_thinking(&text);
            assert_eq!(
                error_lines_of(route, &text),
                [
                    format!("The Game is busy, so {}.", words_of(route)),
                    "Still thinking...".to_string()
                ],
                "autoplay busy {route}"
            );
            assert!(!text.contains("<span"), "autoplay busy {route}: no markup");
            assert_eq!(
                stamp_of_changes(&run_app).await,
                run_before,
                "autoplay busy {route}: wrote nothing"
            );
        }
    })
    .await;
}

pub(crate) const GAME_BOUND_READS: [&str; 1] = ["/debug/is_busy"];

pub(crate) fn game_bound_rows(message: u64) -> Vec<(&'static str, String, String)> {
    let named = format!("message={message}");
    let row =
        |route: &'static str, uri: &str, body: &str| (route, uri.to_string(), body.to_string());
    vec![
        row("/action", "/action", "command=look"),
        row("/action/check", "/action/check", "command=look"),
        row("/autoplay", "/autoplay", "cycles=1"),
        row("/swipe/new", "/swipe/new", &named),
        row("/retrigger", "/retrigger", &named),
        row("/reset", "/reset", ""),
        row(
            "/message/:id/swipe/:index",
            &format!("/message/{message}/swipe/0"),
            "",
        ),
        row(
            "/message/:id/room",
            &format!("/message/{message}/room"),
            "room_id=room_1",
        ),
        row(
            "/history/:id",
            &format!("/history/{message}"),
            "text=Edited",
        ),
        row("/history/delete", "/history/delete", &named),
        row("/rewrite", "/rewrite", &format!("{named}&request=Shorter")),
        row("/rewrite/new-draft", "/rewrite/new-draft", &named),
        row(
            "/rewrite/show",
            "/rewrite/show",
            &format!("{named}&draft=1"),
        ),
        row("/rewrite/use", "/rewrite/use", &format!("{named}&draft=1")),
        row("/status/reset-busy", "/status/reset-busy", ""),
    ]
}

// [docs/specs/screen.md] SCENARIO: 4
#[tokio::test]
async fn test_a_stale_game_header_is_refused_on_each_game_bound_route() {
    let (app, state, _storage, second) = two_game_app();
    let message = story_of(&state).last().expect("a story").id;
    let story_before = story_of(&state);
    let stamp_before = stamp_of_changes(&app).await;
    let stale = second.to_string();

    let rows = game_bound_rows(message);
    assert_eq!(rows.len(), 15, "the router has 15 Game-bound POST routes");
    let post_rows = rows
        .iter()
        .map(|(route, _, _)| *route)
        .collect::<BTreeSet<_>>();
    assert_eq!(
        post_rows
            .iter()
            .copied()
            .chain(GAME_BOUND_READS)
            .collect::<BTreeSet<_>>(),
        game_bound_routes_of_router(),
        "the tables hold the routes that the router puts behind the Game layer"
    );
    assert_eq!(
        crate::test_utils::stub_request_layers::GAME_BOUND_ROUTES
            .into_iter()
            .collect::<BTreeSet<_>>(),
        post_rows,
        "the stub server refuses a stale Game on the POST routes that the router does"
    );
    for (route, uri, body) in rows {
        let response =
            post_form_with_headers(&app, &uri, &body, &[(GAME_HEADER, stale.as_str())]).await;
        assert_eq!(
            response.status(),
            StatusCode::CONFLICT,
            "POST {route} with a stale Game header is refused"
        );
        revision_header_of(&response, route);
        assert_eq!(
            stamp_of_changes(&app).await,
            stamp_before,
            "POST {route}: the refusal wrote nothing"
        );
    }
    for route in GAME_BOUND_READS {
        assert_eq!(
            get_with_headers(&app, route, &[(GAME_HEADER, stale.as_str())])
                .await
                .status(),
            StatusCode::CONFLICT,
            "GET {route} with a stale Game header is refused"
        );
    }
    assert_eq!(
        story_of(&state).len(),
        story_before.len(),
        "no refused request touched the story"
    );
}

// [docs/specs/screen.md] SCENARIO: 5
#[tokio::test]
async fn test_a_stale_stop_does_not_stop_the_job_of_the_active_game() {
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let hold = model.hold(Role::Narrator);
    let (app, state) = app_with_model(Arc::clone(&model));
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(hold.wait_started(1000), "the Job reaches its narrator call");
    let stale = (active_game_of(&state).0 + 1000).to_string();

    let refused = post_form_with_headers(
        &app,
        "/status/reset-busy",
        "",
        &[(GAME_HEADER, stale.as_str())],
    )
    .await;
    assert_eq!(refused.status(), StatusCode::CONFLICT);

    hold.release();
    assert!(wait_settled(&state, 2000).await, "the Job ends by itself");
    let narrations = story_of(&state)
        .iter()
        .filter(|message| message.message_type == MessageType::Narration)
        .count();
    assert_eq!(
        narrations, 2,
        "the Job was not stopped: the opening Narration and the Narration of the Action"
    );
}

// [docs/specs/screen.md] SCENARIO: 6
#[tokio::test]
async fn test_a_request_without_the_header_or_with_the_active_game_acts_on_the_active_game() {
    let (app, state, _storage, _second) = two_game_app();
    let active = active_game_of(&state).0.to_string();
    let message = story_of(&state).last().expect("a story").id;

    let without = post_form(&app, &format!("/history/{message}"), "text=First").await;
    assert_eq!(
        without.status(),
        StatusCode::OK,
        "no header: the edit lands"
    );
    let with_active = post_form_with_headers(
        &app,
        &format!("/history/{message}"),
        "text=Second",
        &[(GAME_HEADER, active.as_str())],
    )
    .await;
    assert_eq!(
        with_active.status(),
        StatusCode::OK,
        "the active Game: the edit lands"
    );
    let entry = story_of(&state)
        .into_iter()
        .find(|entry| entry.id == message)
        .expect("the Message is still there");
    let text = entry.swipes[entry.active_swipe_index].text.clone();
    assert_eq!(text, "Second");
}

// [docs/specs/screen.md] SCENARIO: 7
#[tokio::test]
async fn test_a_header_that_names_no_game_is_refused_and_a_read_ignores_the_header() {
    let (app, state, _storage, _second) = two_game_app();
    let message = story_of(&state).last().expect("a story").id;
    let stamp_before = stamp_of_changes(&app).await;

    let refused = post_form_with_headers(
        &app,
        &format!("/history/{message}"),
        "text=Edited",
        &[(GAME_HEADER, "not-a-game")],
    )
    .await;
    assert_eq!(refused.status(), StatusCode::CONFLICT);
    assert_eq!(stamp_of_changes(&app).await, stamp_before);

    let request = Request::builder()
        .uri("/screen?parts=story-log")
        .header(GAME_HEADER, "999999")
        .body(Body::empty())
        .unwrap();
    let read = app.clone().oneshot(request).await.unwrap();
    assert_eq!(
        read.status(),
        StatusCode::OK,
        "a read carries no Game check"
    );

    let no_game_app = TestAppBuilder::default_test()
        .storage(Arc::new(
            chronicler_engine::test_support::empty_sqlite_storage(),
        ))
        .skip_seeding(true)
        .build();
    let refused =
        post_form_with_headers(&no_game_app, "/history/delete", "", &[(GAME_HEADER, "1")]).await;
    assert_eq!(
        refused.status(),
        StatusCode::CONFLICT,
        "a header names a Game and no Game is active"
    );
}

// [docs/specs/screen.md] SCENARIO: 27
#[tokio::test]
async fn test_every_game_bound_route_answers_400_with_no_active_game() {
    let app = TestAppBuilder::default_test()
        .storage(Arc::new(empty_sqlite_storage()))
        .skip_seeding(true)
        .build();

    let rows = game_bound_rows(1);
    assert_eq!(
        rows.iter()
            .map(|(route, _, _)| *route)
            .chain(GAME_BOUND_READS)
            .collect::<BTreeSet<_>>(),
        game_bound_routes_of_router(),
        "every Game-bound route is tested with no active Game"
    );

    for (route, uri, body) in rows {
        let response = post_form(&app, &uri, &body).await;
        assert_eq!(
            response.status(),
            StatusCode::BAD_REQUEST,
            "POST {route} with no active Game"
        );
        revision_header_of(&response, route);
        let text = response_body(response).await;
        assert!(
            text.contains("No active game"),
            "POST {route}: the refusal names the missing Game, got: {text}"
        );
    }
    for route in GAME_BOUND_READS {
        let response = get_with_headers(&app, route, &[]).await;
        assert_eq!(
            response.status(),
            StatusCode::BAD_REQUEST,
            "GET {route} with no active Game"
        );
        let text = response_body(response).await;
        assert!(
            text.contains("No active game"),
            "GET {route}: the refusal names the missing Game, got: {text}"
        );
    }
}
