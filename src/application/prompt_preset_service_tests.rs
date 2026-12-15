use std::sync::Arc;

use crate::application::prompt_preset_service::{PresetEdit, PromptPresetService};
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::settings::ResponseLength;

type Storage = crate::adapters::driven::storage::Storage;

fn make_service() -> (PromptPresetService, Arc<Storage>) {
    let storage = Arc::new(Storage::new_in_memory());
    let service = PromptPresetService::new(Arc::clone(&storage));
    (service, storage)
}

fn system_preset(id: &str, name: &str) -> PromptPreset {
    PromptPreset {
        id: id.to_string(),
        name: name.to_string(),
        preset_type: PresetType::System,
        ..Default::default()
    }
}

#[test]
fn test_save_preset_refuses_an_engine_key_in_the_custom_parameters_and_names_it() {
    let (service, storage) = make_service();
    let mut preset = system_preset("bad", "Bad");
    preset
        .parameters
        .custom
        .insert("stream".to_string(), serde_json::json!(true));

    let error = service.save_preset(&preset).unwrap_err();

    assert!(matches!(
        error,
        crate::application::errors::ApplicationError::Refused(_)
    ));
    assert!(error.to_string().contains("`stream`"), "{error}");
    assert!(storage.get_preset("bad").unwrap().is_none());
}

#[test]
fn test_edit_preset_updates_or_preserves_response_length() {
    let (service, _storage) = make_service();
    let mut preset = system_preset("len", "Length");
    preset.response_length = Some(ResponseLength::Short);
    service.save_preset(&preset).unwrap();

    let kept = service
        .edit_preset(
            "len",
            PresetEdit {
                name: "Length".to_string(),
                role: None,
                instructions: Some("Updated.".to_string()),
                writing_style: None,
                output_format: None,
                allowed_modes: None,
                response_length: None,
            },
        )
        .unwrap();
    assert_eq!(kept.response_length, Some(ResponseLength::Short));

    let updated = service
        .edit_preset(
            "len",
            PresetEdit {
                name: "Length".to_string(),
                role: None,
                instructions: Some("Updated.".to_string()),
                writing_style: None,
                output_format: None,
                allowed_modes: None,
                response_length: Some(ResponseLength::Long),
            },
        )
        .unwrap();
    assert_eq!(updated.response_length, Some(ResponseLength::Long));
}
