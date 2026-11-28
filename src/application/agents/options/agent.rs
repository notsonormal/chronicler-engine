//! [DOC: docs/diataxis/reference/narrative/agent_system.md]
//! Options agent implementation.

use std::sync::Arc;

use crate::error::EngineError;
use crate::domain::model::agent::{AgentSettings, HookInput, OfferedSet};

use crate::application::agents::options::utils::orchestration::generate_options;
use crate::application::agents::trait_def::EndOfJobAgent;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::ports::llm_provider::AGENT_OPTIONS;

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
        AGENT_OPTIONS
    }

    fn run(&self, input: &HookInput, settings: &AgentSettings) -> Result<OfferedSet, EngineError> {
        let options = generate_options(input, self.recorder.as_ref(), settings)?;
        Ok(OfferedSet(options))
    }
}
