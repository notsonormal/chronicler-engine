use std::sync::Arc;

use axum::http::StatusCode;

use chronicler_engine::adapters::driven::storage::{Storage, TestOverride, TxWrite};
use chronicler_engine::domain::model::game::GameSettings;
use chronicler_engine::domain::model::prompt_preset::PresetType;
use chronicler_engine::domain::model::settings::{NarrativePerspective, NarrativeTense, NarratorMode};
use chronicler_engine::test_support::{
    active_game_of, set_game_settings_row, ScriptedModel, TestAppBuilder, TestPromptPreset,
    empty_sqlite_storage,
};

use crate::support::app_wiring::app_with_script;
use crate::support::http_assertions::assert_option_selected;
use crate::support::http_fixtures::{
    active_game, game_settings_body, save_novel_only_system_preset, seed_chosen_presets,
};
use crate::support::http_requests::{assert_answers_nothing, post_form, response_body, fetch_part};

fn failing_storage() -> Arc<Storage> {
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    failures.set_write(
        TxWrite::SetGameSettings,
        TestOverride::internal("update_game_settings failure"),
    );
    Arc::new(storage)
}

// [docs/specs/games.md] SCENARIO: 20.4
#[tokio::test]
async fn test_posture_save_failure_surfaces_500_error_span_http() {
    let storage = failing_storage();
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    let id = active_game_of(&state).0;

    let resp = post_form(
        &app,
        &format!("/games/{id}/posture"),
        "narrative_perspective=second&narrative_tense=past",
    )
    .await;
    assert_eq!(resp.status(), StatusCode::INTERNAL_SERVER_ERROR);
    let body = axum::body::to_bytes(resp.into_body(), 8192).await.unwrap();
    let body_str = String::from_utf8_lossy(&body);
    assert!(
        body_str.contains("update_game_settings failure"),
        "the error fragment must name the storage failure: {body_str}"
    );
}

// [docs/specs/games.md] SCENARIO: 20.5
#[tokio::test]
async fn test_presets_save_failure_surfaces_500_error_span_http() {
    let storage = failing_storage();
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    let id = active_game_of(&state).0;

    let resp = post_form(
        &app,
        &format!("/games/{id}/presets"),
        "system_preset_id=system_default&quantifier_preset_id=quantifier_default&impersonate_preset_id=impersonate_default&options_preset_id=options_default",
    )
    .await;
    assert_eq!(resp.status(), StatusCode::INTERNAL_SERVER_ERROR);
    let body = axum::body::to_bytes(resp.into_body(), 8192).await.unwrap();
    let body_str = String::from_utf8_lossy(&body);
    assert!(
        body_str.contains("update_game_settings failure"),
        "the error fragment must name the storage failure: {body_str}"
    );
}

// [docs/specs/games.md] SCENARIO: 20.6
#[tokio::test]
async fn test_mode_switch_failure_surfaces_500_error_span_http() {
    let storage = failing_storage();
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    let id = active_game_of(&state).0;

    let resp = post_form(
        &app,
        &format!("/games/{id}/mode"),
        "narrator_mode=interactive_fiction",
    )
    .await;
    assert_eq!(resp.status(), StatusCode::INTERNAL_SERVER_ERROR);
    let body = axum::body::to_bytes(resp.into_body(), 8192).await.unwrap();
    let body_str = String::from_utf8_lossy(&body);
    assert!(
        body_str.contains("update_game_settings failure"),
        "the error fragment must name the storage failure: {body_str}"
    );
}

// The select's `hx-post="/games/{id}/posture"` with `hx-include="closest .posture-row"`
// sends exactly this form body. The save answers nothing, so the new value is read
// back from the game and from the Games fragment, which the panel loads.
// [docs/specs/games.md] SCENARIO: 20.7
#[tokio::test]
async fn test_posture_autosave_answers_nothing_and_the_fragment_renders_the_new_tense_http() {
    let (app, state) = TestAppBuilder::default_test().build_with_state();
    let id = active_game_of(&state);

    let resp = post_form(
        &app,
        &format!("/games/{id}/posture"),
        "narrative_perspective=third&narrative_tense=present",
    )
    .await;
    assert_answers_nothing(resp).await;

    let game = state
        .game_catalogue
        .active_game()
        .expect("active_game should succeed")
        .expect("the active game must still exist");
    assert_eq!(game.narrative_tense.as_str(), "present");
    assert_eq!(game.narrative_perspective.as_str(), "third");

    let html = fetch_part(&app, "games").await;
    assert_option_selected(
        &html,
        "present",
        "the fragment's tense select must show 'present' selected",
    );
    assert_option_selected(
        &html,
        "third",
        "the fragment's perspective select must keep 'third' selected",
    );
}

// [docs/specs/games.md] SCENARIO: 20.11
#[tokio::test]
async fn test_options_preset_selection_persists_http() {
    let (app, state) = TestAppBuilder::default_test().build_with_state();
    let id = active_game_of(&state);

    state
        .prompt_preset_service
        .save_preset(&TestPromptPreset::options(
            "options_custom",
            "Custom Options",
        ))
        .expect("save an options preset");

    let current = state
        .game_catalogue
        .active_game()
        .expect("active_game should succeed")
        .expect("the active game must exist");
    let body = format!(
        "system_preset_id={}&quantifier_preset_id={}&impersonate_preset_id={}&options_preset_id=options_custom",
        current.active_system_prompt_preset_id,
        current.active_quantifier_prompt_preset_id,
        current.active_impersonate_prompt_preset_id,
    );

    let resp = post_form(&app, &format!("/games/{id}/presets"), &body).await;
    assert_answers_nothing(resp).await;

    let game = state
        .game_catalogue
        .active_game()
        .expect("active_game should succeed")
        .expect("the active game must still exist");
    assert_eq!(game.active_options_prompt_preset_id, "options_custom");

    let html = fetch_part(&app, "games").await;
    assert_option_selected(
        &html,
        "options_custom",
        "the fragment's Options select must select the chosen preset",
    );
}

// [docs/specs/games.md] SCENARIO: 20.12
#[tokio::test]
async fn test_a_game_settings_save_with_a_rejected_value_answers_400_http() {
    let (app, state) = TestAppBuilder::default_test().build_with_state();
    let id = active_game_of(&state);
    let before = state
        .game_catalogue
        .active_game()
        .expect("active_game should succeed")
        .expect("the active game must exist")
        .narrator_mode;

    let resp = post_form(
        &app,
        &format!("/games/{id}/mode"),
        "narrator_mode=no_such_mode",
    )
    .await;
    assert_eq!(resp.status(), StatusCode::BAD_REQUEST);
    let body = response_body(resp).await;
    assert!(
        body.contains("no_such_mode"),
        "the error fragment must name the rejected value: {body}"
    );

    let after = state
        .game_catalogue
        .active_game()
        .expect("active_game should succeed")
        .expect("the active game must still exist")
        .narrator_mode;
    assert_eq!(after, before, "a rejected value must not change the mode");
}

// [docs/specs/games.md] SCENARIO: 20.62
#[tokio::test]
async fn test_a_save_of_the_game_settings_writes_the_name_and_every_setting_http() {
    let (app, state, storage) = app_with_script(ScriptedModel::new());
    let mut stored = active_game(&state);
    stored.narrator_mode = NarratorMode::Novel;
    stored.narrative_perspective = NarrativePerspective::Third;
    stored.narrative_tense = NarrativeTense::Past;
    stored.options_always_on = false;
    set_game_settings_row(&storage, &stored);
    let presets = seed_chosen_presets(&state);
    let chosen = GameSettings {
        narrator_mode: NarratorMode::InteractiveFiction,
        narrative_perspective: NarrativePerspective::Second,
        narrative_tense: NarrativeTense::Present,
        presets: presets.clone(),
        options_always_on: true,
    };

    let response = post_form(
        &app,
        &format!("/games/{}/settings", stored.id),
        &game_settings_body("  Night Watch  ", &chosen),
    )
    .await;
    assert_answers_nothing(response).await;

    let game = active_game(&state);
    assert_eq!(game.display_name, "Night Watch");
    assert_eq!(game.name, stored.name, "the stable name stays");
    assert_eq!(game.narrator_mode, NarratorMode::InteractiveFiction);
    assert_eq!(
        game.narrative_perspective,
        NarrativePerspective::Second,
        "the form's value, not the Game's or the World's"
    );
    assert_eq!(game.narrative_tense, NarrativeTense::Present);
    assert_eq!(GameSettings::of_game(&game).presets, presets);
    assert!(game.options_always_on, "the form's value");
    let header = fetch_part(&app, "header").await;
    assert!(header.contains("Night Watch"), "{header}");
}

// [docs/specs/games.md] SCENARIO: 20.63
#[tokio::test]
async fn test_a_save_of_the_game_settings_with_an_empty_name_is_refused_http() {
    let (app, state, _storage) = app_with_script(ScriptedModel::new());
    let before = active_game(&state);
    let mut settings = GameSettings::of_game(&before);
    settings.narrator_mode = NarratorMode::InteractiveFiction;
    settings.presets.system_id = "system_if_default".to_string();

    let response = post_form(
        &app,
        &format!("/games/{}/settings", before.id),
        &game_settings_body("   ", &settings),
    )
    .await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = response_body(response).await;
    assert!(body.contains("The Display name cannot be empty"), "{body}");

    let after = active_game(&state);
    assert_eq!(after.display_name, before.display_name);
    assert_eq!(after.narrator_mode, before.narrator_mode);
}

// [docs/specs/games.md] SCENARIO: 20.64
#[tokio::test]
async fn test_a_save_with_a_preset_the_new_mode_does_not_allow_is_refused_with_its_name_http() {
    let (app, state, _storage) = app_with_script(ScriptedModel::new());
    save_novel_only_system_preset(&state);
    let before = active_game(&state);
    assert_eq!(before.narrator_mode, NarratorMode::Novel);
    assert_eq!(before.active_system_prompt_preset_id, "system_default");
    let uri = format!("/games/{}/settings", before.id);

    let mut changed = GameSettings::of_game(&before);
    changed.narrator_mode = NarratorMode::InteractiveFiction;
    changed.presets.system_id = "system_novel_only".to_string();
    let response = post_form(&app, &uri, &game_settings_body("Renamed", &changed)).await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = response_body(response).await;
    assert!(body.contains("Novel Only System"), "{body}");

    let mut kept = GameSettings::of_game(&before);
    kept.narrator_mode = NarratorMode::InteractiveFiction;
    let response = post_form(&app, &uri, &game_settings_body("Renamed", &kept)).await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = response_body(response).await;
    assert!(body.contains("Default Test System"), "{body}");

    let after = active_game(&state);
    assert_eq!(after.display_name, before.display_name);
    assert_eq!(after.narrator_mode, NarratorMode::Novel);
    assert_eq!(after.active_system_prompt_preset_id, "system_default");
}

// [docs/specs/games.md] SCENARIO: 20.65
#[tokio::test]
async fn test_a_save_keeps_a_deleted_preset_of_the_game_only_while_the_mode_stays_http() {
    let (app, state, storage) = app_with_script(ScriptedModel::new());
    let mut stale = active_game(&state);
    stale.active_system_prompt_preset_id = "preset_that_is_gone".to_string();
    stale.narrative_tense = NarrativeTense::Past;
    set_game_settings_row(&storage, &stale);
    let mut settings = GameSettings::of_game(&stale);
    settings.narrative_tense = NarrativeTense::Present;

    let response = post_form(
        &app,
        &format!("/games/{}/settings", stale.id),
        &game_settings_body(&stale.display_name, &settings),
    )
    .await;
    assert_answers_nothing(response).await;

    let after = active_game(&state);
    assert_eq!(after.active_system_prompt_preset_id, "preset_that_is_gone");
    assert_eq!(after.narrative_tense, NarrativeTense::Present);

    let mut mode_change = GameSettings::of_game(&after);
    mode_change.narrator_mode = NarratorMode::InteractiveFiction;
    let response = post_form(
        &app,
        &format!("/games/{}/settings", after.id),
        &game_settings_body(&after.display_name, &mode_change),
    )
    .await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = response_body(response).await;
    assert!(body.contains("Preset not found"), "{body}");
    assert_eq!(
        active_game(&state).narrator_mode,
        stale.narrator_mode,
        "the refused Save writes nothing"
    );
}

// [docs/specs/games.md] SCENARIO: 20.68
#[tokio::test]
async fn test_a_save_stores_exactly_what_the_form_sends_http() {
    let (app, state, storage) = app_with_script(ScriptedModel::new());
    let presets = seed_chosen_presets(&state);
    let mut stored = active_game(&state);
    stored.narrator_mode = NarratorMode::Novel;
    stored.narrative_perspective = NarrativePerspective::Third;
    stored.set_active_preset_id(PresetType::System, presets.system_id.clone());
    stored.set_active_preset_id(PresetType::Quantifier, presets.quantifier_id.clone());
    stored.set_active_preset_id(PresetType::Impersonate, presets.impersonate_id.clone());
    set_game_settings_row(&storage, &stored);
    let mut sent = GameSettings::of_game(&stored);
    sent.narrator_mode = NarratorMode::InteractiveFiction;

    let response = post_form(
        &app,
        &format!("/games/{}/settings", stored.id),
        &game_settings_body(&stored.display_name, &sent),
    )
    .await;
    assert_answers_nothing(response).await;

    let game = active_game(&state);
    assert_eq!(game.narrator_mode, NarratorMode::InteractiveFiction);
    assert_eq!(
        game.narrative_perspective,
        NarrativePerspective::Third,
        "the form's value, not the default Perspective of the new Mode"
    );
    assert_eq!(
        GameSettings::of_game(&game).presets,
        sent.presets,
        "the form's presets, not the bundle of the new Mode"
    );
}

// [docs/specs/games.md] SCENARIO: 20.66
#[tokio::test]
async fn test_a_save_of_the_game_settings_with_a_rejected_value_answers_400_http() {
    let (app, state, _storage) = app_with_script(ScriptedModel::new());
    let before = active_game(&state);
    let uri = format!("/games/{}/settings", before.id);
    let valid = GameSettings::of_game(&before);

    let rejected_mode = game_settings_body("Renamed", &valid).replace(
        &format!("narrator_mode={}", valid.narrator_mode.as_str()),
        "narrator_mode=no_such_mode",
    );
    let response = post_form(&app, &uri, &rejected_mode).await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = response_body(response).await;
    assert!(body.contains("no_such_mode"), "{body}");

    let incomplete = game_settings_body("Renamed", &valid).replace(
        &format!("&narrative_tense={}", valid.narrative_tense.as_str()),
        "",
    );
    assert!(
        !incomplete.contains("narrative_tense"),
        "test setup: the form lacks the Tense"
    );
    let response = post_form(&app, &uri, &incomplete).await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = response_body(response).await;
    assert!(body.contains("The Game settings are incomplete"), "{body}");

    let rejected_toggle = format!(
        "{}&options_always_on=maybe",
        game_settings_body("Renamed", &valid)
    );
    let response = post_form(&app, &uri, &rejected_toggle).await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = response_body(response).await;
    assert!(
        body.contains("Invalid value for Generate options after each narration"),
        "{body}"
    );

    let mut missing_preset = valid.clone();
    missing_preset.presets.system_id = "no_such_preset".to_string();
    let response = post_form(&app, &uri, &game_settings_body("Renamed", &missing_preset)).await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = response_body(response).await;
    assert!(body.contains("Preset not found"), "{body}");

    let response = post_form(
        &app,
        "/games/999999/settings",
        &game_settings_body("Renamed", &valid),
    )
    .await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = response_body(response).await;
    assert!(body.contains("Game not found"), "{body}");

    let after = active_game(&state);
    assert_eq!(after.display_name, before.display_name);
    assert_eq!(after.narrator_mode, before.narrator_mode);
    assert_eq!(
        after.active_system_prompt_preset_id,
        before.active_system_prompt_preset_id
    );
}

// [docs/specs/games.md] SCENARIO: 20.67
#[tokio::test]
async fn test_a_save_of_the_game_settings_that_fails_storage_answers_500_http() {
    let storage = failing_storage();
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    let game = active_game(&state);

    let response = post_form(
        &app,
        &format!("/games/{}/settings", game.id),
        &game_settings_body("Renamed", &GameSettings::of_game(&game)),
    )
    .await;
    assert_eq!(response.status(), StatusCode::INTERNAL_SERVER_ERROR);
    let body = response_body(response).await;
    assert!(body.contains("update_game_settings failure"), "{body}");
}
