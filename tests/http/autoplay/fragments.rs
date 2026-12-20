use std::sync::Arc;

use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::game::GameId;
use chronicler_engine::test_support::{active_game_of, analysis_report, ScriptedModel};

use super::{
    end_paused_run, pause_before_first_job, pause_between_two_jobs, FIRST_INPUT, FIRST_NARRATION,
    SECOND_NARRATION,
};
use crate::support::http_assertions::{
    assert_action_controls, assert_controls, button_tags_with_class, fetch_action_controls,
    opening_tag_of_id, story_changing_controls, ActionControlExpectations, StopShown,
};
use crate::support::app_wiring::{app_after_an_impersonate_with_a_failed_event, app_with_script};
use crate::support::http_fixtures::{create_game_from, seed_offered_set, story_of_game};
use crate::support::http_requests::{
    fetch_body, fetch_part, post_action, post_empty, wait_settled, post_on_last_message,
};

/// Between two Jobs the story ends on the last Job's Narration, with one Swipe, so
/// Previous swipe is always disabled there.
fn between_jobs_controls(story_log: &str) -> Vec<(&'static str, Vec<String>)> {
    let mut controls = story_changing_controls(story_log);
    controls.retain(|(kind, _)| *kind != "Previous swipe");
    controls
}

fn assert_dock_controls(dock: &str, disabled: bool, label: &str) {
    let buttons = button_tags_with_class(dock, "option-btn");
    assert!(
        !buttons.is_empty(),
        "{label}: the dock offers options: {dock}"
    );
    for button in buttons {
        assert_eq!(button.contains(" disabled"), disabled, "{label}: {button}");
    }
}

// [docs/specs/autoplay.md] SCENARIO: 20
#[tokio::test]
async fn test_while_a_run_holds_the_game_the_story_log_and_the_dock_render_their_controls_disabled()
{
    assert_controls_disabled_while_a_run_holds_the_game_before_its_first_job().await;
    assert_controls_disabled_while_a_plain_job_runs().await;
    assert_controls_disabled_between_two_jobs_of_a_run().await;
}

async fn app_with_a_retried_story_and_offered_options(
    model: &Arc<ScriptedModel>,
) -> (axum::Router, AppState, GameId) {
    let (app, state, _storage) = app_with_script(Arc::clone(model));
    let game = active_game_of(&state);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "the Job settles");
    assert!(
        post_on_last_message(&app, "/swipe/new")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await, "the Retry settles");
    seed_offered_set(&state, &["Ask the bartender"]);
    (app, state, game)
}

async fn assert_controls_disabled_while_a_run_holds_the_game_before_its_first_job() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn(FIRST_NARRATION)
            .narration(SECOND_NARRATION)
            .after_narration(analysis_report(&[], None)),
    );
    let (app, state, game) = app_with_a_retried_story_and_offered_options(&model).await;

    let before = fetch_part(&app, "story-log").await;
    assert_controls(&story_changing_controls(&before), false, "no run");
    assert_dock_controls(&fetch_part(&app, "options-dock").await, false, "no run");

    let pause = pause_before_first_job(&app, &state, game).await;
    let during = fetch_part(&app, "story-log").await;
    assert_controls(
        &story_changing_controls(&during),
        true,
        "a run holds the Game",
    );
    assert_dock_controls(
        &fetch_part(&app, "options-dock").await,
        true,
        "a run holds the Game",
    );
    assert!(
        during.contains(SECOND_NARRATION) && during.contains("look"),
        "the entries and their text are as before"
    );

    end_paused_run(&app, &state, game, &pause).await;
    let after = fetch_part(&app, "story-log").await;
    assert_controls(&story_changing_controls(&after), false, "after the stop");
    assert_dock_controls(
        &fetch_part(&app, "options-dock").await,
        false,
        "after the stop",
    );
}

async fn assert_controls_disabled_while_a_plain_job_runs() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn(FIRST_NARRATION)
            .narration(SECOND_NARRATION)
            .after_narration(analysis_report(&[], None))
            .turn(SECOND_NARRATION),
    );
    let (app, state, _storage) = app_with_script(Arc::clone(&model));
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "the first Job settles");
    assert!(
        post_on_last_message(&app, "/swipe/new")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await, "the Retry settles");
    let hold = model.hold(Role::Narrator);
    assert!(post_action(&app, "listen").await.status().is_success());
    assert!(hold.wait_started(2000), "the Job reaches its narrator call");

    let during = fetch_part(&app, "story-log").await;
    assert_controls(
        &story_changing_controls(&during),
        true,
        "a plain Job holds the Game",
    );

    hold.release();
    assert!(wait_settled(&state, 2000).await, "the released Job settles");
}

async fn assert_controls_disabled_between_two_jobs_of_a_run() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn(FIRST_NARRATION)
            .narration(SECOND_NARRATION)
            .after_narration(analysis_report(&[], None))
            .turn(FIRST_INPUT),
    );
    let (app, state, game) = app_with_a_retried_story_and_offered_options(&model).await;

    let before = fetch_part(&app, "story-log").await;
    assert_controls(&story_changing_controls(&before), false, "no run");
    assert_dock_controls(&fetch_part(&app, "options-dock").await, false, "no run");

    let pause = pause_between_two_jobs(&app, &state, game).await;
    // The first Job of the run answered the offered Option, and its Narration emptied the dock.
    seed_offered_set(&state, &["Ask the bartender"]);
    let during = fetch_part(&app, "story-log").await;
    assert_controls(
        &between_jobs_controls(&during),
        true,
        "a run holds the Game",
    );
    assert_dock_controls(
        &fetch_part(&app, "options-dock").await,
        true,
        "a run holds the Game",
    );
    assert!(
        during.contains(SECOND_NARRATION) && during.contains("look"),
        "the entries and their text are as before"
    );

    end_paused_run(&app, &state, game, &pause).await;
    let after = fetch_part(&app, "story-log").await;
    assert_controls(&between_jobs_controls(&after), false, "after the stop");
    assert_dock_controls(
        &fetch_part(&app, "options-dock").await,
        false,
        "after the stop",
    );
}

fn swipe_button(story_log: &str, label: &str) -> String {
    button_tags_with_class(story_log, "swipe-btn")
        .into_iter()
        .find(|tag| tag.contains(&format!("aria-label=\"{label}\"")))
        .unwrap_or_else(|| panic!("the story log offers {label}: {story_log}"))
}

// [docs/specs/autoplay.md] SCENARIO: 24
#[tokio::test]
async fn test_while_a_run_holds_the_game_retrigger_and_next_swipe_render_disabled() {
    assert_retrigger_disabled_while_a_run_holds_the_game().await;
    assert_next_swipe_disabled_while_a_run_holds_the_game().await;
}

async fn assert_retrigger_disabled_while_a_run_holds_the_game() {
    let (app, state) = app_after_an_impersonate_with_a_failed_event().await;
    let game = active_game_of(&state);
    let pause = pause_before_first_job(&app, &state, game).await;

    let during = button_tags_with_class(&fetch_part(&app, "story-log").await, "retrigger-btn");
    assert_eq!(
        during.len(),
        1,
        "the story log offers Retrigger: {during:?}"
    );
    assert!(during[0].contains(" disabled"), "Retrigger: {}", during[0]);

    end_paused_run(&app, &state, game, &pause).await;
    let after = button_tags_with_class(&fetch_part(&app, "story-log").await, "retrigger-btn");
    assert_eq!(after.len(), 1, "the story log offers Retrigger: {after:?}");
    assert!(
        !after[0].contains(" disabled"),
        "after the stop, Retrigger: {}",
        after[0]
    );
}

async fn assert_next_swipe_disabled_while_a_run_holds_the_game() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn(FIRST_NARRATION)
            .narration(SECOND_NARRATION)
            .after_narration(analysis_report(&[], None)),
    );
    let (app, state, _storage) = app_with_script(Arc::clone(&model));
    let game = active_game_of(&state);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "the Job settles");
    assert!(
        post_on_last_message(&app, "/swipe/new")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await, "the Retry settles");
    let narration = story_of_game(&state, game)
        .pop()
        .expect("the story ends on the Narration");
    assert!(
        post_empty(&app, &format!("/message/{}/swipe/0", narration.id))
            .await
            .status()
            .is_success()
    );

    let pause = pause_before_first_job(&app, &state, game).await;
    let during = swipe_button(&fetch_part(&app, "story-log").await, "Next swipe");
    assert!(
        during.contains(" disabled"),
        "a run holds the Game: {during}"
    );

    end_paused_run(&app, &state, game, &pause).await;
    let after = swipe_button(&fetch_part(&app, "story-log").await, "Next swipe");
    assert!(!after.contains(" disabled"), "after the stop: {after}");
}

fn item_of_game<'a>(games_panel: &'a str, game_name: &str) -> &'a str {
    let name = format!("<span class=\"game-name\">{game_name}</span>");
    let named = games_panel
        .find(&name)
        .unwrap_or_else(|| panic!("the Games panel lists {game_name}"));
    let start = games_panel[..named]
        .rfind("<div class=\"game-item")
        .unwrap_or_else(|| panic!("{game_name} sits in an item"));
    let end = games_panel[named..]
        .find("<div class=\"game-actions\">")
        .map(|offset| named + offset)
        .expect("the item has its actions");
    &games_panel[start..end]
}

// [docs/specs/autoplay.md] SCENARIO: 21
#[tokio::test]
async fn test_the_games_fragment_marks_a_game_that_a_run_holds() {
    let model = Arc::new(ScriptedModel::new());
    let (app, state, storage) = app_with_script(Arc::clone(&model));
    let game_a = active_game_of(&state);
    let name_a = state
        .game_catalogue
        .game(game_a)
        .expect("read Game A")
        .expect("Game A exists")
        .display_name;
    let pause_a = pause_before_first_job(&app, &state, game_a).await;
    let game_b = create_game_from(&app, &state, &storage, game_a, "test").await;
    let name_b = state
        .game_catalogue
        .game(game_b)
        .expect("read Game B")
        .expect("Game B exists")
        .display_name;
    assert_ne!(name_a, name_b, "the two Games have distinct names");

    let panel = fetch_part(&app, "games").await;
    assert!(
        item_of_game(&panel, &name_a).contains("run-badge")
            && item_of_game(&panel, &name_a).contains("data-run-held"),
        "the saved Game that a run holds carries the badge and the marker"
    );
    assert!(
        !item_of_game(&panel, &name_b).contains("run-badge")
            && !item_of_game(&panel, &name_b).contains("data-run-held"),
        "the active Game that no run holds carries no badge and no marker"
    );

    let pause_b = pause_before_first_job(&app, &state, game_b).await;
    let panel = fetch_part(&app, "games").await;
    assert!(
        item_of_game(&panel, &name_b).contains("run-badge")
            && item_of_game(&panel, &name_b).contains("data-run-held"),
        "the active Game that a run holds carries the badge and the marker"
    );

    // `end_paused_run` calls `wait_for_jobs`, covering Game A's released run too.
    state
        .game_writer
        .stop(game_a)
        .expect("the stop of Game A lands");
    pause_a.release();
    end_paused_run(&app, &state, game_b, &pause_b).await;
    assert!(
        state.game_view_query.busy(game_a).is_none(),
        "the stopped run no longer holds Game A"
    );
}

const HELD_REASON: &str = "A generation or an Autoplay run holds this Game. Stop it to save.";

fn assert_settings_form(form: &str, held: bool, label: &str) {
    let save = form
        .split("<button")
        .skip(1)
        .find(|button| button.contains(r#"type="submit""#))
        .unwrap_or_else(|| panic!("{label}: the form renders its Save control: {form}"));
    let save_tag = save.split('>').next().expect("the Save tag ends");
    assert_eq!(
        save_tag.contains(" disabled"),
        held,
        "{label}: Save: {save_tag}"
    );
    let reason = form
        .split('<')
        .find(|tag| tag.starts_with("p class=\"game-settings-held\""))
        .unwrap_or_else(|| panic!("{label}: the form renders the reason line: {form}"));
    assert!(
        reason.contains(HELD_REASON),
        "{label}: the reason: {reason}"
    );
    assert_eq!(
        reason.contains(" hidden"),
        !held,
        "{label}: the reason line shows only while the run holds the Game: {reason}"
    );
    for id in [
        "game-settings-name",
        "game-settings-mode",
        "game-settings-perspective",
        "game-settings-tense",
        "game-settings-options-always-on",
        "game-settings-system",
        "game-settings-quantifier",
        "game-settings-objective-check",
        "game-settings-impersonate",
        "game-settings-options",
    ] {
        let tag = opening_tag_of_id(form, id)
            .unwrap_or_else(|| panic!("{label}: the form renders #{id}: {form}"));
        assert!(
            !tag.contains(" disabled"),
            "{label}: #{id} stays enabled: {tag}"
        );
    }
}

// [docs/specs/autoplay.md] SCENARIO: 22
#[tokio::test]
async fn test_while_a_run_holds_the_game_its_game_settings_form_renders_save_disabled_with_the_reason()
 {
    let model = Arc::new(ScriptedModel::new().turn(FIRST_INPUT));
    let (app, state, _storage) = app_with_script(Arc::clone(&model));
    let game = active_game_of(&state);
    let form_uri = format!("/fragment/games/{}/settings", game.0);

    let pause = pause_between_two_jobs(&app, &state, game).await;
    let during = fetch_body(&app, &form_uri).await;
    assert_settings_form(&during, true, "a run holds the Game");

    end_paused_run(&app, &state, game, &pause).await;
    let after = fetch_body(&app, &form_uri).await;
    assert_settings_form(&after, false, "after the stop");
}

// [docs/specs/autoplay.md] SCENARIO: 27
#[tokio::test]
async fn test_while_a_run_holds_the_game_the_action_controls_render_send_and_autoplay_disabled_and_stop_present()
 {
    let model = Arc::new(ScriptedModel::new().turn(FIRST_INPUT));
    let (app, state, _storage) = app_with_script(Arc::clone(&model));
    let game = active_game_of(&state);

    let pause = pause_between_two_jobs(&app, &state, game).await;
    let during = fetch_action_controls(&app).await;
    assert_action_controls(
        &during,
        ActionControlExpectations {
            send_disabled: true,
            more_actions_disabled: true,
            autoplay_disabled: true,
        },
        StopShown::InAutoplayPart,
        "a run holds the Game",
    );
    assert!(
        during
            .send
            .contains("unavailable while Autoplay is running"),
        "disabled Send explains why it is unavailable during Autoplay: {}",
        during.send
    );

    end_paused_run(&app, &state, game, &pause).await;
    let after = fetch_action_controls(&app).await;
    assert_action_controls(
        &after,
        ActionControlExpectations::default(),
        StopShown::Nowhere,
        "after the stop",
    );
}
