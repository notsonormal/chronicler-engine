use std::sync::Arc;

use axum::body::Body;
use axum::http::{Request, StatusCode};
use tower::util::ServiceExt;

use chronicler_engine::adapters::driven::storage::{StorageCall, TestOverride};
use chronicler_engine::domain::model::game::{GameId, GameSettings};
use chronicler_engine::domain::model::settings::{NarrativePerspective, NarrativeTense, NarratorMode};
use chronicler_engine::test_support::{
    active_game_of, empty_sqlite_storage, seed_game_row, test_new_game, TestAppBuilder,
};

use crate::support::app_wiring::two_game_app;
use crate::support::http_assertions::{
    attribute_value, game_menu_switch_items, markup_of_id, opening_tag_of_id, text_of_id,
};
use crate::support::http_fixtures::{game_settings_body, rename_body};
use crate::support::http_requests::{fetch_part, post_form, response_body, templates_of};
use crate::SettingsTestGuard;

async fn get(app: &axum::Router, uri: &str) -> axum::response::Response<Body> {
    let request = Request::builder().uri(uri).body(Body::empty()).unwrap();
    app.clone().oneshot(request).await.unwrap()
}

/// The stamp of `GET /changes`, in the form of `X-Revision`.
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
    let _guard = SettingsTestGuard::new();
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
    let body = response_body(response).await;
    assert!(
        body.contains("settings read failure"),
        "the body names the failure: {body}"
    );
    assert!(!body.contains("<template"), "no part is answered: {body}");

    let header_only = get(&app, "/screen?parts=header").await;
    assert_eq!(header_only.status(), StatusCode::OK);
}

// [docs/specs/screen.md] SCENARIO: 45.16
#[tokio::test]
async fn test_a_part_whose_read_fails_answers_the_failure_of_that_read_not_a_configuration_error() {
    let _guard = SettingsTestGuard::new();
    for part in ["failure-banner", "settings", "llm-messages"] {
        let storage = Arc::new(empty_sqlite_storage());
        let app = TestAppBuilder::default_test()
            .storage(Arc::clone(&storage))
            .build();
        storage.add_failure(
            StorageCall::ListLatestLlmMessages,
            TestOverride::internal("messages read failure"),
        );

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
    let _guard = SettingsTestGuard::new();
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
    let (app, state, _storage, _second) = two_game_app();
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
    assert!(
        header[0].1.contains("Renamed Realm"),
        "the header shows the new name: {:?}",
        header[0].1
    );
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
    assert!(content("header").contains("No active game"));
    assert!(
        !content("header").contains("game-menu"),
        "no active Game, no Game menu: {}",
        content("header")
    );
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

// [docs/specs/screen.md] SCENARIO: 45.26
#[tokio::test]
async fn test_the_header_holds_the_game_menu_of_the_active_game() {
    let (app, state, storage) = {
        let (state, storage) = TestAppBuilder::default_test().build_service_with_storage();
        let app = chronicler_engine::adapters::driving::http::builders::router::build_router(
            state.clone(),
        );
        (app, state, storage)
    };
    let active = state
        .game_catalogue
        .active_game()
        .unwrap()
        .expect("the fixture seeds an active game");
    let posture = post_form(
        &app,
        &format!("/worlds/{}/posture", active.world_key),
        "narrator_mode=interactive_fiction&narrative_perspective=third&narrative_tense=past",
    )
    .await;
    assert_eq!(
        posture.status(),
        StatusCode::OK,
        "the World takes its new defaults"
    );

    let saved_ids: Vec<u64> = (1..=4)
        .map(|number| {
            let mut saved = test_new_game(
                "Far Shore",
                &active.world_key,
                &active.persona_key,
                "Wanderer",
                &format!("saga_{number}"),
            );
            saved.chosen_display_name = Some(format!("Saga {number}"));
            seed_game_row(&storage, &saved).0
        })
        .collect();
    let renamed = post_form(
        &app,
        &format!("/games/{}/settings", saved_ids[1]),
        &rename_body(&state, saved_ids[1], "Saga 2 Renamed"),
    )
    .await;
    assert_eq!(renamed.status(), StatusCode::OK);

    let settings = GameSettings {
        narrator_mode: NarratorMode::Novel,
        narrative_perspective: NarrativePerspective::Second,
        narrative_tense: NarrativeTense::Present,
        ..GameSettings::of_game(&active)
    };
    let saved = post_form(
        &app,
        &format!("/games/{}/settings", active.id),
        &game_settings_body("Lantern Road", &settings),
    )
    .await;
    assert_eq!(
        saved.status(),
        StatusCode::OK,
        "{}",
        response_body(saved).await
    );
    let active = state
        .game_catalogue
        .game(GameId(active.id))
        .unwrap()
        .unwrap();

    let header = fetch_part(&app, "header").await;

    assert_eq!(
        text_of_id(&header, "game-menu-button", "</button>"),
        "Lantern Road",
        "the Game menu button shows the Display name"
    );
    assert_eq!(
        text_of_id(&header, "game-menu-place", "</div>"),
        format!("{} · {}", active.world_name, active.persona_name),
        "the head names the World and the Persona of the active Game"
    );
    assert_eq!(
        text_of_id(&header, "game-menu-narration-line", "</div>"),
        "Novel · Second person · Present",
        "the head names the Game settings of the Game, not the defaults of its World or its Narrator Mode"
    );

    let menu = opening_tag_of_id(&header, "game-menu").expect("the Game menu");
    assert_eq!(
        attribute_value(&menu, "aria-describedby").as_deref(),
        Some("game-menu-head"),
        "the head describes the Game menu: {menu}"
    );
    assert!(
        opening_tag_of_id(&header, "game-menu-head").is_some(),
        "the head carries the id that the menu names"
    );

    let settings_url = format!("/fragment/games/{}/settings", active.id);
    let rename = opening_tag_of_id(&header, "game-menu-rename").expect("the Rename item");
    assert_eq!(
        attribute_value(&rename, "hx-get"),
        Some(settings_url.clone())
    );
    assert!(
        rename.contains(" data-select-text"),
        "Rename selects the text: {rename}"
    );
    let game_settings =
        opening_tag_of_id(&header, "game-menu-settings").expect("the Game settings item");
    assert_eq!(
        attribute_value(&game_settings, "hx-get"),
        Some(settings_url)
    );
    assert!(
        !game_settings.contains("data-select-text"),
        "Game settings selects no text: {game_settings}"
    );
    let new_game = opening_tag_of_id(&header, "game-menu-new").expect("the New Game item");
    assert_eq!(
        attribute_value(&new_game, "hx-get").as_deref(),
        Some("/fragment/games/new")
    );

    let group =
        opening_tag_of_id(&header, "game-menu-switch-group").expect("the Switch Game group");
    assert_eq!(attribute_value(&group, "role").as_deref(), Some("group"));
    assert_eq!(
        attribute_value(&group, "aria-labelledby").as_deref(),
        Some("game-menu-switch-label"),
        "the Switch Game label names the group: {group}"
    );
    assert_eq!(
        text_of_id(&header, "game-menu-switch-label", "</div>"),
        "Switch Game"
    );
    let group_markup = markup_of_id(&header, "game-menu-switch-group", "</div>");

    let switches = game_menu_switch_items(&header);
    assert_eq!(
        switches,
        vec![
            (saved_ids[1], "Saga 2 Renamed Far Shore Switch".to_string()),
            (saved_ids[3], "Saga 4 Far Shore Switch".to_string()),
            (saved_ids[2], "Saga 3 Far Shore Switch".to_string()),
        ],
        "three saved Games, newest change first, each with its World"
    );
    for (id, _) in &switches {
        let item_id = format!("game-menu-switch-{id}");
        let item = opening_tag_of_id(&header, &item_id).unwrap();
        assert_eq!(
            attribute_value(&item, "hx-post"),
            Some(format!("/games/{id}/switch")),
            "the item switches to its own Game"
        );
        assert!(
            group_markup.contains(&format!("id=\"{item_id}\"")),
            "the Switch Game group holds the item {item_id}"
        );
        let item_markup = markup_of_id(&header, &item_id, "</button>");
        assert!(
            !item_markup.contains("aria-hidden"),
            "the whole visible text, with its verb Switch, names the item: {item_markup}"
        );
    }
    let all_games = header
        .find("id=\"game-menu-all-games\"")
        .expect("the All saved Games item");
    let last_switch = header.rfind("id=\"game-menu-switch-").unwrap();
    assert!(
        all_games > last_switch,
        "All saved Games follows the Switch Game section"
    );
    assert_eq!(
        text_of_id(&header, "game-menu-all-games", "</button>"),
        "All saved Games…"
    );

    let reset = opening_tag_of_id(&header, "game-menu-reset").expect("the Reset Game item");
    assert_eq!(
        attribute_value(&reset, "hx-post").as_deref(),
        Some("/reset")
    );
    assert_eq!(
        attribute_value(&reset, "hx-confirm").as_deref(),
        Some(
            "Reset this Game? The story so far is deleted, and the story starts again from the opening. The Display name and the Game settings are kept."
        )
    );
    assert_eq!(
        text_of_id(&header, "game-menu-reset", "</button>"),
        "Reset Game… Start the story again. Keeps the name and the settings."
    );
}

// [docs/specs/screen.md] SCENARIO: 45.27
#[tokio::test]
async fn test_with_no_saved_games_the_game_menu_holds_no_switch_game_section() {
    let (state, _storage) = TestAppBuilder::default_test().build_service_with_storage();
    let app = chronicler_engine::adapters::driving::http::builders::router::build_router(state);

    let header = fetch_part(&app, "header").await;

    assert!(
        opening_tag_of_id(&header, "game-menu").is_some(),
        "the header holds the Game menu: {header}"
    );
    for absent in ["game-menu-switch-label", "game-menu-switch-group"] {
        assert!(
            opening_tag_of_id(&header, absent).is_none(),
            "no saved Game, no #{absent}: {header}"
        );
    }
    assert!(
        !header.contains("Switch Game"),
        "no saved Game, no Switch Game label: {header}"
    );
    assert_eq!(
        text_of_id(&header, "game-menu-all-games", "</button>"),
        "All saved Games…"
    );
}
