use std::sync::Arc;

use crate::adapters::driven::llm::providers::MockBackend;
use crate::adapters::driven::storage::Storage;
use crate::application::connection_test_service::{
    ConnectionTestService, ConnectionTestResult, ProviderFactory,
};
use crate::application::errors::ApplicationError;
use crate::application::ports::llm_provider::{LlmCallFailure, LlmCallResult, LlmProvider};
use crate::application::settings_service::SettingsService;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::settings::{AppSettings, LlmConnection};
use crate::error::{EngineError, LlmFailure};
use crate::test_support::test_connection;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::prompt_part::PromptPart;

fn mock_connection(id: &str, model: &str) -> LlmConnection {
    LlmConnection {
        model: model.to_string(),
        ..test_connection(id, LlmBackendType::Mock)
    }
}

fn passing_factory() -> ProviderFactory {
    Arc::new(|_config: &LlmConnection| Arc::new(MockBackend::new()) as Arc<dyn LlmProvider>)
}

fn failing_factory() -> ProviderFactory {
    Arc::new(|_config: &LlmConnection| {
        Arc::new(MockBackend::new().with_fail()) as Arc<dyn LlmProvider>
    })
}

struct SpentBudgetProvider;

impl LlmProvider for SpentBudgetProvider {
    fn model(&self) -> &str {
        "reasoning-model"
    }

    fn name(&self) -> &str {
        "OpenRouter"
    }

    fn complete(
        &self,
        _agent_name: &str,
        _prompt: &[PromptPart],
        _settings: &CallSettings,
    ) -> Result<LlmCallResult, LlmCallFailure> {
        Err(EngineError::Llm(LlmFailure::TokenBudgetSpent {
            raw_response: "{}".to_string(),
            completion_tokens: Some(8),
            reasoning_tokens: Some(8),
        })
        .into())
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

#[test]
fn test_saved_connection_reports_the_provider_result() {
    let (service, storage) = make_service(passing_factory());

    let result = run_saved(&service).expect("a mock connection must pass");

    assert_eq!(result.backend_name, "Mock");
    assert_eq!(result.model_name, "mock");
    assert!(
        storage
            .list_latest_llm_messages(10)
            .expect("llm message read should succeed")
            .is_empty(),
        "a connection test must not write a forensic row"
    );
}

#[test]
fn test_saved_connection_loads_the_provider_from_its_config() {
    let (service, _storage) = make_service(Arc::new(|config: &LlmConnection| {
        assert_eq!(config.model, "mock-model-a");
        Arc::new(MockBackend::new().with_model("built-from-config")) as Arc<dyn LlmProvider>
    }));

    let result = run_saved(&service).expect("the factory-built provider must be used");

    assert_eq!(result.model_name, "built-from-config");
}

#[test]
fn test_unknown_connection_is_refused() {
    let (service, _storage) = make_service(passing_factory());

    let error = service
        .test_saved_connection("missing")
        .expect_err("an unknown connection must be refused");

    assert!(
        matches!(error, ApplicationError::Validation(_)),
        "got {error:?}"
    );
}

#[test]
fn test_spent_token_budget_still_proves_the_provider_is_reachable() {
    let (service, _storage) = make_service(Arc::new(|_config: &LlmConnection| {
        Arc::new(SpentBudgetProvider) as Arc<dyn LlmProvider>
    }));

    let result =
        run_saved(&service).expect("a reasoning model that spends the probe budget is reachable");

    assert_eq!(result.backend_name, "OpenRouter");
    assert_eq!(result.model_name, "reasoning-model");
}

#[test]
fn test_provider_failure_propagates_and_records_nothing() {
    let (service, storage) = make_service(failing_factory());

    let error = run_saved(&service).expect_err("a failing provider must surface its error");

    assert!(
        matches!(error, ApplicationError::Engine(_)),
        "got {error:?}"
    );
    assert!(
        storage
            .list_latest_llm_messages(10)
            .expect("llm message read should succeed")
            .is_empty(),
        "a failed connection test must not write a forensic row"
    );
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
