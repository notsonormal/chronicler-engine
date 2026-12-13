use std::sync::Arc;

use axum::body::Body;
use axum::http::{self, Request, StatusCode};
use tower::util::ServiceExt;

use chronicler_engine::adapters::driven::storage::{Storage, StorageCall, TestOverride};
use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::adapters::driving::http::builders::router::build_router;
use chronicler_engine::application::prompt_preset_service::PromptPresetService;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::generation_parameters::GenerationParameters;
use chronicler_engine::domain::model::prompt_preset::{ModeTaggedPresetType, PresetType, PromptPreset};
use chronicler_engine::application::prompting::token_budget::MAX_CONTEXT_TOKENS;
use chronicler_engine::domain::model::settings::{
    AppSettings, LlmConnection, NarratorMode, DEFAULT_AGENT_MAX_TOKENS, DEFAULT_MAX_TOKENS,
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
use crate::SettingsTestGuard;

fn assert_one_error_message_holding(body: &str, failure_text: &str) {
    assert!(
        body.starts_with(r#"<div class="error-message">"#)
            && body.ends_with("</div>")
            && body.matches("<div").count() == 1,
        "the body is one error-message element: {body}"
    );
    assert!(
        body.contains(failure_text),
        "the body holds the text of the failure: {body}"
    );
}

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

/// Read through the preset module, not scraped from the panel: a name match
/// against the panel's text can hit a truncated or escaped form.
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

/// Cards carry no data-id, so the slice is located via the always-rendered
/// duplicate URL.
fn preset_card_slice<'a>(body: &'a str, preset_id: &str) -> &'a str {
    let anchor = format!(r#"hx-post="/prompt-presets/{preset_id}/duplicate""#);
    preset_card_html_slice(body, &anchor)
        .unwrap_or_else(|| panic!("preset card for {preset_id} missing: no duplicate button"))
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.1
#[tokio::test]
async fn test_prompt_presets_panel_renders_full_surface() {
    let _guard = SettingsTestGuard::new();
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
    // Default test fixture seeds one default system preset; the spec assumes a
    // default quantifier preset is also present, but the fixture does not seed one.
    assert!(body.contains("preset-card"));
    assert!(
        body.contains(r#"id="preset-card-system_default""#),
        "a card carries a stable id, so a load keeps it: {body}"
    );
    assert!(body.contains("Default"));
    assert!(body.contains("<h2>Impersonate Prompts</h2>"));
    assert!(body.contains("Add Impersonate Prompt Preset"));
    assert!(
        !body.contains("<form") && !body.contains("<textarea"),
        "the panel holds no form that waits for a Save: {body}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.28
#[tokio::test]
async fn test_prompt_presets_add_controls_open_the_dialog() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.42
#[tokio::test]
async fn test_prompt_preset_add_form_is_a_dialog_fragment_for_its_type() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.43
#[tokio::test]
async fn test_prompt_preset_add_form_of_an_unknown_type_is_refused() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.4
#[tokio::test]
async fn test_prompt_preset_edit_form_renders_for_non_default() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.5
#[tokio::test]
async fn test_prompt_preset_edit_form_missing_returns_error() {
    let _guard = SettingsTestGuard::new();
    let app = TestAppBuilder::default_app();

    let response = app
        .oneshot(get_request("/fragment/prompt-presets/does-not-exist/edit"))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::NOT_FOUND);
    let body = body_text(response).await;
    assert_eq!(
        body,
        "<div class=\"error-message\">The form was not opened: Preset not found.</div>"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.6
#[tokio::test]
async fn test_prompt_preset_edit_form_default_returns_error() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.7
#[tokio::test]
async fn test_prompt_preset_view_form_renders_for_default() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.8
#[tokio::test]
async fn test_prompt_preset_view_form_missing_returns_error() {
    let _guard = SettingsTestGuard::new();
    let app = TestAppBuilder::default_app();

    let response = app
        .oneshot(get_request("/fragment/prompt-presets/does-not-exist/view"))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::NOT_FOUND);
    let body = body_text(response).await;
    assert_eq!(
        body,
        "<div class=\"error-message\">The form was not opened: Preset not found.</div>"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.9
#[tokio::test]
async fn test_create_system_preset_renders_panel() {
    let _guard = SettingsTestGuard::new();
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
    assert!(body.contains("Set Active"));
    assert!(body.contains("Edit"));
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.10
#[tokio::test]
async fn test_create_quantifier_preset_renders_panel() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.11
#[tokio::test]
async fn test_create_preset_invalid_type_returns_error() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.12
#[tokio::test]
async fn test_create_preset_missing_type_returns_422() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.13
#[tokio::test]
async fn test_create_preset_reports_save_failure() {
    let _guard = SettingsTestGuard::new();
    let mut app_state = TestAppBuilder::default_test().build_service();
    app_state.prompt_preset_service =
        PromptPresetService::new(Arc::new(empty_sqlite_storage().with_failure(
            StorageCall::SavePreset,
            TestOverride::internal("preset save failure"),
        )));
    let app = build_router(app_state);

    let response = post_form(
        &app,
        "/prompt-presets",
        "name=Fail+Preset&instructions=Will+fail.&preset_type=system",
    )
    .await;
    assert_eq!(response.status(), StatusCode::INTERNAL_SERVER_ERROR);
    let body = body_text(response).await;
    assert_one_error_message_holding(&body, "preset save failure");
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.14
#[tokio::test]
async fn test_update_preset_renders_card_with_new_name() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.15
#[tokio::test]
async fn test_update_missing_preset_returns_error() {
    let _guard = SettingsTestGuard::new();
    let app = TestAppBuilder::default_app();

    let response = post_form(
        &app,
        "/prompt-presets/does-not-exist",
        "name=Updated&instructions=Updated.&preset_type=system",
    )
    .await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert_eq!(
        body,
        "<div class=\"error-message\">The preset &quot;Updated&quot; was not saved: Preset not found.</div>"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.16
#[tokio::test]
async fn test_update_preset_ignores_form_preset_type() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.17
#[tokio::test]
async fn test_update_default_preset_returns_error() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.18
#[tokio::test]
async fn test_delete_non_default_preset_returns_empty_body() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.19
#[tokio::test]
async fn test_delete_missing_preset_returns_error() {
    let _guard = SettingsTestGuard::new();
    let app = TestAppBuilder::default_app();

    let response = app
        .oneshot(empty_post_request("/prompt-presets/does-not-exist/delete"))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert_eq!(
        body,
        "<div class=\"error-message\">The preset was not deleted: Preset not found.</div>"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.20
#[tokio::test]
async fn test_delete_default_preset_returns_error() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.37
#[tokio::test]
async fn test_delete_refuses_a_preset_referenced_as_a_mode_default() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.37
#[tokio::test]
async fn test_delete_refuses_a_preset_named_only_by_the_quantifier_or_impersonate_slot() {
    for preset_type in [
        ModeTaggedPresetType::Quantifier,
        ModeTaggedPresetType::Impersonate,
    ] {
        let _guard = SettingsTestGuard::new();
        let storage = Arc::new(empty_sqlite_storage());
        storage
            .save_preset(&PromptPreset {
                id: "slot_ref".to_string(),
                name: "Slot Ref".to_string(),
                instructions: Some("Slot.".to_string()),
                is_default: false,
                preset_type: preset_type.into(),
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.38
#[tokio::test]
async fn test_delete_refuses_the_active_options_default() {
    let _guard = SettingsTestGuard::new();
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

    let activate = app
        .clone()
        .oneshot(empty_post_request(
            "/prompt-presets/options_custom/activate",
        ))
        .await
        .unwrap();
    assert_eq!(activate.status(), StatusCode::OK);

    let response = app
        .oneshot(empty_post_request("/prompt-presets/options_custom/delete"))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert!(
        body.contains("Preset is the default Options preset; change the default before deleting"),
        "the refusal must name the Options default: {body}"
    );
    assert!(
        app_state
            .prompt_preset_service
            .get_preset("options_custom")
            .unwrap()
            .is_some(),
        "the active Options preset must not be deleted"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.41
#[tokio::test]
async fn test_delete_preset_storage_failure_answers_non_2xx_and_keeps_the_preset() {
    let _guard = SettingsTestGuard::new();
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    storage
        .save_preset(&TestPromptPreset::system("doomed_ref", "Doomed"))
        .expect("seed a system preset");
    let app_state = TestAppBuilder::default_test()
        .storage(Arc::new(storage))
        .build_service();
    let app = build_router(app_state);

    failures.set(
        StorageCall::DeletePreset,
        TestOverride::internal("preset delete failure"),
    );

    let response = app
        .clone()
        .oneshot(empty_post_request("/prompt-presets/doomed_ref/delete"))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::INTERNAL_SERVER_ERROR);
    let body = body_text(response).await;
    assert_one_error_message_holding(&body, "preset delete failure");

    failures.clear(StorageCall::DeletePreset);

    let panel_body = fetch_part(&app, "prompt-presets").await;
    assert!(
        panel_body.contains("Doomed"),
        "the preset must stay stored: {panel_body}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.40
#[tokio::test]
async fn test_delete_refuses_a_preset_that_a_game_uses_and_names_the_count() {
    use chronicler_engine::domain::model::game::{Game, GameSettings, PresetSelection};

    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.21
#[tokio::test]
async fn test_duplicate_preset_renders_panel_with_copy() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.22
#[tokio::test]
async fn test_duplicate_missing_preset_returns_error() {
    let _guard = SettingsTestGuard::new();
    let app = TestAppBuilder::default_app();

    let response = app
        .oneshot(empty_post_request(
            "/prompt-presets/does-not-exist/duplicate",
        ))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert_eq!(
        body,
        "<div class=\"error-message\">The preset was not duplicated: Preset not found.</div>"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.23
#[tokio::test]
async fn test_activate_system_preset_renders_active_badge() {
    let _guard = SettingsTestGuard::new();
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
            "/prompt-presets/{preset_id}/activate"
        )))
        .await
        .unwrap();
    let body = panel_after(&app, response).await;
    // A check over the whole panel could pass on another preset's badge.
    let card = preset_card_slice(&body, &preset_id);
    assert!(
        card.contains("Active · Novel"),
        "activated preset's card must carry the Active · Novel badge"
    );
    assert!(
        !card.contains("Set Active (Novel)"),
        "activated preset's card must hide its Set Active (Novel) button once active"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.24
#[tokio::test]
async fn test_activate_missing_preset_returns_error() {
    let _guard = SettingsTestGuard::new();
    let app = TestAppBuilder::default_app();

    let response = app
        .oneshot(empty_post_request(
            "/prompt-presets/does-not-exist/activate",
        ))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert_eq!(
        body,
        "<div class=\"error-message\">The preset was not activated: Preset not found.</div>"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.25
#[tokio::test]
async fn test_activate_refuses_preset_not_allowed_for_mode() {
    use chronicler_engine::domain::model::prompt_preset::{PresetType, PromptPreset};

    let _guard = SettingsTestGuard::new();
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

    let app = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build();

    let response = app
        .oneshot(empty_post_request("/prompt-presets/if-only/activate"))
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert_eq!(
        body,
        "<div class=\"error-message\">The preset &quot;IF Only&quot; was not activated: Preset not allowed for novel mode.</div>"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.25
#[tokio::test]
async fn test_activate_if_only_preset_via_if_mode_populates_if_bundle() {
    use chronicler_engine::domain::model::prompt_preset::{PresetType, PromptPreset};

    let _guard = SettingsTestGuard::new();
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
            "/prompt-presets/if-only/activate?mode=interactive_fiction",
        ))
        .await
        .unwrap();
    let body = panel_after(&app, response).await;
    assert!(
        body.contains("Active · Interactive Fiction"),
        "IF activation must badge the preset Active · Interactive Fiction"
    );

    let settings = app_state.settings_service.get_settings().unwrap();
    let if_bundle = settings
        .mode_preset_registry
        .bundle_for(NarratorMode::InteractiveFiction);
    assert_eq!(
        if_bundle.system_prompt_preset_id, "if-only",
        "IF activation must write the IF bundle's system slot"
    );
    let novel_bundle = settings
        .mode_preset_registry
        .bundle_for(NarratorMode::Novel);
    assert_eq!(
        novel_bundle.system_prompt_preset_id, novel_before,
        "IF activation must not touch the Novel bundle"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.26
#[tokio::test]
async fn test_panel_gates_activation_buttons_by_allowed_modes() {
    use chronicler_engine::domain::model::prompt_preset::{PresetType, PromptPreset};

    let _guard = SettingsTestGuard::new();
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

    let app = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build();

    let body = fetch_part(&app, "prompt-presets").await;
    assert!(
        body.contains(r#"hx-post="/prompt-presets/if-only/activate?mode=interactive_fiction""#),
        "IF-only preset must render an IF activation button"
    );
    assert!(
        !body.contains(r#"hx-post="/prompt-presets/if-only/activate?mode=novel""#),
        "IF-only preset must not render a Novel activation button"
    );
}

// The click handling between the hops is wiring, which no server response can
// observe.
// [docs/specs/prompt_presets.md] SCENARIO: 21.27
#[tokio::test]
async fn test_allowed_modes_duplicate_edit_save_chain_http() {
    let _guard = SettingsTestGuard::new();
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
        card.contains("Set Active (Interactive Fiction)"),
        "the saved card must offer Set Active (Interactive Fiction): {card}"
    );
    assert!(
        card.contains("Set Active (Novel)"),
        "the saved card must still offer Set Active (Novel): {card}"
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.45
#[tokio::test]
async fn test_edit_form_checks_only_the_modes_the_preset_allows() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.29
#[tokio::test]
async fn test_create_preset_duplicate_name_in_category_is_refused() {
    let _guard = SettingsTestGuard::new();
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
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.30
#[tokio::test]
async fn test_create_preset_case_and_space_variant_is_refused() {
    let _guard = SettingsTestGuard::new();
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
        "name=++alpha++&instructions=Second.&preset_type=system",
    )
    .await;
    assert_eq!(
        second.status(),
        StatusCode::BAD_REQUEST,
        "a case-and-space variant must be refused"
    );
    let body = body_text(second).await;
    assert!(
        body.contains("A system preset named") && body.contains("already exists"),
        "the refusal says a system preset with that name already exists: {body}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.31
#[tokio::test]
async fn test_create_preset_same_name_in_another_category_is_allowed() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.32
#[tokio::test]
async fn test_update_preset_keeps_its_own_name() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.33
#[tokio::test]
async fn test_duplicate_same_preset_twice_yields_distinct_copies() {
    let _guard = SettingsTestGuard::new();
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
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.34
#[tokio::test]
async fn test_update_preset_onto_sibling_name_is_refused() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.35
#[tokio::test]
async fn test_prompt_presets_panel_renders_options_section() {
    let _guard = SettingsTestGuard::new();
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
        card.contains("Set Active</button>"),
        "an Options card must offer a single Set Active button: {card}"
    );
    assert!(
        !card.contains("Set Active (Novel)") && !card.contains("Set Active (Interactive Fiction)"),
        "an Options card must not offer mode-specific activation: {card}"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.36
#[tokio::test]
async fn test_activate_options_preset_sets_the_settings_default() {
    let _guard = SettingsTestGuard::new();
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
            "/prompt-presets/options_custom/activate",
        ))
        .await
        .unwrap();
    let body = panel_after(&app, response).await;

    let card = preset_card_slice(&body, "options_custom");
    assert!(
        card.contains(r#"badge primary">Active"#),
        "the activated Options card must carry the Active badge: {card}"
    );
    assert!(
        !card.contains("Set Active</button>"),
        "an active Options preset must hide its Set Active button: {card}"
    );

    let settings = app_state.settings().expect("settings read should succeed");
    assert_eq!(settings.active_options_prompt_preset_id, "options_custom");
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.39
#[tokio::test]
async fn test_update_preset_storage_failure_answers_non_2xx_and_keeps_the_preset() {
    let _guard = SettingsTestGuard::new();
    let storage = empty_sqlite_storage();
    let (storage, failures) = storage.with_test_failures();
    storage
        .save_preset(&TestPromptPreset::system("original_ref", "Original"))
        .expect("seed a system preset");
    let app = TestAppBuilder::default_test()
        .storage(Arc::new(storage))
        .build_service();
    let app = build_router(app);

    failures.set(
        StorageCall::SavePreset,
        TestOverride::internal("preset save failure"),
    );

    let response = post_form(
        &app,
        "/prompt-presets/original_ref",
        "name=Changed&instructions=Updated.&preset_type=system",
    )
    .await;
    assert_eq!(
        response.status(),
        StatusCode::INTERNAL_SERVER_ERROR,
        "a failed update must answer non-2xx, not a 200 card replacement"
    );
    let body = body_text(response).await;
    assert_one_error_message_holding(&body, "preset save failure");
    assert!(
        body.contains("The preset &quot;Changed&quot; was not saved"),
        "the sentence names the typed name: {body}"
    );
    assert!(
        !body.contains("Original"),
        "the sentence does not name the stored name: {body}"
    );
    assert!(
        !body.contains("preset-card"),
        "a failed update must not swap the card into the response: {body}"
    );

    failures.clear(StorageCall::SavePreset);

    let panel_body = fetch_part(&app, "prompt-presets").await;
    assert!(
        panel_body.contains("Original"),
        "the stored preset must keep its original name: {panel_body}"
    );
}

fn preset_with_parameters(
    id: &str,
    name: &str,
    preset_type: PresetType,
    max_tokens: Option<u32>,
    temperature: f64,
) -> PromptPreset {
    PromptPreset {
        id: id.to_string(),
        name: name.to_string(),
        role: Some(format!("You are a test {name}.")),
        preset_type,
        parameters: GenerationParameters {
            max_tokens,
            temperature: Some(temperature),
            ..Default::default()
        },
        ..PromptPreset::default()
    }
}

fn connection_with_ceiling(id: &str, model: &str, ceiling: u32) -> LlmConnection {
    LlmConnection {
        max_tokens_ceiling: Some(ceiling),
        ..mock_connection(id, model)
    }
}

/// No ceiling, and a window that leaves room for the largest default response length.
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.44
#[tokio::test]
async fn test_preset_parameters_and_connection_ceilings_set_the_calls_http() {
    let settings = AppSettings {
        connections: vec![
            connection_with_ceiling("narration-conn", "narration-model", 700),
            connection_with_ceiling("quantifier-conn", "quantifier-model", 600),
            connection_with_ceiling("options-conn", "options-model", 500),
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
            Some(900),
            0.3,
        ))
        .expect("save the System preset");
    state
        .prompt_preset_service
        .save_preset(&preset_with_parameters(
            "quantifier_ceiling",
            "Quantifier Ceiling",
            PresetType::Quantifier,
            Some(900),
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
        narrator.settings.max_tokens, 700,
        "the Narration ceiling lowers the preset's 900 tokens"
    );
    assert_eq!(narrator.settings.temperature, Some(0.3));
    assert_eq!(
        narrator.settings.game,
        Some(game),
        "the call carries the Game the provider reads as its session"
    );

    let quantifier = call_of(Role::Quantifier);
    assert_eq!(
        quantifier.settings.max_tokens, 600,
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
        options.settings.max_tokens, 500,
        "the Options call reads the Options slot"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.48
#[tokio::test]
async fn test_a_call_whose_preset_sets_no_response_length_asks_for_the_default_of_its_type() {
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
            .save_preset(&preset_with_parameters(id, name, preset_type, None, 0.3))
            .expect("save the preset");
        choose_preset(&storage, &state, preset_type, id);
    }

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "the Action should settle");
    assert!(post_action(&app, "/options").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "/options should settle");

    let calls = model.calls();
    let call_of = |role: Role| {
        calls
            .iter()
            .find(|call| call.role == role)
            .unwrap_or_else(|| panic!("the Job makes one {role:?} call"))
    };

    assert_eq!(
        call_of(Role::Narrator).settings.max_tokens,
        DEFAULT_MAX_TOKENS,
        "the Narrator call asks for the default of the System preset type"
    );
    assert_eq!(
        call_of(Role::Quantifier).settings.max_tokens,
        DEFAULT_AGENT_MAX_TOKENS,
        "the Quantifier call asks for the default of the Quantifier preset type"
    );
    assert_eq!(
        call_of(Role::Options).settings.max_tokens,
        DEFAULT_AGENT_MAX_TOKENS,
        "the Options call asks for the default of the Options preset type"
    );
}

// [docs/specs/prompt_presets.md] SCENARIO: 21.46
#[tokio::test]
async fn test_create_with_one_mode_checked_saves_the_preset_for_that_mode_only() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/prompt_presets.md] SCENARIO: 21.47
#[tokio::test]
async fn test_each_list_of_the_panel_shows_the_presets_of_its_own_type() {
    let _guard = SettingsTestGuard::new();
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
