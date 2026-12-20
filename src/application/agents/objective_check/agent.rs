//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use std::sync::Arc;

use crate::application::agents::objective_check::utils::orchestration::check_objectives;
use crate::application::agents::trait_def::ObjectiveCheckAgent;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::prompting::PromptAssembler;
use crate::domain::model::agent::{ObjectiveCheckHookInput, Role};
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::objective::ObjectiveCheckResult;
use crate::domain::model::prompt_preset::PromptPreset;
use crate::error::EngineError;

#[derive(Debug)]
pub struct ObjectiveCheckRunnerAgent {
    recorder: Arc<LlmCallRecorder>,
}

impl ObjectiveCheckRunnerAgent {
    pub fn new(recorder: Arc<LlmCallRecorder>) -> Self {
        Self { recorder }
    }
}

impl ObjectiveCheckAgent for ObjectiveCheckRunnerAgent {
    fn name(&self) -> &str {
        Role::ObjectiveCheck.agent_name()
    }

    fn run(
        &self,
        input: &ObjectiveCheckHookInput,
        preset: &PromptPreset,
        call: &CallSettings,
    ) -> Result<ObjectiveCheckResult, EngineError> {
        Ok(check_objectives(
            input,
            &PromptAssembler,
            self.recorder.as_ref(),
            preset,
            call,
        ))
    }
}
