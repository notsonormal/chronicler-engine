use std::sync::Arc;

use chronicler_engine::TestAppBuilder;
use chronicler_engine::domain::model::game::{GameId, GameSettings};
use chronicler_engine::domain::model::settings::{NarrativePerspective, NarrativeTense, NarratorMode};
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::domain::model::utils::game_name::default_display_name;
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::{
    active_game_of, ScriptedModel, TestMap, TestPersona, TestWorld, empty_sqlite_storage,
};

use crate::support::app_wiring::app_with_script;
use crate::support::http_assertions::assert_refused;
use crate::support::http_fixtures::{
    active_game, create_game_body, post_create_game, save_novel_only_system_preset,
    seed_chosen_presets, story_of, world_game_settings,
};
use crate::support::http_requests::{assert_answers_nothing, post_form};

// [docs/specs/games.md] SCENARIO: 1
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
            fired_triggers: vec![],
            objectives: vec![],
        },
    ];
    let mut map = TestMap::single_room("start");
    map.overworld.regions[0].rooms[0].id = "start".to_string();
    storage.seed_world(&world, &map).unwrap();
    let player = TestPersona::standard();
    storage.seed_persona(&player.key, None, &player).unwrap();

    let initial_game_id = chronicler_engine::test_support::seed_game_row(
        &storage,
        &chronicler_engine::test_support::test_new_game(
            &world.name,
            &world.key,
            &player.key,
            "Initial Game",
        ),
    )
    .0;

    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .active_game(GameId(initial_game_id))
        .build_with_state();

    let old_id = active_game_of(&state);

    let response = post_create_game(&app, &state, &world.key, &player.key).await;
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

// [docs/specs/games.md] SCENARIO: 2
#[tokio::test]
async fn test_create_game_handler_unknown_world_key() {
    let (app, state) = TestAppBuilder::default_test().build_with_state();
    let settings = active_game(&state).settings;

    let form_data = create_game_body("no_such_world", "test_player", "", &settings);
    let response = post_form(&app, "/games", &form_data).await;

    assert_refused(response, "World not found").await;
}

// [docs/specs/games.md] SCENARIO: 3
#[tokio::test]
async fn test_create_game_handler_unknown_persona_key() {
    let (app, state) = TestAppBuilder::default_test().build_with_state();

    let response = post_create_game(&app, &state, "test", "no_such_persona").await;
    assert_refused(response, "Persona not found").await;
}

fn create_body(world_key: &str, display_name: &str, settings: &GameSettings) -> String {
    create_game_body(world_key, "test_player", display_name, settings)
}

fn game_count(state: &chronicler_engine::adapters::driving::http::AppState) -> usize {
    state
        .game_catalogue
        .list_games()
        .expect("the Games list reads")
        .len()
}

// [docs/specs/games.md] SCENARIO: 4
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
        authors_note: "Nobody in this world can lie.".to_string(),
    };

    let response = post_form(
        &app,
        "/games",
        &create_body(&world.key, "  The Long Road  ", &chosen),
    )
    .await;
    assert_answers_nothing(response).await;

    assert_ne!(active_game_of(&state), previous, "the new Game is active");
    let game = active_game(&state);
    assert_eq!(game.world_key, world.key);
    assert_eq!(game.display_name, "The Long Road");
    assert_eq!(
        game.settings.narrator_mode,
        NarratorMode::InteractiveFiction
    );
    assert_eq!(
        game.settings.narrative_perspective,
        NarrativePerspective::Third
    );
    assert_eq!(game.settings.narrative_tense, NarrativeTense::Present);
    assert_eq!(game.settings.presets, presets);
    assert!(
        game.settings.options_always_on,
        "the form's value, not the World's"
    );
    assert_eq!(game.settings.authors_note, "Nobody in this world can lie.");
}

// [docs/specs/games.md] SCENARIO: 5
#[tokio::test]
async fn test_a_create_with_an_empty_display_name_gets_the_generated_name() {
    let (app, state, _storage) = app_with_script(ScriptedModel::new());
    let previous = active_game_of(&state);
    let settings = world_game_settings(&state, "test");

    let response = post_form(&app, "/games", &create_body("test", "   ", &settings)).await;
    assert_answers_nothing(response).await;

    assert_ne!(active_game_of(&state), previous, "the new Game is active");
    let game = active_game(&state);
    assert_eq!(game.display_name, default_display_name(&game.name));
}

// [docs/specs/games.md] SCENARIO: 6
#[tokio::test]
async fn test_a_create_with_a_preset_the_mode_does_not_allow_is_refused_with_its_name() {
    let (app, state, _storage) = app_with_script(ScriptedModel::new());
    save_novel_only_system_preset(&state);
    let previous = active_game_of(&state);
    let games_before = game_count(&state);
    let mut chosen = active_game(&state).settings;
    chosen.narrator_mode = NarratorMode::InteractiveFiction;
    chosen.presets.system_id = "system_novel_only".to_string();

    let response = post_form(&app, "/games", &create_body("test", "", &chosen)).await;
    assert_refused(response, "Novel Only System").await;

    assert_eq!(active_game_of(&state), previous);
    assert_eq!(game_count(&state), games_before, "no Game was made");
}

// [docs/specs/games.md] SCENARIO: 7
#[tokio::test]
async fn test_a_create_with_incomplete_or_rejected_settings_answers_400_and_makes_no_game() {
    let (app, state, _storage) = app_with_script(ScriptedModel::new());
    let previous = active_game_of(&state);
    let games_before = game_count(&state);
    let settings = active_game(&state).settings;

    let no_setting =
        serde_urlencoded::to_string([("world_key", "test"), ("persona_key", "test_player")])
            .expect("the create form serializes");
    let response = post_form(&app, "/games", &no_setting).await;
    assert_refused(response, "The Game settings are incomplete").await;

    let incomplete = create_body("test", "", &settings).replace(
        &format!("&narrative_tense={}", settings.narrative_tense.as_str()),
        "",
    );
    let response = post_form(&app, "/games", &incomplete).await;
    assert_refused(response, "The Game settings are incomplete").await;

    // A lone checkbox is a setting field: the World's value must not fill in for the rest.
    let lone_checkbox = serde_urlencoded::to_string([
        ("world_key", "test"),
        ("persona_key", "test_player"),
        ("options_always_on", "true"),
    ])
    .expect("the create form serializes");
    let response = post_form(&app, "/games", &lone_checkbox).await;
    assert_refused(response, "The Game settings are incomplete").await;

    let rejected = create_body("test", "", &settings).replace(
        &format!("narrator_mode={}", settings.narrator_mode.as_str()),
        "narrator_mode=no_such_mode",
    );
    let response = post_form(&app, "/games", &rejected).await;
    assert_refused(response, "no_such_mode").await;

    let mut missing_preset = settings.clone();
    missing_preset.presets.system_id = "no_such_preset".to_string();
    let response = post_form(&app, "/games", &create_body("test", "", &missing_preset)).await;
    assert_refused(response, "Preset not found").await;

    assert_eq!(active_game_of(&state), previous);
    assert_eq!(game_count(&state), games_before, "no Game was made");
}

// [docs/specs/games.md] SCENARIO: 8
#[tokio::test]
async fn test_an_empty_create_form_answers_400_and_makes_no_game() {
    let (app, state, _storage) = app_with_script(ScriptedModel::new());
    let previous = active_game_of(&state);
    let games_before = game_count(&state);

    let response = post_form(&app, "/games", "").await;
    assert_refused(response, "The Game settings are incomplete").await;

    assert_eq!(active_game_of(&state), previous);
    assert_eq!(game_count(&state), games_before, "no Game was made");
}

// [docs/specs/games.md] SCENARIO: 50
#[tokio::test]
async fn test_a_create_with_a_persona_of_another_world_answers_400_while_a_free_persona_plays_any_world_http()
 {
    let (app, state, storage) = app_with_script(ScriptedModel::new());
    let world_a = WorldCard {
        key: "world_a".to_string(),
        name: "World A".to_string(),
        ..TestWorld::minimal()
    };
    let world_b = WorldCard {
        key: "world_b".to_string(),
        name: "World B".to_string(),
        ..TestWorld::minimal()
    };
    let map = TestMap::single_room("start");
    let world_a_id = storage.seed_world(&world_a, &map).unwrap();
    let world_b_id = storage.seed_world(&world_b, &map).unwrap();
    let persona_a = crate::support::http_fixtures::persona_with_key("persona_a", "Persona A");
    let persona_b = crate::support::http_fixtures::persona_with_key("persona_b", "Persona B");
    let free = crate::support::http_fixtures::persona_with_key("free_hero", "Free Hero");
    storage
        .seed_persona("persona_a", Some(world_a_id), &persona_a)
        .unwrap();
    storage
        .seed_persona("persona_b", Some(world_b_id), &persona_b)
        .unwrap();
    storage.seed_persona("free_hero", None, &free).unwrap();

    let previous = active_game_of(&state);
    let games_before = game_count(&state);

    let refused = post_create_game(&app, &state, "world_b", "persona_a").await;
    assert_refused(refused, "Persona A").await;
    assert_eq!(active_game_of(&state), previous);
    assert_eq!(game_count(&state), games_before, "no Game was made");

    let accepted = post_create_game(&app, &state, "world_b", "free_hero").await;
    assert_answers_nothing(accepted).await;
    let created = active_game(&state);
    assert_eq!(created.world_key, "world_b");
    assert_eq!(created.persona_key, "free_hero");
}

// [docs/specs/games.md] SCENARIO: 11
#[tokio::test]
async fn test_create_game_seeds_scenario_fired_triggers_http() {
    use chronicler_engine::domain::model::scenario::StartingScenario;
    use chronicler_engine::domain::model::trigger::{Trigger, TriggerLoads, TriggerNarration};
    use chronicler_engine::test_support::analysis_report;
    use crate::support::http_requests::{post_action, wait_settled};

    let storage = Arc::new(empty_sqlite_storage());
    let model = Arc::new(
        ScriptedModel::new()
            .narration("Morning breaks quietly.")
            .after_narration(analysis_report(&[], None)),
    );
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .model(Arc::clone(&model))
        .build_with_state();

    let world = WorldCard {
        key: "chapter_three".to_string(),
        name: "Chapter Three".to_string(),
        scenarios: vec![StartingScenario {
            id: "ch3".to_string(),
            name: "Day 2".to_string(),
            description: "Later chapter.".to_string(),
            starting_room_id: "start".to_string(),
            text: "You wake up.".to_string(),
            characters_present: vec![],
            fired_triggers: vec!["ch1_intro".to_string()],
            objectives: vec![],
        }],
        triggers: vec![Trigger {
            key: "ch1_intro".to_string(),
            character_id: None,
            requirement: None,
            narration: Some(TriggerNarration {
                name: "Chapter 1 Intro".to_string(),
                narration_prompt: "Should not fire again.".to_string(),
            }),
            repeat: false,
            room_id: None,
            region_id: None,
            loads: TriggerLoads::default(),
            objective: None,
            after: None,
            nudge: None,
            every: None,
        }],
        ..TestWorld::minimal()
    };
    storage
        .seed_world(&world, &TestMap::single_room("start"))
        .expect("seed world");
    let persona = TestPersona::standard();
    storage
        .seed_persona(&persona.key, None, &persona)
        .expect("seed persona");

    let created = post_create_game(&app, &state, "chapter_three", &persona.key).await;
    assert_answers_nothing(created).await;

    let debug = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("debug state reads");
    assert!(debug.fired_triggers.contains("ch1_intro"));

    let resp = post_action(&app, "look around").await;
    assert_answers_nothing(resp).await;
    assert!(wait_settled(&state, 2000).await, "action completes");

    let messages = story_of(&state);
    assert!(
        messages.iter().all(|m| m.event_header().is_none()),
        "already-fired Trigger from Scenario must not fire on Action"
    );
}
