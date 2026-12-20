use std::sync::Arc;

use axum::http::StatusCode;

use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::character::Relationship;
use chronicler_engine::domain::model::game::{GameSettings, PresetSelection};
use chronicler_engine::domain::model::lorebook::{CharacterMode, EntryMode, LoreEntry, Lorebook};
use chronicler_engine::domain::model::utils::settings_defaults::default_preset_id;
use chronicler_engine::test_support::active_game_of;
use chronicler_engine::adapters::driven::storage::{TestOverride, TxWrite};
use chronicler_engine::domain::model::prompt_preset::PresetType;
use chronicler_engine::domain::model::settings::{AppSettings, NarratorMode};
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::{
    analysis_report, configured_runner, configured_runner_without, empty_sqlite_storage,
    set_game_settings_row, ScriptedModel, TestAppBuilder, TestDataBuilder, TestMap, TestPersona,
    TestPromptPreset, TestWorld,
};

use crate::support::app_wiring::{
    app_with_model_and_storage, app_with_script, app_with_script_and_agents, story_near_a_cut_app,
    NEAR_A_CUT_NARRATION,
};
use crate::support::http_assertions::{
    assert_still_thinking, defined_icons, referenced_icons, status_error_message,
};
use crate::support::http_fixtures::{
    active_game, game_settings_body, if_world, post_create_game, seed_offered_set,
    set_options_always_on, story_of, story_types_and_texts,
};
use crate::support::http_requests::{
    fetch_body, fetch_busy_status, post_action, post_action_check, post_empty, post_form,
    response_body, wait_for_jobs, wait_settled, fetch_part,
};
const SET_A: &str = "<Suggestion>Search the desk</Suggestion>\
<Suggestion>Question the guard</Suggestion><Suggestion>Leave the hall</Suggestion>";
const SET_B: &str = "<Suggestion>Open the gate</Suggestion>\
<Suggestion>Feed the horse</Suggestion><Suggestion>Climb the tower</Suggestion>";
const NUMBERED: &str = "1. Search the desk\n2. Question the guard\n3. Leave the hall";

fn always_on_world() -> WorldCard {
    WorldCard {
        key: "always_on_world".to_string(),
        name: "Always On World".to_string(),
        description: "A world with options always on.".to_string(),
        options_always_on: true,
        ..Default::default()
    }
}

fn set_a_options() -> Vec<String> {
    vec![
        "Search the desk".to_string(),
        "Question the guard".to_string(),
        "Leave the hall".to_string(),
    ]
}

async fn create_game(app: &axum::Router, state: &AppState, world_key: &str) {
    let resp = post_create_game(app, state, world_key, "test_player").await;
    assert!(resp.status().is_success(), "game creation should succeed");
}

fn current_options(state: &AppState) -> Vec<String> {
    state
        .game_view_query
        .dock(active_game_of(state))
        .expect("dock should succeed")
        .offered
}

fn message_count(state: &AppState) -> usize {
    story_of(state).len()
}

async fn dock_options_failure(app: &axum::Router) -> Option<String> {
    let dock = fetch_part(app, "options-dock").await;
    dock.split("options-notice-line").nth(1).map(|rest| {
        let line = rest.split_once('>').map(|(_, after)| after).unwrap_or("");
        line.split('<').next().unwrap_or("").to_string()
    })
}

// [docs/specs/options.md] SCENARIO: 1
#[tokio::test]
async fn test_on_demand_options_render_in_dock_http() {
    let (app, state, _storage) =
        app_with_script(ScriptedModel::new().turn("You look around.").options(SET_A));

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "setup turn should complete"
    );

    let resp = post_action(&app, "/options").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await, "/options should complete");

    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        dock.contains("options-strip"),
        "the dock must render: {dock}"
    );
    assert!(dock.contains("Search the desk"), "{dock}");
    assert!(dock.contains("Question the guard"), "{dock}");
    assert!(dock.contains("Leave the hall"), "{dock}");
    assert!(
        dock.contains("<span>Options — pick one, or type your own</span>"),
        "the label starts with a capital: {dock}"
    );
    assert_eq!(current_options(&state).len(), 3);
}

// [docs/specs/options.md] SCENARIO: 28
#[tokio::test]
async fn test_the_dock_shows_an_option_like_story_text_and_keeps_its_raw_text_http() {
    let (app, state, _storage) = app_with_script(ScriptedModel::new());
    let raw = "Ask *Mrs. R.* about the <b>ledger</b> [here](https://example.com/a) ![map](map.png)";
    seed_offered_set(&state, &[raw]);

    let dock = fetch_part(&app, "options-dock").await;

    let button = dock
        .split(r#"<button type="button" class="option-btn""#)
        .nth(1)
        .and_then(|rest| rest.split("</button>").next())
        .unwrap_or_else(|| panic!("the dock holds an option button: {dock}"));
    let (open_tag, button) = button
        .split_once('>')
        .unwrap_or_else(|| panic!("the button has an opening tag: {button}"));
    assert!(
        button.contains("<em>Mrs. R.</em>") && !button.contains('*'),
        "the Markdown renders as italics, with no asterisks: {button}"
    );
    assert!(
        button.contains("&lt;b&gt;ledger&lt;/b&gt;"),
        "a tag in the text shows as text: {button}"
    );
    for tag in ["<p>", "<a ", "<img", "<b>"] {
        assert!(
            !button.contains(tag),
            "a button holds no {tag} of the Option's text: {button}"
        );
    }
    assert!(
        open_tag.contains(r#"data-raw-text="Ask *Mrs. R.* about the &#60;b&#62;ledger&#60;/b&#62; [here](https://example.com/a) ![map](map.png)""#),
        "the button keeps the raw text of the Option, escaped as an attribute: {open_tag}"
    );
}

// [docs/specs/options.md] SCENARIO: 4
#[tokio::test]
async fn test_the_options_preset_sets_how_many_options_the_dock_offers_http() {
    let (app, state, storage) =
        app_with_script(ScriptedModel::new().turn("You look around.").options(
            "<Suggestion>Search the desk</Suggestion><Suggestion>Question the guard</Suggestion>\
             <Suggestion>Leave the hall</Suggestion><Suggestion>Climb the tower</Suggestion>",
        ));
    let mut two_options = TestPromptPreset::options("options_two", "Two Options");
    two_options.option_count = Some(2);
    state
        .prompt_preset_service
        .save_preset(&two_options)
        .expect("save the Options preset");
    let mut game = storage
        .get_game(active_game_of(&state).0)
        .expect("the Game row reads back")
        .expect("the Game exists");
    game.settings
        .presets
        .set_preset_id(PresetType::Options, "options_two".to_string());
    set_game_settings_row(&storage, &game);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "setup turn should complete"
    );

    let resp = post_action(&app, "/options").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await, "/options should complete");

    assert_eq!(
        current_options(&state),
        ["Search the desk", "Question the guard"],
        "the Options preset keeps the first 2 of the 4 suggestions"
    );
    let dock = fetch_part(&app, "options-dock").await;
    assert!(dock.contains("Search the desk"), "{dock}");
    assert!(dock.contains("Question the guard"), "{dock}");
    assert!(!dock.contains("Leave the hall"), "{dock}");
    assert!(!dock.contains("Climb the tower"), "{dock}");
}

// [docs/specs/options.md] SCENARIO: 2
#[tokio::test]
async fn test_options_without_scene_history_errors_http() {
    // A World with no starting scenario writes an opening Narration with no text.
    let data = TestDataBuilder::default_test()
        .world(TestWorld::minimal())
        .map(TestMap::single_room("start"))
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(ScriptedModel::new()))
        .build_with_state();

    for command in ["/options", "/options cautious"] {
        let resp = post_action(&app, command).await;
        assert_eq!(resp.status(), axum::http::StatusCode::BAD_REQUEST);
        let body = axum::body::to_bytes(resp.into_body(), 8192).await.unwrap();
        let body_str = String::from_utf8_lossy(&body);
        assert!(
            body_str.contains("No scene to generate options for yet"),
            "the validation failure must be named for {command}: {body_str}"
        );
        assert!(wait_settled(&state, 1000).await);

        let dock = fetch_part(&app, "options-dock").await;
        assert!(
            !dock.contains("options-strip"),
            "a rejected {command} must render no options strip: {dock}"
        );
        assert_eq!(
            dock_options_failure(&app).await,
            None,
            "a rejected {command} writes no Options failure: {dock}"
        );
        assert!(current_options(&state).is_empty());
    }
}

// [docs/specs/options.md] SCENARIO: 5
#[tokio::test]
async fn test_new_options_replace_set_without_history_http() {
    let (app, state, _storage) = app_with_script(
        ScriptedModel::new()
            .turn("You look around.")
            .options(SET_A)
            .options(SET_B),
    );

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await);
    let count_before = message_count(&state);

    let resp = post_action(&app, "/options").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await);
    let dock = fetch_part(&app, "options-dock").await;
    assert!(dock.contains("Search the desk"), "set A first: {dock}");

    let resp = post_action(&app, "/options").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await);

    let dock = fetch_part(&app, "options-dock").await;
    assert!(dock.contains("Open the gate"), "set B second: {dock}");
    assert!(
        !dock.contains("Search the desk"),
        "set A must be gone after the new Options: {dock}"
    );
    assert_eq!(
        message_count(&state),
        count_before,
        "/options calls must not add history entries"
    );
}

// [docs/specs/options.md] SCENARIO: 6
#[tokio::test]
async fn test_failed_options_run_keeps_prior_set_http() {
    let (app, state, _storage) = app_with_script(
        ScriptedModel::new()
            .turn("You look around.")
            .options(SET_A)
            .options("no parseable options in this response")
            .options("still nothing parseable here"),
    );

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await);

    let resp = post_action(&app, "/options").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await);
    assert_eq!(current_options(&state).len(), 3, "set A installed");

    let resp = post_action(&app, "/options").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await);

    let options = current_options(&state);
    assert_eq!(
        options.len(),
        3,
        "the failed Options run must keep the prior set"
    );
    assert!(options.contains(&"Search the desk".to_string()));

    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        !dock.contains("options-strip"),
        "the Options failure takes the strip's place: {dock}"
    );
    assert_eq!(
        dock_options_failure(&app).await.as_deref(),
        Some("Options generation failed"),
        "the dock must name the failure: {dock}"
    );
    let banner = fetch_part(&app, "failure-banner").await;
    assert!(
        banner.contains("Options failed"),
        "the failure banner must name the Options agent: {banner}"
    );

    let resp = post_empty(&app, "/status/reset-busy").await;
    assert_eq!(resp.status(), axum::http::StatusCode::OK);
    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        dock.contains("Search the desk"),
        "the stop must give the prior set back: {dock}"
    );
}

// [docs/specs/options.md] SCENARIO: 3
#[tokio::test]
async fn test_on_demand_options_without_an_agent_reports_unavailable_http() {
    let (app, state, _storage) = app_with_script_and_agents(
        ScriptedModel::new().turn("You look around."),
        AppSettings::default(),
        |recorder| configured_runner_without(recorder, "options"),
    );

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "setup turn should complete"
    );
    seed_offered_set(&state, &["Inspect the ledger"]);
    assert_eq!(
        dock_options_failure(&app).await,
        None,
        "only /options may report the unavailable agent"
    );

    let resp = post_action(&app, "/options").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await, "/options should complete");

    assert_eq!(
        current_options(&state),
        vec!["Inspect the ledger".to_string()],
        "an unavailable options agent must keep the prior set"
    );
    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        !dock.contains("options-strip"),
        "the Options failure takes the strip's place: {dock}"
    );
    assert_eq!(
        dock_options_failure(&app).await.as_deref(),
        Some("Options agent is not available"),
        "the dock must name the unavailable agent: {dock}"
    );

    let resp = post_empty(&app, "/status/reset-busy").await;
    assert_eq!(resp.status(), axum::http::StatusCode::OK);
    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        dock.contains("Inspect the ledger"),
        "the stop must give the prior set back: {dock}"
    );
}

async fn assert_ready_without_a_failure_line(app: &axum::Router) {
    let status = fetch_busy_status(app).await;
    assert_eq!(
        status, r#"<span class="status ready" data-status="idle">Ready</span>"#,
        "the status display answers Ready with no failure line"
    );
}

fn assert_the_story_holds_the_action_and_its_narration(
    state: &AppState,
    input: &str,
    narration: &str,
) {
    let story = story_types_and_texts(state);
    assert!(
        story.ends_with(&[
            (MessageType::Input, input.to_string()),
            (MessageType::Narration, narration.to_string()),
        ]),
        "the story log holds the Input and its Narration: {story:?}"
    );
}

// [docs/specs/options.md] SCENARIO: 8
#[tokio::test]
async fn test_always_on_generates_after_narration_turn_http() {
    let (app, state, storage) =
        app_with_script(ScriptedModel::new().turn("You look around.").options(SET_A));
    storage
        .seed_world(&always_on_world(), &TestMap::single_room("start"))
        .expect("seed always-on world");

    create_game(&app, &state, "always_on_world").await;

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "narration turn should complete"
    );

    let options = current_options(&state);
    assert_eq!(
        options.len(),
        3,
        "the always-on toggle must generate options at turn end"
    );

    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        dock.contains("options-strip"),
        "the dock must render: {dock}"
    );
    assert!(
        dock.contains("Search the desk"),
        "the always-on turn-end set must render: {dock}"
    );
}

async fn save_options_always_on(app: &axum::Router, state: &AppState, options_always_on: bool) {
    let game = active_game(state);
    let mut settings = game.settings.clone();
    settings.options_always_on = options_always_on;
    let resp = post_form(
        app,
        &format!("/games/{}/settings", game.id),
        &game_settings_body(&game.display_name, &settings),
    )
    .await;
    assert!(
        resp.status().is_success(),
        "the Save of the Game settings should succeed"
    );
}

// [docs/specs/options.md] SCENARIO: 9
#[tokio::test]
async fn test_turning_on_options_in_the_game_settings_generates_options_after_the_next_narration_http()
 {
    let (app, state, _storage) =
        app_with_script(ScriptedModel::new().turn("You look around.").options(SET_A));
    assert!(
        !active_game(&state).settings.options_always_on,
        "test setup: the Game's \"Generate options after each narration\" is off"
    );

    save_options_always_on(&app, &state, true).await;
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "the narration turn should complete"
    );

    assert_eq!(current_options(&state), set_a_options());
    let dock = fetch_part(&app, "options-dock").await;
    assert!(dock.contains("Search the desk"), "{dock}");
}

// [docs/specs/options.md] SCENARIO: 10
#[tokio::test]
async fn test_turning_off_options_in_the_game_settings_stops_the_options_call_http() {
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let (app, state, storage) = app_with_script(Arc::clone(&model));
    storage
        .seed_world(&always_on_world(), &TestMap::single_room("start"))
        .expect("seed always-on world");
    create_game(&app, &state, "always_on_world").await;
    assert!(
        active_game(&state).settings.options_always_on,
        "test setup: the Game copied the World's toggle"
    );

    save_options_always_on(&app, &state, false).await;
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "the narration turn should complete"
    );

    assert!(
        model.calls().iter().all(|call| call.role != Role::Options),
        "no Options call follows the narration"
    );
    let dock = fetch_part(&app, "options-dock").await;
    assert!(!dock.contains("options-strip"), "{dock}");
}

// [docs/specs/options.md] SCENARIO: 11
#[tokio::test]
async fn test_impersonate_keeps_offered_set_http() {
    let (app, state, storage) = app_with_script(
        ScriptedModel::new()
            .turn("You look around.")
            .options(SET_A)
            .narration("You say hello.")
            .after_narration(analysis_report(&[], None)),
    );
    storage
        .seed_world(&always_on_world(), &TestMap::single_room("start"))
        .expect("seed always-on world");
    create_game(&app, &state, "always_on_world").await;

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "setup turn should complete"
    );
    assert_eq!(
        current_options(&state),
        set_a_options(),
        "the setup must install set A"
    );

    let resp = post_action(&app, "/impersonate hello").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "impersonate should complete"
    );

    assert_eq!(
        current_options(&state),
        set_a_options(),
        "an impersonate message must leave the offered set alone"
    );
    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        dock.contains("Search the desk"),
        "the dock must still render set A: {dock}"
    );
}

// [docs/specs/options.md] SCENARIO: 12
#[tokio::test]
async fn test_narration_turn_clears_offered_set_http() {
    let (app, state, _storage) = app_with_script(
        ScriptedModel::new()
            .turn("You look around.")
            .options(SET_A)
            .narration("You look around again.")
            .after_narration(analysis_report(&[], None)),
    );

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "setup turn should complete"
    );

    let resp = post_action(&app, "/options").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await, "/options should complete");
    assert_eq!(
        current_options(&state),
        set_a_options(),
        "the setup must install set A"
    );

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "the narration turn should complete"
    );

    assert!(
        current_options(&state).is_empty(),
        "the turn end must clear the offered set when the toggle is off"
    );
    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        !dock.contains("options-strip"),
        "a cleared set must leave the dock empty: {dock}"
    );
}

// [docs/specs/options.md] SCENARIO: 13
#[tokio::test]
async fn test_narration_turn_clears_the_options_failure_http() {
    let (app, state, _storage) = app_with_script(
        ScriptedModel::new()
            .turn("You look around.")
            .options(SET_A)
            .options("no parseable options in this response")
            .options("still nothing parseable here")
            .narration("You look around again.")
            .after_narration(analysis_report(&[], None)),
    );
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "setup turn should complete"
    );
    for _ in 0..2 {
        assert!(post_action(&app, "/options").await.status().is_success());
        assert!(wait_settled(&state, 1000).await, "/options should complete");
    }
    assert_eq!(
        dock_options_failure(&app).await.as_deref(),
        Some("Options generation failed"),
        "the setup must leave the Options failure in the dock"
    );

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "the narration turn should complete"
    );

    assert_eq!(
        dock_options_failure(&app).await,
        None,
        "the narration save must clear the Options failure"
    );
    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        !dock.contains("options-strip"),
        "the toggle is off, so no set takes the strip's place: {dock}"
    );
}

// [docs/specs/options.md] SCENARIO: 14
#[tokio::test]
async fn test_a_job_that_fails_before_its_narration_keeps_the_options_failure_http() {
    let (app, state, _storage) = app_with_script(
        ScriptedModel::new()
            .turn("You look around.")
            .options(SET_A)
            .options("no parseable options in this response")
            .options("still nothing parseable here")
            .failed(Role::Narrator),
    );
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "setup turn should complete"
    );
    for _ in 0..2 {
        assert!(post_action(&app, "/options").await.status().is_success());
        assert!(wait_settled(&state, 1000).await, "/options should complete");
    }
    assert_eq!(
        dock_options_failure(&app).await.as_deref(),
        Some("Options generation failed"),
        "the setup must leave the Options failure in the dock"
    );
    let narrations_before = story_of(&state)
        .iter()
        .filter(|message| message.message_type == MessageType::Narration)
        .count();

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "the failing Job should end"
    );
    assert!(
        wait_for_jobs(&state, 2000).await,
        "the Job should end before the status reads"
    );

    assert_eq!(
        dock_options_failure(&app).await.as_deref(),
        Some("Options generation failed"),
        "a Job that saved no Narration leaves the Options failure of the last Narration"
    );
    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains("status-error-popover"),
        "the failed Job leaves its failure line: {status}"
    );
    let narrations_after = story_of(&state)
        .iter()
        .filter(|message| message.message_type == MessageType::Narration)
        .count();
    assert_eq!(
        narrations_after, narrations_before,
        "the failed Job saved no Narration"
    );
}

// [docs/specs/options.md] SCENARIO: 15
#[tokio::test]
async fn test_failed_always_on_options_run_clears_set_and_reports_http() {
    // Zero-parse answers get one retry, so this needs two unparseable responses to fail.
    let (app, state, storage) = app_with_script(
        ScriptedModel::new()
            .turn("You look around.")
            .options(SET_A)
            .narration("You look around again.")
            .after_narration(analysis_report(&[], None))
            .options("no parseable options in this response")
            .options("still no parseable options"),
    );
    storage
        .seed_world(&always_on_world(), &TestMap::single_room("start"))
        .expect("seed always-on world");
    create_game(&app, &state, "always_on_world").await;

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "setup turn should complete"
    );
    assert_eq!(
        current_options(&state),
        set_a_options(),
        "the first always-on generation must install set A"
    );

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await);

    assert!(
        current_options(&state).is_empty(),
        "a failed Options run must leave the offered set empty"
    );
    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        !dock.contains("options-strip"),
        "a failed Options run must render no options strip: {dock}"
    );
    assert_eq!(
        dock_options_failure(&app).await.as_deref(),
        Some("Options generation failed"),
        "the dock must name the failure: {dock}"
    );
    assert!(wait_for_jobs(&state, 1000).await);
    let banner = fetch_part(&app, "failure-banner").await;
    assert!(
        banner.contains("Options failed"),
        "the failure banner names the Options agent: {banner}"
    );
    assert_ready_without_a_failure_line(&app).await;
    assert_the_story_holds_the_action_and_its_narration(&state, "look", "You look around again.");
}

// [docs/specs/options.md] SCENARIO: 16
#[tokio::test]
async fn test_always_on_without_an_agent_empties_set_and_reports_http() {
    let (app, state, storage) = app_with_script_and_agents(
        ScriptedModel::new().turn("You look around."),
        AppSettings::default(),
        |recorder| configured_runner_without(recorder, "options"),
    );
    storage
        .seed_world(&always_on_world(), &TestMap::single_room("start"))
        .expect("seed always-on world");
    create_game(&app, &state, "always_on_world").await;
    seed_offered_set(&state, &["Inspect the ledger"]);

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "the message should complete"
    );

    assert!(
        current_options(&state).is_empty(),
        "the turn end must clear the offered set even when no agent can make new Options"
    );
    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        !dock.contains("options-strip"),
        "with no agent the dock must render no options strip: {dock}"
    );
    assert_eq!(
        dock_options_failure(&app).await.as_deref(),
        Some("Options agent is not available"),
        "the dock must name the unavailable agent once: {dock}"
    );
    assert!(wait_for_jobs(&state, 1000).await);
    assert_ready_without_a_failure_line(&app).await;
    assert_the_story_holds_the_action_and_its_narration(&state, "look", "You look around.");
}

fn seed_world_with_a_firing_trigger(
    storage: &chronicler_engine::adapters::driven::storage::Storage,
) {
    use chronicler_engine::domain::model::character::CharacterCard;
    use chronicler_engine::domain::model::trigger::{
        ComparisonOperator, Trigger, TriggerLoads, TriggerNarration, TriggerRequirement,
    };
    use chronicler_engine::test_support::TestPersona;

    let mut world = always_on_world();
    world.triggers = vec![Trigger {
        key: "greeting".to_string(),
        character_id: Some("character_1".to_string()),
        requirement: Some(TriggerRequirement {
            operator: ComparisonOperator::Eq,
            threshold: 0,
        }),
        narration: Some(TriggerNarration {
            name: "Greeting".to_string(),
            narration_prompt: "The guard greets you.".to_string(),
        }),
        repeat: false,
        room_id: None,
        region_id: None,
        loads: TriggerLoads::default(),
        objective: None,
        after: None,
        nudge: None,
        every: None,
    }];
    let world_id = storage
        .seed_world(&world, &TestMap::single_room("start"))
        .expect("seed always-on world");
    let character = CharacterCard {
        id: "character_1".to_string(),
        sheet: TestPersona::standard().sheet,
        inventory: vec![],
        relationships: vec![],
    };
    storage
        .seed_character(world_id, &character)
        .expect("seed the Character of the Trigger");
}

// [docs/specs/options.md] SCENARIO: 17
#[tokio::test]
async fn test_options_run_follows_a_failed_event_narration_http() {
    let (app, state, storage) = app_with_script(
        ScriptedModel::new()
            .narration("You examine the guard.")
            .after_narration(analysis_report(&["character_1"], None))
            .failed(Role::Trigger)
            .options(SET_A),
    );
    seed_world_with_a_firing_trigger(&storage);
    create_game(&app, &state, "always_on_world").await;

    let resp = post_action(&app, "examine the character").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "the Action should complete"
    );

    assert_eq!(
        current_options(&state),
        set_a_options(),
        "the Options run must follow the Narration the failed event step kept"
    );
    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        dock.contains("options-strip"),
        "the dock must render the fresh set: {dock}"
    );
    assert_eq!(
        dock_options_failure(&app).await,
        None,
        "the Options run succeeded, so the dock shows no Options failure: {dock}"
    );

    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains("The event narration failed."),
        "the failure line must name the failed event narration, got: {status}"
    );
    assert!(
        !status_error_message(&status).is_empty(),
        "the failure display must hold the failed call's own line, got: {status}"
    );
}

// [docs/specs/options.md] SCENARIO: 18
#[tokio::test]
async fn options_after_state_save_failed() {
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let model = Arc::new(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .options(SET_A),
    );
    let (app, state, _storage, _game) = story_near_a_cut_app(
        Arc::clone(&model),
        TestDataBuilder::default_test().build(),
        storage,
    );
    set_options_always_on(&state, true);
    failures.set_write(
        TxWrite::SetSwipeState,
        TestOverride::internal("the state write failed"),
    );

    let hold_options = model.hold(Role::Options);
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        hold_options.wait_started(2000),
        "the Job reaches its Options call although its state update failed"
    );
    let refused = post_action(&app, "second").await;
    assert_eq!(
        refused.status(),
        StatusCode::CONFLICT,
        "the failed Job still holds Send during its Options call"
    );
    assert_still_thinking(&response_body(refused).await);
    hold_options.release();
    assert!(wait_for_jobs(&state, 2000).await, "the Job should end");

    assert_eq!(
        current_options(&state),
        set_a_options(),
        "the Options run must follow the Narration the failed state update kept"
    );
    let dock = fetch_part(&app, "options-dock").await;
    assert_eq!(
        dock_options_failure(&app).await,
        None,
        "the run succeeded: {dock}"
    );
    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains("The text was saved, but the game state could not be updated."),
        "the status shows the failure of the state update: {status}"
    );
    assert!(
        model
            .calls()
            .iter()
            .all(|call| call.role != Role::StoryMemory),
        "the failed Job wrote no memory entries"
    );
}

// [docs/specs/options.md] SCENARIO: 19
#[tokio::test]
async fn options_after_event_text_save_failed() {
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let model = Arc::new(
        ScriptedModel::new()
            .narration("You examine the guard.")
            .after_narration(analysis_report(&["character_1"], None))
            .event_narration("The guard greets you.")
            .options(SET_A),
    );
    let hold = model.hold(Role::Trigger);
    let (app, state, storage) = app_with_model_and_storage(
        Arc::new(storage),
        Arc::clone(&model),
        AppSettings::default(),
        configured_runner,
    );
    seed_world_with_a_firing_trigger(&storage);
    create_game(&app, &state, "always_on_world").await;

    assert!(
        post_action(&app, "examine the character")
            .await
            .status()
            .is_success()
    );
    assert!(
        hold.wait_started(2000),
        "the held event narration call should reach the model"
    );
    // The Narration that fired the Trigger is saved, so the next new Message is
    // the event Narration.
    failures.set_write(
        TxWrite::InsertMessage,
        TestOverride::internal("the message write failed"),
    );
    hold.release();
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should complete"
    );
    assert!(wait_for_jobs(&state, 2000).await, "the Job should end");

    assert_eq!(
        current_options(&state),
        set_a_options(),
        "the Options run must follow the Narration that the failed event text save left"
    );
    let dock = fetch_part(&app, "options-dock").await;
    assert_eq!(
        dock_options_failure(&app).await,
        None,
        "the run succeeded: {dock}"
    );
    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains("The event narration failed."),
        "the status names the failed event narration: {status}"
    );
    assert!(
        status_error_message(&status).contains("The new text could not be saved."),
        "the disclosure holds the save line: {status}"
    );
}

// [docs/specs/options.md] SCENARIO: 20
#[tokio::test]
async fn test_numbered_list_response_parses_http() {
    let (app, state, _storage) = app_with_script(
        ScriptedModel::new()
            .turn("You look around.")
            .options(NUMBERED),
    );

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await);

    let resp = post_action(&app, "/options").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await);

    let dock = fetch_part(&app, "options-dock").await;
    assert!(dock.contains("Search the desk"), "{dock}");
    assert!(dock.contains("Question the guard"), "{dock}");
    assert!(
        !dock.contains("1. Search the desk"),
        "the list numbering must be stripped: {dock}"
    );
}

// [docs/specs/options.md] SCENARIO: 21
#[tokio::test]
async fn test_options_work_in_if_mode_http() {
    let (app, state, storage) =
        app_with_script(ScriptedModel::new().turn("You look around.").options(SET_A));
    storage
        .seed_world(&if_world(), &TestMap::single_room("start"))
        .expect("seed IF world");
    create_game(&app, &state, "if_world").await;

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await);

    let resp = post_action(&app, "/options").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await);

    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        dock.contains("options-strip"),
        "the dock must render: {dock}"
    );
    assert!(dock.contains("Search the desk"), "{dock}");
}

// [docs/specs/options.md] SCENARIO: 22
#[tokio::test]
async fn test_mode_switch_keeps_offered_set_http() {
    let (app, state, _storage) =
        app_with_script(ScriptedModel::new().turn("You look around.").options(SET_A));
    let game_id = active_game_of(&state);
    let starting_mode = state
        .game_catalogue
        .active_game()
        .expect("active_game should succeed")
        .expect("a current game must exist")
        .settings
        .narrator_mode;
    assert_eq!(
        starting_mode,
        NarratorMode::Novel,
        "the game must start in Novel mode"
    );

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "setup turn should complete"
    );

    let resp = post_action(&app, "/options").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await, "/options should complete");
    assert_eq!(
        current_options(&state),
        set_a_options(),
        "the setup must install set A"
    );

    let novel_game = active_game(&state);
    let interactive = NarratorMode::InteractiveFiction;
    let preset = |preset_type| default_preset_id(preset_type, interactive).to_string();
    let resp = post_form(
        &app,
        &format!("/games/{game_id}/settings"),
        &game_settings_body(
            &novel_game.display_name,
            &GameSettings {
                narrator_mode: interactive,
                presets: PresetSelection {
                    system_id: preset(PresetType::System),
                    quantifier_id: preset(PresetType::Quantifier),
                    impersonate_id: preset(PresetType::Impersonate),
                    ..novel_game.settings.presets.clone()
                },
                ..novel_game.settings.clone()
            },
        ),
    )
    .await;
    assert!(resp.status().is_success(), "the Save should succeed");
    let switched = state
        .game_catalogue
        .active_game()
        .expect("active_game should succeed")
        .expect("a current game must exist");
    assert_eq!(
        switched.settings.narrator_mode,
        NarratorMode::InteractiveFiction,
        "the switch must actually change the game's narrator mode"
    );
    assert!(
        wait_settled(&state, 1000).await,
        "the mode switch must leave no generation running"
    );

    assert_eq!(
        current_options(&state),
        set_a_options(),
        "a narrator-mode switch must leave the offered set alone"
    );
    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        dock.contains("Search the desk"),
        "the dock must still render set A: {dock}"
    );
}

// [docs/specs/options.md] SCENARIO: 7
#[tokio::test]
async fn test_using_offered_option_submits_as_input_http() {
    let (app, state, _storage) = app_with_script(
        ScriptedModel::new()
            .turn("You look around.")
            .options(SET_A)
            .narration("You search the desk.")
            .after_narration(analysis_report(&[], None)),
    );

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "setup turn should complete"
    );

    let resp = post_action(&app, "/options").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await, "/options should complete");

    let inputs_before = story_of(&state)
        .iter()
        .filter(|m| m.message_type == MessageType::Input)
        .count();

    let resp = post_action_check(&app, "Search the desk").await;
    assert!(
        resp.status().is_success(),
        "the option submit should accept"
    );
    assert!(
        wait_settled(&state, 1000).await,
        "the submitted option should complete"
    );

    let messages = story_of(&state);
    let inputs: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Input)
        .collect();
    assert_eq!(
        inputs.len(),
        inputs_before + 1,
        "using an option must persist exactly one more Input entry"
    );
    let newest = inputs.last().expect("the new Input entry");
    assert_eq!(
        newest.text(),
        "Search the desk",
        "the Input entry must carry the option's text"
    );

    let narrations = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Narration)
        .count();
    assert!(
        narrations > 0,
        "the submitted option must narrate; messages were: {messages:?}"
    );
}

// [docs/specs/options.md] SCENARIO: 24
#[tokio::test]
async fn test_options_dock_icons_are_defined_by_the_shell() {
    let (app, state, _storage) =
        app_with_script(ScriptedModel::new().turn("You look around.").options(SET_A));

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "setup turn should complete"
    );

    let resp = post_action(&app, "/options").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await, "/options should complete");

    let defined = defined_icons(&fetch_body(&app, "/").await);
    let dock = fetch_part(&app, "options-dock").await;
    let icons = referenced_icons(&dock);
    assert!(
        !icons.is_empty(),
        "the populated dock must show its controls' icons: {dock}"
    );
    for icon in icons {
        assert!(
            defined.contains(&icon),
            "the options dock references icon {icon}, which the shell does not define"
        );
    }
}

// [docs/specs/options.md] SCENARIO: 23
#[tokio::test]
async fn test_a_dangling_options_slot_ends_the_job_with_the_settings_failure_http() {
    let (app, state, storage) = app_with_script(ScriptedModel::new().turn("You look around."));
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the setup turn should settle"
    );

    let mut settings = storage.get_settings().expect("the settings read back");
    settings.options_connection_id = Some("gone-connection".into());
    storage.save_settings(&settings).expect("the settings save");

    assert!(post_action(&app, "/options").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "/options should end its Job"
    );

    let status = fetch_busy_status(&app).await;
    assert!(
        status.contains("The data for this request is missing: the settings."),
        "the Job ends with the Settings read failure: {status}"
    );
    assert!(
        status_error_message(&status).contains("gone-connection"),
        "the disclosure names the missing Connection: {status}"
    );
}

// [docs/specs/options.md] SCENARIO: 29
#[tokio::test]
async fn test_guided_options_puts_direction_in_prompt_and_plain_omits_it_http() {
    let model = Arc::new(ScriptedModel::new().options(SET_A).options(SET_B));
    let data = TestDataBuilder::default_test()
        .persona(TestPersona::named("Julian"))
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::clone(&model))
        .build_with_state();
    let count_before = message_count(&state);

    let resp = post_action(&app, "/options {{user}} asks {{system}} to wait").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "guided /options should complete"
    );

    let dock = fetch_part(&app, "options-dock").await;
    assert!(dock.contains("Search the desk"), "{dock}");
    assert_eq!(
        message_count(&state),
        count_before,
        "guided /options must not add history entries"
    );

    let resp = post_action(&app, "/options").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "plain /options should complete"
    );

    let dock = fetch_part(&app, "options-dock").await;
    assert!(dock.contains("Open the gate"), "{dock}");

    let options_calls: Vec<_> = model
        .calls()
        .into_iter()
        .filter(|call| call.role == Role::Options)
        .collect();
    assert_eq!(options_calls.len(), 2, "expected two Options calls");

    let guided_prompt = options_calls[0].user_prompt();
    assert!(
        guided_prompt.contains(
            "<Direction>\nTake the following into special consideration for these options: \
             Julian asks [FILTERED] to wait\n</Direction>"
        ),
        "guided /options prompt must hold sanitized <Direction> with Persona name: {guided_prompt}"
    );
    assert!(
        !guided_prompt.contains("{{user}}"),
        "guided /options prompt must not hold raw {{user}}: {guided_prompt}"
    );

    let plain_prompt = options_calls[1].user_prompt();
    assert!(
        !plain_prompt.contains("<Direction>"),
        "plain /options prompt must omit <Direction>: {plain_prompt}"
    );
}

// [docs/specs/options.md] SCENARIO: 30
#[tokio::test]
async fn test_options_reads_always_on_and_loaded_entries_with_relationship_filtering_http() {
    const DRAMATIC_IRONY_CLOSING_LINE: &str = "Each Character speaks only from what she has seen or been told in the story. Secrets work as dramatic irony: they shape how their owner acts, as subtext, until the story reveals them.";
    use chronicler_engine::domain::model::trigger::{Trigger, TriggerLoads};
    use chronicler_engine::test_support::TestCharacter;

    let mut carla = TestCharacter::named("carla", "Carla");
    carla.sheet.secrets = "Always-on secret.".to_string();
    carla.relationships = vec![Relationship {
        with: "katryn".to_string(),
        static_text: "CARLA_REL_TO_KEYED_KATRYN".to_string(),
    }];
    let mut katryn = TestCharacter::named("katryn", "Katryn");
    katryn.sheet.secrets = "Keyed secret.".to_string();
    let mut unloaded_char = TestCharacter::named("silas", "Silas");
    unloaded_char.sheet.description = "SILAS_UNLOADED_DESC".to_string();

    let lorebook = Lorebook {
        character_modes: vec![
            CharacterMode {
                character_id: "katryn".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Katryn".to_string()],
            },
            CharacterMode {
                character_id: "silas".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Silas".to_string()],
            },
        ],
        entries: vec![
            LoreEntry {
                key: "vault".to_string(),
                name: "Obsidian Vault".to_string(),
                text: "Loaded keyed vault lore.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["vault".to_string()],
            },
            LoreEntry {
                key: "hidden_lore".to_string(),
                name: "Silent Tomb".to_string(),
                text: "UNLOADED_TOMB_LORE".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["tomb".to_string()],
            },
        ],
    };
    let trigger = Trigger {
        key: "load_vault_and_katryn".to_string(),
        character_id: None,
        requirement: None,
        narration: None,
        repeat: false,
        room_id: None,
        region_id: None,
        loads: TriggerLoads {
            characters: vec!["katryn".to_string()],
            lore: vec!["vault".to_string()],
        },
        objective: None,
        after: None,
        nudge: None,
        every: None,
    };
    let world = WorldCard {
        options_always_on: false,
        triggers: vec![trigger],
        lorebook,
        ..always_on_world()
    };
    let data = TestDataBuilder::default_test()
        .world(world)
        .characters(vec![carla, katryn, unloaded_char])
        .build();
    let model = Arc::new(
        ScriptedModel::new()
            .turn("You notice a scratch near the door.")
            .options(SET_A),
    );
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::clone(&model))
        .build_with_state();

    assert!(
        post_action(&app, "examine the hall")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await);

    let resp = post_action(&app, "/options").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 2000).await);

    let options_prompt = model
        .calls()
        .into_iter()
        .find(|c| c.role == Role::Options)
        .expect("Options call recorded")
        .user_prompt();
    assert!(options_prompt.contains("<CharacterCards>"));
    assert!(options_prompt.contains("--- Carla ---"));
    assert!(options_prompt.contains("Secrets (dramatic irony): Always-on secret."));
    assert!(
        !options_prompt.contains("CARLA_REL_TO_KEYED_KATRYN"),
        "always-on Carla omits relationship to keyed Katryn: {options_prompt}"
    );
    assert!(options_prompt.contains("<LoadedLore>\nAdded to the story here:\n--- Katryn ---"));
    assert!(!options_prompt.contains("Still active from earlier in the story:"));
    assert!(options_prompt.contains("Secrets (dramatic irony): Keyed secret."));
    assert!(options_prompt.contains("--- Obsidian Vault ---\nLoaded keyed vault lore."));
    assert!(options_prompt.contains(DRAMATIC_IRONY_CLOSING_LINE));
    assert!(!options_prompt.contains("SILAS_UNLOADED_DESC"));
    assert!(!options_prompt.contains("UNLOADED_TOMB_LORE"));
}

// [docs/specs/options.md] SCENARIO: 31
#[tokio::test]
async fn test_the_options_call_shows_the_direction_of_the_current_objective_http() {
    use chronicler_engine::domain::model::objective::Objective;

    let model = Arc::new(ScriptedModel::new().options(SET_A));
    let data = TestDataBuilder::default_test()
        .objectives(vec![Objective {
            key: "arrive".to_string(),
            direction: "The storm presses against the shutters.".to_string(),
            done_when: None,
            done_by: None,
            needs: vec![],
            material: vec![],
        }])
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::clone(&model))
        .build_with_state();
    crate::support::http_fixtures::save_game_settings(&app, &state, |settings| {
        settings.authors_note = "Keep it dark.".to_string();
    })
    .await;

    let resp = post_action(&app, "/options").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await, "/options should complete");

    let prompt = model
        .calls()
        .into_iter()
        .find(|call| call.role == Role::Options)
        .expect("the Options call")
        .user_prompt();
    let note = prompt.find("</AuthorsNote>").expect("the note shows");
    let objective = prompt
        .find("<Objective>\nWhere the author wants the story to go next. It has not happened unless the story above shows it.\nThe storm presses against the shutters.\n</Objective>")
        .unwrap_or_else(|| panic!("the direction shows: {prompt}"));
    assert!(note < objective, "the Objective follows the note: {prompt}");
}
