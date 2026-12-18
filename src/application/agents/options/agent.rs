//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use std::sync::Arc;

use crate::error::EngineError;
use crate::domain::model::agent::{AgentSettings, HookInput, OfferedSet, Role};

use crate::application::agents::options::utils::orchestration::generate_options;
use crate::application::agents::trait_def::EndOfJobAgent;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::prompting::token_budget::TokenBudget;

#[derive(Debug)]
pub struct OptionsGeneratorAgent {
    recorder: Arc<LlmCallRecorder>,
}

impl OptionsGeneratorAgent {
    pub fn new(recorder: Arc<LlmCallRecorder>) -> Self {
        Self { recorder }
    }
}

impl EndOfJobAgent for OptionsGeneratorAgent {
    fn name(&self) -> &str {
        Role::Options.agent_name()
    }

    // jscpd:ignore-start the Quantifier agent implements a sibling hook with the same parameters
    fn run(
        &self,
        input: &HookInput,
        settings: &AgentSettings,
        budget: TokenBudget,
    ) -> Result<OfferedSet, EngineError> {
        // jscpd:ignore-end
        let options = generate_options(input, self.recorder.as_ref(), settings, budget)?;
        Ok(OfferedSet(options))
    }
}
