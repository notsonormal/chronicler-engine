use std::sync::Arc;

use axum::body::Body;
use axum::http::{header, Request, StatusCode};
use serde_json::Value;
use tower::util::ServiceExt;

use chronicler_engine::adapters::driven::storage::{StorageCall, TestOverride, TxWrite};
use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::game::GameId;
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::{
    active_game_of, empty_sqlite_storage, ScriptedModel, TestAppBuilder, TestMap,
};

use crate::support::app_wiring::{app_with_model, app_with_script, two_game_app};
use crate::support::http_fixtures::{
    append_narrations, create_game_body, create_game_from, rename_body, story_of, world_form_body,
    world_game_settings,
};
use crate::support::http_requests::{
    post_action, post_form, response_body, wait_for_jobs, wait_settled,
};
use crate::SettingsTestGuard;

async fn fetch_changes(app: &axum::Router) -> Value {
    let request = Request::builder()
        .uri("/changes")
        .body(Body::empty())
        .unwrap();
    let response = app.clone().oneshot(request).await.unwrap();
    assert_eq!(
        response.status(),
        StatusCode::OK,
        "GET /changes answers 200"
    );
    let content_type = response
        .headers()
        .get(header::CONTENT_TYPE)
        .and_then(|value| value.to_str().ok())
        .unwrap_or_default()
        .to_string();
    assert!(
        content_type.starts_with("application/json"),
        "GET /changes answers JSON, got: {content_type:?}"
    );
    serde_json::from_str(&response_body(response).await).expect("the answer is a JSON object")
}

async fn revision_of(app: &axum::Router) -> u64 {
    let answer = fetch_changes(app).await;
    answer["revision"]
        .as_u64()
        .unwrap_or_else(|| panic!("the answer holds a whole-number revision: {answer}"))
}

async fn assert_revision_went_up_since(app: &axum::Router, before: u64, label: &str) -> u64 {
    let after = revision_of(app).await;
    assert!(
        after > before,
        "{label}: the revision went up, from {before} to {after}"
    );
    after
}

async fn assert_revision_stayed(app: &axum::Router, before: u64, label: &str) {
    assert_eq!(
        revision_of(app).await,
        before,
        "{label}: the revision stayed"
    );
}

fn probe_world() -> WorldCard {
    WorldCard {
        key: "probe_world".to_string(),
        name: "Probe World".to_string(),
        description: "A World that no Game uses.".to_string(),
        ..Default::default()
    }
}

fn connection_form(name: &str, model: &str) -> String {
    format!("conn_name={name}&conn_provider=mock&conn_model={model}&conn_api_key=&conn_base_url=")
}

// [docs/specs/changes.md] SCENARIO: 43.1
#[tokio::test]
async fn test_changes_answer_holds_the_server_id_and_the_revision() {
    let app = TestAppBuilder::default_test().build();

    let answer = fetch_changes(&app).await;
    let mut fields: Vec<&str> = answer
        .as_object()
        .unwrap_or_else(|| panic!("the answer is a JSON object: {answer}"))
        .keys()
        .map(String::as_str)
        .collect();
    fields.sort_unstable();
    assert_eq!(fields, ["revision", "server"], "the fields of {answer}");
    assert!(
        answer["server"]
            .as_str()
            .is_some_and(|server| !server.is_empty()),
        "the server id is a non-empty string: {answer}"
    );
    assert!(
        answer["revision"].is_u64(),
        "the revision is a whole number: {answer}"
    );
}

// [docs/specs/changes.md] SCENARIO: 43.2
#[tokio::test]
async fn test_the_server_id_is_the_same_in_one_server_and_differs_between_two() {
    let (app, state) = TestAppBuilder::default_test().build_with_state();
    let first = fetch_changes(&app).await;
    let rename = post_form(
        &app,
        &format!("/games/{}/settings", active_game_of(&state).0),
        &rename_body(&state, active_game_of(&state).0, "Renamed"),
    )
    .await;
    assert_eq!(rename.status(), StatusCode::OK);
    let second = fetch_changes(&app).await;
    assert_eq!(
        first["server"], second["server"],
        "one server keeps its id through a save"
    );

    let other = TestAppBuilder::default_test().build();
    assert_ne!(
        first["server"],
        fetch_changes(&other).await["server"],
        "two servers hold two ids"
    );
}

// [docs/specs/changes.md] SCENARIO: 43.3
#[tokio::test]
async fn test_a_read_leaves_the_revision() {
    let _guard = SettingsTestGuard::new();
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let (app, state, _storage) = app_with_script(model);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "the Job ends");

    let baseline = revision_of(&app).await;
    for uri in [
        "/changes",
        "/screen?parts=header",
        "/screen?parts=failure-banner",
        "/screen?parts=story-log",
        "/screen?parts=visual-sidebar",
        "/screen?parts=options-dock",
        "/screen?parts=send-control,autoplay-controls",
        "/screen?parts=games",
        "/screen?parts=worlds",
        "/screen?parts=settings",
        "/screen?parts=prompt-presets",
        "/screen?parts=llm-messages",
        "/screen?parts=status-display",
        "/debug/state",
    ] {
        let request = Request::builder().uri(uri).body(Body::empty()).unwrap();
        let response = app.clone().oneshot(request).await.unwrap();
        assert_eq!(response.status(), StatusCode::OK, "GET {uri} answers 200");
        assert_revision_stayed(&app, baseline, uri).await;
    }
}

// [docs/specs/changes.md] SCENARIO: 43.4
#[tokio::test]
async fn test_a_committed_save_raises_the_revision() {
    let _guard = SettingsTestGuard::new();
    let map = TestMap::single_room("start");
    for row in [
        "create",
        "settings",
        "switch",
        "delete",
        "reset",
        "connection",
        "text check",
        "preset create",
        "preset activate",
        "world update",
        "world delete",
        "story edit",
    ] {
        let (app, state, storage, second) = two_game_app();
        storage
            .seed_world(&probe_world(), &map)
            .expect("seed the probe World");
        let active = active_game_of(&state);
        let (uri, body) = match row {
            "create" => {
                let stored = storage.require_game(active.0).expect("the Game reads back");
                (
                    "/games".to_string(),
                    create_game_body(
                        &stored.world_key,
                        &stored.persona_key,
                        "",
                        &world_game_settings(&state, &stored.world_key),
                    ),
                )
            }
            "settings" => (
                format!("/games/{second}/settings"),
                rename_body(&state, second, "Renamed"),
            ),
            "switch" => (format!("/games/{second}/switch"), String::new()),
            "delete" => (format!("/games/{second}/delete"), String::new()),
            "reset" => ("/reset".to_string(), String::new()),
            "connection" => (
                "/connections/add".to_string(),
                connection_form("Alpha", "alpha-model"),
            ),
            "text check" => (
                "/settings/text-check".to_string(),
                "check_mode=spell".to_string(),
            ),
            "preset create" => (
                "/prompt-presets".to_string(),
                "name=Probe&instructions=Probe.&preset_type=system".to_string(),
            ),
            "preset activate" => (
                "/prompt-presets/system_default/activate".to_string(),
                String::new(),
            ),
            "world update" => (
                "/worlds/probe_world".to_string(),
                world_form_body(&probe_world(), &map),
            ),
            "world delete" => ("/worlds/probe_world/delete".to_string(), String::new()),
            _ => {
                append_narrations(&storage, active, 1, |_| "A second Narration.".to_string());
                let last = story_of(&state).pop().expect("the story holds a Message");
                (
                    format!("/history/{}", last.id),
                    "text=An+edited+text".to_string(),
                )
            }
        };

        let before = revision_of(&app).await;
        let response = post_form(&app, &uri, &body).await;
        assert_eq!(
            response.status(),
            StatusCode::OK,
            "{row}: the save answers 200"
        );
        assert_revision_went_up_since(&app, before, row).await;
    }
}

enum FailingWrite {
    Call(StorageCall),
    Tx(TxWrite),
}

// [docs/specs/changes.md] SCENARIO: 43.5
#[tokio::test]
async fn test_a_save_that_fails_leaves_the_revision() {
    let _guard = SettingsTestGuard::new();
    for row in [
        "rename",
        "text check",
        "preset create",
        "preset activate",
        "world create",
        "world delete",
    ] {
        let (storage, failures) = empty_sqlite_storage().with_test_failures();
        let storage = Arc::new(storage);
        let (app, state) = TestAppBuilder::default_test()
            .storage(Arc::clone(&storage))
            .build_with_state();
        let active = active_game_of(&state).0;
        let created_world = WorldCard {
            key: "created_world".to_string(),
            name: "Created World".to_string(),
            ..probe_world()
        };
        let (call, uri, body) = match row {
            "rename" => (
                FailingWrite::Tx(TxWrite::SetGameSettings),
                format!("/games/{active}/settings"),
                rename_body(&state, active, "Renamed"),
            ),
            "text check" => (
                FailingWrite::Call(StorageCall::UpdateSettings),
                "/settings/text-check".to_string(),
                "check_mode=spell".to_string(),
            ),
            "preset create" => (
                FailingWrite::Call(StorageCall::SavePreset),
                "/prompt-presets".to_string(),
                "name=Probe&instructions=Probe.&preset_type=system".to_string(),
            ),
            "preset activate" => (
                FailingWrite::Call(StorageCall::UpdateSettings),
                "/prompt-presets/system_default/activate".to_string(),
                String::new(),
            ),
            "world create" => (
                FailingWrite::Call(StorageCall::CreateWorld),
                "/worlds".to_string(),
                world_form_body(&created_world, &TestMap::single_room("start")),
            ),
            _ => (
                FailingWrite::Call(StorageCall::DeleteWorld),
                "/worlds/test/delete".to_string(),
                String::new(),
            ),
        };
        let failure = TestOverride::internal("the write fails");
        match call {
            FailingWrite::Call(call) => failures.set(call, failure),
            FailingWrite::Tx(write) => failures.set_write(write, failure),
        }

        let before = revision_of(&app).await;
        let response = post_form(&app, &uri, &body).await;
        assert_eq!(
            response.status(),
            StatusCode::INTERNAL_SERVER_ERROR,
            "{row}: the save fails with 500"
        );
        assert_revision_stayed(&app, before, row).await;
    }
}

async fn pause_before_first_job(
    app: &axum::Router,
    state: &AppState,
    game: GameId,
) -> chronicler_engine::application::autoplay::pause::PauseHandle {
    let pause = state.job_deps.pause.hold(game);
    assert!(
        post_form(app, "/autoplay", "cycles=2")
            .await
            .status()
            .is_success()
    );
    assert!(
        pause.wait_paused(5000),
        "the run reaches its pause before its first Job"
    );
    pause
}

// [docs/specs/changes.md] SCENARIO: 43.6
#[tokio::test]
async fn test_a_change_of_the_busy_state_raises_the_revision() {
    let (app, state, _storage) = app_with_script(Arc::new(ScriptedModel::new()));
    let game = active_game_of(&state);
    let baseline = revision_of(&app).await;

    let pause = pause_before_first_job(&app, &state, game).await;
    let started = assert_revision_went_up_since(&app, baseline, "the start of a run").await;

    let stopped = post_form(&app, "/status/reset-busy", "").await;
    assert_eq!(response_body(stopped).await, "reset");
    pause.release();
    assert!(wait_for_jobs(&state, 5000).await, "the run ends");
    assert_revision_went_up_since(&app, started, "the stop of a run").await;
}

fn held_action() -> (
    Arc<ScriptedModel>,
    chronicler_engine::test_support::ModelHold,
) {
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let hold = model.hold(Role::Narrator);
    (model, hold)
}

// [docs/specs/changes.md] SCENARIO: 43.7
#[tokio::test]
async fn test_a_job_raises_the_revision_when_it_starts_and_when_it_ends() {
    let (model, hold) = held_action();
    let (app, state) = app_with_model(model);
    let baseline = revision_of(&app).await;

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(hold.wait_started(1000), "the Job reaches its narrator call");
    let running = assert_revision_went_up_since(&app, baseline, "a Job at its narrator call").await;

    hold.release();
    assert!(wait_settled(&state, 2000).await, "the Job ends");
    assert_revision_went_up_since(&app, running, "a Job that ended").await;
}

// [docs/specs/changes.md] SCENARIO: 43.8
#[tokio::test]
async fn test_a_job_in_a_game_that_is_not_active_raises_the_revision() {
    let (model, hold) = held_action();
    let (app, state, storage) = app_with_script(Arc::clone(&model));
    let first = active_game_of(&state);

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(hold.wait_started(1000), "the Job reaches its narrator call");
    let second = create_game_from(&app, &state, &storage, first, "test").await;
    let after_the_create = revision_of(&app).await;

    hold.release();
    assert!(wait_for_jobs(&state, 2000).await, "the Job ends");
    assert_eq!(
        active_game_of(&state),
        second,
        "the second Game stays active"
    );
    assert_revision_went_up_since(
        &app,
        after_the_create,
        "the end of a Job in a Game that is not active",
    )
    .await;
}

// [docs/specs/rewrite.md] SCENARIO: 47.70
#[tokio::test]
async fn test_a_rewrite_chat_write_raises_the_revision() {
    for row in ["request", "new-draft", "show", "use"] {
        let model = ScriptedModel::new()
            .turn("The door creaks open.")
            .narration("Draft one.")
            .narration("Draft two.");
        let model = match row {
            "request" | "new-draft" => model.narration("Draft three."),
            "use" => {
                model.after_narration(chronicler_engine::test_support::analysis_report(&[], None))
            }
            _ => model,
        };
        let (app, state, _storage) = app_with_script(model);
        assert!(
            post_action(&app, "open the door")
                .await
                .status()
                .is_success()
        );
        assert!(
            wait_settled(&state, 2000).await,
            "{row}: the Action settles"
        );
        let narration = story_of(&state).pop().expect("a story").id;
        let named = format!("message={narration}");
        for (uri, body) in [
            ("/rewrite", format!("{named}&request=Shorter")),
            ("/rewrite/new-draft", named.clone()),
        ] {
            assert_eq!(post_form(&app, uri, &body).await.status(), StatusCode::OK);
            assert!(wait_settled(&state, 2000).await, "{row}: {uri} settles");
        }
        let first_draft = state
            .game_view_query
            .rewrite_panel(active_game_of(&state), narration)
            .expect("the panel reads")
            .expect("the Narration is in the story")
            .chat
            .requests[0]
            .drafts[0]
            .id;

        let (uri, body) = match row {
            "request" => ("/rewrite", format!("{named}&request=Darker")),
            "new-draft" => ("/rewrite/new-draft", named.clone()),
            "show" => ("/rewrite/show", format!("{named}&draft={first_draft}")),
            _ => ("/rewrite/use", format!("{named}&draft={first_draft}")),
        };
        let before = revision_of(&app).await;
        let response = post_form(&app, uri, &body).await;
        assert_eq!(response.status(), StatusCode::OK, "{row}");
        assert!(wait_settled(&state, 2000).await, "{row}: the Job settles");
        assert_revision_went_up_since(&app, before, row).await;
    }
}
