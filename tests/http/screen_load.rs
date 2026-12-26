use std::collections::{BTreeMap, BTreeSet};
use std::sync::Arc;

use axum::body::Body;
use axum::http::{Request, StatusCode};
use scraper::Html;
use tower::util::ServiceExt;

use chronicler_engine::adapters::driven::storage::{StorageCall, TestOverride};
use chronicler_engine::adapters::driving::http::builders::router::build_router;
use chronicler_engine::adapters::driving::http::screen::handlers::screen_part_names;
use chronicler_engine::domain::model::settings::AppSettings;
use chronicler_engine::test_support::{
    active_game_of, empty_sqlite_storage, seed_game_row, test_new_game, ScriptedModel,
    TestAppBuilder, TestMap, TestPersona, TestPromptPreset,
};

use crate::support::app_wiring::two_game_app;
use crate::support::html_structure::{
    direct_children_matching, element_label, parent_element, parse_document, parse_fragment,
    select_all, selector,
};
use crate::support::http_fixtures::{
    break_start_room, mock_connection, rename_body, story_of, world_with_key,
};
use crate::support::http_requests::{
    fetch_body, post_action, post_form, response_body, templates_of, wait_settled,
};
use crate::support::router_routes::{is_dialog_get_route, router_routes_of_method};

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

// [docs/specs/screen.md] SCENARIO: 8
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

// [docs/specs/screen.md] SCENARIO: 9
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

// [docs/specs/screen.md] SCENARIO: 10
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
    for (part, call, success_marker) in [
        (
            "settings",
            StorageCall::GetSettings,
            r#"id="subtab-connections""#,
        ),
        (
            "prompt-presets",
            StorageCall::GetSettings,
            r#"id="preset-add-open-system""#,
        ),
        (
            "prompt-presets",
            StorageCall::ListPresets,
            r#"id="preset-add-open-system""#,
        ),
        ("worlds", StorageCall::ListWorlds, r#"id="world-new-open""#),
        (
            "games",
            StorageCall::ListSavedGames,
            r#"class="games-section""#,
        ),
    ] {
        failures.clear_all();
        let healthy = response_body(get(&fail_app, &format!("/screen?parts={part}")).await).await;
        assert!(
            healthy.contains(success_marker),
            "{part}: healthy panel renders `{success_marker}`: {healthy}"
        );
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
            !panel.contains("<template") && !panel.contains(success_marker),
            "{part}: failed panel renders no panel markup: {panel}"
        );
    }
}

// [docs/specs/screen.md] SCENARIO: 15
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

// [docs/specs/screen.md] SCENARIO: 13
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

// [docs/specs/screen.md] SCENARIO: 11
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

// [docs/specs/screen.md] SCENARIO: 12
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

async fn rich_screen_app() -> (axum::Router, u64) {
    let storage = Arc::new(empty_sqlite_storage());
    let settings = AppSettings {
        connections: vec![
            mock_connection("conn-alpha", "mock-alpha"),
            mock_connection("conn-beta", "mock-beta"),
        ],
        narration_connection_id: "conn-alpha".to_string(),
        quantifier_connection_id: "conn-alpha".to_string(),
        ..AppSettings::default()
    };
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .settings(settings)
        .model(model)
        .build_with_state();

    let mut second_world = world_with_key("second_world", "Second World");
    second_world.triggers = vec![
        chronicler_engine::domain::model::trigger::Trigger {
            key: "second_trigger_a".to_string(),
            character_id: Some("nobody".to_string()),
            requirement: Some(
                chronicler_engine::domain::model::trigger::TriggerRequirement {
                    operator: chronicler_engine::domain::model::trigger::ComparisonOperator::Eq,
                    threshold: 0,
                },
            ),
            narration: Some(
                chronicler_engine::domain::model::trigger::TriggerNarration {
                    name: "Second Trigger A".to_string(),
                    narration_prompt: "Prompt A.".to_string(),
                },
            ),
            repeat: false,
            room_id: None,
            region_id: None,
            loads: Default::default(),
            objective: None,
            after: None,
            nudge: None,
            every: None,
        },
        chronicler_engine::domain::model::trigger::Trigger {
            key: "second_trigger_b".to_string(),
            character_id: Some("nobody".to_string()),
            requirement: Some(
                chronicler_engine::domain::model::trigger::TriggerRequirement {
                    operator: chronicler_engine::domain::model::trigger::ComparisonOperator::Gte,
                    threshold: 1,
                },
            ),
            narration: Some(
                chronicler_engine::domain::model::trigger::TriggerNarration {
                    name: "Second Trigger B".to_string(),
                    narration_prompt: "Prompt B.".to_string(),
                },
            ),
            repeat: true,
            room_id: None,
            region_id: None,
            loads: Default::default(),
            objective: None,
            after: None,
            nudge: None,
            every: None,
        },
    ];
    storage
        .seed_world(&second_world, &TestMap::single_room("start"))
        .expect("seed second world");
    let test_world_id = storage
        .require_world("test")
        .expect("test world exists")
        .world_id;
    storage
        .seed_persona(
            "test_resident",
            Some(test_world_id),
            &chronicler_engine::domain::model::character::PersonaCard {
                key: "test_resident".to_string(),
                sheet: chronicler_engine::domain::model::character::CharacterSheet {
                    name: "Test Resident".to_string(),
                    ..Default::default()
                },
                inventory: vec![],
                ..Default::default()
            },
        )
        .expect("seed world persona for screen_load sweep");
    seed_game_row(
        &storage,
        &test_new_game(
            "Test World",
            "test",
            &TestPersona::standard().key,
            "Second Saved Game",
        ),
    );
    for (id, name) in [
        ("custom_preset_a", "Custom Preset A"),
        ("custom_preset_b", "Custom Preset B"),
    ] {
        state
            .prompt_preset_service
            .save_preset(&TestPromptPreset::system(id, name))
            .expect("seed custom preset");
    }

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "the seeded Job settles");

    let last_message = story_of(&state)
        .last()
        .expect("seeded story has a last message")
        .id;
    (app, last_message)
}

fn route_matches_uri(pattern: &str, uri: &str) -> bool {
    let path = uri.split('?').next().unwrap_or(uri);
    let pat_segs: Vec<_> = pattern.split('/').collect();
    let uri_segs: Vec<_> = path.split('/').collect();
    pat_segs.len() == uri_segs.len()
        && pat_segs
            .iter()
            .zip(uri_segs.iter())
            .all(|(p, u)| p.starts_with(':') || p == u)
}

fn opens_a_dialog_without_a_form(opener: &str) -> bool {
    opener.ends_with("/view") || opener.contains("/llm-messages/") || opener.ends_with("/test")
}

fn sweep_error_slots(
    html: &Html,
    place_css: &str,
    allow_notice_report: bool,
    scope: &str,
    problems: &mut Vec<String>,
) -> (usize, usize) {
    let mut examined = 0;
    let mut edit_actions = 0;
    for place in select_all(html, place_css) {
        examined += 1;
        if place.value().classes().any(|c| c == "edit-actions") {
            edit_actions += 1;
        }
        let slots = direct_children_matching(place, "[data-error-slot]");
        let named = place.attr("data-report-slot");
        if slots.len() != 1 {
            problems.push(format!(
                "{scope}: {} holds {} direct slots",
                element_label(place),
                slots.len()
            ));
        } else if let Some(expected) = named {
            let actual = slots[0].attr("data-error-slot").unwrap_or_default();
            if actual != expected {
                problems.push(format!(
                    "{scope}: {} names the slot \"{expected}\" and holds \"{actual}\"",
                    element_label(place)
                ));
            }
        }
    }

    let place_selector = selector(place_css);
    for slot in select_all(html, "[data-error-slot]") {
        let parent = parent_element(slot);
        let in_place = parent
            .as_ref()
            .is_some_and(|parent| place_selector.matches(parent));
        let in_notice = allow_notice_report
            && parent
                .as_ref()
                .is_some_and(|parent| parent.attr("id") == Some("notice"))
            && slot.attr("data-report").is_some();
        if !in_place && !in_notice {
            let holder = parent.map_or_else(|| "nothing".to_string(), element_label);
            let name = slot.attr("data-error-slot").unwrap_or_default();
            problems.push(format!(
                "{scope}: the slot \"{name}\" sits in {holder}, not in a form or report slot of the list"
            ));
        }
    }

    (examined, edit_actions)
}

async fn fetch_screen_parts(app: &axum::Router, last_message: u64) -> Vec<(String, String)> {
    let mut rendered = Vec::new();
    for part in screen_part_names() {
        let uri = if part == "rewrite-panel" {
            format!("/screen?parts={part}&rewrite_message={last_message}")
        } else {
            format!("/screen?parts={part}")
        };
        let body = fetch_body(app, &uri).await;
        let mut templates = templates_of(&body);
        assert_eq!(templates.len(), 1, "{part}: one template in {uri}");
        rendered.push(templates.remove(0));
    }
    rendered
}

async fn fetch_extra_worlds_views(app: &axum::Router) -> Vec<(String, String)> {
    let mut rendered = Vec::new();
    for selection in [
        "world:test:characters",
        "world:test:character:character_1",
        "world:test:personas",
        "world:test:persona:test_resident",
        "free",
        "free:persona:test_player",
    ] {
        let uri = format!("/screen?parts=worlds&worlds_selection={selection}");
        let body = fetch_body(app, &uri).await;
        let mut templates = templates_of(&body);
        assert_eq!(
            templates.len(),
            1,
            "worlds ({selection}): one template in {uri}"
        );
        rendered.push((format!("worlds[{selection}]"), templates.remove(0).1));
    }
    rendered
}

fn opener_requests_in(fragment: &Html) -> Vec<(bool, String, Option<String>)> {
    select_all(fragment, r##"[hx-target="#edit-dialog-body"]"##)
        .into_iter()
        .map(|opener| {
            let id = opener.attr("id").map(str::to_string);
            if let Some(uri) = opener.attr("hx-get") {
                (true, uri.to_string(), id)
            } else if let Some(uri) = opener.attr("hx-post") {
                (false, uri.to_string(), id)
            } else {
                panic!(
                    "dialog opener {} carries neither hx-get nor hx-post",
                    element_label(opener)
                );
            }
        })
        .collect()
}

// [docs/specs/screen.md] SCENARIO: 28
#[tokio::test]
async fn test_each_form_with_its_own_slot_or_report_slot_panel_renders_one_slot() {
    let (app, last_message) = rich_screen_app().await;
    let mut problems = Vec::new();
    let mut examined = 0;
    let mut edit_groups = 0;
    let mut dialogs = 0;
    let mut dialog_forms = 0;
    let mut dialogs_that_lack_a_form = Vec::new();
    let mut opened_get_uris = BTreeSet::new();

    let shell = parse_document(&fetch_body(&app, "/").await);
    for expected_place in ["#command-form", "#autoplay-form", "[data-report-slot]"] {
        assert!(
            !select_all(&shell, expected_place).is_empty(),
            "GET / must render at least one {expected_place}"
        );
    }
    examined += sweep_error_slots(
        &shell,
        "#command-form, #autoplay-form, [data-report-slot]",
        true,
        "GET /",
        &mut problems,
    )
    .0;

    let mut extra_worlds_parts = fetch_extra_worlds_views(&app).await;
    for selection in [
        "world:second_world:triggers",
        "world:second_world:trigger:second_trigger_a",
    ] {
        let body = fetch_body(
            &app,
            &format!("/screen?parts=worlds&worlds_selection={selection}"),
        )
        .await;
        let mut templates = templates_of(&body);
        assert_eq!(templates.len(), 1, "worlds({selection}): one template");
        extra_worlds_parts.push((format!("worlds({selection})"), templates.remove(0).1));
    }

    for (part, part_html) in fetch_screen_parts(&app, last_message)
        .await
        .into_iter()
        .chain(extra_worlds_parts)
    {
        let fragment = parse_fragment(&part_html);
        let (swept, groups) = sweep_error_slots(
            &fragment,
            ".edit-actions, [data-report-slot]",
            false,
            &format!("part {part}"),
            &mut problems,
        );
        examined += swept;
        edit_groups += groups;

        for (is_get, uri, _id) in opener_requests_in(&fragment) {
            let dialog_html = if is_get {
                opened_get_uris.insert(uri.clone());
                fetch_body(&app, &uri).await
            } else {
                let response = post_form(&app, &uri, "").await;
                assert_eq!(response.status(), StatusCode::OK, "POST {uri}");
                response_body(response).await
            };
            let dialog_doc = parse_fragment(&dialog_html);
            let forms = select_all(&dialog_doc, "form").len();
            examined += sweep_error_slots(
                &dialog_doc,
                "form, [data-report-slot]",
                false,
                &format!("dialog {uri}"),
                &mut problems,
            )
            .0;
            dialog_forms += forms;
            dialogs += 1;
            if forms == 0 && !opens_a_dialog_without_a_form(&uri) {
                dialogs_that_lack_a_form.push(uri);
            }
        }
    }

    assert!(
        dialogs_that_lack_a_form.is_empty(),
        "each opener of a dialog with a form reaches a form that the sweep examines, but these did not: {dialogs_that_lack_a_form:?} ({dialog_forms} dialog forms in {dialogs} dialogs, {examined} places examined)"
    );
    assert!(
        edit_groups > 0,
        "the story-log part renders .edit-actions groups and the sweep examines them"
    );

    let router_dialog_gets: BTreeSet<String> = router_routes_of_method("get(")
        .into_iter()
        .filter(|path| is_dialog_get_route(path))
        .collect();
    assert!(
        !router_dialog_gets.is_empty(),
        "router scan finds dialog GET routes"
    );
    let uncovered_routes: Vec<_> = router_dialog_gets
        .iter()
        .filter(|pattern| {
            !opened_get_uris
                .iter()
                .any(|uri| route_matches_uri(pattern, uri))
        })
        .collect();
    assert!(
        uncovered_routes.is_empty(),
        "every dialog GET route in the router is reached from a screen part opener; missed {uncovered_routes:?} (opened {opened_get_uris:?})"
    );

    problems.sort();
    problems.dedup();
    assert!(
        problems.is_empty(),
        "error-slot placement rules failed ({examined} places examined):\n{}",
        problems.join("\n")
    );
}

// [docs/specs/screen.md] SCENARIO: 29
#[tokio::test]
async fn test_each_control_that_opens_the_dialog_renders_a_unique_id() {
    let (app, last_message) = rich_screen_app().await;
    let mut seen: BTreeMap<String, String> = BTreeMap::new();
    let mut counts_by_part: BTreeMap<String, usize> = BTreeMap::new();
    let mut problems = Vec::new();

    for (part, part_html) in fetch_screen_parts(&app, last_message).await {
        let fragment = parse_fragment(&part_html);
        let openers = opener_requests_in(&fragment);
        counts_by_part.insert(part.clone(), openers.len());
        for (_is_get, request, id) in openers {
            let id = id.unwrap_or_default();
            if id.is_empty() {
                problems.push(format!("the opener `{request}` in part `{part}` has no id"));
            } else if let Some(first_place) = seen.insert(id.clone(), format!("{part} ({request})"))
            {
                problems.push(format!(
                    "the id `{id}` names two openers: `{first_place}` and `{part} ({request})`"
                ));
            }
        }
    }

    for selection in [
        "world:second_world:triggers",
        "world:second_world:trigger:second_trigger_a",
    ] {
        let body = fetch_body(
            &app,
            &format!("/screen?parts=worlds&worlds_selection={selection}"),
        )
        .await;
        let part_html = templates_of(&body).remove(0).1;
        let fragment = parse_fragment(&part_html);
        let mut seen_selection: BTreeSet<String> = BTreeSet::new();
        for (_is_get, request, id) in opener_requests_in(&fragment) {
            let id = id.unwrap_or_default();
            if id.is_empty() {
                problems.push(format!(
                    "the opener `{request}` in part `worlds({selection})` has no id"
                ));
            } else if !seen_selection.insert(id.clone()) {
                problems.push(format!(
                    "the id `{id}` names two openers in `worlds({selection})`"
                ));
            }
        }
    }

    for (part, part_html) in fetch_extra_worlds_views(&app).await {
        let fragment = parse_fragment(&part_html);
        let mut view_seen = BTreeSet::new();
        for (_is_get, request, id) in opener_requests_in(&fragment) {
            let id = id.unwrap_or_default();
            if id.is_empty() {
                problems.push(format!("the opener `{request}` in part `{part}` has no id"));
            } else if !view_seen.insert(id.clone()) {
                problems.push(format!(
                    "the id `{id}` names two openers in `{part}` ({request})"
                ));
            } else if let Some(first_place) = seen.get(&id)
                && !first_place.starts_with("worlds ")
            {
                problems.push(format!(
                    "the id `{id}` names two openers: `{first_place}` and `{part} ({request})`"
                ));
            }
        }
    }

    for part in [
        "settings",
        "prompt-presets",
        "worlds",
        "games",
        "llm-messages",
    ] {
        assert!(
            counts_by_part.get(part).copied().unwrap_or(0) >= 2,
            "part `{part}` renders multiple dialog openers so per-row id uniqueness is exercised: {counts_by_part:?}"
        );
    }
    assert!(
        problems.is_empty(),
        "each dialog opener renders a unique id ({} openers examined):\n{}",
        seen.len(),
        problems.join("\n")
    );
}
