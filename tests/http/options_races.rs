//! The Options Step races: a Save of the Game settings and a newer Job against the
//! Options call of an earlier Job.

use std::sync::Arc;

use axum::http::StatusCode;

use chronicler_engine::adapters::driven::storage::StorageCall;
use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::game::{GameId, GameSettings};
use chronicler_engine::test_support::{
    analysis_report, empty_sqlite_storage, ScriptedModel, TestDataBuilder,
};

use super::races::{
    active_game_on_an_always_on_world, GAME_A_NARRATION, GAME_B_NARRATION, MAIN_NARRATION,
    FRESH_OPTIONS_B, LATE_OPTIONS_A,
};
use crate::support::app_wiring::{app_with_script, story_near_a_cut_app, NEAR_A_CUT_NARRATION};
use crate::support::http_assertions::assert_still_thinking;
use crate::support::http_fixtures::game_settings_body;
use crate::support::http_requests::{
    fetch_busy_status, fetch_part, post_action, post_form, response_body, wait_for_jobs,
    wait_settled,
};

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

// [docs/specs/options.md] SCENARIO: 25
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

const SET_A: &str = "<suggestion>Search the desk</suggestion>\
<suggestion>Question the guard</suggestion>";
const SET_B: &str = "<suggestion>Open the gate</suggestion><suggestion>Feed the horse</suggestion>";
const SET_C: &str = "<suggestion>Set C One</suggestion><suggestion>Set C Two</suggestion>";
const WRITER_ENTRY: &str = r#"{"entries": [{"from": 1, "to": 1, "time": "Day 1, evening", "place": "The inn", "took_part": ["Mara"], "others": [], "what_happened": "Mara waited at the gate."}]}"#;

/// The Save of the Game settings with only the Options toggle changed.
async fn save_options_always_on(app: &axum::Router, state: &AppState, game: GameId, on: bool) {
    let row = state
        .game_catalogue
        .game(game)
        .expect("the Game reads back")
        .expect("the Game exists");
    let saved = post_form(
        app,
        &format!("/games/{}/settings", game.0),
        &game_settings_body(
            &row.display_name,
            &GameSettings {
                options_always_on: on,
                ..row.settings.clone()
            },
        ),
    )
    .await;
    assert_eq!(
        saved.status(),
        StatusCode::OK,
        "the Save of the Game settings accepts"
    );
}

fn options_calls(model: &ScriptedModel) -> usize {
    model
        .calls()
        .iter()
        .filter(|call| call.role == Role::Options)
        .count()
}

// [docs/specs/options.md] SCENARIO: 31
#[tokio::test]
async fn test_a_save_during_the_options_step_starts_and_cancels_no_step_and_the_job_keeps_its_settings()
 {
    let model = Arc::new(
        ScriptedModel::new()
            .turn(GAME_A_NARRATION)
            .options(SET_A)
            .turn(GAME_B_NARRATION),
    );
    let (app, state, storage) = app_with_script(Arc::clone(&model));
    let game = active_game_on_an_always_on_world(&app, &state, &storage, false).await;

    let hold_options = model.hold(Role::Options);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold_options.wait_started(1000),
        "the Job reaches its Options call after its Narration and Quantifier"
    );
    save_options_always_on(&app, &state, game, false).await;
    hold_options.release();
    assert!(hold_options.wait_taken(1000), "the Options call answers");
    assert!(wait_for_jobs(&state, 2000).await, "the Job ends");
    assert_eq!(
        state
            .game_view_query
            .dock(game)
            .expect("dock reads")
            .offered,
        ["Search the desk", "Question the guard"],
        "the Save did not cancel the Options Step of the Job: the dock renders set A"
    );

    assert!(post_action(&app, "listen").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);
    assert!(wait_for_jobs(&state, 2000).await);
    assert_eq!(
        options_calls(&model),
        1,
        "the model received no second Options call"
    );
    assert!(
        !fetch_part(&app, "options-dock")
            .await
            .contains("options-strip"),
        "the dock renders no options strip"
    );

    let model = Arc::new(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .story_memory(WRITER_ENTRY),
    );
    let (app, state, _storage, game) = story_near_a_cut_app(
        Arc::clone(&model),
        TestDataBuilder::default_test().build(),
        empty_sqlite_storage(),
    );
    let hold_writer = model.hold(Role::StoryMemory);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold_writer.wait_started(1000),
        "the Job holds at its write ahead after the Quantifier"
    );
    save_options_always_on(&app, &state, game, true).await;
    hold_writer.release();
    assert!(wait_for_jobs(&state, 2000).await, "the Job ends");
    assert_eq!(
        options_calls(&model),
        0,
        "the model received no Options call for that Job"
    );
    assert_a_save_when_send_is_freed_cannot_cancel_the_options_step().await;
}

/// The window between the freeing of Send and the start of the Options Step holds no model
/// call, so the test holds the read of the Game that starts the step.
async fn assert_a_save_when_send_is_freed_cannot_cancel_the_options_step() {
    let model = Arc::new(ScriptedModel::new().turn(GAME_A_NARRATION).options(SET_A));
    let (app, state, storage) = app_with_script(Arc::clone(&model));
    let game = active_game_on_an_always_on_world(&app, &state, &storage, false).await;

    let hold_quantifier = model.hold(Role::Quantifier);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(hold_quantifier.wait_started(1000));
    let mut pause = storage.pause_next(StorageCall::GetGame);
    hold_quantifier.release();
    // The Job reads the Game several times before it frees Send. Each pause is held while the
    // next one is armed, so the Job stops at its first read of the Game after Send is free.
    let mut reads = 0;
    loop {
        assert!(
            pause.wait_entered(2000),
            "the Job reads the Game after its Quantifier call"
        );
        reads += 1;
        if state
            .game_view_query
            .busy(game)
            .is_some_and(|busy| busy.is_send_free())
        {
            break;
        }
        assert!(reads < 20, "the Job never freed Send");
        let next = storage.pause_next(StorageCall::GetGame);
        pause.release();
        pause = next;
    }
    save_options_always_on(&app, &state, game, false).await;
    pause.release();
    assert!(wait_for_jobs(&state, 2000).await, "the Job ends");
    assert_eq!(
        state
            .game_view_query
            .dock(game)
            .expect("dock reads")
            .offered,
        ["Search the desk", "Question the guard"],
        "the Job kept the toggle it started with: the dock renders set A"
    );
}

// [docs/specs/options.md] SCENARIO: 33
#[tokio::test]
async fn test_late_options_show_until_a_newer_narration_saves_and_a_newer_set_drops_them() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn(GAME_A_NARRATION)
            .options(SET_A)
            .turn(GAME_B_NARRATION)
            .options(SET_B),
    );
    let (app, state, storage) = app_with_script(Arc::clone(&model));
    let game = active_game_on_an_always_on_world(&app, &state, &storage, false).await;

    let hold_first_options = model.hold(Role::Options);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold_first_options.wait_started(1000),
        "the first Job's Options call is held after its Narration and Quantifier"
    );
    let hold_second_narrator = model.hold(Role::Narrator);
    assert_eq!(post_action(&app, "listen").await.status(), StatusCode::OK);
    assert!(
        hold_second_narrator.wait_started(1000),
        "the narrator call of the second Job is held"
    );

    hold_first_options.release();
    wait_for_dock_option(&state, game, "Search the desk").await;
    assert_eq!(
        state
            .game_view_query
            .dock(game)
            .expect("dock reads")
            .offered,
        ["Search the desk", "Question the guard"],
        "the late Options of the first Job show set A before the newer Narration saves"
    );

    let hold_second_options = model.hold(Role::Options);
    hold_second_narrator.release();
    assert!(
        hold_second_options.wait_started(1000),
        "the second Job saves its Narration and reaches its Options call"
    );
    assert!(
        !fetch_part(&app, "options-dock")
            .await
            .contains("options-strip"),
        "the newer Narration took set A away: the dock renders no options strip"
    );

    hold_second_options.release();
    wait_for_dock_option(&state, game, "Open the gate").await;
    assert_eq!(
        state
            .game_view_query
            .dock(game)
            .expect("dock reads")
            .offered,
        ["Open the gate", "Feed the horse"],
        "the dock renders set B"
    );
    assert!(wait_for_jobs(&state, 2000).await);

    for late in [LateOptions::Answer(SET_A), LateOptions::Failure] {
        assert_set_c_stays_behind_a_late_first_options_call(late).await;
    }
}

enum LateOptions {
    Answer(&'static str),
    Failure,
}

async fn assert_set_c_stays_behind_a_late_first_options_call(late: LateOptions) {
    let script = ScriptedModel::new().turn(GAME_A_NARRATION).options(SET_C);
    let model = Arc::new(match late {
        LateOptions::Answer(set) => script.options(set),
        LateOptions::Failure => script.failed(Role::Options).failed(Role::Options),
    });
    let (app, state, storage) = app_with_script(Arc::clone(&model));
    let game = active_game_on_an_always_on_world(&app, &state, &storage, false).await;

    let hold_first_options = model.hold(Role::Options);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(hold_first_options.wait_started(1000));
    assert_eq!(
        post_action(&app, "/options").await.status(),
        StatusCode::OK,
        "the /options Action accepts while the first Job's Options call is held"
    );
    wait_for_dock_option(&state, game, "Set C One").await;

    hold_first_options.release();
    assert!(hold_first_options.wait_taken(1000));
    assert!(wait_for_jobs(&state, 2000).await, "both Jobs end");

    let dock = state.game_view_query.dock(game).expect("dock reads");
    assert_eq!(
        dock.offered,
        ["Set C One", "Set C Two"],
        "the dock keeps set C and never shows the late answer of the first Job"
    );
    assert!(
        dock.failure.is_none(),
        "the dock shows no Options failure: {dock:?}"
    );
}

// [docs/specs/options.md] SCENARIO: 26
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

// [docs/specs/options.md] SCENARIO: 27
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
        !send_during_options.contains("submit-btn")
            && send_during_options.contains(r#"id="stop-btn""#),
        "Stop keeps replacing Send while failed event Job runs Options: {send_during_options}"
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
