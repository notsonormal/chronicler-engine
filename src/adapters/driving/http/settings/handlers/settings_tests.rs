use std::sync::Arc;
use axum::Form;
use axum::extract::Path;

use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::settings::{AppSettings, LlmConnection, TextCheckMode};
use crate::adapters::driving::http::settings::handlers::{
    delete_connection_handler, save_text_check_handler, TextCheckForm,
};
use crate::adapters::driving::http::AppState;
use crate::adapters::driven::storage::Storage;
use crate::bootstrap::wiring::build_app_graph_for_tests;

use crate::test_support::{body_text, test_connection};

fn make_test_app_state() -> AppState {
    make_app_state_with_settings(AppSettings::default())
}

fn make_app_state_with_settings(settings: AppSettings) -> AppState {
    let storage = Arc::new(Storage::new_in_memory());
    storage
        .save_settings(&settings)
        .expect("save_settings should succeed");
    let wired = build_app_graph_for_tests(Arc::clone(&storage), None, None)
        .expect("build_app_graph_for_tests should succeed");
    AppState::from_wired(wired)
}

fn mock_connection(id: &str, name: &str) -> LlmConnection {
    LlmConnection {
        name: name.into(),
        model: "mock-model".into(),
        ..test_connection(id, LlmBackendType::Mock)
    }
}

#[tokio::test]
async fn test_save_text_check_handler_grammar_mode() {
    let app_state = make_test_app_state();
    let form = TextCheckForm {
        check_mode: "grammar".into(),
        enable_auto_check: false,
    };

    let _response =
        save_text_check_handler(axum::extract::State(app_state.clone()), Form(form)).await;

    let settings = app_state.settings().expect("settings read should succeed");
    assert_eq!(settings.text_check.mode, TextCheckMode::Grammar);
    assert!(!settings.text_check.enable_auto_check);
}

#[tokio::test]
async fn test_save_text_check_handler_spell_grammar_mode() {
    let app_state = make_test_app_state();
    let form = TextCheckForm {
        check_mode: "spell_grammar".into(),
        enable_auto_check: true,
    };

    let _response =
        save_text_check_handler(axum::extract::State(app_state.clone()), Form(form)).await;

    let settings = app_state.settings().expect("settings read should succeed");
    assert_eq!(settings.text_check.mode, TextCheckMode::SpellGrammar);
    assert!(settings.text_check.enable_auto_check);
}

#[tokio::test]
async fn test_delete_connection_handler_refuses_while_quantifier_uses_it() {
    let settings = AppSettings {
        connections: vec![
            mock_connection("conn-1", "First"),
            mock_connection("conn-2", "Second"),
        ],
        narration_connection_id: "conn-1".into(),
        quantifier_connection_id: "conn-1".into(),
        ..AppSettings::default()
    };
    let app_state = make_app_state_with_settings(settings);

    let response = delete_connection_handler(
        axum::extract::State(app_state.clone()),
        Path("conn-1".into()),
    )
    .await;

    let body = body_text(response).await;
    assert!(
        body.contains("Narrator and Quantifier use this connection"),
        "the refusal must name both roles: {body}"
    );

    let settings = app_state.settings().expect("settings read should succeed");
    assert_eq!(settings.connections.len(), 2);
}
