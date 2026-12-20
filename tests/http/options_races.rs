//! The Options Step races: a Save of the Game settings and a newer Job against the
//! Options call of an earlier Job.

use std::sync::Arc;

use axum::http::StatusCode;

use chronicler_engine::adapters::driven::storage::{CallPause, Storage, StorageCall};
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

const SET_A: &str = "<Suggestion>Search the desk</Suggestion>\
<Suggestion>Question the guard</Suggestion>";
const SET_B: &str = "<Suggestion>Open the gate</Suggestion><Suggestion>Feed the horse</Suggestion>";
const SET_C: &str = "<Suggestion>Set C One</Suggestion><Suggestion>Set C Two</Suggestion>";
const WRITER_ENTRY: &str = r#"{"entries": [{"from": 1, "to": 1, "time": "Day 1, evening", "place": "The inn", "took_part": ["Mara"], "others": [], "what_happened": "Mara waited at the gate."}]}"#;

const STARTED_WITH_NOTE: &str = "Keep the room cold.";
const SAVED_LATER_NOTE: &str = "Make the room warm.";

/// The Save of the Game settings with the change that `change` makes to the stored ones.
async fn save_game_settings_with(
    app: &axum::Router,
    state: &AppState,
    game: GameId,
    change: impl FnOnce(&mut GameSettings),
) {
    let row = state
        .game_catalogue
        .game(game)
        .expect("the Game reads back")
        .expect("the Game exists");
    let mut settings = row.settings.clone();
    change(&mut settings);
    let saved = post_form(
        app,
        &format!("/games/{}/settings", game.0),
        &game_settings_body(&row.display_name, &settings),
    )
    .await;
    assert_eq!(
        saved.status(),
        StatusCode::OK,
        "the Save of the Game settings accepts"
    );
}

async fn save_options_always_on(app: &axum::Router, state: &AppState, game: GameId, on: bool) {
    save_game_settings_with(app, state, game, |settings| {
        settings.options_always_on = on;
    })
    .await;
}

// [docs/specs/options.md] SCENARIO: 32
#[tokio::test]
async fn test_a_save_after_send_frees_changes_nothing_in_the_job_that_started_before_it() {
    // A toggle turned off after Send frees cancels no Options Step, and a Save of the author's
    // note reaches no step of the Job.
    let model = Arc::new(
        ScriptedModel::new()
            .turn(GAME_A_NARRATION)
            .options(SET_A)
            .turn(GAME_B_NARRATION),
    );
    let (app, state, storage) = app_with_script(Arc::clone(&model));
    let game = active_game_on_an_always_on_world(&app, &state, &storage, false).await;
    save_game_settings_with(&app, &state, game, |settings| {
        settings.authors_note = STARTED_WITH_NOTE.to_string();
    })
    .await;

    let hold_quantifier = model.hold(Role::Quantifier);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(hold_quantifier.wait_started(1000));
    let armed = arm_the_reads(&storage);
    hold_quantifier.release();
    let held = hold_the_job_once_send_is_free(&storage, &state, game, armed).await;
    save_game_settings_with(&app, &state, game, |settings| {
        settings.options_always_on = false;
        settings.authors_note = SAVED_LATER_NOTE.to_string();
    })
    .await;
    held.release();
    assert!(wait_for_jobs(&state, 2000).await, "the Job ends");

    assert_eq!(
        model.calls_of(Role::Options).len(),
        1,
        "the Options Step ran once"
    );
    assert_eq!(
        state
            .game_view_query
            .dock(game)
            .expect("dock reads")
            .offered,
        ["Search the desk", "Question the guard"],
        "the dock renders set A"
    );
    let prompt: String = model
        .calls_of(Role::Options)
        .iter()
        .map(|call| format!("{}\n{}", call.system_prompt(), call.user_prompt()))
        .collect();
    assert!(
        prompt.contains(STARTED_WITH_NOTE) && !prompt.contains(SAVED_LATER_NOTE),
        "the Options call carries the author's note the Job started with: {prompt}"
    );

    assert!(post_action(&app, "listen").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);
    assert!(wait_for_jobs(&state, 2000).await);
    assert_eq!(
        model.calls_of(Role::Options).len(),
        1,
        "the next Job started with the toggle off: no second Options call"
    );
    assert!(
        !fetch_part(&app, "options-dock")
            .await
            .contains("options-strip"),
        "the dock renders no options strip"
    );

    a_toggle_turned_on_after_send_frees_starts_no_options_step().await;
}

/// The Job that started with the toggle off frees Send for its write ahead, so the Save of the
/// toggle is accepted before the write ahead.
async fn a_toggle_turned_on_after_send_frees_starts_no_options_step() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .story_memory(WRITER_ENTRY),
    );
    let (app, state, storage, game) = story_near_a_cut_app(
        Arc::clone(&model),
        TestDataBuilder::default_test().build(),
        empty_sqlite_storage(),
    );
    let hold_quantifier = model.hold(Role::Quantifier);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(hold_quantifier.wait_started(1000));
    let armed = arm_the_reads(&storage);
    hold_quantifier.release();
    let held = hold_the_job_once_send_is_free(&storage, &state, game, armed).await;
    save_options_always_on(&app, &state, game, true).await;
    held.release();
    assert!(wait_for_jobs(&state, 2000).await, "the Job ends");
    assert_eq!(
        model.calls_of(Role::Options).len(),
        0,
        "the Job started with the toggle off: it starts no Options Step"
    );
}

/// The Job reads the Game row (or the settings) first when it starts a step that follows its
/// Quantifier. A pause on each read holds the Job before that read, whichever of the two the
/// step makes first.
fn arm_the_reads(storage: &Storage) -> Vec<CallPause> {
    [StorageCall::GetGame, StorageCall::GetSettings]
        .into_iter()
        .map(|call| storage.pause_next(call))
        .collect()
}

/// Holds the Job at its first read after Send is free. Each read before that frees its pause
/// and arms the next, so the Job never passes a read unpaused. Returns the pause that holds
/// the Job. The other pause is released, so the Save of the settings does not wait on it.
async fn hold_the_job_once_send_is_free(
    storage: &Storage,
    state: &AppState,
    game: GameId,
    mut armed: Vec<CallPause>,
) -> CallPause {
    for _ in 0..40 {
        let deadline = std::time::Instant::now() + std::time::Duration::from_secs(5);
        let held = loop {
            if let Some(index) = armed.iter().position(|pause| pause.wait_entered(25)) {
                break armed.swap_remove(index);
            }
            assert!(
                std::time::Instant::now() < deadline,
                "the Job reached no read within 5 s"
            );
        };
        for other in &armed {
            other.release();
        }
        if state
            .game_view_query
            .busy(game)
            .is_some_and(|busy| busy.is_send_free())
        {
            return held;
        }
        let next = arm_the_reads(storage);
        held.release();
        armed = next;
    }
    panic!("the Job never freed Send");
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
