use std::sync::Arc;

use crate::adapters::driven::storage::Storage;
use crate::application::connection_test_service::{
    ConnectionTestService, ConnectionTestResult, ProviderFactory,
};
use crate::application::errors::ApplicationError;
use crate::application::ports::llm_provider::{LlmCallFailure, LlmCallResult, LlmProvider};
use crate::application::settings_service::SettingsService;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::settings::{AppSettings, LlmConnection};
use crate::test_support::test_connection;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::prompt_part::PromptPart;

fn mock_connection(id: &str, model: &str) -> LlmConnection {
    LlmConnection {
        model: model.to_string(),
        ..test_connection(id, LlmBackendType::Mock)
    }
}

fn make_service(factory: ProviderFactory) -> (ConnectionTestService, Arc<Storage>) {
    let storage = Arc::new(Storage::new_in_memory());
    let settings = AppSettings {
        connections: vec![mock_connection("conn-alpha", "mock-model-a")],
        narration_connection_id: "conn-alpha".to_string(),
        quantifier_connection_id: "conn-alpha".to_string(),
        ..AppSettings::default()
    };
    storage
        .save_settings(&settings)
        .expect("save_settings should succeed");
    (
        ConnectionTestService::new(SettingsService::new(Arc::clone(&storage)), factory),
        storage,
    )
}

fn run_saved(service: &ConnectionTestService) -> Result<ConnectionTestResult, ApplicationError> {
    service.test_saved_connection("conn-alpha")
}

struct RecordingProvider {
    seen: Arc<std::sync::Mutex<Vec<CallSettings>>>,
}

impl LlmProvider for RecordingProvider {
    fn model(&self) -> &str {
        "recording-model"
    }

    fn name(&self) -> &str {
        "Recording"
    }

    fn complete(
        &self,
        agent_name: &str,
        _prompt: &[PromptPart],
        settings: &CallSettings,
    ) -> Result<LlmCallResult, LlmCallFailure> {
        self.seen
            .lock()
            .expect("the recording lock")
            .push(settings.clone());
        Ok(LlmCallResult {
            text: "ok".to_string(),
            stopped_at_limit: false,
            raw_request_json: String::new(),
            raw_response_json: String::new(),
            backend_name: self.name().to_string(),
            model_name: self.model().to_string(),
            agent_name: agent_name.to_string(),
        })
    }
}

#[test]
fn test_the_probe_asks_the_provider_for_eight_tokens() {
    let seen = Arc::new(std::sync::Mutex::new(Vec::new()));
    let provider_seen = Arc::clone(&seen);
    let (service, _storage) = make_service(Arc::new(move |_config: &LlmConnection| {
        Arc::new(RecordingProvider {
            seen: Arc::clone(&provider_seen),
        }) as Arc<dyn LlmProvider>
    }));

    run_saved(&service).expect("the probe passes");

    let seen = seen.lock().expect("the recording lock");
    assert_eq!(seen.len(), 1, "one probe call");
    assert_eq!(
        seen[0].max_tokens, 8,
        "a short answer is all the probe needs"
    );
}
