use std::sync::Arc;

use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::adapters::driving::http::builders::router::build_router;
use chronicler_engine::application::agents::AgentRunner;
use chronicler_engine::application::llm_recorder::LlmCallRecorder;
use chronicler_engine::bootstrap::wiring::build_app_graph;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::character::CharacterCard;
use chronicler_engine::domain::model::game::GameId;
use chronicler_engine::domain::model::llm_backend::LlmBackendType;
use chronicler_engine::domain::model::map::MapDef;
use chronicler_engine::domain::model::settings::{AppSettings, LlmConnection};
use chronicler_engine::domain::model::trigger::{ComparisonOperator, Trigger};
use chronicler_engine::test_support::{
    active_game_of, analysis_report, configured_runner, empty_sqlite_storage, seed_default_preset,
    seed_game_row, test_connection, test_new_game, ScriptedModel, TestAppBuilder, TestCharacter,
    TestData, TestDataBuilder, TestMap, TestPersona, TestTrigger, TestWorld,
};

use crate::support::http_fixtures::{
    append_narrations, post_create_game, seeded_storage_with_initial_game, story_of,
};
use crate::support::http_requests::{post_action, wait_settled};

pub fn app_with_model(model: Arc<ScriptedModel>) -> (axum::Router, AppState) {
    app_with_model_and_settings(model, AppSettings::default())
}

pub fn app_with_model_and_settings(
    model: Arc<ScriptedModel>,
    settings: AppSettings,
) -> (axum::Router, AppState) {
    let (app, state, _storage) = app_with_script_and_agents(model, settings, configured_runner);
    (app, state)
}

pub fn app_with_script(
    model: impl Into<Arc<ScriptedModel>>,
) -> (axum::Router, AppState, Arc<Storage>) {
    app_with_script_and_agents(model, AppSettings::default(), configured_runner)
}

pub fn app_with_script_and_agents(
    model: impl Into<Arc<ScriptedModel>>,
    settings: AppSettings,
    agents: impl FnOnce(Arc<LlmCallRecorder>) -> AgentRunner + 'static,
) -> (axum::Router, AppState, Arc<Storage>) {
    app_with_model_and_storage(
        Arc::new(empty_sqlite_storage()),
        model.into(),
        settings,
        agents,
    )
}

pub fn app_with_model_and_storage(
    storage: Arc<Storage>,
    model: Arc<ScriptedModel>,
    settings: AppSettings,
    agents: impl FnOnce(Arc<LlmCallRecorder>) -> AgentRunner + 'static,
) -> (axum::Router, AppState, Arc<Storage>) {
    app_over_data(
        TestDataBuilder::default_test().build(),
        storage,
        model,
        settings,
        agents,
    )
}

pub fn app_with_data_and_script(
    data: TestData,
    model: Arc<ScriptedModel>,
) -> (axum::Router, AppState, Arc<Storage>) {
    app_over_data(
        data,
        Arc::new(empty_sqlite_storage()),
        model,
        AppSettings::default(),
        configured_runner,
    )
}

fn app_over_data(
    data: TestData,
    storage: Arc<Storage>,
    model: Arc<ScriptedModel>,
    settings: AppSettings,
    agents: impl FnOnce(Arc<LlmCallRecorder>) -> AgentRunner + 'static,
) -> (axum::Router, AppState, Arc<Storage>) {
    let (app, state) = TestAppBuilder::with_data(data)
        .storage(Arc::clone(&storage))
        .model(model)
        .agents(agents)
        .settings(settings)
        .build_with_state();
    (app, state, storage)
}

pub fn story_of_53_messages_app() -> (axum::Router, AppState) {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    append_narrations(&storage, active_game_of(&state), 52, |index| {
        format!("Padded Narration {index}.")
    });
    assert_eq!(story_of(&state).len(), 53, "the story holds 53 Messages");
    (app, state)
}

pub fn app_with_production_graph(settings: AppSettings) -> (axum::Router, AppState, Arc<Storage>) {
    app_with_production_graph_over(Arc::new(empty_sqlite_storage()), settings)
}

pub fn app_with_production_graph_over(
    storage: Arc<Storage>,
    settings: AppSettings,
) -> (axum::Router, AppState, Arc<Storage>) {
    assert!(
        settings
            .connections
            .iter()
            .all(|c| c.provider == LlmBackendType::Mock || c.check_api_key_available().is_err()),
        "app_with_production_graph_over requires Mock or keyless connections: the production \
         graph builds the provider the settings name, and only a keyless one fails before its call"
    );

    storage.save_settings(&settings).expect("seed settings");
    let wired = build_app_graph(Arc::clone(&storage), None, Vec::new())
        .expect("production graph should build");
    let state = AppState::from_wired(wired);
    (build_router(state.clone()), state, storage)
}

pub async fn production_graph_with_a_game(settings: AppSettings) -> (axum::Router, AppState) {
    let storage = Arc::new(empty_sqlite_storage());
    storage
        .seed_world(&TestWorld::minimal(), &TestMap::single_room("start"))
        .expect("the World seeds");
    let persona = TestPersona::standard();
    storage
        .seed_persona(&persona.key, None, &persona)
        .expect("the Persona seeds");
    seed_default_preset(&storage);
    let (app, state, _storage) = app_with_production_graph_over(storage, settings);
    let created = post_create_game(&app, &state, "test", "hero").await;
    assert!(created.status().is_success(), "the Game should be created");
    assert!(wait_settled(&state, 2000).await, "the create should settle");
    (app, state)
}

pub fn app_with_a_triggered_character(
    map: MapDef,
    character: CharacterCard,
    trigger: Trigger,
    model: ScriptedModel,
) -> (axum::Router, AppState) {
    let data = TestDataBuilder::default_test()
        .map(map)
        .characters(vec![character])
        .trigger(trigger)
        .build();
    TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(model))
        .build_with_state()
}

/// An app whose Action "wait" settles on a Narration, then on an event Narration of the
/// Shopkeeper that moves the player from "room_1" to "room2". Nothing is posted yet.
pub fn app_with_an_event_that_moves_the_player() -> (axum::Router, AppState) {
    moving_event_app(false)
}

/// The same app, with a Narration scripted for one more Action after the event.
pub fn app_with_an_event_that_moves_the_player_and_a_later_action() -> (axum::Router, AppState) {
    moving_event_app(true)
}

fn moving_event_app(scripts_a_later_action: bool) -> (axum::Router, AppState) {
    let shopkeeper = TestCharacter::named("shopkeeper", "Shopkeeper Sarah");
    let trigger =
        TestTrigger::times_met("shopkeeper", "Shopkeeper Sarah", ComparisonOperator::Eq, 0);
    let model = ScriptedModel::new()
        .narration("You wait by the door.")
        .after_narration(analysis_report(&[], None))
        .event_narration("Sarah leads you through to the back room.")
        .after_narration(analysis_report(&["shopkeeper"], Some("room2")));
    let model = if scripts_a_later_action {
        model
            .narration("You look around.")
            .after_narration(analysis_report(&["shopkeeper"], None))
    } else {
        model
    };
    app_with_a_triggered_character(
        TestMap::two_rooms("room_1", "room2"),
        shopkeeper,
        trigger,
        model,
    )
}

pub async fn app_after_an_impersonate_with_a_failed_event() -> (axum::Router, AppState) {
    impersonated_app_with_a_failed_event(false).await
}

pub async fn app_ready_to_retrigger_after_a_failed_event() -> (axum::Router, AppState) {
    impersonated_app_with_a_failed_event(true).await
}

async fn impersonated_app_with_a_failed_event(
    scripts_a_retrigger: bool,
) -> (axum::Router, AppState) {
    let character = TestCharacter::named("character_1", "Test Character");
    let trigger =
        TestTrigger::times_met("character_1", "Test Character", ComparisonOperator::Eq, 0);
    let model = ScriptedModel::new()
        .narration("I say hello.")
        .after_narration(analysis_report(&["character_1"], None))
        .failed(Role::Trigger);
    let model = if scripts_a_retrigger {
        model
            .event_narration("The event fires again.")
            .after_narration(analysis_report(&["character_1"], None))
    } else {
        model
    };
    let (app, state) =
        app_with_a_triggered_character(TestMap::single_room("room_1"), character, trigger, model);

    assert!(
        post_action(&app, "/impersonate hello")
            .await
            .status()
            .is_success()
    );
    assert!(
        wait_settled(&state, 2000).await,
        "the impersonate turn should settle after its failed continuation"
    );
    (app, state)
}

pub const TALE_OF_THE_INN_ENTRIES: &str = r#"{"entries": [{"from": 1, "to": 1, "time": "Day 1, evening", "place": "The inn", "took_part": [], "others": [], "what_happened": "The tale of the inn was told at length."}]}"#;

pub fn long_story_app(window: Option<u32>) -> (axum::Router, AppState, Arc<Storage>, GameId) {
    // A narrow window cuts the history at one of the two Actions, and the cut
    // calls the story memory writer. The Job of that Action then writes ahead for
    // the next cut, which a window that narrow makes after one more Input.
    let model = Arc::new(
        ScriptedModel::new()
            .turn("First narration.")
            .turn("Second narration.")
            .story_memory(TALE_OF_THE_INN_ENTRIES)
            .story_memory(TALE_OF_THE_INN_ENTRIES),
    );
    padded_story_app(model, window, 150)
}

/// A story this long passes the history space of this window, so its next Action
/// cuts the history and calls the story memory writer before the narrator call.
pub const CUTTING_WINDOW: u32 = 8192;
pub const CUTTING_PADDING: usize = 300;

pub fn story_at_a_cut_app(
    model: Arc<ScriptedModel>,
) -> (axum::Router, AppState, Arc<Storage>, GameId) {
    padded_story_app(model, Some(CUTTING_WINDOW), CUTTING_PADDING)
}

pub fn padded_story_app(
    model: Arc<ScriptedModel>,
    window: Option<u32>,
    padding: usize,
) -> (axum::Router, AppState, Arc<Storage>, GameId) {
    padded_story_app_over(
        model,
        story_connection(window),
        TestDataBuilder::default_test().build(),
        empty_sqlite_storage(),
        padding,
    )
}

pub fn story_connection(window: Option<u32>) -> LlmConnection {
    LlmConnection {
        model: "mock-model".into(),
        max_context_tokens: window,
        ..test_connection("narration-conn", LlmBackendType::Mock)
    }
}

pub fn padded_story_app_over(
    model: Arc<ScriptedModel>,
    connection: LlmConnection,
    data: TestData,
    storage: Storage,
    padding: usize,
) -> (axum::Router, AppState, Arc<Storage>, GameId) {
    let settings = AppSettings {
        connections: vec![connection],
        narration_connection_id: "narration-conn".into(),
        quantifier_connection_id: "narration-conn".into(),
        ..AppSettings::default()
    };
    let (app, state, storage) =
        app_over_data(data, Arc::new(storage), model, settings, configured_runner);
    let game_id = active_game_of(&state);
    pad_story(&storage, game_id, 0, padding);
    (app, state, storage, game_id)
}

/// Each padding Narration starts from the newest Swipe state, so it keeps that
/// state's story memory.
pub fn pad_story(storage: &Storage, game: GameId, from: usize, count: usize) {
    append_narrations(storage, game, count, |index| {
        format!(
            "Story entry {}: the long tale of the inn, told again at length \
             for everyone who came to listen that evening.",
            from + index
        )
    });
}

/// A Narration of about 250 tokens, which brings a story near a cut to the edge of its
/// history space.
pub const NEAR_A_CUT_NARRATION: &str = "The lamps of the inn burn low while the rain \
drums on the shutters. Mara counts the coins on the table twice, then pushes half of them \
toward you without a word. Outside, the caravan master shouts at his drivers, and the wagons \
creak as the mules lean into their harnesses. The innkeeper wipes the same mug for the third \
time, watching the door. A stranger in a grey cloak sits by the fire, his boots still wet, his \
hand never far from the hilt at his side. When the wind rattles the latch he looks up, meets \
your eyes, and looks away again. Mara leans close and says that the road north is closed by \
the flood, that the bridge at Harrow fell two nights ago, and that the only other way is the \
old smuggler path through the marsh. She says it costs a day, maybe two, and that the caravan \
will not wait. Then she sits back, folds her arms, and waits for your answer while the fire \
spits and the stranger listens.";

/// A Player Input under the stand-in of the write ahead, and long enough that it passes
/// the history space of a story near a cut after `NEAR_A_CUT_NARRATION`.
pub const INPUT_SHORTER_THAN_THE_STAND_IN: &str = "I keep my voice low and tell Mara that I will \
not leave the caravan to the marsh road without a guide. I ask her who still knows the \
smuggler path, how deep the water stands this time of year, and whether the stranger by the \
fire came in from the north before the bridge fell. I push the coins back across the table \
and say that I would rather pay a guide than pay for a funeral. Then I tell her my plan: we \
wait until the caravan master has finished shouting, we offer him half of what we carry for \
one more day at the inn, and at first light I ride out with her to the ford below Harrow to \
see the flood with my own eyes. If the ford is passable we bring the wagons that way, and if \
it is not, we take the marsh path together and nobody walks it alone. I finish my drink, \
look once at the stranger, and ask Mara whether she trusts him.";

pub const NEAR_A_CUT_HISTORY_TOKENS: u32 = 6_000;

/// A story that fits a history space of `NEAR_A_CUT_HISTORY_TOKENS` with the next Input in it.
/// `NEAR_A_CUT_NARRATION` then brings it so near the space that `INPUT_SHORTER_THAN_THE_STAND_IN`
/// passes it. The window is wide, so the history size of the Connection alone sets the
/// space.
pub fn story_near_a_cut_app(
    model: Arc<ScriptedModel>,
    data: TestData,
    storage: Storage,
) -> (axum::Router, AppState, Arc<Storage>, GameId) {
    let connection = LlmConnection {
        max_history_tokens: Some(NEAR_A_CUT_HISTORY_TOKENS),
        ..story_connection(Some(131_072))
    };
    padded_story_app_over(model, connection, data, storage, 180)
}

pub fn two_game_app() -> (axum::Router, AppState, Arc<Storage>, u64) {
    let (storage, _world_key, persona_key, _initial_game_id) = seeded_storage_with_initial_game();
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    let other_id = seed_game_row(
        &storage,
        &test_new_game(
            "Test World",
            "Test World",
            &persona_key,
            "Test World_2026-01-01_1",
        ),
    )
    .0;
    assert_ne!(
        other_id,
        active_game_of(&state).0,
        "the second saved Game is not the active one"
    );
    (app, state, storage, other_id)
}
