use std::sync::Arc;

use axum::http::StatusCode;
use tokio::sync::Barrier;

use chronicler_engine::adapters::driven::storage::{Storage, StorageCall};
use chronicler_engine::application::games::view_query::Status;
use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::game::{GameId, GameSettings, PresetSelection};
use chronicler_engine::domain::model::llm_message::LlmMessagesFilter;
use chronicler_engine::domain::model::message::Message;
use chronicler_engine::domain::model::prompt_preset::{PresetType, PromptPreset};
use chronicler_engine::domain::model::settings::NarratorMode;
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::test_support::{
    active_game_of, analysis_report, empty_sqlite_storage, sent_system_text, ModelHold,
    ScriptedModel, TestAppBuilder, TestDataBuilder, TestMap,
};

use crate::support::app_wiring::{
    app_with_model, app_with_script, story_at_a_cut_app, story_near_a_cut_app,
    INPUT_SHORTER_THAN_THE_STAND_IN, NEAR_A_CUT_NARRATION, TALE_OF_THE_INN_ENTRIES,
};
use crate::support::http_assertions::{assert_still_thinking, llm_call_count, STILL_THINKING};
use crate::support::http_fixtures::{
    create_game_from, game_settings_body, room_header_of, story_of, story_of_game, OFFERED_SET,
};
use crate::support::http_requests::{
    fetch_body, fetch_busy_status, fetch_part, fetch_status_label, post_action, post_empty,
    post_form, post_on_last_message, post_on_message, response_body, wait_for_jobs, wait_idle,
    wait_settled,
};

fn held_action() -> (Arc<ScriptedModel>, ModelHold) {
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let hold = model.hold(Role::Narrator);
    (model, hold)
}

// [docs/specs/actions.md] SCENARIO: 3.4
#[tokio::test]
async fn test_action_while_job_runs_is_refused_http() {
    let (model, hold) = held_action();
    let (app, state) = app_with_model(Arc::clone(&model));

    let first = post_action(&app, "look").await;
    assert!(
        first.status().is_success(),
        "the first Action should accept"
    );
    assert!(
        hold.wait_started(1000),
        "the held narration call should reach the model"
    );

    let refused = post_action(&app, "listen").await;
    assert_eq!(refused.status(), StatusCode::CONFLICT);
    let body = response_body(refused).await;
    assert_still_thinking(&body);
    assert_eq!(
        texts_of(&state, active_game_of(&state), MessageType::Input),
        Vec::<String>::new(),
        "the held Action saves its Input with its Narration, and the refused Action saves \
         no Input of its own"
    );

    hold.release();
    assert!(
        wait_settled(&state, 1000).await,
        "the held Action should complete once released"
    );
    assert_eq!(
        texts_of(&state, active_game_of(&state), MessageType::Input),
        vec!["look".to_string()],
        "the held Action's own input is the only one saved"
    );
    let narrations = story_of(&state)
        .into_iter()
        .filter(|message| message.message_type == MessageType::Narration)
        .count();
    assert_eq!(
        narrations, 2,
        "the opening Narration and the held Action's own one, and nothing of the \
         refused Action's"
    );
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

// [docs/specs/options.md] SCENARIO: 24.21
#[tokio::test]
async fn test_options_while_job_runs_is_refused_http() {
    let (model, hold) = held_action();
    let (app, state) = app_with_model(Arc::clone(&model));

    let first = post_action(&app, "look").await;
    assert!(
        first.status().is_success(),
        "the first Action should accept"
    );
    assert!(
        hold.wait_started(1000),
        "the held narration call should reach the model"
    );

    let refused = post_action(&app, "/options").await;
    assert_eq!(refused.status(), StatusCode::CONFLICT);
    let body = response_body(refused).await;
    assert_still_thinking(&body);

    hold.release();
    assert!(
        wait_settled(&state, 1000).await,
        "the held Action should complete once released"
    );
    assert_eq!(
        llm_call_count(&state, "options"),
        0,
        "the refused /options must generate nothing"
    );
    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        !dock.contains("options-strip"),
        "the refused /options must leave the dock empty: {dock}"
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

// [docs/specs/story_log.md] SCENARIO: 8.7
#[tokio::test]
async fn test_edit_and_delete_while_job_runs_are_refused() {
    let (model, hold) = held_action();
    let (app, state) = app_with_model(Arc::clone(&model));
    let game = active_game_of(&state);

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold.wait_started(1000),
        "the Job should reach its narrator call"
    );
    let before = story_of_game(&state, game);
    let target = before.last().expect("the Job saved its Input").id;

    let edit = post_form(&app, &format!("/history/{target}"), "text=An+edited+text").await;
    assert_eq!(edit.status(), StatusCode::CONFLICT);
    let edit_body = response_body(edit).await;
    assert_still_thinking(&edit_body);

    let delete = post_on_last_message(&app, "/history/delete").await;
    assert_eq!(delete.status(), StatusCode::CONFLICT);
    let delete_body = response_body(delete).await;
    assert_still_thinking(&delete_body);

    let after = story_of_game(&state, game);
    assert_eq!(
        after.len(),
        before.len(),
        "a refused edit and a refused delete write nothing"
    );
    assert_eq!(
        after.last().map(|message| message.text().to_string()),
        before.last().map(|message| message.text().to_string()),
        "the Message the client tried to edit keeps the text it had"
    );

    hold.release();
    assert!(
        wait_settled(&state, 1000).await,
        "the held Job should complete once released"
    );
}

// [docs/specs/story_log.md] SCENARIO: 8.18
#[tokio::test]
async fn test_the_busy_refusal_comes_before_the_other_checks_of_an_edit_and_a_delete() {
    let (model, hold) = held_action();
    let (app, state) = app_with_model(Arc::clone(&model));
    let game = active_game_of(&state);

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold.wait_started(1000),
        "the Job should reach its narrator call"
    );
    let before = story_of_game(&state, game);
    let first = before.first().expect("the Game holds its opening").id;
    let no_message = before.iter().map(|message| message.id).max().unwrap_or(0) + 1000;

    let edit = post_form(
        &app,
        &format!("/history/{no_message}"),
        "text=An+edited+text",
    )
    .await;
    assert_eq!(edit.status(), StatusCode::CONFLICT);
    assert_still_thinking(&response_body(edit).await);

    let delete = post_on_message(&app, "/history/delete", first).await;
    assert_eq!(delete.status(), StatusCode::CONFLICT);
    assert_still_thinking(&response_body(delete).await);

    assert_eq!(
        story_of_game(&state, game),
        before,
        "a refused edit and a refused delete write nothing"
    );

    hold.release();
    assert!(
        wait_settled(&state, 1000).await,
        "the held Job should complete once released"
    );
}

struct HeldOnTwoSwipes {
    app: axum::Router,
    state: AppState,
    game: GameId,
    narration: Message,
    hold: ModelHold,
}

async fn held_job_on_two_swipes() -> HeldOnTwoSwipes {
    let model = Arc::new(
        ScriptedModel::new()
            .turn("You look around.")
            .turn("You look around again.")
            .turn("You listen."),
    );
    let (app, state, _storage) = app_with_script(Arc::clone(&model));
    let game = active_game_of(&state);

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 1000).await, "the first Job settles");
    assert!(
        post_on_last_message(&app, "/swipe/new")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 1000).await, "the retry settles");

    let narration = story_of_game(&state, game)
        .into_iter()
        .rev()
        .find(|message| {
            message.message_type == MessageType::Narration && message.swipe_count() == 2
        })
        .expect("the retry leaves two Swipes on the Narration");

    // Continuing ("") saves no Input, keeping the Narration as the last Message.
    let hold = model.hold(Role::Narrator);
    assert!(post_action(&app, "").await.status().is_success());
    assert!(
        hold.wait_started(1000),
        "the held Job should reach its narrator call"
    );
    HeldOnTwoSwipes {
        app,
        state,
        game,
        narration,
        hold,
    }
}

impl HeldOnTwoSwipes {
    async fn release(self) {
        self.hold.release();
        assert!(
            wait_settled(&self.state, 1000).await,
            "the held Job should complete once released"
        );
    }
}

// [docs/specs/swipe_switch.md] SCENARIO: 36.3
#[tokio::test]
async fn test_swipe_switch_while_job_runs_is_refused() {
    let held = held_job_on_two_swipes().await;
    let narration = &held.narration;
    let target = if narration.active_swipe_index == 0 {
        1
    } else {
        0
    };

    let resp = post_empty(
        &held.app,
        &format!("/message/{}/swipe/{target}", narration.id),
    )
    .await;
    assert_eq!(resp.status(), StatusCode::CONFLICT);
    let body = response_body(resp).await;
    assert_still_thinking(&body);

    let after = story_of_game(&held.state, held.game)
        .into_iter()
        .find(|message| message.id == narration.id)
        .expect("the Narration stays");
    assert_eq!(
        after.active_swipe_index, narration.active_swipe_index,
        "a refused swipe switch must not change the active Swipe"
    );

    held.release().await;
}

// [docs/specs/swipe_switch.md] SCENARIO: 36.8
#[tokio::test]
async fn test_the_busy_refusal_comes_before_the_other_checks_of_a_swipe_switch() {
    let held = held_job_on_two_swipes().await;
    let before = story_of_game(&held.state, held.game);
    let earlier = before
        .iter()
        .find(|message| message.id != held.narration.id)
        .expect("the story holds a Message before the Narration")
        .id;

    let past_the_last = post_empty(
        &held.app,
        &format!("/message/{}/swipe/2", held.narration.id),
    )
    .await;
    assert_eq!(past_the_last.status(), StatusCode::CONFLICT);
    assert_still_thinking(&response_body(past_the_last).await);

    let not_the_last = post_empty(&held.app, &format!("/message/{earlier}/swipe/0")).await;
    assert_eq!(not_the_last.status(), StatusCode::CONFLICT);
    assert_still_thinking(&response_body(not_the_last).await);

    assert_eq!(
        story_of_game(&held.state, held.game),
        before,
        "a refused swipe switch changes no Message"
    );

    held.release().await;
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

// [docs/specs/actions.md] SCENARIO: 6.8
#[tokio::test]
async fn test_mid_job_settings_save_refused_in_active_phase_and_accepted_when_send_free() {
    use chronicler_engine::test_support::TestPromptPreset;

    let data = trigger_world();
    let model = Arc::new(triggered_script(MAIN_NARRATION, EVENT_NARRATION).options(OFFERED_SET));
    let hold_narrator = model.hold(Role::Narrator);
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

    let initial_row = state
        .game_catalogue
        .game(game)
        .expect("the Game reads back")
        .expect("the Game exists");
    let enable_options = post_form(
        &app,
        &format!("/games/{}/settings", game.0),
        &game_settings_body(
            &initial_row.display_name,
            &GameSettings {
                options_always_on: true,
                ..initial_row.settings.clone()
            },
        ),
    )
    .await;
    assert_eq!(enable_options.status(), StatusCode::OK);

    assert!(
        post_action(&app, "enter the shop")
            .await
            .status()
            .is_success()
    );
    assert!(
        hold_narrator.wait_started(1000),
        "the Job should reach its narrator call"
    );

    let settings_uri = format!("/fragment/games/{}/settings", game.0);
    let form_during_active = fetch_body(&app, &settings_uri).await;
    assert!(
        form_during_active.contains("disabled")
            && form_during_active
                .contains("A generation or an Autoplay run holds this Game. Stop it to save."),
        "Game settings form disables Save with held notice during active phase: {form_during_active}"
    );
    let games_during_active = fetch_part(&app, "games").await;
    assert!(
        games_during_active.contains("data-settings-held")
            && !games_during_active.contains("run-badge")
            && !games_during_active.contains("data-run-held"),
        "Games row marks data-settings-held without Autoplay markers during plain Job active phase: {games_during_active}"
    );

    let game_row = state
        .game_catalogue
        .game(game)
        .expect("the Game reads back")
        .expect("the Game exists");
    let changed_settings = GameSettings {
        presets: PresetSelection {
            system_id: "system_second".to_string(),
            ..game_row.settings.presets.clone()
        },
        ..game_row.settings.clone()
    };
    let refused = post_form(
        &app,
        &format!("/games/{}/settings", game.0),
        &game_settings_body(&game_row.display_name, &changed_settings),
    )
    .await;
    assert_eq!(
        refused.status(),
        StatusCode::CONFLICT,
        "Game settings cannot save while a Job is in its active phase"
    );
    assert_still_thinking(&response_body(refused).await);

    let hold_options = model.hold(Role::Options);
    hold_narrator.release();
    assert!(
        hold_options.wait_started(1000),
        "the Job should finish Narrator, Quantifier, and Trigger and hold at Options"
    );

    let form_during_send_free = fetch_body(&app, &settings_uri).await;
    assert!(
        !form_during_send_free.contains("disabled"),
        "Game settings Save renders enabled once Send is released: {form_during_send_free}"
    );
    let games_during_send_free = fetch_part(&app, "games").await;
    assert!(
        !games_during_send_free.contains("data-settings-held"),
        "Games row clears data-settings-held once Send is released: {games_during_send_free}"
    );

    let accepted = post_form(
        &app,
        &format!("/games/{}/settings", game.0),
        &game_settings_body(&game_row.display_name, &changed_settings),
    )
    .await;
    assert_eq!(
        accepted.status(),
        StatusCode::OK,
        "Game settings save cleanly once Send is released"
    );

    hold_options.release();
    assert!(wait_settled(&state, 2000).await, "the Job should settle");

    let calls = state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 20)
        .expect("the LLM call records read back");
    let event_call = calls
        .iter()
        .find(|call| call.parsed_response.contains(EVENT_NARRATION))
        .unwrap_or_else(|| panic!("the event Narration's call must be recorded: {calls:?}"));
    assert!(
        !sent_system_text(event_call).contains(SECOND_PRESET_TEXT),
        "the event Narration's call keeps the preset active before send_free, got: {}",
        sent_system_text(event_call)
    );
    let saved_row = state
        .game_catalogue
        .game(game)
        .expect("the Game reads back")
        .expect("the Game exists");
    assert_eq!(
        saved_row.settings.presets.system_id, "system_second",
        "the settings save made during send_free landed"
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
        status: Some("Writing an Impersonate Input…"),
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

async fn start_stop_job(row: &StopRow) -> StopJob {
    match row.kind {
        JobKind::Narration { fires_trigger } => {
            let model = Arc::new(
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
            let hold = model.hold(row.held);
            let (app, state, storage) = app_with_script(Arc::clone(&model));
            let game =
                active_game_on_an_always_on_world(&app, &state, &storage, fires_trigger).await;
            let story_before = story_of_game(&state, game);
            assert!(post_action(&app, ACTION_INPUT).await.status().is_success());
            StopJob {
                app,
                state,
                game,
                model,
                hold,
                story_before,
            }
        }
        JobKind::NarrationAtCut => {
            let model = Arc::new(ScriptedModel::new().story_memory(TALE_OF_THE_INN_ENTRIES));
            let hold = model.hold(row.held);
            let (app, state, _storage, game) = story_at_a_cut_app(Arc::clone(&model));
            let story_before = story_of_game(&state, game);
            assert!(post_action(&app, ACTION_INPUT).await.status().is_success());
            StopJob {
                app,
                state,
                game,
                model,
                hold,
                story_before,
            }
        }
        JobKind::NarrationBeforeCut => {
            let model = Arc::new(
                ScriptedModel::new()
                    .narration(NEAR_A_CUT_NARRATION)
                    .after_narration(analysis_report(&[], Some(MOVED_ROOM)))
                    // The held call, then the writer call before the narrator of the next Action.
                    .story_memory(TALE_OF_THE_INN_ENTRIES)
                    .story_memory(TALE_OF_THE_INN_ENTRIES)
                    .turn(SCRIPTED_NARRATION),
            );
            let hold = model.hold(row.held);
            let (app, state, _storage, game) = story_near_a_cut_app(
                Arc::clone(&model),
                TestDataBuilder::default_test()
                    .map(TestMap::two_rooms(STARTING_ROOM, MOVED_ROOM))
                    .build(),
                empty_sqlite_storage(),
            );
            let story_before = story_of_game(&state, game);
            assert!(post_action(&app, ACTION_INPUT).await.status().is_success());
            StopJob {
                app,
                state,
                game,
                model,
                hold,
                story_before,
            }
        }
        JobKind::Impersonate => {
            let model = Arc::new(
                ScriptedModel::new()
                    .narration(SCRIPTED_NARRATION)
                    .after_narration(analysis_report(&[], Some(MOVED_ROOM)))
                    .optional(),
            );
            let hold = model.hold(row.held);
            let (app, state, storage) = app_with_script(Arc::clone(&model));
            let game = active_game_on_an_always_on_world(&app, &state, &storage, false).await;
            let story_before = story_of_game(&state, game);
            assert!(
                post_action(&app, "/impersonate hello")
                    .await
                    .status()
                    .is_success()
            );
            StopJob {
                app,
                state,
                game,
                model,
                hold,
                story_before,
            }
        }
        JobKind::EventNarration | JobKind::EventNarrationAnalysis => {
            let data = trigger_world();
            let model = Arc::new(stoppable_triggered_script(SCRIPTED_NARRATION, EVENT_TEXT));
            // The Job's first analysis call comes before the event's own, so
            // the hold of the event's call waits behind a hold of the first.
            let first_analysis =
                (row.kind == JobKind::EventNarrationAnalysis).then(|| model.hold(Role::Quantifier));
            let hold_at_row_call = first_analysis.is_none().then(|| model.hold(row.held));
            let (app, state) = TestAppBuilder::default_test()
                .data(data)
                .model(Arc::clone(&model))
                .build_with_state();
            let game = active_game_of(&state);
            let story_before = story_of_game(&state, game);
            assert!(
                post_action(&app, EVENT_ACTION_INPUT)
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
                    let event_analysis = model.hold(Role::Quantifier);
                    first.release();
                    event_analysis
                }
                (None, Some(hold)) => hold,
                _ => unreachable!("a row holds exactly one call"),
            };
            StopJob {
                app,
                state,
                game,
                model,
                hold,
                story_before,
            }
        }
        JobKind::Draft => {
            let model = Arc::new(ScriptedModel::new().narration(SCRIPTED_DRAFT));
            let hold = model.hold(row.held);
            let (app, state, storage) = app_with_script(Arc::clone(&model));
            let game = active_game_on_an_always_on_world(&app, &state, &storage, false).await;
            let story_before = story_of_game(&state, game);
            let last_id = story_before.last().expect("opening Narration").id;
            assert!(
                post_form(
                    &app,
                    "/rewrite",
                    &format!("message={last_id}&request={DRAFT_REQUEST}"),
                )
                .await
                .status()
                .is_success()
            );
            StopJob {
                app,
                state,
                game,
                model,
                hold,
                story_before,
            }
        }
        JobKind::UseDraft => {
            let model = Arc::new(
                ScriptedModel::new()
                    .turn(SCRIPTED_NARRATION)
                    .narration(SCRIPTED_DRAFT)
                    .after_narration(analysis_report(&[], Some(MOVED_ROOM)))
                    .optional(),
            );
            let (app, state, _storage) = app_with_script(Arc::clone(&model));
            let game = active_game_of(&state);
            assert!(post_action(&app, ACTION_INPUT).await.status().is_success());
            assert!(wait_settled(&state, 2000).await, "the first Job settles");
            let last_id = story_of_game(&state, game)
                .last()
                .expect("last Narration")
                .id;
            assert!(
                post_form(
                    &app,
                    "/rewrite",
                    &format!("message={last_id}&request={DRAFT_REQUEST}"),
                )
                .await
                .status()
                .is_success()
            );
            assert!(wait_settled(&state, 2000).await, "the Draft Job settles");
            let draft_id = state
                .game_view_query
                .rewrite_panel(game, last_id)
                .expect("panel reads")
                .expect("Message exists")
                .chat
                .requests[0]
                .drafts[0]
                .id;
            let story_before = story_of_game(&state, game);
            let hold = model.hold(row.held);
            assert!(
                post_form(
                    &app,
                    "/rewrite/use",
                    &format!("message={last_id}&draft={draft_id}"),
                )
                .await
                .status()
                .is_success()
            );
            StopJob {
                app,
                state,
                game,
                model,
                hold,
                story_before,
            }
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
    let mut failures: Vec<String> = Vec::new();
    for row in STOP_ROWS {
        if let Err(join_error) = tokio::spawn(run_stop_row(row)).await {
            failures.push(join_error.to_string());
        }
    }
    assert!(
        failures.is_empty(),
        "a stop did not keep the records of the design's table at {} stop point(s):\n{}",
        failures.len(),
        failures.join("\n")
    );
}

async fn run_stop_row(row: &'static StopRow) {
    let label = format!("{} at the {} call", row.kind.label(), row.held.agent_name());
    let start = start_stop_job(row).await;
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

async fn active_game_on_an_always_on_world(
    app: &axum::Router,
    state: &AppState,
    storage: &Arc<Storage>,
    fires_trigger: bool,
) -> GameId {
    use chronicler_engine::domain::model::scenario::StartingScenario;
    use chronicler_engine::domain::model::world::WorldCard;
    use chronicler_engine::test_support::TestMap;

    let world = WorldCard {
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
    };
    let world_id = storage
        .seed_world(&world, &TestMap::two_rooms(STARTING_ROOM, MOVED_ROOM))
        .expect("the always-on World seeds");
    if fires_trigger {
        storage
            .seed_character(world_id, &triggered_character())
            .expect("the Character of the Trigger seeds");
    }
    create_game_from(app, state, storage, active_game_of(state), &world.key).await
}

// [docs/specs/dashboard.md] SCENARIO: 39.25
#[tokio::test(flavor = "multi_thread", worker_threads = 2)]
async fn test_status_read_never_returns_idle_during_failed_to_busy_transition() {
    let model = Arc::new(
        ScriptedModel::new()
            .failed(Role::Narrator)
            .turn("You look around."),
    );
    let (app, state, storage) = app_with_script(Arc::clone(&model));

    let failed = post_action(&app, "fail").await;
    assert!(failed.status().is_success(), "the first Action accepts");
    assert!(wait_settled(&state, 1000).await, "the failed Job settles");
    let initial_status = fetch_part(&app, "status-display").await;
    assert!(
        initial_status.contains("data-status=\"failed\""),
        "the status display begins failed: {initial_status}"
    );

    let hold = model.hold(Role::Narrator);
    let pause = storage.pause_next(StorageCall::GetGame);

    let status_app = app.clone();
    let status_task = tokio::spawn(async move { fetch_part(&status_app, "status-display").await });
    assert!(
        pause.wait_entered(1000),
        "GET /screen?parts=status-display should reach storage GetGame"
    );

    let action_app = app.clone();
    let action_task = tokio::spawn(async move { post_action(&action_app, "look").await });
    tokio::task::yield_now().await;
    pause.release();

    let status_html = status_task.await.expect("status task joins");
    let action_resp = action_task.await.expect("action task joins");
    assert!(
        action_resp.status().is_success(),
        "the recovery Action should accept"
    );
    assert!(
        hold.wait_started(1000),
        "the recovery Action should reach the held narrator call"
    );
    hold.release();
    assert!(wait_settled(&state, 2000).await, "the Job settles");

    assert!(
        !status_html.contains("data-status=\"idle\""),
        "status-display across Failed -> Busy must never render Idle: {status_html}"
    );
    assert!(
        status_html.contains("data-status=\"failed\"")
            || status_html.contains("data-status=\"thinking\""),
        "status-display must show failed or thinking: {status_html}"
    );
}

// [docs/specs/dashboard.md] SCENARIO: 39.26
#[tokio::test]
async fn test_failed_second_job_during_tail_surfaces_failure_line_and_keeps_send_beside_stop() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn(GAME_A_NARRATION)
            .options(FRESH_OPTIONS_B)
            .failed(Role::Narrator),
    );
    let (app, state, storage) = app_with_script(Arc::clone(&model));
    let game = active_game_on_an_always_on_world(&app, &state, &storage, false).await;

    let hold_first_options = model.hold(Role::Options);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold_first_options.wait_started(1000),
        "the first Job reaches post-Quantifier Options"
    );

    let hold_second_narrator = model.hold(Role::Narrator);
    assert_eq!(
        post_action(&app, "listen").await.status(),
        StatusCode::OK,
        "second Action accepts in send_free"
    );
    assert!(
        hold_second_narrator.wait_started(1000),
        "the second Job reaches Narrator"
    );
    hold_second_narrator.release();

    let failed_shown = crate::test_utils::wait_for_condition_async(
        std::time::Duration::from_secs(2),
        std::time::Duration::from_millis(10),
        || async { matches!(state.game_view_query.status(game), Ok(Status::Failed(_))) },
    )
    .await;
    assert!(
        failed_shown,
        "status must surface the failed second Job while first Job's Options stay held"
    );

    let status_html = fetch_part(&app, "status-display").await;
    assert!(
        status_html.contains("data-status=\"failed\""),
        "status-display shows second Job's failure instead of masking behind tail: {status_html}"
    );
    let send_html = fetch_part(&app, "send-control").await;
    assert!(
        !send_html.contains("disabled")
            && send_html.contains(">Send<")
            && send_html.contains("stop-btn"),
        "Send stays enabled beside Stop while tail Job remains in flight: {send_html}"
    );
    let log_html = fetch_part(&app, "story-log").await;
    assert!(
        !log_html.contains("data-pending"),
        "story-log has no pending row after second Job failed: {log_html}"
    );

    hold_first_options.release();
    assert!(wait_for_jobs(&state, 2000).await, "first Job settles");
    let final_status = fetch_part(&app, "status-display").await;
    assert!(
        final_status.contains("data-status=\"failed\""),
        "failure line stays visible after tail Job finishes: {final_status}"
    );
}

// [docs/specs/games.md] SCENARIO: 20.81
#[tokio::test(flavor = "multi_thread", worker_threads = 3)]
async fn test_save_game_settings_preset_check_does_not_race_with_mode_switch_and_delete() {
    use chronicler_engine::test_support::TestPromptPreset;

    let model = Arc::new(ScriptedModel::new());
    let (app, state, storage) = app_with_script(model);
    let game = active_game_of(&state);

    let novel_sys = PromptPreset {
        allowed_modes: vec![NarratorMode::Novel],
        ..TestPromptPreset::system("novel_sys", "Novel System")
    };
    let if_sys = PromptPreset {
        allowed_modes: vec![NarratorMode::InteractiveFiction],
        ..TestPromptPreset::system("if_sys", "IF System")
    };
    let imp_both = PromptPreset {
        preset_type: PresetType::Impersonate,
        allowed_modes: vec![NarratorMode::Novel, NarratorMode::InteractiveFiction],
        ..TestPromptPreset::system("imp_both", "Both Impersonate")
    };
    let quant_alt = PromptPreset {
        preset_type: PresetType::Quantifier,
        ..TestPromptPreset::system("quant_alt", "Alt Quantifier")
    };
    state
        .prompt_preset_service
        .save_preset(&novel_sys)
        .expect("novel_sys saves");
    state
        .prompt_preset_service
        .save_preset(&if_sys)
        .expect("if_sys saves");
    state
        .prompt_preset_service
        .save_preset(&imp_both)
        .expect("imp_both saves");
    state
        .prompt_preset_service
        .save_preset(&quant_alt)
        .expect("quant_alt saves");

    let initial = state
        .game_catalogue
        .game(game)
        .expect("game reads")
        .expect("game exists");
    let novel_settings = GameSettings {
        narrator_mode: NarratorMode::Novel,
        presets: PresetSelection {
            system_id: "novel_sys".to_string(),
            impersonate_id: "imp_both".to_string(),
            ..initial.settings.presets.clone()
        },
        ..initial.settings.clone()
    };
    let seed_resp = post_form(
        &app,
        &format!("/games/{}/settings", game.0),
        &game_settings_body(&initial.display_name, &novel_settings),
    )
    .await;
    assert_eq!(seed_resp.status(), StatusCode::OK);

    let pause = storage.pause_next(StorageCall::GetPreset);
    let app_a = app.clone();
    let name_a = initial.display_name.clone();
    let settings_a = GameSettings {
        presets: PresetSelection {
            quantifier_id: "quant_alt".to_string(),
            ..novel_settings.presets.clone()
        },
        ..novel_settings.clone()
    };
    let task_a = tokio::spawn(async move {
        post_form(
            &app_a,
            &format!("/games/{}/settings", game.0),
            &game_settings_body(&name_a, &settings_a),
        )
        .await
    });
    assert!(
        pause.wait_entered(1000),
        "first settings write should reach GetPreset"
    );

    let app_b = app.clone();
    let state_b = state.clone();
    let name_b = initial.display_name.clone();
    let settings_b = GameSettings {
        narrator_mode: NarratorMode::InteractiveFiction,
        presets: PresetSelection {
            system_id: "if_sys".to_string(),
            impersonate_id: "imp_both".to_string(),
            ..initial.settings.presets.clone()
        },
        ..initial.settings.clone()
    };
    let mut task_b = tokio::spawn(async move {
        let resp = post_form(
            &app_b,
            &format!("/games/{}/settings", game.0),
            &game_settings_body(&name_b, &settings_b),
        )
        .await;
        assert_eq!(
            resp.status(),
            StatusCode::OK,
            "switching to IF mode succeeds"
        );
        state_b
            .prompt_preset_service
            .delete_preset("novel_sys")
            .expect("novel_sys is no longer used and deletes cleanly");
        resp
    });
    let early_b = tokio::time::timeout(std::time::Duration::from_millis(200), &mut task_b).await;
    pause.release();

    let resp_a = task_a.await.expect("task A joins");
    let early_ok = early_b.is_ok();
    let resp_b = match early_b {
        Ok(res) => res.expect("task B joins"),
        Err(_) => task_b.await.expect("task B joins"),
    };
    assert_eq!(resp_b.status(), StatusCode::OK, "task B succeeded");
    let status_a = resp_a.status();
    let body_a = response_body(resp_a).await;

    let saved = state
        .game_catalogue
        .game(game)
        .expect("game lookup succeeds")
        .expect("game exists");
    let saved_preset = state
        .prompt_preset_service
        .get_preset(&saved.settings.presets.system_id)
        .expect("preset lookup succeeds");
    assert!(
        saved_preset.is_some(),
        "saved system preset {:?} must still exist after concurrent mode switch + delete (early_ok={early_ok}, task A: {status_a} {body_a})",
        saved.settings.presets.system_id
    );
}

// [docs/specs/autoplay.md] SCENARIO: 41.30
#[tokio::test]
async fn test_save_game_settings_refuses_autoplay_before_checking_presets() {
    use chronicler_engine::test_support::TestPromptPreset;

    let model = Arc::new(
        ScriptedModel::new()
            .turn("Autoplay player.")
            .turn("Autoplay turn."),
    );
    let hold = model.hold(Role::Narrator);
    let (app, state, storage) = app_with_script(Arc::clone(&model));
    let game = active_game_of(&state);

    let novel_sys = PromptPreset {
        allowed_modes: vec![NarratorMode::Novel],
        ..TestPromptPreset::system("novel_sys", "Novel System")
    };
    state
        .prompt_preset_service
        .save_preset(&novel_sys)
        .expect("novel_sys saves");

    let started = post_form(&app, "/autoplay", "cycles=1").await;
    assert!(started.status().is_success(), "Autoplay starts");
    assert!(hold.wait_started(1000), "Autoplay holds at Narrator");

    let row = storage.require_game(game.0).expect("game reads");
    let resp = post_form(
        &app,
        &format!("/games/{}/settings", game.0),
        &game_settings_body(
            &row.display_name,
            &GameSettings {
                narrator_mode: NarratorMode::InteractiveFiction,
                presets: PresetSelection {
                    system_id: "novel_sys".to_string(),
                    ..row.settings.presets.clone()
                },
                ..row.settings.clone()
            },
        ),
    )
    .await;
    let status = resp.status();
    let body = response_body(resp).await;
    hold.release();
    assert!(wait_settled(&state, 2000).await, "Autoplay settles");

    assert_eq!(
        status,
        StatusCode::CONFLICT,
        "held Autoplay must refuse settings save with 409 before preset validation: {body}"
    );
    assert_still_thinking(&body);
}

const LATE_OPTIONS_A: &str =
    "<suggestion>Stale Option Alpha</suggestion><suggestion>Stale Option Beta</suggestion>";
const FRESH_OPTIONS_B: &str =
    "<suggestion>Fresh Option One</suggestion><suggestion>Fresh Option Two</suggestion>";

async fn wait_for_dock_option(state: &AppState, game: GameId, expected: &str) {
    let found = crate::test_utils::wait_for_condition_async(
        std::time::Duration::from_secs(2),
        std::time::Duration::from_millis(10),
        || async {
            state
                .game_view_query
                .dock(game)
                .expect("dock reads")
                .offered
                .iter()
                .any(|opt| opt == expected)
        },
    )
    .await;
    assert!(found, "timed out waiting for dock to show {expected:?}");
}

// [docs/specs/options.md] SCENARIO: 24.31
#[tokio::test]
async fn test_send_accepted_during_options_drops_late_options_behind_newer_narration() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn(GAME_A_NARRATION)
            .options(FRESH_OPTIONS_B)
            .turn(GAME_B_NARRATION)
            .options(LATE_OPTIONS_A),
    );
    let (app, state, storage) = app_with_script(Arc::clone(&model));
    let game = active_game_on_an_always_on_world(&app, &state, &storage, false).await;

    let hold_first_options = model.hold(Role::Options);
    assert!(
        post_action(&app, "look").await.status().is_success(),
        "the first Action accepts"
    );
    assert!(
        hold_first_options.wait_started(1000),
        "the first Job reaches end-of-Job Options"
    );

    let hold_second_options = model.hold(Role::Options);
    let second = post_action(&app, "listen").await;
    assert_eq!(
        second.status(),
        StatusCode::OK,
        "the second Action is accepted while the first Job's Options run"
    );
    assert!(
        hold_second_options.wait_started(1000),
        "the second Job saves its Narration and reaches Options"
    );

    // ScriptedModel replies are FIFO, so releasing the second Job first hands it `FRESH_OPTIONS_B`.
    hold_second_options.release();
    assert!(
        hold_second_options.wait_taken(1000),
        "the second Job takes FRESH_OPTIONS_B"
    );
    wait_for_dock_option(&state, game, "Fresh Option One").await;

    hold_first_options.release();
    assert!(
        hold_first_options.wait_taken(1000),
        "the first Job takes LATE_OPTIONS_A"
    );
    assert!(wait_for_jobs(&state, 2000).await, "both Jobs settle");

    let dock = state.game_view_query.dock(game).expect("dock reads");
    assert_eq!(
        dock.offered,
        vec![
            "Fresh Option One".to_string(),
            "Fresh Option Two".to_string()
        ],
        "the tail fence keeps set B and drops late set A: {dock:?}"
    );
}

// [docs/specs/options.md] SCENARIO: 24.32
#[tokio::test]
async fn test_late_options_failure_behind_newer_narration_leaves_newer_dock_untouched() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn(GAME_A_NARRATION)
            .options(FRESH_OPTIONS_B)
            .turn(GAME_B_NARRATION)
            .failed(Role::Options)
            .failed(Role::Options),
    );
    let (app, state, storage) = app_with_script(Arc::clone(&model));
    let game = active_game_on_an_always_on_world(&app, &state, &storage, false).await;

    let hold_first_options = model.hold(Role::Options);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(hold_first_options.wait_started(1000));

    let hold_second_options = model.hold(Role::Options);
    let second = post_action(&app, "listen").await;
    assert_eq!(second.status(), StatusCode::OK);
    assert!(hold_second_options.wait_started(1000));

    hold_second_options.release();
    assert!(hold_second_options.wait_taken(1000));
    wait_for_dock_option(&state, game, "Fresh Option One").await;

    hold_first_options.release();
    assert!(hold_first_options.wait_taken(1000));
    assert!(wait_for_jobs(&state, 2000).await, "both Jobs settle");

    let dock = state.game_view_query.dock(game).expect("dock reads");
    assert!(
        dock.failure.is_none(),
        "late Options failure must not write over newer Swipe's dock: {dock:?}"
    );
    assert_eq!(
        dock.offered,
        vec![
            "Fresh Option One".to_string(),
            "Fresh Option Two".to_string()
        ]
    );
}

// [docs/specs/options.md] SCENARIO: 24.33
#[tokio::test]
async fn test_event_narration_failure_keeps_send_locked_during_options_and_keeps_failure_line() {
    let model = Arc::new(
        ScriptedModel::new()
            .narration(MAIN_NARRATION)
            .after_narration(analysis_report(&["character_1"], None))
            .failed(Role::Trigger)
            .options(FRESH_OPTIONS_B),
    );
    let (app, state, storage) = app_with_script(Arc::clone(&model));
    let game = active_game_on_an_always_on_world(&app, &state, &storage, true).await;

    let hold_options = model.hold(Role::Options);
    assert!(
        post_action(&app, "examine the guard")
            .await
            .status()
            .is_success()
    );
    assert!(
        hold_options.wait_started(1000),
        "Options still runs after Trigger event narration failed"
    );

    let send_during_options = fetch_part(&app, "send-control").await;
    assert!(
        send_during_options.contains("disabled"),
        "Send stays disabled while failed event Job runs Options: {send_during_options}"
    );
    let refused = post_action(&app, "second").await;
    assert_eq!(
        refused.status(),
        StatusCode::CONFLICT,
        "second Action must be refused while event failure Job runs Options"
    );
    assert_still_thinking(&response_body(refused).await);

    hold_options.release();
    assert!(wait_for_jobs(&state, 2000).await, "Job settles");

    let dock = state.game_view_query.dock(game).expect("dock reads");
    assert_eq!(
        dock.offered,
        vec![
            "Fresh Option One".to_string(),
            "Fresh Option Two".to_string()
        ],
        "Options still saved for primary Narration: {dock:?}"
    );
    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains("The event narration failed."),
        "event failure line must not be dropped: {status}"
    );
}
