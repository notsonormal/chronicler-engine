use std::sync::Arc;

use axum::http::StatusCode;

use chronicler_engine::adapters::driven::storage::{Storage, TestOverride, TxWrite};
use chronicler_engine::domain::model::game::GameSettings;
use chronicler_engine::domain::model::prompt_preset::PresetType;
use chronicler_engine::domain::model::settings::{NarrativePerspective, NarrativeTense, NarratorMode};
use chronicler_engine::test_support::{
    set_game_settings_row, ScriptedModel, TestAppBuilder, empty_sqlite_storage,
};

use crate::support::app_wiring::app_with_script;
use crate::support::http_assertions::assert_refused;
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

// [docs/specs/games.md] SCENARIO: 21
#[tokio::test]
async fn test_a_save_of_the_game_settings_writes_the_name_and_every_setting_http() {
    let (app, state, storage) = app_with_script(ScriptedModel::new());
    let mut stored = active_game(&state);
    stored.settings.narrator_mode = NarratorMode::Novel;
    stored.settings.narrative_perspective = NarrativePerspective::Third;
    stored.settings.narrative_tense = NarrativeTense::Past;
    stored.settings.options_always_on = false;
    stored.settings.authors_note = String::new();
    set_game_settings_row(&storage, &stored);
    let presets = seed_chosen_presets(&state);
    let chosen = GameSettings {
        narrator_mode: NarratorMode::InteractiveFiction,
        narrative_perspective: NarrativePerspective::Second,
        narrative_tense: NarrativeTense::Present,
        presets: presets.clone(),
        options_always_on: true,
        authors_note: "Harry Potter with guns.".to_string(),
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
    assert_eq!(
        game.settings.narrator_mode,
        NarratorMode::InteractiveFiction
    );
    assert_eq!(
        game.settings.narrative_perspective,
        NarrativePerspective::Second,
        "the form's value, not the Game's or the World's"
    );
    assert_eq!(game.settings.narrative_tense, NarrativeTense::Present);
    assert_eq!(game.settings.presets, presets);
    assert!(game.settings.options_always_on, "the form's value");
    assert_eq!(game.settings.authors_note, "Harry Potter with guns.");
    let header = fetch_part(&app, "header").await;
    assert!(header.contains("Night Watch"), "{header}");
}

// [docs/specs/games.md] SCENARIO: 22
#[tokio::test]
async fn test_a_save_of_the_game_settings_with_an_empty_name_is_refused_http() {
    let (app, state, _storage) = app_with_script(ScriptedModel::new());
    let before = active_game(&state);
    let mut settings = before.settings.clone();
    settings.narrator_mode = NarratorMode::InteractiveFiction;
    settings.presets.system_id = "system_if_default".to_string();

    let response = post_form(
        &app,
        &format!("/games/{}/settings", before.id),
        &game_settings_body("   ", &settings),
    )
    .await;
    assert_refused(response, "The Display name cannot be empty").await;

    let after = active_game(&state);
    assert_eq!(after.display_name, before.display_name);
    assert_eq!(after.settings.narrator_mode, before.settings.narrator_mode);
}

// [docs/specs/games.md] SCENARIO: 23
#[tokio::test]
async fn test_a_save_with_a_preset_the_new_mode_does_not_allow_is_refused_with_its_name_http() {
    let (app, state, _storage) = app_with_script(ScriptedModel::new());
    save_novel_only_system_preset(&state);
    let before = active_game(&state);
    assert_eq!(before.settings.narrator_mode, NarratorMode::Novel);
    assert_eq!(before.settings.presets.system_id, "system_default");
    let uri = format!("/games/{}/settings", before.id);

    let mut changed = before.settings.clone();
    changed.narrator_mode = NarratorMode::InteractiveFiction;
    changed.presets.system_id = "system_novel_only".to_string();
    let response = post_form(&app, &uri, &game_settings_body("Renamed", &changed)).await;
    assert_refused(response, "Novel Only System").await;

    let mut kept = before.settings.clone();
    kept.narrator_mode = NarratorMode::InteractiveFiction;
    let response = post_form(&app, &uri, &game_settings_body("Renamed", &kept)).await;
    assert_refused(response, "Default Test System").await;

    let after = active_game(&state);
    assert_eq!(after.display_name, before.display_name);
    assert_eq!(after.settings.narrator_mode, NarratorMode::Novel);
    assert_eq!(after.settings.presets.system_id, "system_default");
}

// [docs/specs/games.md] SCENARIO: 24
#[tokio::test]
async fn test_a_save_keeps_a_deleted_preset_of_the_game_only_while_the_mode_stays_http() {
    let (app, state, storage) = app_with_script(ScriptedModel::new());
    let mut stale = active_game(&state);
    stale.settings.presets.system_id = "preset_that_is_gone".to_string();
    stale.settings.narrative_tense = NarrativeTense::Past;
    set_game_settings_row(&storage, &stale);
    let mut settings = stale.settings.clone();
    settings.narrative_tense = NarrativeTense::Present;

    let response = post_form(
        &app,
        &format!("/games/{}/settings", stale.id),
        &game_settings_body(&stale.display_name, &settings),
    )
    .await;
    assert_answers_nothing(response).await;

    let after = active_game(&state);
    assert_eq!(after.settings.presets.system_id, "preset_that_is_gone");
    assert_eq!(after.settings.narrative_tense, NarrativeTense::Present);

    let mut mode_change = after.settings.clone();
    mode_change.narrator_mode = NarratorMode::InteractiveFiction;
    let response = post_form(
        &app,
        &format!("/games/{}/settings", after.id),
        &game_settings_body(&after.display_name, &mode_change),
    )
    .await;
    assert_refused(response, "Preset not found").await;
    assert_eq!(
        active_game(&state).settings.narrator_mode,
        stale.settings.narrator_mode,
        "the refused Save writes nothing"
    );
}

// [docs/specs/games.md] SCENARIO: 27
#[tokio::test]
async fn test_a_save_stores_exactly_what_the_form_sends_http() {
    let (app, state, storage) = app_with_script(ScriptedModel::new());
    let presets = seed_chosen_presets(&state);
    let mut stored = active_game(&state);
    stored.settings.narrator_mode = NarratorMode::Novel;
    stored.settings.narrative_perspective = NarrativePerspective::Third;
    stored
        .settings
        .presets
        .set_preset_id(PresetType::System, presets.system_id.clone());
    stored
        .settings
        .presets
        .set_preset_id(PresetType::Quantifier, presets.quantifier_id.clone());
    stored
        .settings
        .presets
        .set_preset_id(PresetType::Impersonate, presets.impersonate_id.clone());
    stored.settings.authors_note = "An old note.".to_string();
    set_game_settings_row(&storage, &stored);
    let mut sent = stored.settings.clone();
    sent.narrator_mode = NarratorMode::InteractiveFiction;
    sent.authors_note = "  {{user}} cannot lie.\n  ".to_string();
    let uri = format!("/games/{}/settings", stored.id);

    let response = post_form(&app, &uri, &game_settings_body(&stored.display_name, &sent)).await;
    assert_answers_nothing(response).await;

    let game = active_game(&state);
    assert_eq!(
        game.settings.narrator_mode,
        NarratorMode::InteractiveFiction
    );
    assert_eq!(
        game.settings.narrative_perspective,
        NarrativePerspective::Third,
        "the form's value, not the default Perspective of the new Mode"
    );
    assert_eq!(
        game.settings.presets, sent.presets,
        "the form's presets, not the bundle of the new Mode"
    );
    assert_eq!(
        game.settings.authors_note, "  {{user}} cannot lie.\n  ",
        "the note as sent: not trimmed, and its template variable not rendered"
    );

    let without_note = GameSettings {
        authors_note: String::new(),
        ..sent
    };
    let body = game_settings_body(&stored.display_name, &without_note);
    assert!(
        !body.contains("authors_note"),
        "the form sends no note field: {body}"
    );
    let response = post_form(&app, &uri, &body).await;
    assert_answers_nothing(response).await;
    assert_eq!(
        active_game(&state).settings.authors_note,
        "",
        "a missing note is no note"
    );
}

// [docs/specs/games.md] SCENARIO: 25
#[tokio::test]
async fn test_a_save_of_the_game_settings_with_a_rejected_value_answers_400_http() {
    let (app, state, _storage) = app_with_script(ScriptedModel::new());
    let before = active_game(&state);
    let uri = format!("/games/{}/settings", before.id);
    let valid = before.settings.clone();

    let rejected_mode = game_settings_body("Renamed", &valid).replace(
        &format!("narrator_mode={}", valid.narrator_mode.as_str()),
        "narrator_mode=no_such_mode",
    );
    let response = post_form(&app, &uri, &rejected_mode).await;
    assert_refused(response, "no_such_mode").await;

    let incomplete = game_settings_body("Renamed", &valid).replace(
        &format!("&narrative_tense={}", valid.narrative_tense.as_str()),
        "",
    );
    assert!(
        !incomplete.contains("narrative_tense"),
        "test setup: the form lacks the Tense"
    );
    let response = post_form(&app, &uri, &incomplete).await;
    assert_refused(response, "The Game settings are incomplete").await;

    let unchecked = GameSettings {
        options_always_on: false,
        ..valid.clone()
    };
    let rejected_toggle = format!(
        "{}&options_always_on=maybe",
        game_settings_body("Renamed", &unchecked)
    );
    assert_eq!(
        rejected_toggle.matches("options_always_on").count(),
        1,
        "test setup: the form names the option once: {rejected_toggle}"
    );
    let response = post_form(&app, &uri, &rejected_toggle).await;
    assert_refused(
        response,
        "Invalid value for Generate options after each narration",
    )
    .await;

    let mut missing_preset = valid.clone();
    missing_preset.presets.system_id = "no_such_preset".to_string();
    let response = post_form(&app, &uri, &game_settings_body("Renamed", &missing_preset)).await;
    assert_refused(response, "Preset not found").await;

    let response = post_form(
        &app,
        "/games/999999/settings",
        &game_settings_body("Renamed", &valid),
    )
    .await;
    assert_refused(response, "Game not found").await;

    let after = active_game(&state);
    assert_eq!(after.display_name, before.display_name);
    assert_eq!(after.settings.narrator_mode, before.settings.narrator_mode);
    assert_eq!(
        after.settings.presets.system_id,
        before.settings.presets.system_id
    );
}

// [docs/specs/games.md] SCENARIO: 26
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
        &game_settings_body("Renamed", &game.settings),
    )
    .await;
    assert_eq!(response.status(), StatusCode::INTERNAL_SERVER_ERROR);
    let body = response_body(response).await;
    assert!(body.contains("update_game_settings failure"), "{body}");

    let after = active_game(&state);
    assert_eq!(
        after.display_name, game.display_name,
        "the failed Save keeps the Display name"
    );
    assert_eq!(
        after.settings, game.settings,
        "the failed Save keeps every Game setting"
    );
}

// [docs/specs/games.md] SCENARIO: 55
#[tokio::test]
async fn test_a_save_with_an_omitted_objective_check_preset_preserves_the_custom_preset_http() {
    let (app, state, _storage) = app_with_script(ScriptedModel::new());
    let presets = seed_chosen_presets(&state);
    let game = active_game(&state);
    let mut chosen = game.settings.clone();
    chosen.presets = presets.clone();

    let save_custom = post_form(
        &app,
        &format!("/games/{}/settings", game.id),
        &game_settings_body("Custom Objective Check", &chosen),
    )
    .await;
    assert_answers_nothing(save_custom).await;
    assert_eq!(
        active_game(&state).settings.presets.objective_check_id,
        "objective_check_chosen"
    );

    let partial_body = game_settings_body("Renamed Without Objective Check", &chosen)
        .replace("&objective_check_preset_id=objective_check_chosen", "");
    assert!(
        !partial_body.contains("objective_check_preset_id"),
        "test setup: the partial form omits objective_check_preset_id: {partial_body}"
    );
    let save_partial =
        post_form(&app, &format!("/games/{}/settings", game.id), &partial_body).await;
    assert_answers_nothing(save_partial).await;

    let after = active_game(&state);
    assert_eq!(after.display_name, "Renamed Without Objective Check");
    assert_eq!(
        after.settings.presets.objective_check_id, "objective_check_chosen",
        "an unrelated edit that omits objective_check_preset_id must not revert to objective_check_default"
    );
}
