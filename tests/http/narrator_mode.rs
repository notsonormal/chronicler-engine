use chronicler_engine::test_support::active_game_of;
use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::application::ports::llm_provider::AGENT_NARRATOR;
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::test_support::{
    sent_system_text, sent_user_text, set_game_settings_row, ScriptedModel, TestMap,
    TestPromptPreset,
};
use chronicler_engine::domain::model::game::{GameSettings, PresetSelection};
use chronicler_engine::domain::model::llm_message::LlmMessagesFilter;
use chronicler_engine::domain::model::prompt_preset::{ModeTaggedPresetType, PromptPreset};
use chronicler_engine::domain::model::settings::{NarrativePerspective, NarratorMode};
use chronicler_engine::domain::model::utils::settings_defaults::default_preset_id;

use crate::support::app_wiring::app_with_script;
use crate::support::http_fixtures::{
    active_game, game_settings_body, if_world, post_create_game, story_of,
};
use crate::support::http_requests::{post_action, post_form, wait_settled};

fn narrator_prompts(state: &AppState) -> Vec<(String, String)> {
    state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 50)
        .expect("list_latest_llm_messages should succeed")
        .into_iter()
        .filter(|m| m.agent_name == AGENT_NARRATOR)
        .map(|m| (sent_system_text(&m), sent_user_text(&m)))
        .collect()
}

fn novel_prompt_marker() -> &'static str {
    "You are a test narrator."
}

fn if_prompt_marker() -> &'static str {
    "test interactive fiction narrator"
}

// [docs/specs/narrator_mode.md] SCENARIO: 23.1
#[tokio::test]
async fn test_if_world_game_inherits_posture_and_bundle_http() {
    let (app, state, storage) = app_with_script(ScriptedModel::new().turn("You look around."));
    storage
        .seed_world(&if_world(), &TestMap::single_room("start"))
        .expect("seed IF world");

    let resp = post_create_game(&app, &state, "if_world", "test_player").await;
    assert!(resp.status().is_success(), "game creation should succeed");

    let resp = post_action(&app, "open the door").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await, "action should complete");

    let prompts = narrator_prompts(&state);
    assert!(
        !prompts.is_empty(),
        "the narration must have recorded a prompt"
    );
    for (system_prompt, _) in &prompts {
        assert!(
            system_prompt.contains(if_prompt_marker()),
            "narrator system prompt must carry the IF system preset: {system_prompt}"
        );
    }
    assert!(
        prompts
            .iter()
            .any(|(_, user)| user.contains("second-person limited perspective")),
        "perspective macro must resolve to the inherited second person"
    );
    assert!(
        prompts
            .iter()
            .any(|(_, user)| user.contains("present tense narrative prose")),
        "tense macro must resolve to the inherited present tense"
    );

    let messages = story_of(&state);
    let inputs: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Input)
        .collect();
    assert_eq!(inputs.len(), 1, "one Input entry");
    assert_eq!(inputs[0].text(), "open the door");
    assert!(
        messages
            .iter()
            .any(|m| m.message_type == MessageType::Narration),
        "a Narration entry must follow"
    );
}

// [docs/specs/narrator_mode.md] SCENARIO: 23.2
#[tokio::test]
async fn test_mode_switch_retargets_system_preset_http() {
    let (app, state, storage) = app_with_script(
        ScriptedModel::new()
            .turn("You look around.")
            .turn("You look around again."),
    );
    let game_id = active_game_of(&state);
    let mut game = active_game(&state);
    game.settings.narrative_perspective = NarrativePerspective::Second;
    set_game_settings_row(&storage, &game);

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await);
    let prompts = narrator_prompts(&state);
    assert!(
        prompts
            .iter()
            .all(|(system, _)| system.contains(novel_prompt_marker())),
        "the Novel game must narrate with the Novel preset before the switch"
    );

    let novel_game = active_game(&state);
    let interactive = NarratorMode::InteractiveFiction;
    let preset = |preset_type| default_preset_id(preset_type, interactive).to_string();
    // A System preset of Interactive Fiction that is not its default, and the Perspective
    // that is not its default either: only a narration that reads the Game's own values
    // carries them.
    state
        .prompt_preset_service
        .save_preset(&PromptPreset {
            allowed_modes: vec![interactive],
            writing_style: Some(
                "{{narrative_perspective}}-person limited perspective.".to_string(),
            ),
            ..TestPromptPreset::system("saved_if_system", "Saved interactive fiction narrator")
        })
        .expect("test setup: the System preset saves");
    let switched = GameSettings {
        narrator_mode: interactive,
        narrative_perspective: NarrativePerspective::Third,
        presets: PresetSelection {
            system_id: "saved_if_system".to_string(),
            quantifier_id: preset(ModeTaggedPresetType::Quantifier),
            impersonate_id: preset(ModeTaggedPresetType::Impersonate),
            ..novel_game.settings.presets.clone()
        },
        ..novel_game.settings.clone()
    };
    let resp = post_form(
        &app,
        &format!("/games/{game_id}/settings"),
        &game_settings_body(&novel_game.display_name, &switched),
    )
    .await;
    assert!(resp.status().is_success(), "the Save should succeed");

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await);

    let (last_system, last_user) = narrator_prompts(&state)
        .pop()
        .expect("the switched-mode narration must record a prompt");
    assert!(
        last_system.contains("Saved interactive fiction narrator"),
        "the switched game must narrate with the saved System preset: {last_system}"
    );
    assert!(
        !last_system.contains(if_prompt_marker()),
        "the default System preset of Interactive Fiction is not the saved one: {last_system}"
    );
    assert!(
        !last_system.contains(novel_prompt_marker()),
        "the Novel preset must be gone after the switch: {last_system}"
    );
    assert!(
        last_user.contains("third-person limited perspective"),
        "the saved perspective must reach the prompt: {last_user}"
    );
}

// [docs/specs/narrator_mode.md] SCENARIO: 23.5
#[tokio::test]
async fn test_impersonate_works_in_if_game_http() {
    let (app, state, storage) = app_with_script(ScriptedModel::new().turn("You look around."));
    storage
        .seed_world(&if_world(), &TestMap::single_room("start"))
        .expect("seed IF world");
    let resp = post_create_game(&app, &state, "if_world", "test_player").await;
    assert!(resp.status().is_success());

    let resp = post_action(&app, "/impersonate hello").await;
    assert!(resp.status().is_success(), "/impersonate should accept");
    assert!(
        wait_settled(&state, 1000).await,
        "impersonate should complete"
    );

    let messages = story_of(&state);
    let inputs: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Input)
        .collect();
    assert_eq!(inputs.len(), 1, "exactly one Input entry");
    assert!(
        inputs[0].impersonated(),
        "the impersonated flag must be stored on the swipe"
    );
    assert_eq!(
        inputs[0].impersonate_direction(),
        Some("hello"),
        "the impersonate direction must be stored on the swipe"
    );
    assert!(
        !inputs[0].text().contains("/impersonate"),
        "the raw command must not be persisted"
    );
}
