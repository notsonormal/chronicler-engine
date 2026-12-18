//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use std::sync::Arc;

use crate::error::EngineError;
use crate::domain::model::agent::{AgentSettings, HookInput, Role};
use crate::domain::model::quantifier::QuantifierResult;

use crate::application::agents::trait_def::AfterNarrationAgent;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::prompting::token_budget::TokenBudget;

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
        Role::Quantifier.agent_name()
    }

    fn run(
        &self,
        input: &HookInput,
        settings: &AgentSettings,
        budget: TokenBudget,
    ) -> Result<QuantifierResult, EngineError> {
        determine_characters_present(input, self.recorder.as_ref(), settings, budget)
            .map(QuantifierReading::into_result)
    }
}
