use std::sync::Arc;

use axum::http::StatusCode;
use tokio::sync::Barrier;

use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::game::{GameId, GameSettings, PresetSelection};
use chronicler_engine::domain::model::message::Message;
use chronicler_engine::domain::model::scenario::StartingScenario;
use chronicler_engine::domain::model::settings::{AppSettings, LlmConnection};
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::{
    active_game_of, analysis_report, empty_sqlite_storage, sent_system_text, ModelHold,
    ScriptedModel, TestAppBuilder, TestDataBuilder, TestMap,
};

use crate::support::app_wiring::{
    app_with_model, app_with_script, pad_story, story_connection, CUTTING_PADDING, CUTTING_WINDOW,
    INPUT_SHORTER_THAN_THE_STAND_IN, NEAR_A_CUT_HISTORY_TOKENS, NEAR_A_CUT_NARRATION,
    TALE_OF_THE_INN_ENTRIES,
};
use crate::support::http_assertions::{llm_call_count, STILL_THINKING};
use crate::support::http_fixtures::{
    create_game_from, game_settings_body, room_header_of, story_of, story_of_game, OFFERED_SET,
};
use crate::support::http_requests::{
    fetch_status_label, post_action, post_empty, post_form, response_body, wait_for_jobs,
    wait_idle, wait_settled, fetch_part,
};

fn held_action() -> (Arc<ScriptedModel>, ModelHold) {
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let hold = model.hold(Role::Narrator);
    (model, hold)
}

// [docs/specs/actions.md] SCENARIO: 3.5
#[tokio::test(flavor = "multi_thread", worker_threads = 2)]
async fn test_two_actions_at_the_same_moment_save_one_input_http() {
    let (model, hold) = held_action();
    let (app, state) = app_with_model(Arc::clone(&model));
    let barrier = Arc::new(Barrier::new(2));

    let click = |app: axum::Router, barrier: Arc<Barrier>| async move {
        barrier.wait().await;
        let resp = post_action(&app, "look").await;
        let status = resp.status();
        (status, response_body(resp).await)
    };
    let first = tokio::spawn(click(app.clone(), Arc::clone(&barrier)));
    let second = tokio::spawn(click(app.clone(), Arc::clone(&barrier)));
    let bodies = [
        first.await.expect("the first click joins"),
        second.await.expect("the second click joins"),
    ];

    let refused = bodies
        .iter()
        .filter(|(_, body)| body.contains(STILL_THINKING))
        .count();
    assert_eq!(refused, 1, "exactly one click is refused: {bodies:?}");
    for (status, body) in &bodies {
        let expected = if body.contains(STILL_THINKING) {
            StatusCode::CONFLICT
        } else {
            StatusCode::OK
        };
        assert_eq!(
            *status, expected,
            "the refused click answers 409 and the accepted one 2xx: {bodies:?}"
        );
    }
    assert!(
        hold.wait_started(1000),
        "the accepted click's narration call should reach the model"
    );

    hold.release();
    assert!(
        wait_settled(&state, 1000).await,
        "the accepted click's Job should complete once released"
    );
    assert_eq!(
        texts_of(&state, active_game_of(&state), MessageType::Input),
        vec!["look".to_string()],
        "two clicks at the same moment save exactly one input"
    );
    let narrations = story_of(&state)
        .into_iter()
        .filter(|message| message.message_type == MessageType::Narration)
        .count();
    assert_eq!(
        narrations, 2,
        "the opening Narration and one Narration of the accepted Action"
    );
    assert_eq!(
        llm_call_count(&state, "narrator"),
        1,
        "the refused click spends no narration call"
    );
}

fn texts_of(state: &AppState, game: GameId, kind: MessageType) -> Vec<String> {
    story_of_game(state, game)
        .into_iter()
        .filter(|message| message.message_type == kind)
        .map(|message| message.text().to_string())
        .collect()
}

const STOPPED_NARRATION: &str = "The stopped Job's narration.";
const NEXT_NARRATION: &str = "The next Job's narration.";

// [docs/specs/dashboard.md] SCENARIO: 39.5
#[tokio::test]
async fn test_a_stopped_job_writes_nothing_and_the_next_job_saves_its_own_text() {
    let model = Arc::new(
        ScriptedModel::new()
            .narration(STOPPED_NARRATION)
            .narration(NEXT_NARRATION)
            .after_narration(analysis_report(&[], None)),
    );
    let stopped_hold = model.hold(Role::Narrator);
    let (app, state, _storage) = app_with_script(Arc::clone(&model));
    let game = active_game_of(&state);

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        stopped_hold.wait_started(1000),
        "the first Job should reach its narrator call"
    );

    let stop = post_empty(&app, "/status/reset-busy").await;
    assert_eq!(
        response_body(stop).await,
        "reset",
        "a stop of a busy Game answers reset"
    );

    let next_hold = model.hold(Role::Narrator);
    assert!(post_action(&app, "listen").await.status().is_success());
    assert!(
        next_hold.wait_started(1000),
        "the second Job should reach its narrator call"
    );

    // The call released first takes the first scripted answer.
    stopped_hold.release();
    assert!(
        stopped_hold.wait_taken(1000),
        "the stopped call should take its answer"
    );
    next_hold.release();
    assert!(wait_for_jobs(&state, 2000).await, "both Jobs should end");
    assert!(
        wait_idle(&state, 2000).await,
        "the next Job should end idle"
    );

    assert_eq!(
        texts_of(&state, game, MessageType::Input),
        vec!["listen".to_string()],
        "the stopped Job saved no Input, and the next Job saves its own"
    );
    let narrations = texts_of(&state, game, MessageType::Narration);
    assert_eq!(
        narrations.iter().skip(1).cloned().collect::<Vec<_>>(),
        vec![NEXT_NARRATION.to_string()],
        "the stopped Job's late answer adds no Narration, so the next Job's text is \
         the only one after the opening"
    );
}

// [docs/specs/reset.md] SCENARIO: 7.3
#[tokio::test]
async fn test_reset_while_job_runs_keeps_only_the_new_game_opening() {
    let model = Arc::new(ScriptedModel::new().narration("The stopped narration."));
    let hold = model.hold(Role::Narrator);
    let (app, state, _storage) = app_with_script(Arc::clone(&model));
    let before = active_game_of(&state);

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold.wait_started(1000),
        "the Job should reach its narrator call"
    );

    let reset = post_empty(&app, "/reset").await;
    assert!(reset.status().is_success(), "the reset should accept");

    hold.release();
    assert!(
        wait_for_jobs(&state, 2000).await,
        "the Job the reset ended should end"
    );
    let after = active_game_of(&state);
    assert_ne!(after, before, "the reset points the app at a new Game");
    assert!(
        wait_idle(&state, 2000).await,
        "the new Game should end idle"
    );

    assert!(
        texts_of(&state, after, MessageType::Input).is_empty(),
        "the new Game holds no Input of the Job the reset ended"
    );
    let narrations = texts_of(&state, after, MessageType::Narration);
    assert_eq!(
        narrations.len(),
        1,
        "the new Game holds its opening Narration only, got: {narrations:?}"
    );
    assert!(
        !narrations
            .iter()
            .any(|text| text == "The stopped narration."),
        "the late answer of the Job the reset ended must not join the new Game"
    );
    assert_eq!(
        fetch_status_label(&app).await,
        "Ready",
        "the new Game answers Ready, with no failure line"
    );
}

// [docs/specs/games.md] SCENARIO: 18.4
#[tokio::test]
async fn test_a_job_goes_on_for_its_own_game_while_another_game_is_active() {
    let model = Arc::new(
        ScriptedModel::new()
            .narration(GAME_A_NARRATION)
            .after_narration(analysis_report(&[], None))
            .narration(GAME_B_NARRATION)
            .after_narration(analysis_report(&[], None)),
    );
    let hold_a = model.hold(Role::Narrator);
    let (app, state, storage) = app_with_script(Arc::clone(&model));
    let game_a = active_game_of(&state);

    assert!(post_action(&app, "look on A").await.status().is_success());
    assert!(
        hold_a.wait_started(1000),
        "Game A's Job should reach its narrator call"
    );

    let game_b = create_game_from(&app, &state, &storage, game_a, "test").await;

    let hold_b = model.hold(Role::Narrator);
    assert!(post_action(&app, "look on B").await.status().is_success());
    assert!(
        hold_b.wait_started(1000),
        "Game B's Job should reach its narrator call"
    );

    // The call released first takes the first scripted answer.
    hold_a.release();
    assert!(
        hold_a.wait_taken(1000),
        "Game A's call should take its answer"
    );
    hold_b.release();
    assert!(wait_for_jobs(&state, 2000).await, "both Jobs should end");

    let switch_back = post_empty(&app, &format!("/games/{}/switch", game_a.0)).await;
    assert!(switch_back.status().is_success(), "the switch back accepts");
    assert_eq!(active_game_of(&state), game_a, "Game A is active again");

    let a_narrations = texts_of(&state, game_a, MessageType::Narration);
    let b_narrations = texts_of(&state, game_b, MessageType::Narration);
    assert!(
        a_narrations.contains(&GAME_A_NARRATION.to_string()),
        "Game A's story log holds its own Narration, got: {a_narrations:?}"
    );
    assert!(
        !a_narrations.contains(&GAME_B_NARRATION.to_string()),
        "Game A's story log holds no Narration of Game B, got: {a_narrations:?}"
    );
    assert!(
        b_narrations.contains(&GAME_B_NARRATION.to_string()),
        "Game B's story log holds its own Narration, got: {b_narrations:?}"
    );
    assert!(
        !b_narrations.contains(&GAME_A_NARRATION.to_string()),
        "Game B's story log holds no Narration of Game A, got: {b_narrations:?}"
    );
}

const GAME_A_NARRATION: &str = "Game A's narration.";
const GAME_B_NARRATION: &str = "Game B's narration.";
const MAIN_NARRATION: &str = "The main narration.";
const EVENT_NARRATION: &str = "The Character greets you warmly.";
const SECOND_PRESET_TEXT: &str = "SecondPresetMarker";

// [docs/specs/actions.md] SCENARIO: 6.4
#[tokio::test]
async fn test_the_event_narration_call_uses_the_preset_active_when_it_runs() {
    use chronicler_engine::test_support::TestPromptPreset;

    let data = trigger_world();
    let model = Arc::new(triggered_script(MAIN_NARRATION, EVENT_NARRATION));
    let hold = model.hold(Role::Narrator);
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .storage(Arc::clone(&storage))
        .model(Arc::clone(&model))
        .build_with_state();
    let game = active_game_of(&state);

    storage
        .save_preset(&TestPromptPreset::system(
            "system_second",
            SECOND_PRESET_TEXT,
        ))
        .expect("the second preset seeds");

    assert!(
        post_action(&app, "enter the shop")
            .await
            .status()
            .is_success()
    );
    assert!(
        hold.wait_started(1000),
        "the Job should reach its narrator call"
    );

    let game_row = storage.require_game(game.0).expect("the Game reads back");
    let changed = post_form(
        &app,
        &format!("/games/{}/settings", game.0),
        &game_settings_body(
            &game_row.display_name,
            &GameSettings {
                presets: PresetSelection {
                    system_id: "system_second".to_string(),
                    ..game_row.settings.presets.clone()
                },
                ..game_row.settings.clone()
            },
        ),
    )
    .await;
    assert_eq!(
        changed.status(),
        StatusCode::OK,
        "the preset change should save"
    );

    hold.release();
    assert!(wait_settled(&state, 2000).await, "the Job should settle");

    let narrations = texts_of(&state, game, MessageType::Narration);
    assert_eq!(
        narrations.iter().skip(1).cloned().collect::<Vec<_>>(),
        vec![MAIN_NARRATION.to_string(), EVENT_NARRATION.to_string()],
        "the Job narrates its own text and the Trigger's, after the opening Narration"
    );

    let calls = state
        .game_view_query
        .list_latest_llm_messages(20)
        .expect("the LLM call records read back");
    let event_call = calls
        .iter()
        .find(|call| call.parsed_response.contains(EVENT_NARRATION))
        .unwrap_or_else(|| panic!("the event Narration's call must be recorded: {calls:?}"));
    assert!(
        sent_system_text(event_call).contains(SECOND_PRESET_TEXT),
        "the event Narration's call must show the system prompt of the preset the client set, got: {}",
        sent_system_text(event_call)
    );
    let main_call = calls
        .iter()
        .find(|call| call.parsed_response.contains(MAIN_NARRATION))
        .unwrap_or_else(|| panic!("the Narration's call must be recorded: {calls:?}"));
    assert!(
        !sent_system_text(main_call).contains(SECOND_PRESET_TEXT),
        "the Narration's call must show the preset that was active when the Job started, got: {}",
        sent_system_text(main_call)
    );
}

fn trigger_world() -> chronicler_engine::test_support::TestData {
    TestDataBuilder::default_test()
        .characters(vec![triggered_character()])
        .build()
}

fn triggered_script(narration: &str, event_narration: &str) -> ScriptedModel {
    ScriptedModel::new()
        .narration(narration)
        .after_narration(analysis_report(&["character_1"], None))
        .event_narration(event_narration)
        .after_narration(analysis_report(&["character_1"], None))
}

fn stoppable_triggered_script(narration: &str, event_narration: &str) -> ScriptedModel {
    ScriptedModel::new()
        .narration(narration)
        .after_narration(analysis_report(&["character_1"], None))
        .optional()
        .event_narration(event_narration)
        .optional()
        .after_narration(analysis_report(&["character_1"], None))
        .optional()
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
enum JobKind {
    Narration {
        fires_trigger: bool,
    },
    /// The cut comes at this Narration: its writer call comes before the narrator call.
    NarrationAtCut,
    /// The Job writes ahead: its writer call comes after the Narration.
    NarrationBeforeCut,
    /// The Input of an Impersonate Job comes at its text save.
    Impersonate,
    EventNarration,
    /// Held at the event's own analysis call, the second analysis call of the Job.
    EventNarrationAnalysis,
    Draft,
    UseDraft,
}

impl JobKind {
    fn label(self) -> String {
        match self {
            Self::Narration {
                fires_trigger: true,
            } => "Narration that fires a Trigger".to_string(),
            Self::Narration {
                fires_trigger: false,
            } => "Narration".to_string(),
            Self::NarrationAtCut => "Narration at a history cut".to_string(),
            Self::NarrationBeforeCut => "Narration before a history cut".to_string(),
            Self::Impersonate => "Impersonate".to_string(),
            Self::EventNarration | Self::EventNarrationAnalysis => "event Narration".to_string(),
            Self::Draft => "Draft".to_string(),
            Self::UseDraft => "use of a Draft".to_string(),
        }
    }

    fn action_input(self) -> Option<&'static str> {
        match self {
            Self::Narration { .. } | Self::NarrationAtCut | Self::NarrationBeforeCut => {
                Some(ACTION_INPUT)
            }
            Self::EventNarration | Self::EventNarrationAnalysis => Some(EVENT_ACTION_INPUT),
            Self::Impersonate | Self::Draft | Self::UseDraft => None,
        }
    }
}

const ACTION_INPUT: &str = "look";
const EVENT_ACTION_INPUT: &str = "enter the shop";
const EVENT_TEXT: &str = "The event's narration.";

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
enum StoryLogAfterStop {
    InputAndNarration,
    InRoom { room: &'static str },
    ImpersonateInput,
    NoMessage,
    InRoomWithNoMemoryEntry { room: &'static str },
    MainNarrationOnly,
    EventNarrationWithFiredTrigger,
    DraftRequestOnly,
    UsedDraftWithoutRoom,
}

struct StopRow {
    kind: JobKind,
    held: Role,
    status: Option<&'static str>,
    after_stop: StoryLogAfterStop,
}

/// A transaction takes no time a client can observe, so a stop just before one
/// leaves the records of the model call before it.
static STOP_ROWS: &[StopRow] = &[
    StopRow {
        kind: JobKind::Narration {
            fires_trigger: false,
        },
        held: Role::Narrator,
        status: Some("Generating narration…"),
        after_stop: StoryLogAfterStop::NoMessage,
    },
    StopRow {
        kind: JobKind::Narration {
            fires_trigger: true,
        },
        held: Role::Quantifier,
        status: Some("Quantifying…"),
        after_stop: StoryLogAfterStop::InputAndNarration,
    },
    StopRow {
        kind: JobKind::Narration {
            fires_trigger: false,
        },
        held: Role::Options,
        status: Some("Generating options…"),
        after_stop: StoryLogAfterStop::InRoom { room: MOVED_ROOM },
    },
    StopRow {
        kind: JobKind::NarrationAtCut,
        held: Role::StoryMemory,
        status: Some("Writing the story memory…"),
        after_stop: StoryLogAfterStop::NoMessage,
    },
    StopRow {
        kind: JobKind::NarrationBeforeCut,
        held: Role::StoryMemory,
        status: Some("Writing the story memory…"),
        after_stop: StoryLogAfterStop::InRoomWithNoMemoryEntry { room: MOVED_ROOM },
    },
    StopRow {
        kind: JobKind::Impersonate,
        held: Role::Narrator,
        status: Some("Generating narration…"),
        after_stop: StoryLogAfterStop::NoMessage,
    },
    StopRow {
        kind: JobKind::Impersonate,
        held: Role::Quantifier,
        status: Some("Quantifying…"),
        after_stop: StoryLogAfterStop::ImpersonateInput,
    },
    StopRow {
        kind: JobKind::EventNarration,
        held: Role::Trigger,
        status: Some("Generating event…"),
        after_stop: StoryLogAfterStop::MainNarrationOnly,
    },
    StopRow {
        kind: JobKind::EventNarrationAnalysis,
        held: Role::Quantifier,
        status: Some("Quantifying…"),
        after_stop: StoryLogAfterStop::EventNarrationWithFiredTrigger,
    },
    StopRow {
        kind: JobKind::Draft,
        held: Role::Narrator,
        status: Some("Writing a Draft…"),
        after_stop: StoryLogAfterStop::DraftRequestOnly,
    },
    StopRow {
        kind: JobKind::UseDraft,
        held: Role::Quantifier,
        status: Some("Quantifying…"),
        after_stop: StoryLogAfterStop::UsedDraftWithoutRoom,
    },
];

const SCRIPTED_NARRATION: &str = "The Job's narration.";
const SCRIPTED_DRAFT: &str = "The Job's Draft.";
const DRAFT_REQUEST: &str = "Shorter";
const WORLD_OPENING_TEXT: &str = "The World begins.";
const MOVED_ROOM: &str = "room2";
const STARTING_ROOM: &str = "room_1";

struct StopJob {
    app: axum::Router,
    state: AppState,
    game: GameId,
    model: Arc<ScriptedModel>,
    hold: ModelHold,
    story_before: Vec<Message>,
}

struct StopHarness {
    app: axum::Router,
    state: AppState,
    storage: Arc<Storage>,
    model: Arc<ScriptedModel>,
}

impl StopHarness {
    fn restore_default_settings(&self) {
        self.storage
            .save_settings(&AppSettings::default())
            .expect("restore default settings");
    }

    fn stop_job(&self, game: GameId, hold: ModelHold, story_before: Vec<Message>) -> StopJob {
        StopJob {
            app: self.app.clone(),
            state: self.state.clone(),
            game,
            model: Arc::clone(&self.model),
            hold,
            story_before,
        }
    }
}

fn default_world_without_starting_characters() -> WorldCard {
    let mut world = TestDataBuilder::default_test()
        .build()
        .world
        .as_ref()
        .clone();
    world.scenarios[0].characters_present.clear();
    world
}

async fn seed_stop_game(
    harness: &StopHarness,
    key: &str,
    world: WorldCard,
    map: chronicler_engine::domain::model::map::MapDef,
    character: Option<&chronicler_engine::domain::model::character::CharacterCard>,
    padding: usize,
) -> GameId {
    let world_id = harness
        .storage
        .seed_world(
            &WorldCard {
                key: key.to_string(),
                ..world
            },
            &map,
        )
        .expect("stop row world seeds");
    if let Some(character) = character {
        harness
            .storage
            .seed_character(world_id, character)
            .expect("stop row character seeds");
    }
    let game = create_game_from(
        &harness.app,
        &harness.state,
        &harness.storage,
        active_game_of(&harness.state),
        key,
    )
    .await;
    if padding > 0 {
        pad_story(&harness.storage, game, 0, padding);
    }
    game
}

fn always_on_world_card() -> WorldCard {
    WorldCard {
        key: "always_on_world".to_string(),
        name: "Always On World".to_string(),
        description: "A World whose turn-end Options run is always on.".to_string(),
        options_always_on: true,
        scenarios: vec![StartingScenario {
            id: "start".to_string(),
            name: "Start".to_string(),
            description: "The World's opening.".to_string(),
            starting_room_id: STARTING_ROOM.to_string(),
            text: WORLD_OPENING_TEXT.to_string(),
            characters_present: vec![],
        }],
        ..Default::default()
    }
}

fn connection_settings(connection: LlmConnection) -> AppSettings {
    AppSettings {
        connections: vec![connection],
        narration_connection_id: "narration-conn".into(),
        quantifier_connection_id: "narration-conn".into(),
        ..AppSettings::default()
    }
}

async fn start_stop_job(index: usize, row: &StopRow, harness: &StopHarness) -> StopJob {
    let world_key = format!("stop_world_{index}");
    match row.kind {
        JobKind::Narration { fires_trigger } => {
            harness.restore_default_settings();
            let character = fires_trigger.then(triggered_character);
            let game = seed_stop_game(
                harness,
                &world_key,
                always_on_world_card(),
                TestMap::two_rooms(STARTING_ROOM, MOVED_ROOM),
                character.as_ref(),
                0,
            )
            .await;
            harness.model.reset_script(
                if fires_trigger {
                    stoppable_triggered_script(SCRIPTED_NARRATION, SCRIPTED_NARRATION)
                } else {
                    ScriptedModel::new()
                        .narration(SCRIPTED_NARRATION)
                        .after_narration(analysis_report(&[], Some(MOVED_ROOM)))
                        .optional()
                }
                .options(OFFERED_SET)
                .optional(),
            );
            let hold = harness.model.hold(row.held);
            let story_before = story_of_game(&harness.state, game);
            assert!(
                post_action(&harness.app, ACTION_INPUT)
                    .await
                    .status()
                    .is_success()
            );
            harness.stop_job(game, hold, story_before)
        }
        JobKind::NarrationAtCut => {
            harness
                .storage
                .save_settings(&connection_settings(story_connection(Some(CUTTING_WINDOW))))
                .expect("save cutting window settings");
            let game = seed_stop_game(
                harness,
                &world_key,
                default_world_without_starting_characters(),
                TestMap::single_room(STARTING_ROOM),
                None,
                CUTTING_PADDING,
            )
            .await;
            harness
                .model
                .reset_script(ScriptedModel::new().story_memory(TALE_OF_THE_INN_ENTRIES));
            let hold = harness.model.hold(row.held);
            let story_before = story_of_game(&harness.state, game);
            assert!(
                post_action(&harness.app, ACTION_INPUT)
                    .await
                    .status()
                    .is_success()
            );
            harness.stop_job(game, hold, story_before)
        }
        JobKind::NarrationBeforeCut => {
            let connection = LlmConnection {
                max_history_tokens: Some(NEAR_A_CUT_HISTORY_TOKENS),
                ..story_connection(Some(131_072))
            };
            harness
                .storage
                .save_settings(&connection_settings(connection))
                .expect("save near-cut settings");
            let game = seed_stop_game(
                harness,
                &world_key,
                default_world_without_starting_characters(),
                TestMap::two_rooms(STARTING_ROOM, MOVED_ROOM),
                None,
                180,
            )
            .await;
            harness.model.reset_script(
                ScriptedModel::new()
                    .narration(NEAR_A_CUT_NARRATION)
                    .after_narration(analysis_report(&[], Some(MOVED_ROOM)))
                    // The held call, then the writer call before the narrator of the next Action.
                    .story_memory(TALE_OF_THE_INN_ENTRIES)
                    .story_memory(TALE_OF_THE_INN_ENTRIES)
                    .turn(SCRIPTED_NARRATION),
            );
            let hold = harness.model.hold(row.held);
            let story_before = story_of_game(&harness.state, game);
            assert!(
                post_action(&harness.app, ACTION_INPUT)
                    .await
                    .status()
                    .is_success()
            );
            harness.stop_job(game, hold, story_before)
        }
        JobKind::Impersonate => {
            harness.restore_default_settings();
            let game = seed_stop_game(
                harness,
                &world_key,
                always_on_world_card(),
                TestMap::two_rooms(STARTING_ROOM, MOVED_ROOM),
                None,
                0,
            )
            .await;
            harness.model.reset_script(
                ScriptedModel::new()
                    .narration(SCRIPTED_NARRATION)
                    .after_narration(analysis_report(&[], Some(MOVED_ROOM)))
                    .optional(),
            );
            let hold = harness.model.hold(row.held);
            let story_before = story_of_game(&harness.state, game);
            assert!(
                post_action(&harness.app, "/impersonate hello")
                    .await
                    .status()
                    .is_success()
            );
            harness.stop_job(game, hold, story_before)
        }
        JobKind::EventNarration | JobKind::EventNarrationAnalysis => {
            harness.restore_default_settings();
            let character = triggered_character();
            let game = seed_stop_game(
                harness,
                &world_key,
                default_world_without_starting_characters(),
                TestMap::single_room(STARTING_ROOM),
                Some(&character),
                0,
            )
            .await;
            harness
                .model
                .reset_script(stoppable_triggered_script(SCRIPTED_NARRATION, EVENT_TEXT));
            // The Job's first analysis call comes before the event's own, so
            // the hold of the event's call waits behind a hold of the first.
            let first_analysis = (row.kind == JobKind::EventNarrationAnalysis)
                .then(|| harness.model.hold(Role::Quantifier));
            let hold_at_row_call = first_analysis
                .is_none()
                .then(|| harness.model.hold(row.held));
            let story_before = story_of_game(&harness.state, game);
            assert!(
                post_action(&harness.app, EVENT_ACTION_INPUT)
                    .await
                    .status()
                    .is_success()
            );
            let hold = match (first_analysis, hold_at_row_call) {
                (Some(first), None) => {
                    assert!(
                        first.wait_started(2000),
                        "the first analysis call should reach the model"
                    );
                    let event_analysis = harness.model.hold(Role::Quantifier);
                    first.release();
                    event_analysis
                }
                (None, Some(hold)) => hold,
                _ => unreachable!("a row holds exactly one call"),
            };
            harness.stop_job(game, hold, story_before)
        }
        JobKind::Draft => {
            harness.restore_default_settings();
            let game = seed_stop_game(
                harness,
                &world_key,
                always_on_world_card(),
                TestMap::two_rooms(STARTING_ROOM, MOVED_ROOM),
                None,
                0,
            )
            .await;
            harness
                .model
                .reset_script(ScriptedModel::new().narration(SCRIPTED_DRAFT));
            let hold = harness.model.hold(row.held);
            let story_before = story_of_game(&harness.state, game);
            let last_id = story_before.last().expect("opening Narration").id;
            assert!(
                post_form(
                    &harness.app,
                    "/rewrite",
                    &format!("message={last_id}&request={DRAFT_REQUEST}"),
                )
                .await
                .status()
                .is_success()
            );
            harness.stop_job(game, hold, story_before)
        }
        JobKind::UseDraft => {
            harness.restore_default_settings();
            let game = seed_stop_game(
                harness,
                &world_key,
                default_world_without_starting_characters(),
                TestMap::single_room(STARTING_ROOM),
                None,
                0,
            )
            .await;
            harness.model.reset_script(
                ScriptedModel::new()
                    .turn(SCRIPTED_NARRATION)
                    .narration(SCRIPTED_DRAFT)
                    .after_narration(analysis_report(&[], Some(MOVED_ROOM)))
                    .optional(),
            );
            assert!(
                post_action(&harness.app, ACTION_INPUT)
                    .await
                    .status()
                    .is_success()
            );
            assert!(
                wait_settled(&harness.state, 2000).await,
                "the first Job settles"
            );
            let last_id = story_of_game(&harness.state, game)
                .last()
                .expect("last Narration")
                .id;
            assert!(
                post_form(
                    &harness.app,
                    "/rewrite",
                    &format!("message={last_id}&request={DRAFT_REQUEST}"),
                )
                .await
                .status()
                .is_success()
            );
            assert!(
                wait_settled(&harness.state, 2000).await,
                "the Draft Job settles"
            );
            let draft_id = harness
                .state
                .game_view_query
                .rewrite_panel(game, last_id)
                .expect("panel reads")
                .expect("Message exists")
                .chat
                .requests[0]
                .drafts[0]
                .id;
            let story_before = story_of_game(&harness.state, game);
            let hold = harness.model.hold(row.held);
            assert!(
                post_form(
                    &harness.app,
                    "/rewrite/use",
                    &format!("message={last_id}&draft={draft_id}"),
                )
                .await
                .status()
                .is_success()
            );
            harness.stop_job(game, hold, story_before)
        }
    }
}

fn triggered_character() -> chronicler_engine::domain::model::character::CharacterCard {
    use chronicler_engine::domain::model::trigger::{
        ComparisonOperator, Trigger, TriggerNarration, TriggerRequirement,
    };
    use chronicler_engine::test_support::TestPersona;

    chronicler_engine::domain::model::character::CharacterCard {
        id: "character_1".to_string(),
        sheet: TestPersona::standard().sheet,
        inventory: vec![],
        triggers: vec![Trigger {
            requirement: TriggerRequirement {
                operator: ComparisonOperator::Eq,
                threshold: 0,
            },
            narration: TriggerNarration {
                name: "Greeting".to_string(),
                narration_prompt: EVENT_NARRATION.to_string(),
            },
            repeat: false,
            room_id: None,
        }],
        relationships: vec![],
    }
}

// [docs/specs/dashboard.md] SCENARIO: 39.4
#[tokio::test]
async fn test_a_stop_at_each_model_call_keeps_the_records_of_that_step() {
    let model = Arc::new(ScriptedModel::new());
    let (app, state, storage) = app_with_script(Arc::clone(&model));
    let harness = StopHarness {
        app,
        state,
        storage,
        model,
    };
    for (index, row) in STOP_ROWS.iter().enumerate() {
        run_stop_row(index, row, &harness).await;
    }
}

async fn run_stop_row(index: usize, row: &'static StopRow, harness: &StopHarness) {
    let label = format!("{} at the {} call", row.kind.label(), row.held.agent_name());
    let start = start_stop_job(index, row, harness).await;
    assert!(
        start.hold.wait_started(2000),
        "{label}: the Job should reach the held call"
    );

    if let Some(status) = row.status {
        assert_eq!(
            fetch_status_label(&start.app).await,
            status,
            "{label}: the status display names the step the call runs in"
        );
    }

    let stop = post_empty(&start.app, "/status/reset-busy").await;
    assert_eq!(
        response_body(stop).await,
        "reset",
        "{label}: a stop answers reset"
    );
    assert!(
        wait_idle(&start.state, 2000).await,
        "{label}: the Game should end idle at once"
    );
    assert_eq!(
        fetch_status_label(&start.app).await,
        "Ready",
        "{label}: a stopped Game is idle, with no failure line"
    );

    start.hold.release();
    assert!(
        wait_for_jobs(&start.state, 2000).await,
        "{label}: the Job should end"
    );

    assert_story_log_after_stop(row, &label, &start).await;
}

async fn assert_story_log_after_stop(row: &StopRow, label: &str, start: &StopJob) {
    let after = story_of_game(&start.state, start.game);
    let after_texts: Vec<String> = after
        .iter()
        .map(|message| message.text().to_string())
        .collect();
    let before_texts: Vec<String> = start
        .story_before
        .iter()
        .map(|message| message.text().to_string())
        .collect();
    let narrations: Vec<&Message> = after
        .iter()
        .filter(|message| message.message_type == MessageType::Narration)
        .collect();
    let job_narration = narrations
        .iter()
        .find(|message| message.text() == SCRIPTED_NARRATION);
    let plan_input = row.kind.action_input();

    match row.after_stop {
        StoryLogAfterStop::InputAndNarration => {
            let input = plan_input.expect("this row's Job saves a plan Input");
            assert_eq!(
                texts_of(&start.state, start.game, MessageType::Input),
                vec![input.to_string()],
                "{label}: the Input of the Job stays"
            );
            assert_eq!(
                texts_of(&start.state, start.game, MessageType::Narration),
                vec![
                    WORLD_OPENING_TEXT.to_string(),
                    SCRIPTED_NARRATION.to_string()
                ],
                "{label}: the text stays, and no event Narration joins it"
            );
            let narration = job_narration.expect("the text save wrote the Narration");
            assert_eq!(
                room_header_of(&start.state, narration.id),
                None,
                "{label}: the pre-analysis state is the start state, so the player has not moved"
            );
            assert_eq!(
                narration.event_header(),
                None,
                "{label}: the stop ends the Job before a Trigger's event Narration"
            );
        }
        StoryLogAfterStop::InRoom { room } => {
            let input = plan_input.expect("this row's Job saves a plan Input");
            assert_eq!(
                texts_of(&start.state, start.game, MessageType::Input),
                vec![input.to_string()],
                "{label}: the Input of the Job stays"
            );
            assert_eq!(
                texts_of(&start.state, start.game, MessageType::Narration),
                vec![
                    WORLD_OPENING_TEXT.to_string(),
                    SCRIPTED_NARRATION.to_string()
                ],
                "{label}: the text stays"
            );
            let narration = job_narration.expect("the text save wrote the Narration");
            let expected = format!("Room {room}");
            assert_eq!(
                room_header_of(&start.state, narration.id).as_deref(),
                Some(expected.as_str()),
                "{label}: the state update landed, so the Narration shows the room it arrived in"
            );
            let dock = fetch_part(&start.app, "options-dock").await;
            assert!(
                !dock.contains("options-strip"),
                "{label}: the text save emptied the offered set, and the refused Options run leaves it empty, got: {dock}"
            );
        }
        StoryLogAfterStop::ImpersonateInput => {
            assert_eq!(
                after_texts,
                vec![
                    WORLD_OPENING_TEXT.to_string(),
                    SCRIPTED_NARRATION.to_string()
                ],
                "{label}: the Impersonate Job saves its Input and no Narration of its own"
            );
            let impersonate_input = after
                .iter()
                .find(|message| message.message_type == MessageType::Input)
                .expect("the text save wrote the Input");
            assert_eq!(
                room_header_of(&start.state, impersonate_input.id),
                None,
                "{label}: the pre-analysis state is the start state, so the Input shows no room"
            );
            let room = start
                .state
                .game_view_query
                .get_debug_state(start.game)
                .expect("the debug state reads back")
                .current_room_id;
            assert_eq!(
                room, STARTING_ROOM,
                "{label}: the refused state update leaves the player in the room the Job started in"
            );
        }
        StoryLogAfterStop::InRoomWithNoMemoryEntry { room } => {
            let input = plan_input.expect("this row's Job saves a plan Input");
            assert_eq!(
                texts_of(&start.state, start.game, MessageType::Input),
                vec![input.to_string()],
                "{label}: the Input of the Job stays"
            );
            let narration = narrations.last().expect("the story holds Narrations");
            assert_eq!(
                narration.text(),
                NEAR_A_CUT_NARRATION,
                "{label}: the Narration of the Job stays"
            );
            assert_eq!(
                narrations.len(),
                start
                    .story_before
                    .iter()
                    .filter(|message| message.message_type == MessageType::Narration)
                    .count()
                    + 1,
                "{label}: the Job saves one Narration"
            );
            let expected = format!("Room {room}");
            assert_eq!(
                room_header_of(&start.state, narration.id).as_deref(),
                Some(expected.as_str()),
                "{label}: the state update landed, so the Narration shows the room it arrived in"
            );
            assert_the_held_writer_call_left_no_memory_entry(start, label).await;
        }
        StoryLogAfterStop::NoMessage => {
            assert_eq!(
                after_texts, before_texts,
                "{label}: a stopped Job saves no Message of its own"
            );
        }
        StoryLogAfterStop::MainNarrationOnly => {
            let input = plan_input.expect("this row's Job saves a plan Input");
            assert_eq!(
                texts_of(&start.state, start.game, MessageType::Input),
                vec![input.to_string()],
                "{label}: the Input of the Job stays"
            );
            assert_eq!(
                narrations.len(),
                start
                    .story_before
                    .iter()
                    .filter(|message| message.message_type == MessageType::Narration)
                    .count()
                    + 1,
                "{label}: the Narration that fired the Trigger stays, and the event Narration does not join it"
            );
            assert!(
                narrations
                    .iter()
                    .all(|message| message.event_header().is_none()),
                "{label}: no event Narration is saved after the stop"
            );
        }
        StoryLogAfterStop::EventNarrationWithFiredTrigger => {
            let input = plan_input.expect("this row's Job saves a plan Input");
            assert_eq!(
                texts_of(&start.state, start.game, MessageType::Input),
                vec![input.to_string()],
                "{label}: the Input of the Job stays"
            );
            assert_eq!(
                texts_of(&start.state, start.game, MessageType::Narration),
                before_texts
                    .iter()
                    .cloned()
                    .chain([SCRIPTED_NARRATION.to_string(), EVENT_TEXT.to_string()])
                    .collect::<Vec<_>>(),
                "{label}: the Narration that fired the Trigger and the text of the event Narration stay"
            );
            let debug = start
                .state
                .game_view_query
                .get_debug_state(start.game)
                .expect("the debug state reads back");
            assert_eq!(
                debug
                    .encounters
                    .get("character_1")
                    .and_then(|encounter| encounter.trigger_fired.get(&0))
                    .copied(),
                Some(true),
                "{label}: the one-shot Trigger is fired in the pre-analysis state the stop keeps"
            );
        }
        StoryLogAfterStop::DraftRequestOnly => {
            assert_eq!(
                after_texts, before_texts,
                "{label}: a stopped Draft Job leaves the story unchanged"
            );
            let last_id = after.last().expect("opening Narration").id;
            let chat = start
                .state
                .game_view_query
                .rewrite_panel(start.game, last_id)
                .expect("panel reads")
                .expect("Message exists")
                .chat;
            assert_eq!(
                chat.requests.len(),
                1,
                "{label}: the accepted request stays in the Rewrite chat"
            );
            assert_eq!(chat.requests[0].text, DRAFT_REQUEST);
            assert!(
                chat.requests[0].drafts.is_empty(),
                "{label}: the stopped Draft call writes no Draft"
            );
        }
        StoryLogAfterStop::UsedDraftWithoutRoom => {
            let last = after.last().expect("last Message");
            assert_eq!(
                last.text(),
                SCRIPTED_DRAFT,
                "{label}: the Swipe made from the Draft stays active"
            );
            assert_eq!(
                last.swipes.len(),
                2,
                "{label}: the used Draft added one Swipe"
            );
            assert_eq!(
                room_header_of(&start.state, last.id),
                None,
                "{label}: the stopped analysis call leaves no room on the Swipe"
            );
            let chat = start
                .state
                .game_view_query
                .rewrite_panel(start.game, last.id)
                .expect("panel reads")
                .expect("Message exists")
                .chat;
            assert!(
                chat.requests[0].drafts[0].used,
                "{label}: the Draft stays marked as used"
            );
        }
    }
}

/// A memory entry of the held call would cover its Messages, so the writer of the next cut
/// would start after them, with that entry as its previous entry.
async fn assert_the_held_writer_call_left_no_memory_entry(start: &StopJob, label: &str) {
    assert!(
        post_action(&start.app, INPUT_SHORTER_THAN_THE_STAND_IN)
            .await
            .status()
            .is_success()
    );
    assert!(
        wait_settled(&start.state, 2000).await,
        "{label}: the next Action settles"
    );
    let writers: Vec<String> = start
        .model
        .calls()
        .into_iter()
        .filter(|call| call.role == Role::StoryMemory)
        .map(|call| call.user_prompt())
        .collect();
    let first_message = |prompt: &str| {
        prompt
            .split_once("story Messages #")
            .and_then(|(_, rest)| rest.split_once(' '))
            .map(|(id, _)| id.to_string())
            .unwrap_or_else(|| panic!("{label}: a writer prompt names its first Message: {prompt}"))
    };
    let [held, next, ..] = writers.as_slice() else {
        panic!(
            "{label}: the held writer call and the next one, got {} calls",
            writers.len()
        );
    };
    assert_eq!(
        first_message(next),
        first_message(held),
        "{label}: the writer of the next cut starts at the first Message of the held call"
    );
    assert!(
        next.contains("<PreviousEntry>\n(none"),
        "{label}: the writer of the next cut has no previous entry: {next}"
    );
}
