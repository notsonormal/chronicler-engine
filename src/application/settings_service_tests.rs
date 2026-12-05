use std::sync::Arc;

use crate::adapters::driven::storage::Storage;
use crate::application::settings_service::SettingsService;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::settings::{AppSettings, LlmConnection};
use crate::test_support::test_connection;

fn mock_connection(id: &str, name: &str) -> LlmConnection {
    LlmConnection {
        name: name.to_string(),
        model: "mock-model".to_string(),
        ..test_connection(id, LlmBackendType::Mock)
    }
}

fn make_service() -> (SettingsService, Arc<Storage>) {
    let storage = Arc::new(Storage::new_in_memory());
    let settings = AppSettings {
        connections: vec![mock_connection("conn-alpha", "Alpha")],
        narration_connection_id: "conn-alpha".to_string(),
        quantifier_connection_id: "conn-alpha".to_string(),
        ..AppSettings::default()
    };
    storage
        .save_settings(&settings)
        .expect("save_settings should succeed");
    (SettingsService::new(Arc::clone(&storage)), storage)
}

#[test]
fn test_update_connection_keeps_own_name() {
    let (service, _storage) = make_service();

    let (updated, is_narrator, is_quantifier) = service
        .update_connection("conn-alpha", |connection| {
            connection.name = "Alpha".to_string();
            connection.model = "changed-model".to_string();
        })
        .expect("keeping the connection's own name must succeed");

    assert_eq!(updated.name, "Alpha");
    assert_eq!(updated.model, "changed-model");
    assert!(is_narrator);
    assert!(is_quantifier);
}
