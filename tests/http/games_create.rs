use std::sync::Arc;

use axum::{body::Body, http::Request, http::StatusCode};
use tower::util::ServiceExt;

use chronicler_engine::TestAppBuilder;
use chronicler_engine::domain::model::game::{GameId, GameSettings};
use chronicler_engine::domain::model::settings::{NarrativePerspective, NarrativeTense, NarratorMode};
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::domain::model::utils::game_name::default_display_name;
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::{
    active_game_of, ScriptedModel, TestMap, TestPersona, TestPromptPreset, TestWorld,
    empty_sqlite_storage,
};

use crate::support::app_wiring::app_with_script;
use crate::support::http_fixtures::{
    active_game, game_settings_fields, if_world, save_novel_only_system_preset,
    seed_chosen_presets, story_of,
};
use crate::support::http_requests::{assert_answers_nothing, post_form, response_body};

// [docs/specs/games.md] SCENARIO: 17.1
#[tokio::test]
async fn test_create_game_handler() {
    // games_create needs a world with a scenario; the shared helper seeds a
    // minimal world without one, so build storage directly here.
    let storage = Arc::new(empty_sqlite_storage());

    let mut world = TestWorld::minimal();
    world.scenarios = vec![
        chronicler_engine::domain::model::scenario::StartingScenario {
            id: "test_intro".to_string(),
            name: "Test Intro".to_string(),
            description: "Test scenario".to_string(),
            starting_room_id: "start".to_string(),
            text: "Welcome to the test world!".to_string(),
            characters_present: vec![],
        },
    ];
    let mut map = TestMap::single_room("start");
    map.overworld.regions[0].rooms[0].id = "start".to_string();
    storage.seed_world(&world, &map).unwrap();
    let player = TestPersona::standard();
    storage.seed_persona(&player.key, &player).unwrap();

    let initial_game_id = chronicler_engine::test_support::seed_game_row(
        &storage,
        &chronicler_engine::test_support::test_new_game(
            &world.name,
            &world.key,
            &player.key,
            &player.sheet.name,
            "Initial Game",
        ),
    )
    .0;

    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .active_game(GameId(initial_game_id))
        .build_with_state();

    let old_id = active_game_of(&state);

    let req = Request::builder()
        .uri("/games")
        .method(http::Method::POST)
        .header("Content-Type", "application/x-www-form-urlencoded")
        .body(Body::from(format!(
            "world_key={}&persona_key={}",
            world.key, player.key
        )))
        .unwrap();
    let response = app.oneshot(req).await.unwrap();
    assert_answers_nothing(response).await;

    assert_ne!(
        active_game_of(&state),
        old_id,
        "Should have switched to the new game"
    );

    let messages = story_of(&state);
    assert!(
        !messages.is_empty(),
        "New game should have at least one message (scenario introduction)"
    );
    let scenario_msg = &messages[0];
    assert_eq!(
        scenario_msg.message_type,
        MessageType::Narration,
        "First message should be Narration type"
    );
    assert!(
        !scenario_msg.swipes.is_empty(),
        "the scenario message must carry its first swipe"
    );
    // The create unit writes the opening Message and the Swipe that carries the
    // state the Game starts from; the Swipe's own state is not a tier-1 read
    // surface, so this test reads the records the story reads return.
}

// [docs/specs/games.md] SCENARIO: 17.2
#[tokio::test]
async fn test_create_game_handler_unknown_world_key() {
    let app = TestAppBuilder::default_app();

    let form_data = "world_key=no_such_world&persona_key=test_player";
    let req = Request::builder()
        .uri("/games")
        .method(http::Method::POST)
        .header("Content-Type", "application/x-www-form-urlencoded")
        .body(Body::from(form_data))
        .unwrap();

    let response = app.oneshot(req).await.unwrap();

    assert_eq!(
        response.status(),
        StatusCode::BAD_REQUEST,
        "Expected 400 for unknown world_key: {:?}",
        response.status()
    );

    let body = axum::body::to_bytes(response.into_body(), 8192)
        .await
        .unwrap();
    let body_str = String::from_utf8_lossy(&body);
    assert!(
        body_str.contains("World not found"),
        "Expected 'World not found' in error body: {body_str}"
    );
}

// [docs/specs/games.md] SCENARIO: 17.3
#[tokio::test]
async fn test_create_game_handler_unknown_persona_key() {
    let app = TestAppBuilder::default_app();

    let form_data = "world_key=test&persona_key=no_such_persona";
    let req = Request::builder()
        .uri("/games")
        .method(http::Method::POST)
        .header("Content-Type", "application/x-www-form-urlencoded")
        .body(Body::from(form_data))
        .unwrap();

    let response = app.oneshot(req).await.unwrap();
    assert_eq!(
        response.status(),
        StatusCode::BAD_REQUEST,
        "Expected 400 for unknown persona_key: {:?}",
        response.status()
    );

    let body = axum::body::to_bytes(response.into_body(), 8192)
        .await
        .unwrap();
    let body_str = String::from_utf8_lossy(&body);
    assert!(
        body_str.contains("Persona not found"),
        "Expected 'Persona not found' in error body: {body_str}"
    );
}

fn create_body(world_key: &str, display_name: &str, settings: Option<&GameSettings>) -> String {
    let mut fields = vec![
        ("world_key", world_key.to_string()),
        ("persona_key", "test_player".to_string()),
        ("display_name", display_name.to_string()),
    ];
    if let Some(settings) = settings {
        fields.extend(game_settings_fields(settings));
    }
    serde_urlencoded::to_string(fields).expect("the create form serializes")
}

fn game_count(state: &chronicler_engine::adapters::driving::http::AppState) -> usize {
    state
        .game_catalogue
        .list_games()
        .expect("the Games list reads")
        .len()
}

// [docs/specs/games.md] SCENARIO: 17.6
#[tokio::test]
async fn test_a_create_with_a_display_name_and_game_settings_makes_a_game_with_those_values() {
    let (app, state, storage) = app_with_script(ScriptedModel::new());
    let world = WorldCard {
        key: "second_person_novel".to_string(),
        name: "Second Person Novel".to_string(),
        narrator_mode: NarratorMode::Novel,
        narrative_perspective: NarrativePerspective::Second,
        narrative_tense: NarrativeTense::Past,
        options_always_on: false,
        ..TestWorld::minimal()
    };
    storage
        .seed_world(&world, &TestMap::single_room("start"))
        .expect("test setup: the World seeds");
    let presets = seed_chosen_presets(&state);
    let previous = active_game_of(&state);
    let chosen = GameSettings {
        narrator_mode: NarratorMode::InteractiveFiction,
        narrative_perspective: NarrativePerspective::Third,
        narrative_tense: NarrativeTense::Present,
        presets: presets.clone(),
        options_always_on: true,
    };

    let response = post_form(
        &app,
        "/games",
        &create_body(&world.key, "  The Long Road  ", Some(&chosen)),
    )
    .await;
    assert_answers_nothing(response).await;

    assert_ne!(active_game_of(&state), previous, "the new Game is active");
    let game = active_game(&state);
    assert_eq!(game.world_key, world.key);
    assert_eq!(game.display_name, "The Long Road");
    assert_eq!(game.narrator_mode, NarratorMode::InteractiveFiction);
    assert_eq!(game.narrative_perspective, NarrativePerspective::Third);
    assert_eq!(game.narrative_tense, NarrativeTense::Present);
    assert_eq!(GameSettings::of_game(&game).presets, presets);
    assert!(game.options_always_on, "the form's value, not the World's");
}

// [docs/specs/games.md] SCENARIO: 17.7
#[tokio::test]
async fn test_a_create_with_an_empty_name_and_no_settings_gets_the_generated_name_and_the_worlds_settings()
 {
    let (app, state, storage) = app_with_script(ScriptedModel::new());
    // The Interactive Fiction mode has its own Quantifier and Impersonate presets, so a
    // Game that took the Novel mode's presets, or the form's, cannot pass.
    for preset in [
        TestPromptPreset::quantifier("quantifier_if_mode", "Interactive Fiction Quantifier"),
        TestPromptPreset::impersonate("impersonate_if_mode", "Interactive Fiction Impersonate"),
    ] {
        state
            .prompt_preset_service
            .save_preset(&preset)
            .expect("test setup: the mode preset saves");
    }
    storage
        .update_settings(|settings| {
            let mut bundle = settings
                .mode_preset_registry
                .bundle_for(NarratorMode::InteractiveFiction);
            bundle.quantifier_prompt_preset_id = "quantifier_if_mode".to_string();
            bundle.impersonate_prompt_preset_id = "impersonate_if_mode".to_string();
            settings.mode_preset_registry.set_bundle(bundle);
            Ok(())
        })
        .expect("test setup: the mode presets register");
    let world = WorldCard {
        narrative_perspective: NarrativePerspective::Third,
        options_always_on: true,
        ..if_world()
    };
    storage
        .seed_world(&world, &TestMap::single_room("start"))
        .expect("test setup: the World seeds");

    let response = post_form(&app, "/games", &create_body(&world.key, "   ", None)).await;
    assert_answers_nothing(response).await;

    let game = active_game(&state);
    assert_eq!(game.world_key, world.key);
    assert_eq!(game.display_name, default_display_name(&game.name));
    assert_eq!(game.narrator_mode, NarratorMode::InteractiveFiction);
    assert_eq!(
        game.narrative_perspective,
        NarrativePerspective::Third,
        "the World's value, not the mode's default"
    );
    assert_eq!(game.narrative_tense, NarrativeTense::Present);
    assert!(game.options_always_on, "the World's value");
    assert_eq!(game.active_system_prompt_preset_id, "system_if_default");
    assert_eq!(
        game.active_quantifier_prompt_preset_id,
        "quantifier_if_mode"
    );
    assert_eq!(
        game.active_impersonate_prompt_preset_id,
        "impersonate_if_mode"
    );
}

// [docs/specs/games.md] SCENARIO: 17.8
#[tokio::test]
async fn test_a_create_with_a_preset_the_mode_does_not_allow_is_refused_with_its_name() {
    let (app, state, _storage) = app_with_script(ScriptedModel::new());
    save_novel_only_system_preset(&state);
    let previous = active_game_of(&state);
    let games_before = game_count(&state);
    let mut chosen = GameSettings::of_game(&active_game(&state));
    chosen.narrator_mode = NarratorMode::InteractiveFiction;
    chosen.presets.system_id = "system_novel_only".to_string();

    let response = post_form(&app, "/games", &create_body("test", "", Some(&chosen))).await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = response_body(response).await;
    assert!(body.contains("Novel Only System"), "{body}");

    assert_eq!(active_game_of(&state), previous);
    assert_eq!(game_count(&state), games_before, "no Game was made");
}

// [docs/specs/games.md] SCENARIO: 17.9
#[tokio::test]
async fn test_a_create_with_incomplete_or_rejected_settings_answers_400_and_makes_no_game() {
    let (app, state, _storage) = app_with_script(ScriptedModel::new());
    let previous = active_game_of(&state);
    let games_before = game_count(&state);
    let settings = GameSettings::of_game(&active_game(&state));

    let incomplete = create_body("test", "", Some(&settings)).replace(
        &format!("&narrative_tense={}", settings.narrative_tense.as_str()),
        "",
    );
    let response = post_form(&app, "/games", &incomplete).await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = response_body(response).await;
    assert!(body.contains("The Game settings are incomplete"), "{body}");

    // A lone checkbox is a setting field: the World's value must not fill in for the rest.
    let lone_checkbox = serde_urlencoded::to_string([
        ("world_key", "test"),
        ("persona_key", "test_player"),
        ("options_always_on", "true"),
    ])
    .expect("the create form serializes");
    let response = post_form(&app, "/games", &lone_checkbox).await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = response_body(response).await;
    assert!(body.contains("The Game settings are incomplete"), "{body}");

    let rejected = create_body("test", "", Some(&settings)).replace(
        &format!("narrator_mode={}", settings.narrator_mode.as_str()),
        "narrator_mode=no_such_mode",
    );
    let response = post_form(&app, "/games", &rejected).await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = response_body(response).await;
    assert!(body.contains("no_such_mode"), "{body}");

    let mut missing_preset = settings.clone();
    missing_preset.presets.system_id = "no_such_preset".to_string();
    let response = post_form(
        &app,
        "/games",
        &create_body("test", "", Some(&missing_preset)),
    )
    .await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = response_body(response).await;
    assert!(body.contains("Preset not found"), "{body}");

    assert_eq!(active_game_of(&state), previous);
    assert_eq!(game_count(&state), games_before, "no Game was made");
}
