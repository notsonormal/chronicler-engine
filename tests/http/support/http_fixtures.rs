use std::sync::Arc;

use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::adapters::driving::http::games::forms::GameSettingsFields;
use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::character::PersonaCard;
use chronicler_engine::domain::model::dock::DockRecord;
use chronicler_engine::domain::model::game::{Game, GameId, GameSettings, PresetSelection};
use chronicler_engine::domain::model::message::{Maker, Message, Swipe};
use chronicler_engine::domain::model::state::message_types::{MessageKind, MessageType};
use chronicler_engine::domain::model::state::swipe_state::SwipeState;
use chronicler_engine::domain::model::map::MapDef;
use chronicler_engine::domain::model::scenario::StartingScenario;
use chronicler_engine::domain::model::llm_backend::LlmBackendType;
use chronicler_engine::domain::model::settings::{
    LlmConnection, NarrativePerspective, NarrativeTense, NarratorMode,
};
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::{
    active_game_of, empty_sqlite_storage, set_game_settings_row, test_connection, tx_token,
    TestCharacter, TestData, TestDataBuilder, TestMap, TestPersona, TestPromptPreset, TestWorld,
};

use crate::support::http_requests::{assert_answers_nothing, post_form};

pub fn mock_connection(id: &str, model: &str) -> LlmConnection {
    LlmConnection {
        model: model.into(),
        ..test_connection(id, LlmBackendType::Mock)
    }
}

/// An OpenCode Go Connection with no API key at an address of its own, so no environment
/// variable gives it a key and it fails before any call.
pub fn keyless_connection(id: &str, name: &str) -> LlmConnection {
    LlmConnection {
        name: name.into(),
        model: "keyless-model".into(),
        base_url: Some("http://127.0.0.1:9/v1".into()),
        ..test_connection(id, LlmBackendType::OpenCodeGo)
    }
}

pub fn set_options_always_on(state: &AppState, on: bool) {
    let mut game = active_game(state);
    game.settings.options_always_on = on;
    set_game_settings_row(&state.job_deps.storage, &game);
}

pub fn active_game(state: &AppState) -> Game {
    state
        .game_catalogue
        .active_game()
        .expect("the active Game reads")
        .expect("a Game is active")
}

/// Five presets that are neither the presets of either Narrator Mode nor the active Options
/// preset, so a Game that holds them can only have taken them from a form. Each allows both
/// Narrator Modes.
pub fn seed_chosen_presets(state: &AppState) -> PresetSelection {
    for preset in [
        TestPromptPreset::system("system_chosen", "Chosen System"),
        TestPromptPreset::quantifier("quantifier_chosen", "Chosen Quantifier"),
        TestPromptPreset::objective_check("objective_check_chosen", "Chosen Objective Check"),
        TestPromptPreset::impersonate("impersonate_chosen", "Chosen Impersonate"),
        TestPromptPreset::options("options_chosen", "Chosen Options"),
    ] {
        state
            .prompt_preset_service
            .save_preset(&preset)
            .expect("test setup: the chosen preset saves");
    }
    PresetSelection::new(
        "system_chosen",
        "quantifier_chosen",
        "objective_check_chosen",
        "impersonate_chosen",
        "options_chosen",
    )
}

pub fn save_novel_only_system_preset(state: &AppState) {
    let mut novel_only = TestPromptPreset::system("system_novel_only", "Novel Only System");
    novel_only.allowed_modes = vec![NarratorMode::Novel];
    state
        .prompt_preset_service
        .save_preset(&novel_only)
        .expect("test setup: the preset saves");
}

pub fn story_of_game(state: &AppState, game: GameId) -> Vec<Message> {
    state
        .game_view_query
        .story_messages(game)
        .expect("the story log reads back")
}

pub fn story_of(state: &AppState) -> Vec<Message> {
    story_of_game(state, active_game_of(state))
}

pub fn story_types_and_texts(state: &AppState) -> Vec<(MessageType, String)> {
    story_of(state)
        .into_iter()
        .map(|message| (message.message_type.clone(), message.text().to_string()))
        .collect()
}

pub async fn create_game_from(
    app: &axum::Router,
    state: &AppState,
    storage: &Storage,
    first: GameId,
    world_key: &str,
) -> GameId {
    let persona_key = storage
        .require_game(first.0)
        .expect("the first Game reads back")
        .persona_key;
    let created = post_create_game(app, state, world_key, &persona_key).await;
    assert!(created.status().is_success(), "the Game should be created");
    let created_game = active_game_of(state);
    assert_ne!(created_game, first, "the create makes the new Game active");
    created_game
}

pub fn room_header_of(state: &AppState, message: u64) -> Option<String> {
    state
        .game_view_query
        .story_window(active_game_of(state))
        .expect("the story window reads back")
        .entries
        .into_iter()
        .find(|entry| entry.row.id == message)
        .expect("the Message is in the story window")
        .room_header
}

pub fn current_room_id(state: &AppState) -> String {
    state
        .game_view_query
        .get_debug_state(active_game_of(state))
        .expect("get_debug_state should succeed")
        .current_room_id
}

pub fn last_narration_id(state: &AppState) -> u64 {
    story_of(state)
        .iter()
        .rfind(|m| m.message_type == MessageType::Narration)
        .expect("the Action appends a Narration")
        .id
}

pub const OFFERED_SET: &str = "<Suggestion>Search the desk</Suggestion>\
<Suggestion>Question the guard</Suggestion><Suggestion>Leave the hall</Suggestion>";

pub fn seeded_storage_with_initial_game() -> (Arc<Storage>, String, String, i64) {
    let storage = Arc::new(empty_sqlite_storage());

    let world = TestWorld::minimal();
    let map = TestMap::single_room("start");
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

    (
        storage,
        world.key,
        player.key,
        initial_game_id.try_into().unwrap(),
    )
}

pub fn world_with_key(key: &str, name: &str) -> WorldCard {
    WorldCard {
        key: key.to_string(),
        name: name.to_string(),
        ..Default::default()
    }
}

pub fn persona_with_key(key: &str, name: &str) -> PersonaCard {
    PersonaCard {
        key: key.to_string(),
        ..TestPersona::named(name)
    }
}

pub fn if_world() -> WorldCard {
    WorldCard {
        key: "if_world".to_string(),
        name: "IF World".to_string(),
        description: "An Interactive Fiction test world.".to_string(),
        narrator_mode: NarratorMode::InteractiveFiction,
        narrative_perspective: NarrativePerspective::Second,
        narrative_tense: NarrativeTense::Present,
        ..Default::default()
    }
}

pub fn world_game_settings(state: &AppState, world_key: &str) -> GameSettings {
    let (_, world, _) = state
        .world_catalogue
        .get_world(world_key)
        .expect("the World reads")
        .expect("the World exists");
    state
        .game_catalogue
        .settings_defaults()
        .expect("the Game settings defaults read")
        .of_world(&world)
}

pub fn game_settings_fields(settings: &GameSettings) -> String {
    serde_urlencoded::to_string(GameSettingsFields::from(settings))
        .expect("the Game settings fields serialize")
}

pub fn game_settings_body(display_name: &str, settings: &GameSettings) -> String {
    let name = serde_urlencoded::to_string([("display_name", display_name)])
        .expect("the Display name serializes");
    format!("{name}&{}", game_settings_fields(settings))
}

pub fn create_game_body(
    world_key: &str,
    persona_key: &str,
    display_name: &str,
    settings: &GameSettings,
) -> String {
    let choice = serde_urlencoded::to_string([
        ("world_key", world_key),
        ("persona_key", persona_key),
        ("display_name", display_name),
    ])
    .expect("the create form serializes");
    format!("{choice}&{}", game_settings_fields(settings))
}

pub async fn post_create_game(
    app: &axum::Router,
    state: &AppState,
    world_key: &str,
    persona_key: &str,
) -> axum::response::Response<axum::body::Body> {
    let settings = world_game_settings(state, world_key);
    post_form(
        app,
        "/games",
        &create_game_body(world_key, persona_key, "", &settings),
    )
    .await
}

pub fn rename_body(state: &AppState, game_id: u64, display_name: &str) -> String {
    let game = state
        .game_catalogue
        .game(GameId(game_id))
        .expect("the Game reads back")
        .expect("the Game exists");
    game_settings_body(display_name, &game.settings)
}

/// Callers append `options_always_on` when checked.
pub fn world_form_body(world: &WorldCard, map: &MapDef) -> String {
    let map_json = serde_json::to_string(map).expect("map serializes");
    let scenarios_json = serde_json::to_string(&world.scenarios).expect("scenarios serialize");
    let pairs = vec![
        ("key", world.key.clone()),
        ("name", world.name.clone()),
        ("description", world.description.clone()),
        ("global_rules", world.global_rules.join("\n")),
        ("story_frame", world.story_frame.clone()),
        ("writing_style", world.writing_style.clone()),
        ("map_json", map_json),
        ("scenarios_json", scenarios_json),
        ("narrator_mode", world.narrator_mode.as_str().to_string()),
        (
            "narrative_perspective",
            world.narrative_perspective.as_str().to_string(),
        ),
        (
            "narrative_tense",
            world.narrative_tense.as_str().to_string(),
        ),
    ];
    serde_urlencoded::to_string(pairs).expect("world form body serializes")
}

pub fn seed_offered_set(state: &AppState, options: &[&str]) {
    let record = DockRecord {
        offered: options.iter().map(|option| (*option).to_string()).collect(),
        failure: None,
    };
    state
        .job_deps
        .storage
        .transaction(active_game_of(state), tx_token(), |tx| tx.put_dock(&record))
        .expect("the offered set should persist");
}

pub fn append_narrations(
    storage: &Storage,
    game: GameId,
    count: usize,
    text: impl Fn(usize) -> String,
) {
    let tail = storage
        .stories()
        .tail(game)
        .expect("the story reads back")
        .expect("a Game holds its story");
    let state = tail.current_state().cloned().expect("a current state");
    storage
        .transaction(game, tx_token(), |tx| {
            for index in 0..count {
                let narration = text(index);
                let swipe = Swipe::new(narration, Maker::Narrator, state.clone());
                let message = Message::new(MessageType::Narration, MessageKind::Narration, swipe);
                tx.insert_message_with_swipes(&message)?;
            }
            Ok(())
        })
        .expect("the seeded story should persist");
}

pub fn append_typed_input(storage: &Storage, game: GameId, text: &str) {
    append_typed_input_with_swipes(storage, game, &[text]);
}

pub fn append_typed_input_with_swipes(storage: &Storage, game: GameId, texts: &[&str]) {
    let tail = storage
        .stories()
        .tail(game)
        .expect("the story reads back")
        .expect("a Game holds its story");
    let state = tail.current_state().cloned().expect("a current state");
    let swipes: Vec<Swipe> = texts
        .iter()
        .map(|text| Swipe::new(*text, Maker::Player, state.clone()))
        .collect();
    let active = swipes.len() - 1;
    let message = Message::with_swipes(MessageType::Input, MessageKind::TypedInput, swipes, active);
    storage
        .transaction(game, tx_token(), |tx| {
            tx.insert_message_with_swipes(&message)
        })
        .expect("the seeded Input should persist");
}

pub fn corrupt_start_state(storage: &Storage, game: GameId, edit: impl FnOnce(&mut SwipeState)) {
    let tail = storage
        .stories()
        .tail(game)
        .expect("the story reads back")
        .expect("a Game holds its story");
    let at = tail.start_at();
    let mut broken = storage
        .stories()
        .swipe_state(game, at)
        .expect("the Swipe state reads back")
        .expect("a generated Swipe holds a state");
    edit(&mut broken);
    storage
        .transaction(game, tx_token(), |tx| tx.set_swipe_state(at, &broken))
        .expect("the broken state should persist");
}

pub fn break_start_room(storage: &Storage, game: GameId, room: &str) {
    corrupt_start_state(storage, game, |state| {
        state.movement.current_room_id = room.to_string();
    });
}

const FIRST_TEXT: &str = "Carla greets {{user}} at the gates.";
const SECOND_TEXT: &str = "Giles leads {{user}} into the hall.";

pub fn two_scenario_data(default_scenario_id: Option<&str>) -> TestData {
    let world = WorldCard {
        scenarios: vec![
            StartingScenario {
                id: "gates".to_string(),
                name: "At the gates".to_string(),
                description: "Carla meets the Persona at the gates".to_string(),
                starting_room_id: "room_1".to_string(),
                text: FIRST_TEXT.to_string(),
                characters_present: vec!["carla".to_string()],
                fired_triggers: vec![],
                objectives: vec![],
            },
            StartingScenario {
                id: "hall".to_string(),
                name: "In the hall".to_string(),
                description: "Giles meets the Persona in the hall".to_string(),
                starting_room_id: "room2".to_string(),
                text: SECOND_TEXT.to_string(),
                characters_present: vec!["giles".to_string()],
                fired_triggers: vec![],
                objectives: vec![],
            },
        ],
        default_scenario_id: default_scenario_id.map(str::to_string),
        ..TestWorld::minimal()
    };
    TestDataBuilder::default_test()
        .world(world)
        .map(TestMap::two_rooms("room_1", "room2"))
        .characters(vec![
            TestCharacter::named("carla", "Carla"),
            TestCharacter::named("giles", "Giles"),
        ])
        .build()
}

pub async fn create_game_in(app: &axum::Router, state: &AppState) -> u64 {
    let previous = active_game_of(state);
    let response = post_create_game(app, state, "test", "test_player").await;
    assert_answers_nothing(response).await;
    assert_ne!(active_game_of(state), previous, "the new Game is active");
    let opening = story_of(state);
    assert_eq!(opening.len(), 1, "a new Game holds its opening Message");
    opening[0].id
}

pub async fn save_game_settings(
    app: &axum::Router,
    state: &AppState,
    change: impl FnOnce(&mut GameSettings),
) {
    let game = active_game(state);
    let mut settings = game.settings.clone();
    change(&mut settings);
    let response = post_form(
        app,
        &format!("/games/{}/settings", game.id),
        &game_settings_body(&game.display_name, &settings),
    )
    .await;
    assert!(
        response.status().is_success(),
        "the Save of the Game settings should succeed"
    );
}
