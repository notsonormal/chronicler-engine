//! [DOC: docs/diataxis/reference/narrative/narration_system.md]
//! Probes a connection directly via `ProviderFactory` rather than `LlmCallRecorder`,
//! so test calls do not persist LLM messages or alter `role_health` and the failure banner.

use std::sync::Arc;
use std::time::Instant;

use crate::application::errors::{ApplicationError, MissingRecord};
use crate::application::ports::llm_provider::{LlmCallFailure, LlmProvider};
use crate::application::settings_service::SettingsService;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::prompt_part::PromptPart;
use crate::domain::model::settings::LlmConnection;
use crate::error::{EngineError, LlmFailure};

pub type ProviderFactory = Arc<dyn Fn(&LlmConnection) -> Arc<dyn LlmProvider> + Send + Sync>;

const TEST_AGENT_NAME: &str = "connection_test";
const TEST_SYSTEM_PROMPT: &str = "You are a connectivity probe. Answer with one short word.";
const TEST_USER_PROMPT: &str = "Reply with one short word to confirm you are reachable.";
const TEST_MAX_TOKENS: u32 = 8;

#[derive(Debug)]
pub struct ConnectionTestResult {
    pub elapsed_ms: u128,
    pub backend_name: String,
    pub model_name: String,
}

#[derive(Clone)]
pub struct ConnectionTestService {
    settings_service: SettingsService,
    provider_factory: ProviderFactory,
}

impl ConnectionTestService {
    pub fn new(settings_service: SettingsService, provider_factory: ProviderFactory) -> Self {
        Self {
            settings_service,
            provider_factory,
        }
    }

    pub fn test_saved_connection(
        &self,
        connection_id: &str,
    ) -> Result<ConnectionTestResult, ApplicationError> {
        let settings = self.settings_service.get_settings()?;
        let connection = settings
            .find_connection(connection_id)
            .ok_or_else(|| ApplicationError::not_found(MissingRecord::Connection))?
            .clone();
        self.test_connection(&connection)
    }

    pub fn test_connection(
        &self,
        connection: &LlmConnection,
    ) -> Result<ConnectionTestResult, ApplicationError> {
        connection.check_api_key_available()?;
        let provider = (self.provider_factory)(connection);
        let started = Instant::now();
        let (backend_name, model_name) = match provider.complete(
            TEST_AGENT_NAME,
            &PromptPart::system_and_user(TEST_SYSTEM_PROMPT, TEST_USER_PROMPT),
            &CallSettings {
                max_tokens: TEST_MAX_TOKENS,
                ..CallSettings::default()
            },
        ) {
            Ok(result) => (result.backend_name, result.model_name),
            // Reasoning models can spend `TEST_MAX_TOKENS` before emitting content, which still proves reachability.
            Err(LlmCallFailure {
                error: EngineError::Llm(LlmFailure::TokenBudgetSpent { .. }),
                ..
            }) => (provider.name().to_string(), provider.model().to_string()),
            Err(failure) => return Err(failure.error.into()),
        };
        Ok(ConnectionTestResult {
            elapsed_ms: started.elapsed().as_millis(),
            backend_name,
            model_name,
        })
    }

    #[cfg(feature = "testing")]
    pub fn with_provider_factory(self, provider_factory: ProviderFactory) -> Self {
        Self {
            provider_factory,
            ..self
        }
    }
}
