//! [DOC: docs/diataxis/reference/narrative/agent_system.md]
//! Quantifier agent implementation.

use std::sync::Arc;

use crate::error::EngineError;
use crate::domain::model::agent::{AgentSettings, HookInput};
use crate::domain::model::quantifier::QuantifierResult;

use crate::application::agents::trait_def::AfterNarrationAgent;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::ports::llm_provider::AGENT_QUANTIFIER;

use super::types::QuantifierReading;
use super::utils::orchestration::determine_characters_present;

#[derive(Debug)]
pub struct QuantifierAgent {
    recorder: Arc<LlmCallRecorder>,
}

impl QuantifierAgent {
    pub fn new(recorder: Arc<LlmCallRecorder>) -> Self {
        Self { recorder }
    }
}

impl AfterNarrationAgent for QuantifierAgent {
    fn name(&self) -> &str {
        AGENT_QUANTIFIER
    }

    fn run(
        &self,
        input: &HookInput,
        settings: &AgentSettings,
    ) -> Result<QuantifierResult, EngineError> {
        determine_characters_present(input, self.recorder.as_ref(), settings)
            .map(QuantifierReading::into_result)
    }
}
