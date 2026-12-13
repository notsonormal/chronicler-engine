use std::sync::Arc;

use crate::application::errors::ApplicationError;
use crate::application::prompt_preset_service::PromptPresetService;
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};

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

    assert!(matches!(error, ApplicationError::Validation(_)));
    assert!(error.to_string().contains("`stream`"), "{error}");
    assert!(storage.get_preset("bad").unwrap().is_none());
}
