use std::sync::Arc;

use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::settings::NarratorMode;
use crate::adapters::driving::http::prompt_presets::handlers::{PresetForm, update_preset_handler};
use crate::adapters::driven::storage::Storage;
use crate::test_support::TestPromptPreset;
use crate::test_support::body_text;

fn make_test_app_state_with_preset(
    preset: PromptPreset,
) -> crate::adapters::driving::http::AppState {
    make_test_app_state_with_storage(Arc::new(Storage::new_in_memory()), preset)
}

fn make_test_app_state_with_storage(
    storage: Arc<Storage>,
    preset: PromptPreset,
) -> crate::adapters::driving::http::AppState {
    let _ = storage.save_preset(&preset);

    let wired = crate::bootstrap::wiring::build_app_graph_for_tests(
        Arc::clone(&storage),
        None,
        None,
        Vec::new(),
    )
    .expect("build_app_graph_for_tests should succeed");
    crate::adapters::driving::http::AppState::from_wired(wired)
}

#[tokio::test]
async fn test_update_preset_sets_allowed_modes_from_form() {
    let preset = TestPromptPreset::system("custom", "Custom");
    let app_state = make_test_app_state_with_preset(preset.clone());
    assert!(preset.allows(NarratorMode::Novel));

    let response = update_preset_handler(
        axum::extract::State(app_state.clone()),
        axum::extract::Path("custom".to_string()),
        axum::extract::Form(PresetForm {
            name: "Custom".into(),
            instructions: Some("Updated.".into()),
            preset_type: "system".into(),
            allowed_mode_if: true,
            ..Default::default()
        }),
    )
    .await;
    let body = body_text(response).await;
    assert!(
        !body.contains("error-message"),
        "update should succeed: {body}"
    );

    let stored = app_state
        .prompt_preset_service
        .get_preset("custom")
        .unwrap()
        .expect("preset still present");
    assert!(
        !stored.allows(NarratorMode::Novel),
        "novel flag must be cleared"
    );
    assert!(stored.allows(NarratorMode::InteractiveFiction));
}
