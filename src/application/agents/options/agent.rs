//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use std::sync::Arc;

use crate::application::agents::options::utils::orchestration::generate_options;
use crate::application::agents::trait_def::EndOfJobAgent;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::prompting::PromptAssembler;
use crate::domain::model::agent::{OfferedSet, OptionsHookInput, Role};
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::prompt_preset::PromptPreset;
use crate::error::EngineError;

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

    fn run(
        &self,
        input: &OptionsHookInput,
        preset: &PromptPreset,
        call: &CallSettings,
    ) -> Result<OfferedSet, EngineError> {
        let options = generate_options(
            input,
            &PromptAssembler,
            self.recorder.as_ref(),
            preset,
            call,
        )?;
        Ok(OfferedSet(options))
    }
}
