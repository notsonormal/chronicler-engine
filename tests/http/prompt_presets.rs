use std::sync::Arc;

use axum::body::Body;
use axum::http::{self, Request, StatusCode};
use tower::util::ServiceExt;

use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::adapters::driving::http::builders::router::build_router;
use chronicler_engine::application::prompt_preset_service::PromptPresetService;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::generation_parameters::GenerationParameters;
use chronicler_engine::domain::model::prompt_preset::{PresetType, PromptPreset};
use chronicler_engine::application::prompting::token_budget::{
    estimate_tokens, MAX_CONTEXT_TOKENS, MESSAGE_OVERHEAD_TOKENS, SAFETY_MARGIN_TOKENS,
};
use chronicler_engine::domain::model::settings::{
    AppSettings, LlmConnection, NarratorMode, ResponseLength, DEFAULT_MAX_OUTPUT_TOKENS,
};
use chronicler_engine::test_support::TestPromptPreset;
use chronicler_engine::test_support::empty_sqlite_storage;
use chronicler_engine::test_support::{assert_answers_nothing, body_text};
use chronicler_engine::test_support::{
    ScriptedModel, active_game_of, configured_runner, set_game_settings_row,
};
use chronicler_engine::TestAppBuilder;

use crate::test_utils::preset_card_html_slice;
use crate::test_utils::panel_section_html_slice;

use crate::support::app_wiring::{app_with_script_and_agents, two_game_app};
use crate::support::http_fixtures::mock_connection;
use crate::support::http_requests::{fetch_body, fetch_part, post_action, post_form, wait_settled};

fn get_request(uri: &str) -> Request<Body> {
    Request::builder()
        .uri(uri)
        .method(http::Method::GET)
        .body(Body::empty())
        .unwrap()
}

fn empty_post_request(uri: &str) -> Request<Body> {
    Request::builder()
        .uri(uri)
        .method(http::Method::POST)
        .body(Body::empty())
        .unwrap()
}

fn preset_id_by_name(presets: &PromptPresetService, name: &str) -> String {
    use chronicler_engine::domain::model::prompt_preset::PresetType;
    for preset_type in [
        PresetType::System,
        PresetType::Quantifier,
        PresetType::Impersonate,
    ] {
        for preset in presets.list_presets(preset_type).unwrap() {
            if preset.name == name {
                return preset.id;
            }
        }
    }
    panic!("no preset named {name:?} in the preset library");
}

async fn panel_after(app: &axum::Router, response: axum::response::Response) -> String {
    assert_answers_nothing(response).await;
    fetch_part(app, "prompt-presets").await
}

async fn card_in_panel(app: &axum::Router, preset_id: &str) -> String {
    let panel = fetch_part(app, "prompt-presets").await;
    preset_card_slice(&panel, preset_id).to_string()
}

fn extract_first_preset_id(body: &str) -> String {
    let delete_marker = "/delete\"";
    let delete_pos = body
        .find(delete_marker)
        .expect("preset delete button in response");
    let url_prefix = "/prompt-presets/";
    let search_area = &body[..delete_pos];
    let url_pos = search_area
        .rfind(url_prefix)
        .expect("preset URL before delete");
    let id_start = url_pos + url_prefix.len();
    body[id_start..delete_pos].to_string()
}

fn preset_card_slice<'a>(body: &'a str, preset_id: &str) -> &'a str {
    let anchor = format!(r#"hx-post="/prompt-presets/{preset_id}/duplicate""#);
    preset_card_html_slice(body, &anchor)
        .unwrap_or_else(|| panic!("preset card for {preset_id} missing: no duplicate button"))
}

// [docs/specs/prompt_presets.md] SCENARIO: 1
#[tokio::test]
async fn test_prompt_presets_panel_renders_full_surface() {
    let app = TestAppBuilder::default_app();

    let body = fetch_part(&app, "prompt-presets").await;

    assert!(
        !body.contains("prompt-presets-panel"),
        "the shell's .prompt-presets-panel is the part: the fragment repeats no root: {body}"
    );
    assert!(body.contains("<h2>System Prompts</h2>"));
    assert!(body.contains("<h2>Quantifier Prompts</h2>"));
    assert!(body.contains("Add System Prompt Preset"));
    assert!(body.contains("Add Quantifier Prompt Preset"));
    assert!(body.contains("preset-card"));
    assert!(
        body.contains(r#"id="preset-card-system_default""#),
        "a card carries a stable id, so a load keeps it: {body}"
    );
    assert!(
        body.contains(r#"<span class="badge">Built-in</span>"#),
        "built-in presets must carry the Built-in badge: {body}"
    );
    assert!(
        !body.contains(r#"<span class="badge">Default</span>"#),
        "the Built-in badge replaces the Default badge: {body}"
    );
    assert!(body.contains("<h2>Impersonate Prompts</h2>"));
    assert!(body.contains("Add Impersonate Prompt Preset"));
    assert!(
        !body.contains("<form") && !body.contains("<textarea"),
        "the panel holds no form that waits for a Save: {body}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 2
#[tokio::test]
async fn test_prompt_presets_add_controls_open_the_dialog() {
    let app = TestAppBuilder::default_app();

    let body = fetch_part(&app, "prompt-presets").await;

    for preset_type in ["system", "quantifier", "impersonate", "options"] {
        assert!(
            body.contains(&format!(
                r##"hx-get="/fragment/prompt-presets/new?type={preset_type}" hx-target="#edit-dialog-body""##
            )),
            "the {preset_type} section must have an Add control that opens the dialog: {body}"
        );
    }
    assert!(
        !body.contains("<details"),
        "the panel holds no disclosure: {body}"
    );
    assert!(body.contains("Add System Prompt Preset"));
    assert!(body.contains("Add Quantifier Prompt Preset"));
    assert!(body.contains("Add Impersonate Prompt Preset"));
    assert!(body.contains("Add Options Prompt Preset"));
}

// [docs/specs/prompt_presets.md] SCENARIO: 3
#[tokio::test]
async fn test_prompt_preset_add_form_is_a_dialog_fragment_for_its_type() {
    let app = TestAppBuilder::default_app();

    for (preset_type, has_writing_style) in [
        ("system", true),
        ("quantifier", false),
        ("impersonate", true),
        ("options", true),
    ] {
        let body = fetch_body(
            &app,
            &format!("/fragment/prompt-presets/new?type={preset_type}"),
        )
        .await;
        assert!(
            body.contains("data-dialog-form") && body.contains(r#"id="edit-dialog-title""#),
            "the {preset_type} form is a dialog form with the title that names the dialog: {body}"
        );
        assert!(
            body.contains(r#"hx-post="/prompt-presets""#),
            "the {preset_type} form posts to the create route: {body}"
        );
        assert!(
            body.contains(&format!(
                r#"<input type="hidden" name="preset_type" value="{preset_type}" />"#
            )),
            "the {preset_type} form carries its type: {body}"
        );
        for field in ["name", "role", "instructions", "output_format"] {
            assert!(
                body.contains(&format!(r#"name="{field}""#)),
                "the {preset_type} form must contain `{field}`: {body}"
            );
        }
        assert_eq!(
            body.contains(r#"name="writing_style""#),
            has_writing_style,
            "only the Quantifier form has no Writing Style: {body}"
        );
        assert!(
            body.contains(&format!(r#"data-error-slot="preset-add-{preset_type}""#)),
            "the {preset_type} form carries the inline error slot: {body}"
        );
        assert!(
            body.contains("data-close-dialog"),
            "the {preset_type} form has a Cancel control that closes the dialog: {body}"
        );
    }
}

// [docs/specs/prompt_presets.md] SCENARIO: 4
#[tokio::test]
async fn test_prompt_preset_add_form_of_an_unknown_type_is_refused() {
    let app = TestAppBuilder::default_app();

    let response = app
        .oneshot(get_request("/fragment/prompt-presets/new?type=bogus"))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert_eq!(
        body,
        "<div class=\"error-message\">The form was not opened: Invalid preset type.</div>"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 5
#[tokio::test]
async fn test_prompt_preset_edit_form_renders_for_non_default() {
    let app = TestAppBuilder::default_app();

    let create_response = post_form(
        &app,
        "/prompt-presets",
        "name=Editable&instructions=Edit+me.&preset_type=system",
    )
    .await;
    let panel = panel_after(&app, create_response).await;
    let preset_id = extract_first_preset_id(&panel);

    let response = app
        .oneshot(get_request(&format!(
            "/fragment/prompt-presets/{preset_id}/edit"
        )))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::OK);
    let body = body_text(response).await;
    assert!(
        body.contains(r#"<div class="preset-form edit-form" data-dialog-form>"#)
            && body.contains(r#"<h2 id="edit-dialog-title">Edit Editable</h2>"#),
        "the editor is a dialog form with the title that names the dialog: {body}"
    );
    assert!(body.contains(&format!(r#"hx-post="/prompt-presets/{preset_id}""#)));
    assert!(body.contains(r#"<input type="hidden" name="preset_type" value="system" />"#));
    assert!(body.contains(r#"value="Editable""#));
    assert!(body.contains(r#"name="role""#));
    assert!(body.contains(r#"name="instructions""#));
    assert!(body.contains(r#"name="writing_style""#));
    assert!(body.contains(r#"name="output_format""#));
    assert!(body.contains("Save"));
    assert!(
        body.contains("Cancel") && body.contains("data-close-dialog"),
        "Cancel closes the dialog: {body}"
    );
    assert!(
        body.contains(&format!(r#"data-error-slot="preset-edit-{preset_id}""#)),
        "the edit form must carry the inline error slot the client renders into"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 6
#[tokio::test]
async fn test_prompt_preset_edit_form_default_returns_error() {
    let app = TestAppBuilder::default_app();

    let response = app
        .oneshot(get_request("/fragment/prompt-presets/system_default/edit"))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert_eq!(
        body,
        "<div class=\"error-message\">The form was not opened: Cannot edit default presets.</div>"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 7
#[tokio::test]
async fn test_prompt_preset_view_form_renders_for_default() {
    let app = TestAppBuilder::default_app();

    let response = app
        .oneshot(get_request("/fragment/prompt-presets/system_default/view"))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::OK);
    let body = body_text(response).await;
    assert!(
        body.contains(r#"<div class="preset-form view-form" data-dialog-form>"#)
            && body.contains(r#"<h2 id="edit-dialog-title">View Default Test System</h2>"#),
        "the view is a dialog form with the title that names the dialog: {body}"
    );
    assert!(body.contains("Default Test System"));
    assert!(body.contains("Role"));
    assert!(body.contains("Instructions"));
    assert!(body.contains("Writing Style"));
    assert!(body.contains("Output Format"));
    assert!(
        body.contains("Close") && body.contains("data-close-dialog"),
        "Close closes the dialog: {body}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 8
#[tokio::test]
async fn test_create_system_preset_renders_panel() {
    let app = TestAppBuilder::default_app();

    let response = post_form(
        &app,
        "/prompt-presets",
        "name=My+System+Prompt&instructions=You+are+a+test+narrator.&preset_type=system",
    )
    .await;
    let body = panel_after(&app, response).await;
    assert!(body.contains("My System Prompt"));
    assert!(body.contains("You are a test narrator."));
    assert!(body.contains("Make Novel default"));
    assert!(body.contains("Edit"));
}

// [docs/specs/prompt_presets.md] SCENARIO: 9
#[tokio::test]
async fn test_create_quantifier_preset_renders_panel() {
    let app = TestAppBuilder::default_app();

    let response = post_form(
        &app,
        "/prompt-presets",
        "name=My+Quantifier+Prompt&instructions=Quantify+this+scene.&preset_type=quantifier",
    )
    .await;
    let body = panel_after(&app, response).await;
    assert!(body.contains("My Quantifier Prompt"));
    assert!(body.contains("Quantify this scene."));
}

// [docs/specs/prompt_presets.md] SCENARIO: 10
#[tokio::test]
async fn test_create_preset_invalid_type_returns_error() {
    let app = TestAppBuilder::default_app();

    let response = post_form(
        &app,
        "/prompt-presets",
        "name=Bad+Type&instructions=Test.&preset_type=invalid",
    )
    .await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert_eq!(
        body,
        "<div class=\"error-message\">The preset was not saved: Invalid preset type.</div>"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 11
#[tokio::test]
async fn test_create_preset_missing_type_returns_422() {
    let app = TestAppBuilder::default_app();

    let response = post_form(
        &app,
        "/prompt-presets",
        "name=Missing+Type&instructions=Test.",
    )
    .await;
    assert_eq!(response.status(), StatusCode::UNPROCESSABLE_ENTITY);
    let body = body_text(response).await;
    assert!(
        body.contains("preset_type"),
        "the form rejection names the missing field: {body}"
    );
    let panel = fetch_part(&app, "prompt-presets").await;
    assert!(
        !panel.contains("Missing Type"),
        "the rejected preset must not be stored: {panel}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 12
#[tokio::test]
async fn test_update_preset_renders_card_with_new_name() {
    let app_state = TestAppBuilder::default_test().build_service();
    let app = build_router(app_state.clone());

    let create_response = post_form(
        &app,
        "/prompt-presets",
        "name=Before&instructions=Original.&preset_type=system",
    )
    .await;
    let panel = panel_after(&app, create_response).await;
    let preset_id = extract_first_preset_id(&panel);
    let mut stored = app_state
        .prompt_preset_service
        .get_preset(&preset_id)
        .unwrap()
        .unwrap();
    stored.parameters.temperature = Some(0.4);
    stored
        .parameters
        .custom
        .insert("top_k".into(), serde_json::json!(25));
    app_state
        .prompt_preset_service
        .save_preset(&stored)
        .unwrap();

    let response = post_form(
        &app,
        &format!("/prompt-presets/{preset_id}"),
        "name=After&instructions=Updated.&preset_type=system",
    )
    .await;
    assert_answers_nothing(response).await;
    let body = card_in_panel(&app, &preset_id).await;
    assert!(body.contains(r#"<div class="preset-card""#));
    assert!(body.contains("After"));
    assert!(!body.contains("Before"));
    let after = app_state
        .prompt_preset_service
        .get_preset(&preset_id)
        .unwrap()
        .unwrap();
    assert_eq!(after.parameters, stored.parameters);
}

// [docs/specs/prompt_presets.md] SCENARIO: 13
#[tokio::test]
async fn test_update_preset_ignores_form_preset_type() {
    let app_state = TestAppBuilder::default_test().build_service();
    let app = build_router(app_state.clone());

    let create_response = post_form(
        &app,
        "/prompt-presets",
        "name=Update+Type&instructions=Test.&preset_type=system",
    )
    .await;
    let panel = panel_after(&app, create_response).await;
    let preset_id = extract_first_preset_id(&panel);

    let response = post_form(
        &app,
        &format!("/prompt-presets/{preset_id}"),
        "name=Updated&instructions=Updated.&preset_type=quantifier",
    )
    .await;
    assert_answers_nothing(response).await;

    let stored = app_state
        .prompt_preset_service
        .get_preset(&preset_id)
        .unwrap()
        .expect("preset still present");
    assert_eq!(stored.preset_type.as_str(), "system");
    assert_eq!(stored.name, "Updated");
}

// [docs/specs/prompt_presets.md] SCENARIO: 14
#[tokio::test]
async fn test_update_default_preset_returns_error() {
    let app = TestAppBuilder::default_app();

    let response = post_form(
        &app,
        "/prompt-presets/system_default",
        "name=Changed&instructions=Changed.&preset_type=system",
    )
    .await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert_eq!(
        body,
        "<div class=\"error-message\">The preset &quot;Changed&quot; was not saved: Cannot edit default presets.</div>"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 15
#[tokio::test]
async fn test_delete_non_default_preset_returns_empty_body() {
    let app = TestAppBuilder::default_app();

    let create_response = post_form(
        &app,
        "/prompt-presets",
        "name=Delete+Me&instructions=Delete.&preset_type=system",
    )
    .await;
    let panel = panel_after(&app, create_response).await;
    let preset_id = extract_first_preset_id(&panel);

    let response = app
        .clone()
        .oneshot(empty_post_request(&format!(
            "/prompt-presets/{preset_id}/delete"
        )))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::OK);
    let body = body_text(response).await;
    assert!(body.is_empty());
    let listed = fetch_part(&app, "prompt-presets").await;
    assert!(
        !listed.contains(&format!(r#"id="preset-card-{preset_id}""#)),
        "the panel no longer lists the deleted preset: {listed}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 16
#[tokio::test]
async fn test_delete_default_preset_returns_error() {
    let app = TestAppBuilder::default_app();

    let response = app
        .oneshot(empty_post_request("/prompt-presets/system_default/delete"))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert_eq!(
        body,
        "<div class=\"error-message\">The preset &quot;Default Test System&quot; was not deleted: Cannot delete default presets.</div>"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 17
#[tokio::test]
async fn test_delete_refuses_a_preset_referenced_as_a_mode_default() {
    assert_delete_refuses_a_preset_named_by_the_system_slot().await;
    assert_delete_refuses_a_preset_named_only_by_the_quantifier_or_impersonate_slot().await;
}

async fn assert_delete_refuses_a_preset_named_by_the_system_slot() {
    let storage = Arc::new(empty_sqlite_storage());
    storage
        .save_preset(&TestPromptPreset::system("custom_ref", "Custom Ref"))
        .expect("seed a system preset");
    let app_state = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_service();

    app_state
        .settings_service
        .update_settings(|settings| {
            let mut bundle = settings
                .mode_preset_registry
                .bundle_for(NarratorMode::InteractiveFiction);
            bundle.system_prompt_preset_id = "custom_ref".to_string();
            settings.mode_preset_registry.set_bundle(bundle);
            Ok(())
        })
        .expect("update_settings should succeed");
    let app = build_router(app_state.clone());

    let response = app
        .oneshot(empty_post_request("/prompt-presets/custom_ref/delete"))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert!(
        body.contains("Preset is a mode default; change the default before deleting"),
        "the refusal must name the mode default: {body}"
    );
    assert!(
        app_state
            .prompt_preset_service
            .get_preset("custom_ref")
            .unwrap()
            .is_some(),
        "a referenced preset must not be deleted"
    );
}

async fn assert_delete_refuses_a_preset_named_only_by_the_quantifier_or_impersonate_slot() {
    for preset_type in [PresetType::Quantifier, PresetType::Impersonate] {
        let storage = Arc::new(empty_sqlite_storage());
        storage
            .save_preset(&PromptPreset {
                id: "slot_ref".to_string(),
                name: "Slot Ref".to_string(),
                instructions: Some("Slot.".to_string()),
                is_default: false,
                preset_type,
                ..Default::default()
            })
            .expect("seed a preset");
        let app_state = TestAppBuilder::default_test()
            .storage(Arc::clone(&storage))
            .build_service();
        app_state
            .settings_service
            .update_settings(|settings| {
                let mut bundle = settings
                    .mode_preset_registry
                    .bundle_for(NarratorMode::Novel);
                *bundle.slot_mut(preset_type) = "slot_ref".to_string();
                settings.mode_preset_registry.set_bundle(bundle);
                Ok(())
            })
            .expect("update_settings should succeed");
        let app = build_router(app_state.clone());

        let response = app
            .oneshot(empty_post_request("/prompt-presets/slot_ref/delete"))
            .await
            .unwrap();

        assert_eq!(
            response.status(),
            StatusCode::BAD_REQUEST,
            "{preset_type:?}"
        );
        let body = body_text(response).await;
        assert!(
            body.contains("Preset is a mode default; change the default before deleting"),
            "a {preset_type:?} slot must protect its preset: {body}"
        );
        assert!(
            app_state
                .prompt_preset_service
                .get_preset("slot_ref")
                .unwrap()
                .is_some(),
            "the {preset_type:?} preset must not be deleted"
        );
    }
}

// [docs/specs/prompt_presets.md] SCENARIO: 18
#[tokio::test]
async fn test_delete_refuses_an_options_preset_that_an_options_slot_names() {
    let storage = Arc::new(empty_sqlite_storage());
    storage
        .save_preset(&TestPromptPreset::options(
            "options_custom",
            "Custom Options",
        ))
        .expect("seed an options preset");
    let app_state = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_service();
    let app = build_router(app_state.clone());

    let set_default = app
        .clone()
        .oneshot(empty_post_request(
            "/prompt-presets/options_custom/mode-default?mode=interactive_fiction",
        ))
        .await
        .unwrap();
    assert_eq!(set_default.status(), StatusCode::OK);

    let response = app
        .oneshot(empty_post_request("/prompt-presets/options_custom/delete"))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert!(
        body.contains("Preset is a mode default; change the default before deleting"),
        "the refusal must name the mode default: {body}"
    );
    assert!(
        app_state
            .prompt_preset_service
            .get_preset("options_custom")
            .unwrap()
            .is_some(),
        "an Options preset that a bundle names must not be deleted"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 19
#[tokio::test]
async fn test_delete_refuses_a_preset_that_a_game_uses_and_names_the_count() {
    use chronicler_engine::domain::model::game::{Game, GameSettings, PresetSelection};

    let (app, state, _storage, other_id) = two_game_app();
    state
        .prompt_preset_service
        .save_preset(&TestPromptPreset::system("game_ref", "Game Ref"))
        .expect("seed a system preset");
    let use_preset = |game: &Game| {
        state
            .game_catalogue
            .save_game_settings(
                game.id,
                &game.display_name,
                GameSettings {
                    presets: PresetSelection {
                        system_id: "game_ref".to_string(),
                        ..game.settings.presets.clone()
                    },
                    ..game.settings.clone()
                },
            )
            .expect("the Game takes the preset");
    };
    let games = state.game_catalogue.list_games().expect("list the Games");
    let other = games.iter().find(|game| game.id == other_id).unwrap();
    use_preset(other);

    let response = app
        .clone()
        .oneshot(empty_post_request("/prompt-presets/game_ref/delete"))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    assert_eq!(
        body_text(response).await,
        "<div class=\"error-message\">The preset &quot;Game Ref&quot; was not deleted: Cannot delete preset used by 1 game.</div>"
    );

    let active = games.iter().find(|game| game.id != other_id).unwrap();
    use_preset(active);

    let response = app
        .oneshot(empty_post_request("/prompt-presets/game_ref/delete"))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    assert_eq!(
        body_text(response).await,
        "<div class=\"error-message\">The preset &quot;Game Ref&quot; was not deleted: Cannot delete preset used by 2 games.</div>"
    );
    assert!(
        state
            .prompt_preset_service
            .get_preset("game_ref")
            .unwrap()
            .is_some(),
        "a preset that a Game uses must not be deleted"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 20
#[tokio::test]
async fn test_duplicate_preset_renders_panel_with_copy() {
    let app = TestAppBuilder::default_app();

    let create_response = post_form(
        &app,
        "/prompt-presets",
        "name=Original&instructions=Original.&preset_type=system",
    )
    .await;
    let panel = panel_after(&app, create_response).await;
    let preset_id = extract_first_preset_id(&panel);

    let response = app
        .clone()
        .oneshot(empty_post_request(&format!(
            "/prompt-presets/{preset_id}/duplicate"
        )))
        .await
        .unwrap();
    let body = panel_after(&app, response).await;
    assert!(body.contains("Original (Copy)"));
}

// [docs/specs/prompt_presets.md] SCENARIO: 21
#[tokio::test]
async fn test_set_mode_default_system_preset_renders_badge() {
    let app = TestAppBuilder::default_app();

    let create_response = post_form(
        &app,
        "/prompt-presets",
        "name=Activate+Me&instructions=Activate.&preset_type=system",
    )
    .await;
    let panel = panel_after(&app, create_response).await;
    let preset_id = extract_first_preset_id(&panel);

    let response = app
        .clone()
        .oneshot(empty_post_request(&format!(
            "/prompt-presets/{preset_id}/mode-default"
        )))
        .await
        .unwrap();
    let body = panel_after(&app, response).await;
    let card = preset_card_slice(&body, &preset_id);
    assert!(
        card.contains(
            r#"<span class="badge primary" title="New Novel Games, and Games switched to Novel, start with this preset.">Novel default</span>"#
        ),
        "mode default preset's card must carry the Novel default badge and tooltip: {card}"
    );
    assert!(
        !card.contains("Make Novel default"),
        "mode default preset's card must hide its Make Novel default button once set: {card}"
    );
}

fn storage_with_an_if_only_preset() -> Arc<Storage> {
    use chronicler_engine::domain::model::prompt_preset::{PresetType, PromptPreset};

    let storage = Arc::new(empty_sqlite_storage());
    let preset = PromptPreset {
        id: "if-only".to_string(),
        name: "IF Only".to_string(),
        instructions: Some("IF.".to_string()),
        allowed_modes: vec![NarratorMode::InteractiveFiction],
        is_default: false,
        preset_type: PresetType::System,
        ..Default::default()
    };
    storage.save_preset(&preset).unwrap();
    storage
}

async fn assert_setting_an_if_only_preset_without_the_mode_is_refused() {
    let storage = storage_with_an_if_only_preset();

    let app = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build();

    let response = app
        .oneshot(empty_post_request("/prompt-presets/if-only/mode-default"))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert_eq!(
        body,
        "<div class=\"error-message\">The preset &quot;IF Only&quot; was not made Mode default: Preset not allowed for novel mode.</div>"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 22
#[tokio::test]
async fn test_set_mode_default_if_only_preset_populates_if_bundle() {
    assert_setting_an_if_only_preset_via_if_mode_populates_the_if_bundle().await;
}

// [docs/specs/prompt_presets.md] SCENARIO: 23
#[tokio::test]
async fn test_set_mode_default_if_only_preset_without_mode_is_refused() {
    assert_setting_an_if_only_preset_without_the_mode_is_refused().await;
}

async fn assert_setting_an_if_only_preset_via_if_mode_populates_the_if_bundle() {
    let storage = storage_with_an_if_only_preset();

    let app_state = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_service();
    let app = build_router(app_state.clone());

    let novel_before = app_state
        .settings_service
        .get_settings()
        .unwrap()
        .mode_preset_registry
        .bundle_for(NarratorMode::Novel)
        .system_prompt_preset_id
        .clone();

    let response = app
        .clone()
        .oneshot(empty_post_request(
            "/prompt-presets/if-only/mode-default?mode=interactive_fiction",
        ))
        .await
        .unwrap();
    let body = panel_after(&app, response).await;
    assert!(
        body.contains(
            r#"<span class="badge primary" title="New Interactive Fiction Games, and Games switched to Interactive Fiction, start with this preset.">Interactive Fiction default</span>"#
        ),
        "IF mode default must badge the preset Interactive Fiction default with its tooltip: {body}"
    );

    let settings = app_state.settings_service.get_settings().unwrap();
    let if_bundle = settings
        .mode_preset_registry
        .bundle_for(NarratorMode::InteractiveFiction);
    assert_eq!(
        if_bundle.system_prompt_preset_id, "if-only",
        "IF mode default must write the IF bundle's system slot"
    );
    let novel_bundle = settings
        .mode_preset_registry
        .bundle_for(NarratorMode::Novel);
    assert_eq!(
        novel_bundle.system_prompt_preset_id, novel_before,
        "IF mode default must not touch the Novel bundle"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 24
#[tokio::test]
async fn test_panel_gates_mode_default_buttons_by_allowed_modes() {
    let storage = storage_with_an_if_only_preset();

    let app = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build();

    let body = fetch_part(&app, "prompt-presets").await;
    let card = preset_card_slice(&body, "if-only");
    assert!(
        card.contains(r#"hx-post="/prompt-presets/if-only/mode-default?mode=interactive_fiction""#)
            && card.contains("Make Interactive Fiction default"),
        "IF-only preset must render an IF mode default button: {card}"
    );
    assert!(
        !card.contains(r#"hx-post="/prompt-presets/if-only/mode-default?mode=novel""#)
            && !card.contains("Make Novel default"),
        "IF-only preset must not render a Novel mode default button: {card}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 25
#[tokio::test]
async fn test_allowed_modes_duplicate_edit_save_chain_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let app_state = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_service();
    let app = build_router(app_state.clone());

    use chronicler_engine::domain::model::prompt_preset::{PresetType, PromptPreset};
    storage
        .save_preset(&PromptPreset {
            id: "chain-source".to_string(),
            name: "Chain".to_string(),
            instructions: Some("Chain.".to_string()),
            allowed_modes: vec![NarratorMode::Novel, NarratorMode::InteractiveFiction],
            is_default: false,
            preset_type: PresetType::System,
            ..Default::default()
        })
        .unwrap();
    let preset_id = "chain-source".to_string();

    let duplicated = app
        .clone()
        .oneshot(empty_post_request(&format!(
            "/prompt-presets/{preset_id}/duplicate"
        )))
        .await
        .unwrap();
    assert_eq!(duplicated.status(), StatusCode::OK);
    let copy_id = preset_id_by_name(&app_state.prompt_preset_service, "Chain (Copy)");
    assert_ne!(copy_id, preset_id, "the duplicate must be a new preset");

    let edit_form = app
        .clone()
        .oneshot(get_request(&format!(
            "/fragment/prompt-presets/{copy_id}/edit"
        )))
        .await
        .unwrap();
    assert_eq!(edit_form.status(), StatusCode::OK);
    let form = body_text(edit_form).await;
    assert!(
        form.contains(r#"class="preset-form edit-form""#),
        "the edit form must render for the copy: {form}"
    );
    assert!(
        form.contains(r#"name="allowed_mode_novel" value="true" checked"#),
        "the stored Novel flag must render checked: {form}"
    );
    assert!(
        form.contains(r#"name="allowed_mode_if" value="true" checked"#),
        "the stored IF flag must render checked: {form}"
    );

    let saved = post_form(
        &app,
        &format!("/prompt-presets/{copy_id}"),
        "name=Chain+Copy&instructions=Chain.&preset_type=system\
             &allowed_mode_novel=true&allowed_mode_if=true",
    )
    .await;
    assert_answers_nothing(saved).await;
    let card = card_in_panel(&app, &copy_id).await;
    assert!(
        card.contains("Make Interactive Fiction default"),
        "the saved card must offer Make Interactive Fiction default: {card}"
    );
    assert!(
        card.contains("Make Novel default"),
        "the saved card must still offer Make Novel default: {card}"
    );

    let stored = app_state
        .prompt_preset_service
        .get_preset(&copy_id)
        .unwrap()
        .expect("the updated copy must persist");
    assert!(
        stored.allowed_modes.contains(&NarratorMode::Novel)
            && stored
                .allowed_modes
                .contains(&NarratorMode::InteractiveFiction),
        "both flags must persist: {:?}",
        stored.allowed_modes
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 26
#[tokio::test]
async fn test_edit_form_checks_only_the_modes_the_preset_allows() {
    let storage = Arc::new(empty_sqlite_storage());
    storage
        .save_preset(&PromptPreset {
            id: "novel-only".to_string(),
            name: "Novel Only".to_string(),
            instructions: Some("Novel.".to_string()),
            allowed_modes: vec![NarratorMode::Novel],
            is_default: false,
            preset_type: PresetType::System,
            ..Default::default()
        })
        .unwrap();
    let app = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build();

    let response = app
        .oneshot(get_request("/fragment/prompt-presets/novel-only/edit"))
        .await
        .unwrap();

    assert_eq!(response.status(), StatusCode::OK);
    let form = body_text(response).await;
    assert!(
        form.contains(r#"name="allowed_mode_novel" value="true" checked"#),
        "the allowed Novel mode must render checked: {form}"
    );
    assert!(
        form.contains(r#"name="allowed_mode_if" value="true""#),
        "the Interactive Fiction checkbox must render: {form}"
    );
    assert!(
        !form.contains(r#"name="allowed_mode_if" value="true" checked"#),
        "a mode the preset does not allow must render unchecked: {form}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 27
#[tokio::test]
async fn test_create_preset_duplicate_name_in_category_is_refused() {
    let app = TestAppBuilder::default_app();

    let first = post_form(
        &app,
        "/prompt-presets",
        "name=Alpha&instructions=First.&preset_type=system",
    )
    .await;
    assert_eq!(first.status(), StatusCode::OK);

    let second = post_form(
        &app,
        "/prompt-presets",
        "name=Alpha&instructions=Second.&preset_type=system",
    )
    .await;
    assert_eq!(
        second.status(),
        StatusCode::BAD_REQUEST,
        "a duplicate preset name in the same category must be refused"
    );
    let body = body_text(second).await;
    assert!(body.contains("Alpha"), "body: {body}");
    assert!(body.contains("already exists"), "body: {body}");

    let variant = post_form(
        &app,
        "/prompt-presets",
        "name=++alpha++&instructions=Variant.&preset_type=system",
    )
    .await;
    assert_eq!(
        variant.status(),
        StatusCode::BAD_REQUEST,
        "a case-and-space variant must be refused"
    );
    let variant_body = body_text(variant).await;
    assert!(
        variant_body.contains("A system preset named") && variant_body.contains("already exists"),
        "the refusal says a system preset with that name already exists: {variant_body}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 28
#[tokio::test]
async fn test_create_preset_same_name_in_another_category_is_allowed() {
    let app = TestAppBuilder::default_app();

    let first = post_form(
        &app,
        "/prompt-presets",
        "name=Alpha&instructions=First.&preset_type=system",
    )
    .await;
    assert_eq!(first.status(), StatusCode::OK);

    let second = post_form(
        &app,
        "/prompt-presets",
        "name=Alpha&instructions=Second.&preset_type=quantifier",
    )
    .await;
    let body = panel_after(&app, second).await;
    let quantifier_section = panel_section_html_slice(&body, "Quantifier Prompts")
        .expect("the panel must render a Quantifier section");
    assert!(
        quantifier_section.contains("<span class=\"card-title\">Alpha</span>"),
        "the Quantifier section must list the same-named preset: {quantifier_section}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 29
#[tokio::test]
async fn test_update_preset_keeps_its_own_name() {
    let app = TestAppBuilder::default_app();

    let created = post_form(
        &app,
        "/prompt-presets",
        "name=Alpha&instructions=First.&preset_type=system",
    )
    .await;
    let panel = panel_after(&app, created).await;
    let preset_id = extract_first_preset_id(&panel);

    let response = post_form(
        &app,
        &format!("/prompt-presets/{preset_id}"),
        "name=Alpha&instructions=Changed.&preset_type=system",
    )
    .await;
    assert_answers_nothing(response).await;
    let body = fetch_part(&app, "prompt-presets").await;
    let card = preset_card_html_slice(&body, "Alpha").expect("the updated card must render");
    assert!(
        card.contains("<span class=\"card-title\">Alpha</span>"),
        "the card must keep the preset's own name: {card}"
    );
    assert!(
        card.contains("Changed."),
        "the card must show the posted instructions: {card}"
    );
    assert!(
        !body.contains("error-message"),
        "keeping the own name must succeed: {body}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 30
#[tokio::test]
async fn test_duplicate_same_preset_three_times_yields_distinct_copies() {
    let app = TestAppBuilder::default_app();

    let created = post_form(
        &app,
        "/prompt-presets",
        "name=Original&instructions=Original.&preset_type=system",
    )
    .await;
    let panel = panel_after(&app, created).await;
    let source_id = extract_first_preset_id(&panel);

    let first = app
        .clone()
        .oneshot(empty_post_request(&format!(
            "/prompt-presets/{source_id}/duplicate"
        )))
        .await
        .unwrap();
    let first_panel = panel_after(&app, first).await;
    assert!(
        first_panel.contains("Original (Copy)"),
        "first copy: {first_panel}"
    );

    let second = app
        .clone()
        .oneshot(empty_post_request(&format!(
            "/prompt-presets/{source_id}/duplicate"
        )))
        .await
        .unwrap();
    let second_panel = panel_after(&app, second).await;
    assert!(
        second_panel.contains("Original (Copy 2)"),
        "second copy must get the next free number: {second_panel}"
    );
    assert!(
        second_panel.contains("Original (Copy)"),
        "the first copy must remain: {second_panel}"
    );

    let third = app
        .clone()
        .oneshot(empty_post_request(&format!(
            "/prompt-presets/{source_id}/duplicate"
        )))
        .await
        .unwrap();
    let third_panel = panel_after(&app, third).await;
    assert!(
        third_panel.contains("Original (Copy 3)"),
        "third copy must count past the taken numbers: {third_panel}"
    );
    assert!(
        third_panel.contains("Original (Copy 2)"),
        "the second copy must remain: {third_panel}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 31
#[tokio::test]
async fn test_update_preset_onto_sibling_name_is_refused() {
    let storage = Arc::new(empty_sqlite_storage());
    let app_state = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_service();
    let app = build_router(app_state.clone());

    for name in ["Alpha", "Beta"] {
        let response = post_form(
            &app,
            "/prompt-presets",
            &format!("name={name}&instructions=First.&preset_type=system"),
        )
        .await;
        assert_eq!(response.status(), StatusCode::OK);
    }

    let beta_id = preset_id_by_name(&app_state.prompt_preset_service, "Beta");
    let response = post_form(
        &app,
        &format!("/prompt-presets/{beta_id}"),
        "name=Alpha&instructions=Changed.&preset_type=system",
    )
    .await;
    assert_eq!(
        response.status(),
        StatusCode::BAD_REQUEST,
        "renaming onto a sibling's name must be refused"
    );
    let body = body_text(response).await;
    assert!(body.contains("Alpha"), "body: {body}");
    assert!(body.contains("already exists"), "body: {body}");

    let stored = app_state
        .prompt_preset_service
        .get_preset(&beta_id)
        .unwrap()
        .unwrap();
    assert_eq!(stored.name, "Beta");
    assert_eq!(stored.instructions.as_deref(), Some("First."));
}

// [docs/specs/prompt_presets.md] SCENARIO: 32
#[tokio::test]
async fn test_prompt_presets_panel_renders_options_section() {
    let storage = Arc::new(empty_sqlite_storage());
    storage
        .save_preset(&TestPromptPreset::options(
            "options_custom",
            "Custom Options",
        ))
        .expect("seed an options preset");
    let app = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build();

    let body = fetch_part(&app, "prompt-presets").await;

    assert!(body.contains("<h2>Options Prompts</h2>"));
    assert!(body.contains("Add Options Prompt Preset"));
    assert!(body.contains(r##"hx-get="/fragment/prompt-presets/new?type=options""##));
    assert!(body.contains("Custom Options"));

    let card = preset_card_slice(&body, "options_custom");
    assert!(
        card.contains("Make Novel default</button>")
            && card.contains("Make Interactive Fiction default</button>"),
        "an Options card must offer one Mode default button for each Mode it allows: {card}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 33
#[tokio::test]
async fn test_set_mode_default_options_preset_sets_the_slot_of_the_mode() {
    let storage = Arc::new(empty_sqlite_storage());
    storage
        .save_preset(&TestPromptPreset::options(
            "options_custom",
            "Custom Options",
        ))
        .expect("seed an options preset");
    let app_state = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_service();
    let app = build_router(app_state.clone());

    let response = app
        .clone()
        .oneshot(empty_post_request(
            "/prompt-presets/options_custom/mode-default?mode=interactive_fiction",
        ))
        .await
        .unwrap();
    let body = panel_after(&app, response).await;

    let card = preset_card_slice(&body, "options_custom");
    assert!(
        card.contains(
            r#"badge primary" title="New Interactive Fiction Games, and Games switched to Interactive Fiction, start with this preset.">Interactive Fiction default"#
        ),
        "the Mode default Options card must carry the Interactive Fiction default badge: {card}"
    );
    assert!(
        !card.contains("Make Interactive Fiction default") && card.contains("Make Novel default"),
        "the Mode default hides its button and the other Mode keeps its own: {card}"
    );

    let settings = app_state.settings().expect("settings read should succeed");
    assert_eq!(
        settings.mode_default_preset_id(PresetType::Options, NarratorMode::InteractiveFiction),
        "options_custom"
    );
    assert_eq!(
        settings.mode_default_preset_id(PresetType::Options, NarratorMode::Novel),
        "options_default",
        "the Novel slot keeps its default"
    );
}

fn preset_with_parameters(
    id: &str,
    name: &str,
    preset_type: PresetType,
    temperature: f64,
) -> PromptPreset {
    PromptPreset {
        id: id.to_string(),
        name: name.to_string(),
        role: Some(format!("You are a test {name}.")),
        preset_type,
        parameters: GenerationParameters {
            temperature: Some(temperature),
            ..Default::default()
        },
        ..PromptPreset::default()
    }
}

fn connection_with_max_output(id: &str, model: &str, max_output_tokens: u32) -> LlmConnection {
    LlmConnection {
        max_output_tokens: Some(max_output_tokens),
        max_context_tokens: Some(WIDE_WINDOW),
        ..mock_connection(id, model)
    }
}

fn connection_with_window(id: &str, model: &str, window: u32) -> LlmConnection {
    LlmConnection {
        max_context_tokens: Some(window),
        ..mock_connection(id, model)
    }
}

/// Wider than the default Max output tokens, so only the Connection's own limit applies.
const WIDE_WINDOW: u32 = 200_000;

fn connection_with_room(id: &str, model: &str) -> LlmConnection {
    LlmConnection {
        max_context_tokens: Some(MAX_CONTEXT_TOKENS),
        ..mock_connection(id, model)
    }
}

fn choose_preset(storage: &Storage, state: &AppState, preset_type: PresetType, id: &str) {
    let mut game = storage
        .get_game(active_game_of(state).0)
        .expect("the Game row reads back")
        .expect("the seeded Game exists");
    game.settings
        .presets
        .set_preset_id(preset_type, id.to_string());
    set_game_settings_row(storage, &game);
}

// [docs/specs/prompt_presets.md] SCENARIO: 34
#[tokio::test]
async fn test_preset_samplers_and_connection_max_output_set_the_calls_http() {
    let settings = AppSettings {
        connections: vec![
            connection_with_max_output("narration-conn", "narration-model", 10_000),
            connection_with_max_output("quantifier-conn", "quantifier-model", 9_000),
            connection_with_max_output("options-conn", "options-model", 8_000),
        ],
        narration_connection_id: "narration-conn".into(),
        quantifier_connection_id: "quantifier-conn".into(),
        options_connection_id: Some("options-conn".into()),
        ..AppSettings::default()
    };
    let model = Arc::new(
        ScriptedModel::new()
            .turn("You look around.")
            .options("<suggestion>Search the desk</suggestion>"),
    );
    let (app, state, storage) =
        app_with_script_and_agents(Arc::clone(&model), settings, configured_runner);
    state
        .prompt_preset_service
        .save_preset(&preset_with_parameters(
            "system_ceiling",
            "System Ceiling",
            PresetType::System,
            0.3,
        ))
        .expect("save the System preset");
    state
        .prompt_preset_service
        .save_preset(&preset_with_parameters(
            "quantifier_ceiling",
            "Quantifier Ceiling",
            PresetType::Quantifier,
            0.5,
        ))
        .expect("save the Quantifier preset");
    choose_preset(&storage, &state, PresetType::System, "system_ceiling");
    choose_preset(
        &storage,
        &state,
        PresetType::Quantifier,
        "quantifier_ceiling",
    );

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "the Action should settle");
    assert!(post_action(&app, "/options").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "/options should settle");

    let game = active_game_of(&state);
    let calls = model.calls();
    let call_of = |role: Role| {
        calls
            .iter()
            .find(|call| call.role == role)
            .unwrap_or_else(|| panic!("the Job makes one {role:?} call"))
    };

    let narrator = call_of(Role::Narrator);
    assert_eq!(
        narrator.settings.max_tokens, 10_000,
        "the call asks for the Max output tokens of the Narration Connection"
    );
    assert_eq!(narrator.settings.temperature, Some(0.3));
    assert_eq!(
        narrator.settings.game,
        Some(game),
        "the call carries the Game the provider reads as its session"
    );

    let quantifier = call_of(Role::Quantifier);
    assert_eq!(
        quantifier.settings.max_tokens, 9_000,
        "the Quantifier call reads the Quantifier slot"
    );
    assert_eq!(
        quantifier.settings.temperature,
        Some(0.5),
        "the Quantifier call reads the Quantifier preset"
    );
    assert_eq!(quantifier.settings.game, Some(game));

    let options = call_of(Role::Options);
    assert_eq!(
        options.settings.max_tokens, 8_000,
        "the Options call reads the Options slot"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 37
#[tokio::test]
async fn test_a_call_under_a_connection_with_no_max_output_asks_for_the_default() {
    let model =
        run_look_and_options_under(|id, model| connection_with_window(id, model, WIDE_WINDOW))
            .await;

    for role in [Role::Narrator, Role::Quantifier, Role::Options] {
        assert_eq!(
            call_of(&model, role).settings.max_tokens,
            DEFAULT_MAX_OUTPUT_TOKENS,
            "the {role:?} call asks for the default Max output tokens, whatever its preset type"
        );
    }
}

// [docs/specs/prompt_presets.md] SCENARIO: 43
#[tokio::test]
async fn test_each_call_asks_for_no_more_than_the_room_its_prompt_leaves() {
    const WINDOW: u32 = 8_192;
    let model =
        run_look_and_options_under(|id, model| connection_with_window(id, model, WINDOW)).await;

    for role in [Role::Narrator, Role::Quantifier, Role::Options] {
        let call = call_of(&model, role);
        let prompt_tokens: usize = call
            .parts
            .iter()
            .map(|part| estimate_tokens(&part.text) + MESSAGE_OVERHEAD_TOKENS)
            .sum();
        let asked = call.settings.max_tokens;
        assert!(
            asked < DEFAULT_MAX_OUTPUT_TOKENS,
            "the {role:?} call asks for less than the default: {asked}"
        );
        assert!(
            prompt_tokens + asked as usize + SAFETY_MARGIN_TOKENS as usize <= WINDOW as usize,
            "the {role:?} prompt of {prompt_tokens} tokens and its {asked} output tokens fit \
             the window with the safety margin"
        );
    }
}

fn call_of(model: &ScriptedModel, role: Role) -> chronicler_engine::test_support::ModelCall {
    model
        .calls()
        .into_iter()
        .find(|call| call.role == role)
        .unwrap_or_else(|| panic!("the Job makes one {role:?} call"))
}

/// Runs "look" and "/options" on Connections of the three slots that `connection` builds,
/// and returns the model that answered the calls.
async fn run_look_and_options_under(
    connection: impl Fn(&str, &str) -> LlmConnection,
) -> Arc<ScriptedModel> {
    let settings = AppSettings {
        connections: vec![
            connection("narration-conn", "narration-model"),
            connection("quantifier-conn", "quantifier-model"),
            connection("options-conn", "options-model"),
        ],
        narration_connection_id: "narration-conn".into(),
        quantifier_connection_id: "quantifier-conn".into(),
        options_connection_id: Some("options-conn".into()),
        ..AppSettings::default()
    };
    let model = Arc::new(
        ScriptedModel::new()
            .turn("You look around.")
            .options("<suggestion>Search the desk</suggestion>"),
    );
    let (app, state, storage) =
        app_with_script_and_agents(Arc::clone(&model), settings, configured_runner);
    for (id, name, preset_type) in [
        ("system_plain", "System Plain", PresetType::System),
        (
            "quantifier_plain",
            "Quantifier Plain",
            PresetType::Quantifier,
        ),
        ("options_plain", "Options Plain", PresetType::Options),
    ] {
        state
            .prompt_preset_service
            .save_preset(&preset_with_parameters(id, name, preset_type, 0.3))
            .expect("save the preset");
        choose_preset(&storage, &state, preset_type, id);
    }

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "the Action should settle");
    assert!(post_action(&app, "/options").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "/options should settle");
    model
}

// [docs/specs/prompt_presets.md] SCENARIO: 35
#[tokio::test]
async fn test_create_with_one_mode_checked_saves_the_preset_for_that_mode_only() {
    let app_state = TestAppBuilder::default_test().build_service();
    let app = build_router(app_state.clone());

    let cases: [(&str, &str, &[NarratorMode]); 4] = [
        (
            "Novel Only",
            "&allowed_mode_novel=true",
            &[NarratorMode::Novel],
        ),
        (
            "IF Only",
            "&allowed_mode_if=true",
            &[NarratorMode::InteractiveFiction],
        ),
        (
            "Both Flags",
            "&allowed_mode_novel=true&allowed_mode_if=true",
            &[NarratorMode::Novel, NarratorMode::InteractiveFiction],
        ),
        (
            "No Flag",
            "",
            &[NarratorMode::Novel, NarratorMode::InteractiveFiction],
        ),
    ];
    for (name, flags, expected) in cases {
        let created = post_form(
            &app,
            "/prompt-presets",
            &format!(
                "name={}&instructions=Modes.&preset_type=system{flags}",
                name.replace(' ', "+")
            ),
        )
        .await;
        assert_answers_nothing(created).await;
        let id = preset_id_by_name(&app_state.prompt_preset_service, name);
        let stored = app_state
            .prompt_preset_service
            .get_preset(&id)
            .unwrap()
            .expect("the created preset is stored");
        let mut modes = stored.allowed_modes.clone();
        modes.sort_by_key(|mode| mode.as_str());
        let mut wanted = expected.to_vec();
        wanted.sort_by_key(|mode| mode.as_str());
        assert_eq!(modes, wanted, "{name}: the stored modes follow the flags");
    }
}

// [docs/specs/prompt_presets.md] SCENARIO: 36
#[tokio::test]
async fn test_each_list_of_the_panel_shows_the_presets_of_its_own_type() {
    let app = TestAppBuilder::default_app();

    for (preset_type, name) in [
        ("system", "ListedSystemPreset"),
        ("quantifier", "ListedQuantifierPreset"),
        ("impersonate", "ListedImpersonatePreset"),
        ("options", "ListedOptionsPreset"),
    ] {
        let created = post_form(
            &app,
            "/prompt-presets",
            &format!("name={name}&instructions=Listed.&preset_type={preset_type}"),
        )
        .await;
        assert_answers_nothing(created).await;
    }

    let panel = fetch_part(&app, "prompt-presets").await;
    let names = [
        ("System Prompts", "ListedSystemPreset"),
        ("Quantifier Prompts", "ListedQuantifierPreset"),
        ("Impersonate Prompts", "ListedImpersonatePreset"),
        ("Options Prompts", "ListedOptionsPreset"),
    ];
    for (heading, own) in names {
        let section = panel_section_html_slice(&panel, heading)
            .unwrap_or_else(|| panic!("the panel holds the {heading} section: {panel}"));
        for (_, listed) in names {
            assert_eq!(
                section.contains(listed),
                listed == own,
                "the {heading} section lists {own} only, not {listed}: {section}"
            );
        }
    }
}

// [docs/specs/prompt_presets.md] SCENARIO: 39
#[tokio::test]
async fn test_prompt_preset_dialogs_show_response_length_for_system_presets_only() {
    let storage = Arc::new(empty_sqlite_storage());
    let mut system_preset = TestPromptPreset::system("sys_mod", "System Moderate");
    system_preset.response_length = Some(ResponseLength::Moderate);
    storage.save_preset(&system_preset).unwrap();
    storage
        .save_preset(&TestPromptPreset::system_default(
            "system_default",
            "Default Test System",
        ))
        .unwrap();
    storage
        .save_preset(&TestPromptPreset::quantifier("quant_edit", "Quant Edit"))
        .unwrap();
    storage
        .save_preset(&TestPromptPreset::impersonate("imp_edit", "Imp Edit"))
        .unwrap();
    storage
        .save_preset(&TestPromptPreset::options("opt_edit", "Opt Edit"))
        .unwrap();

    let app = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build();

    for (preset_type, has_response_length) in [
        ("system", true),
        ("quantifier", false),
        ("impersonate", false),
        ("options", false),
    ] {
        let body = fetch_body(
            &app,
            &format!("/fragment/prompt-presets/new?type={preset_type}"),
        )
        .await;
        assert_eq!(
            body.contains(r#"name="response_length""#),
            has_response_length,
            "Add form for {preset_type} response_length presence: {body}"
        );
        if has_response_length {
            assert!(
                body.contains(r#"<option value="flexible" selected>Flexible</option>"#),
                "System Add form defaults to Flexible selected: {body}"
            );
            for length in ResponseLength::ALL {
                assert!(
                    body.contains(&format!(r#"value="{}""#, length.as_str())),
                    "System Add form lists {}: {body}",
                    length.as_str()
                );
            }
        }
    }

    let sys_edit = fetch_body(&app, "/fragment/prompt-presets/sys_mod/edit").await;
    assert!(
        sys_edit.contains(r#"name="response_length""#),
        "System Edit form renders response_length select: {sys_edit}"
    );
    assert!(
        sys_edit.contains(&format!(
            r#"<option value="moderate" selected>{}</option>"#,
            ResponseLength::Moderate.display_label()
        )),
        "System Edit form selects stored Moderate length: {sys_edit}"
    );

    for non_system in ["quant_edit", "imp_edit", "opt_edit"] {
        let edit = fetch_body(&app, &format!("/fragment/prompt-presets/{non_system}/edit")).await;
        assert!(
            !edit.contains(r#"name="response_length""#),
            "{non_system} Edit form must omit response_length: {edit}"
        );
        let view = fetch_body(&app, &format!("/fragment/prompt-presets/{non_system}/view")).await;
        assert!(
            !view.contains("Response Length"),
            "{non_system} View form must omit Response Length: {view}"
        );
    }

    let sys_view = fetch_body(&app, "/fragment/prompt-presets/sys_mod/view").await;
    assert!(
        sys_view.contains("Response Length")
            && sys_view.contains(ResponseLength::Moderate.display_label()),
        "System View form displays Response Length label: {sys_view}"
    );
    let default_view = fetch_body(&app, "/fragment/prompt-presets/system_default/view").await;
    assert!(
        default_view.contains("Response Length")
            && default_view.contains(ResponseLength::Flexible.display_label()),
        "Default System View form displays Flexible Response Length: {default_view}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 40
#[tokio::test]
async fn test_create_duplicate_and_update_preserve_or_change_response_length() {
    let app_state = TestAppBuilder::default_test().build_service();
    let app = build_router(app_state.clone());

    let created = post_form(
        &app,
        "/prompt-presets",
        "name=Short+Story&instructions=Short.&preset_type=system&response_length=short",
    )
    .await;
    assert_answers_nothing(created).await;
    let source_id = preset_id_by_name(&app_state.prompt_preset_service, "Short Story");

    let edit = fetch_body(&app, &format!("/fragment/prompt-presets/{source_id}/edit")).await;
    assert!(
        edit.contains(r#"<option value="short" selected>"#),
        "created preset edit form selects short: {edit}"
    );

    let duplicated = app
        .clone()
        .oneshot(empty_post_request(&format!(
            "/prompt-presets/{source_id}/duplicate"
        )))
        .await
        .unwrap();
    assert_answers_nothing(duplicated).await;
    let copy_id = preset_id_by_name(&app_state.prompt_preset_service, "Short Story (Copy)");
    let copy_edit = fetch_body(&app, &format!("/fragment/prompt-presets/{copy_id}/edit")).await;
    assert!(
        copy_edit.contains(r#"<option value="short" selected>"#),
        "duplicated preset preserves short: {copy_edit}"
    );

    let updated = post_form(
        &app,
        &format!("/prompt-presets/{copy_id}"),
        "name=Long+Story&instructions=Long.&preset_type=system&response_length=long",
    )
    .await;
    assert_answers_nothing(updated).await;
    let updated_edit = fetch_body(&app, &format!("/fragment/prompt-presets/{copy_id}/edit")).await;
    assert!(
        updated_edit.contains(r#"<option value="long" selected>"#),
        "updated preset selects long: {updated_edit}"
    );

    let kept = post_form(
        &app,
        &format!("/prompt-presets/{copy_id}"),
        "name=Long+Story+Kept&instructions=Kept.&preset_type=system",
    )
    .await;
    assert_answers_nothing(kept).await;
    let kept_edit = fetch_body(&app, &format!("/fragment/prompt-presets/{copy_id}/edit")).await;
    assert!(
        kept_edit.contains(r#"<option value="long" selected>"#),
        "omitting response_length on update keeps stored long: {kept_edit}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 41
#[tokio::test]
async fn test_unknown_or_non_system_response_length_is_rejected_with_400() {
    let storage = Arc::new(empty_sqlite_storage());
    let mut sys = TestPromptPreset::system("sys_editable", "Sys Editable");
    sys.response_length = Some(ResponseLength::Short);
    storage.save_preset(&sys).unwrap();
    storage
        .save_preset(&TestPromptPreset::quantifier(
            "quant_editable",
            "Quant Editable",
        ))
        .unwrap();
    let app_state = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_service();
    let app = build_router(app_state.clone());

    let bad_create = post_form(
        &app,
        "/prompt-presets",
        "name=Bad+Len&instructions=Test.&preset_type=system&response_length=bogus",
    )
    .await;
    assert_eq!(bad_create.status(), StatusCode::BAD_REQUEST);
    assert!(
        app_state
            .prompt_preset_service
            .list_presets(PresetType::System)
            .unwrap()
            .into_iter()
            .all(|preset| preset.name != "Bad Len"),
        "rejected create must not store the preset"
    );

    let bad_update = post_form(
        &app,
        "/prompt-presets/sys_editable",
        "name=Sys+Editable&instructions=Changed.&preset_type=system&response_length=bogus",
    )
    .await;
    assert_eq!(bad_update.status(), StatusCode::BAD_REQUEST);
    assert_eq!(
        app_state
            .prompt_preset_service
            .get_preset("sys_editable")
            .unwrap()
            .unwrap()
            .response_length,
        Some(ResponseLength::Short),
        "rejected update must leave stored response_length unchanged"
    );

    let non_system_create = post_form(
        &app,
        "/prompt-presets",
        "name=Bad+Quant&instructions=Test.&preset_type=quantifier&response_length=short",
    )
    .await;
    assert_eq!(non_system_create.status(), StatusCode::BAD_REQUEST);
    assert!(
        app_state
            .prompt_preset_service
            .list_presets(PresetType::Quantifier)
            .unwrap()
            .into_iter()
            .all(|preset| preset.name != "Bad Quant"),
        "non-System preset with response_length must not be created"
    );

    let non_system_update = post_form(
        &app,
        "/prompt-presets/quant_editable",
        "name=Quant+Editable&instructions=Changed.&preset_type=quantifier&response_length=short",
    )
    .await;
    assert_eq!(non_system_update.status(), StatusCode::BAD_REQUEST);
    assert_eq!(
        app_state
            .prompt_preset_service
            .get_preset("quant_editable")
            .unwrap()
            .unwrap()
            .response_length,
        None
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 42
#[tokio::test]
async fn test_system_response_length_renders_into_narrator_prompts_when_placeholder_is_present() {
    let settings = AppSettings {
        connections: vec![
            connection_with_room("narration-conn", "narration-model"),
            connection_with_room("quantifier-conn", "quantifier-model"),
            connection_with_room("options-conn", "options-model"),
        ],
        narration_connection_id: "narration-conn".into(),
        quantifier_connection_id: "quantifier-conn".into(),
        options_connection_id: Some("options-conn".into()),
        ..AppSettings::default()
    };
    let model = Arc::new(
        ScriptedModel::new()
            .turn("Flexible response.")
            .turn("Explicit flexible response.")
            .turn("Short response.")
            .turn("Moderate response.")
            .turn("Long response.")
            .turn("No placeholder response.")
            .turn("Impersonated action."),
    );
    let (app, state, storage) =
        app_with_script_and_agents(Arc::clone(&model), settings, configured_runner);

    let cases: [(&str, Option<ResponseLength>, ResponseLength); 5] = [
        ("sys_unset", None, ResponseLength::Flexible),
        (
            "sys_flex",
            Some(ResponseLength::Flexible),
            ResponseLength::Flexible,
        ),
        (
            "sys_short",
            Some(ResponseLength::Short),
            ResponseLength::Short,
        ),
        (
            "sys_mod",
            Some(ResponseLength::Moderate),
            ResponseLength::Moderate,
        ),
        ("sys_long", Some(ResponseLength::Long), ResponseLength::Long),
    ];

    for (id, stored_length, expected_length) in cases {
        let preset = PromptPreset {
            id: id.to_string(),
            name: id.to_string(),
            role: Some("You are a narrator.".to_string()),
            output_format: Some("Response Length:\n{{response_length}}".to_string()),
            preset_type: PresetType::System,
            response_length: stored_length,
            ..PromptPreset::default()
        };
        state.prompt_preset_service.save_preset(&preset).unwrap();
        choose_preset(&storage, &state, PresetType::System, id);

        let before_count = model.calls().len();
        assert!(post_action(&app, "look").await.status().is_success());
        assert!(
            wait_settled(&state, 2000).await,
            "{id} Action should settle"
        );

        let calls = model.calls();
        let narrator_call = calls[before_count..]
            .iter()
            .find(|call| call.role == Role::Narrator)
            .expect("the Action makes one Narrator call");
        let full_prompt: String = narrator_call
            .parts
            .iter()
            .map(|part| part.text.as_str())
            .collect::<Vec<_>>()
            .join("\n");
        assert!(
            full_prompt.contains(expected_length.prompt_text()),
            "{id}: Narrator call must contain {expected_length:?} instruction: {full_prompt}",
        );
        assert!(
            !full_prompt.contains("{{response_length}}"),
            "{id}: Narrator call must not leave unrendered placeholder: {full_prompt}"
        );
    }

    let no_placeholder = PromptPreset {
        id: "sys_no_placeholder".to_string(),
        name: "No Placeholder".to_string(),
        role: Some("You are a narrator.".to_string()),
        output_format: Some("Write plain prose.".to_string()),
        preset_type: PresetType::System,
        response_length: Some(ResponseLength::Short),
        ..PromptPreset::default()
    };
    state
        .prompt_preset_service
        .save_preset(&no_placeholder)
        .unwrap();
    choose_preset(&storage, &state, PresetType::System, "sys_no_placeholder");

    let before_noop = model.calls().len();
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);
    let noop_calls = model.calls();
    let noop_call = noop_calls[before_noop..]
        .iter()
        .find(|call| call.role == Role::Narrator)
        .expect("missing-placeholder Action makes one Narrator call");
    let noop_prompt: String = noop_call
        .parts
        .iter()
        .map(|part| part.text.as_str())
        .collect::<Vec<_>>()
        .join("\n");
    assert!(
        !noop_prompt.contains(ResponseLength::Short.prompt_text())
            && !noop_prompt.contains("{{response_length}}"),
        "missing placeholder must be a silent no-op: {noop_prompt}"
    );

    let before_imp = model.calls().len();
    assert!(
        post_action(&app, "/impersonate")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await);
    let imp_calls = model.calls();
    let imp_call = imp_calls[before_imp..]
        .iter()
        .find(|call| call.role == Role::Narrator)
        .expect("/impersonate makes one Narrator-slot call");
    let imp_prompt: String = imp_call
        .parts
        .iter()
        .map(|part| part.text.as_str())
        .collect::<Vec<_>>()
        .join("\n");
    assert!(
        !imp_prompt.contains(ResponseLength::Short.prompt_text())
            && !imp_prompt.contains("{{response_length}}"),
        "Impersonate must not inject System preset response length: {imp_prompt}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 38
#[tokio::test]
async fn test_cards_mark_presets_used_by_the_active_game() {
    use chronicler_engine::domain::model::game::{GameSettings, PresetSelection};

    let (app, state, _storage, second_id) = two_game_app();
    let first_id = active_game_of(&state);
    let duplicate = app
        .clone()
        .oneshot(empty_post_request(
            "/prompt-presets/system_default/duplicate",
        ))
        .await
        .unwrap();
    assert_answers_nothing(duplicate).await;
    let copy_id = preset_id_by_name(&state.prompt_preset_service, "Default Test System (Copy)");

    let first = state
        .game_catalogue
        .game(first_id)
        .unwrap()
        .expect("the first Game exists");
    state
        .game_catalogue
        .save_game_settings(
            first.id,
            &first.display_name,
            GameSettings {
                presets: PresetSelection {
                    system_id: copy_id.clone(),
                    ..first.settings.presets.clone()
                },
                ..first.settings.clone()
            },
        )
        .expect("the first Game switches to the copy");

    let panel = fetch_part(&app, "prompt-presets").await;
    let copy_card = preset_card_slice(&panel, &copy_id);
    assert!(
        copy_card.contains("Used by this Game") && copy_card.contains("Make Novel default"),
        "the copy used by the active Game carries Used by this Game and Make Novel default: {copy_card}"
    );
    let default_card = preset_card_slice(&panel, "system_default");
    assert!(
        default_card.contains("Novel default")
            && default_card.contains("Built-in")
            && !default_card.contains("Used by this Game"),
        "the Mode default keeps Novel default and Built-in without Used by this Game: {default_card}"
    );

    let switched = app
        .clone()
        .oneshot(empty_post_request(&format!("/games/{second_id}/switch")))
        .await
        .unwrap();
    assert_answers_nothing(switched).await;
    let after_switch = fetch_part(&app, "prompt-presets").await;
    let default_after = preset_card_slice(&after_switch, "system_default");
    assert!(
        default_after.contains("Used by this Game"),
        "switching to a Game using the Mode default marks it Used by this Game: {default_after}"
    );
    let copy_after = preset_card_slice(&after_switch, &copy_id);
    assert!(
        !copy_after.contains("Used by this Game"),
        "switching away removes Used by this Game from the first Game's copy: {copy_after}"
    );

    let no_game_app = TestAppBuilder::default_test()
        .storage(Arc::new(empty_sqlite_storage()))
        .skip_seeding(true)
        .build();
    let no_game_panel = fetch_part(&no_game_app, "prompt-presets").await;
    assert!(
        !no_game_panel.contains("Used by this Game"),
        "with no active Game, no card carries Used by this Game: {no_game_panel}"
    );
}
