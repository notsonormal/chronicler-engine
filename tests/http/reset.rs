use std::sync::Arc;

use axum::http::StatusCode;

use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::game::{Game, GameId, GameSettings, PresetSelection};
use chronicler_engine::domain::model::prompt_preset::ModeTaggedPresetType;
use chronicler_engine::domain::model::utils::settings_defaults::default_preset_id;
use chronicler_engine::domain::model::settings::{NarrativePerspective, NarrativeTense, NarratorMode};
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::{
    active_game_of, empty_sqlite_storage, set_game_settings_row, ScriptedModel, TestMap,
    TestPromptPreset,
};
use chronicler_engine::TestAppBuilder;

use crate::support::http_assertions::button_tags_with_class;
use crate::support::http_fixtures::{post_create_game, story_of};
use crate::support::http_requests::{
    assert_answers_nothing, fetch_part, post_action, post_empty, response_body, wait_settled,
};
use crate::test_utils::RESET_CONFIRMATION;

// [docs/specs/reset.md] SCENARIO: 7.1
#[tokio::test]
async fn test_reset_clears_history_http() {
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::new(ScriptedModel::new().turn("You examine the room.")))
        .build_with_state();

    let _ = post_action(&app, "examine room").await;
    assert!(wait_settled(&state, 1000).await);
    let before = story_of(&state);
    assert!(
        before.iter().any(|m| m.message_type == MessageType::Input),
        "history should have an Input before reset"
    );

    let resp = post_empty(&app, "/reset").await;
    assert!(resp.status().is_success());

    let after = story_of(&state);
    let inputs: Vec<_> = after
        .iter()
        .filter(|m| m.message_type == MessageType::Input)
        .collect();
    assert!(
        inputs.is_empty(),
        "previous action's Input should be gone after reset; got {inputs:?}"
    );
    let narrations: Vec<_> = after
        .iter()
        .filter(|m| m.message_type == MessageType::Narration)
        .collect();
    assert_eq!(
        narrations.len(),
        1,
        "reset should leave only the fresh opening narration"
    );
}

// [docs/specs/reset.md] SCENARIO: 7.2
#[tokio::test]
async fn test_reset_then_execute_works_http() {
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::new(
            ScriptedModel::new()
                .turn("You examine the room.")
                .turn("You look around."),
        ))
        .build_with_state();

    let _ = post_action(&app, "examine room").await;
    assert!(wait_settled(&state, 1000).await);

    let resp = post_empty(&app, "/reset").await;
    assert!(resp.status().is_success());

    let _ = post_action(&app, "look around").await;
    assert!(
        wait_settled(&state, 1000).await,
        "action after reset should complete"
    );

    let messages = story_of(&state);
    let inputs: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Input)
        .collect();
    assert_eq!(
        inputs.len(),
        1,
        "only the second action's input should exist"
    );
    assert_eq!(inputs[0].text(), "look around");
}

// [docs/specs/reset.md] SCENARIO: 7.4
#[tokio::test]
async fn test_reset_with_no_active_game_answers_400_http() {
    let app = TestAppBuilder::default_test()
        .storage(Arc::new(empty_sqlite_storage()))
        .skip_seeding(true)
        .build();

    let response = post_empty(&app, "/reset").await;

    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = response_body(response).await;
    assert!(
        body.contains("No active game"),
        "the refusal names the missing Game, got: {body}"
    );
}

// [docs/specs/reset.md] SCENARIO: 7.5
#[tokio::test]
async fn test_reset_answers_nothing_and_makes_a_new_game_active_http() {
    let (app, state) = TestAppBuilder::default_test().build_with_state();
    let before = active_game_of(&state);

    let response = post_empty(&app, "/reset").await;
    assert_answers_nothing(response).await;

    assert_ne!(
        active_game_of(&state),
        before,
        "the reset makes a new Game active"
    );
}

fn game_of(state: &AppState, id: GameId) -> Game {
    state
        .game_catalogue
        .game(id)
        .expect("read the Game")
        .expect("the Game exists")
}

// [docs/specs/reset.md] SCENARIO: 7.6
#[tokio::test]
async fn test_reset_keeps_the_display_name_and_the_game_settings_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    let world = WorldCard {
        key: "kept_settings_world".to_string(),
        name: "Kept Settings World".to_string(),
        description: "A world whose defaults the Game moves away from.".to_string(),
        options_always_on: true,
        ..Default::default()
    };
    storage
        .seed_world(&world, &TestMap::single_room("start"))
        .expect("seed the world");
    let persona_key = game_of(&state, active_game_of(&state)).persona_key;
    let created = post_create_game(&app, &state, "kept_settings_world", &persona_key).await;
    assert!(created.status().is_success(), "the Game should be created");
    let id = active_game_of(&state);

    for preset in [
        TestPromptPreset::system("system_custom", "Custom System"),
        TestPromptPreset::quantifier("quantifier_custom", "Custom Quantifier"),
        TestPromptPreset::impersonate("impersonate_custom", "Custom Impersonate"),
        TestPromptPreset::options("options_custom", "Custom Options"),
    ] {
        state
            .prompt_preset_service
            .save_preset(&preset)
            .expect("save a custom preset");
    }
    let mode_default_system_preset_id = default_preset_id(
        ModeTaggedPresetType::System,
        NarratorMode::InteractiveFiction,
    );
    state
        .game_catalogue
        .save_game_settings(
            id.0,
            "The Long Road",
            GameSettings {
                narrator_mode: NarratorMode::InteractiveFiction,
                narrative_perspective: NarrativePerspective::Second,
                narrative_tense: NarrativeTense::Present,
                presets: PresetSelection::new(
                    "system_custom",
                    "quantifier_custom",
                    "impersonate_custom",
                    "options_custom",
                ),
                options_always_on: true,
                authors_note: "Cyberpunk Lord of the Rings.".to_string(),
            },
        )
        .expect("save the Game settings");
    let before = game_of(&state, id);
    assert_ne!(
        before.settings.narrator_mode, world.narrator_mode,
        "test setup"
    );
    assert_ne!(
        before.settings.narrative_tense, world.narrative_tense,
        "test setup"
    );
    assert_ne!(
        before.settings.narrative_perspective, world.narrative_perspective,
        "test setup"
    );
    assert_ne!(
        mode_default_system_preset_id, "system_custom",
        "test setup: the Mode's default System preset differs from the chosen one"
    );
    assert_eq!(before.settings.presets.system_id, "system_custom");
    assert_eq!(before.settings.presets.quantifier_id, "quantifier_custom");
    assert_eq!(before.settings.presets.impersonate_id, "impersonate_custom");
    assert_eq!(before.settings.presets.options_id, "options_custom");
    storage
        .seed_world(
            &WorldCard {
                options_always_on: false,
                ..world.clone()
            },
            &TestMap::single_room("start"),
        )
        .expect("the World's default moves away from the Game's value");

    let resp = post_empty(&app, "/reset").await;
    assert!(resp.status().is_success());

    let after_id = active_game_of(&state);
    assert_ne!(after_id, id, "a reset makes a new Game");
    let after = game_of(&state, after_id);
    assert_eq!(after.display_name, "The Long Road");
    assert_eq!(after.settings.narrator_mode, before.settings.narrator_mode);
    assert_eq!(
        after.settings.narrative_perspective,
        before.settings.narrative_perspective
    );
    assert_eq!(
        after.settings.narrative_tense,
        before.settings.narrative_tense
    );
    assert_eq!(after.settings.presets.system_id, "system_custom");
    assert_eq!(after.settings.presets.quantifier_id, "quantifier_custom");
    assert_eq!(after.settings.presets.impersonate_id, "impersonate_custom");
    assert_eq!(after.settings.presets.options_id, "options_custom");
    assert!(
        after.settings.options_always_on,
        "the Game keeps its own value, not the World's"
    );
    assert_eq!(after.settings.authors_note, "Cyberpunk Lord of the Rings.");
    let story = story_of(&state);
    assert_eq!(
        story.len(),
        1,
        "the new Game holds only its opening: {story:?}"
    );
    assert_eq!(story[0].message_type, MessageType::Narration);
}

// [docs/specs/reset.md] SCENARIO: 7.7
#[tokio::test]
async fn test_reset_keeps_a_preset_that_is_not_in_storage_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    let id = active_game_of(&state);
    let mut stale = game_of(&state, id);
    stale.settings.presets.system_id = "preset_that_is_gone".to_string();
    set_game_settings_row(&storage, &stale);
    assert!(
        state
            .prompt_preset_service
            .get_preset("preset_that_is_gone")
            .expect("read the preset")
            .is_none(),
        "test setup: the preset is not in storage"
    );

    let resp = post_empty(&app, "/reset").await;
    assert_eq!(resp.status(), StatusCode::OK);

    let after_id = active_game_of(&state);
    assert_ne!(after_id, id, "a reset makes a new Game");
    let after = game_of(&state, after_id);
    assert_eq!(after.settings.presets.system_id, "preset_that_is_gone");
}

// [docs/specs/reset.md] SCENARIO: 7.8
#[tokio::test]
async fn test_reset_confirm_says_what_a_reset_keeps_and_removes_http() {
    let (app, _state) = TestAppBuilder::default_test().build_with_state();

    let html = fetch_part(&app, "games").await;

    let resets = button_tags_with_class(&html, "btn-reset-small");
    assert_eq!(resets.len(), 1, "one Reset control: {html}");
    let confirm = format!(r#"hx-confirm="{RESET_CONFIRMATION}""#);
    assert!(
        resets[0].contains(&confirm),
        "the Reset control asks first and says what a reset removes and keeps: {}",
        resets[0]
    );
}
