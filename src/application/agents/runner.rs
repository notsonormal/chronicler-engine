//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use std::sync::Arc;

use crate::application::agents::objective_check::agent::ObjectiveCheckRunnerAgent;
use crate::application::agents::options::agent::OptionsGeneratorAgent;
use crate::application::agents::quantifier::agent::QuantifierAgent;
use crate::application::agents::trait_def::{AfterNarrationAgent, EndOfJobAgent, ObjectiveCheckAgent};
use crate::application::llm_recorder::LlmCallRecorder;
use crate::domain::model::agent::{
    AgentConfig, AgentSettings, HookInput, ObjectiveCheckHookInput, OptionsHookInput,
};
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::objective::ObjectiveCheckResult;
use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::quantifier::QuantifierResult;
use crate::error::EngineError;

#[derive(Debug, Default)]
pub struct AgentRunner {
    after_narration: Option<Box<dyn AfterNarrationAgent>>,
    objective_check: Option<Box<dyn ObjectiveCheckAgent>>,
    end_of_job: Option<Box<dyn EndOfJobAgent>>,
}

impl AgentRunner {
    pub fn from_configs(configs: &[AgentConfig], recorder: Arc<LlmCallRecorder>) -> Self {
        let default_configs = AgentConfig::defaults();
        let effective_configs = if configs.is_empty() {
            &default_configs[..]
        } else {
            configs
        };

        let mut runner = Self::default();
        for config in effective_configs {
            if !config.enabled {
                continue;
            }
            match config.agent_type.as_str() {
                "quantifier" => {
                    let agent = QuantifierAgent::new(Arc::clone(&recorder));
                    if runner.after_narration.replace(Box::new(agent)).is_some() {
                        tracing::warn!(
                            "A second after-narration Agent config replaces the first: {}",
                            config.name
                        );
                    }
                }
                "objective_check" => {
                    let agent = ObjectiveCheckRunnerAgent::new(Arc::clone(&recorder));
                    if runner.objective_check.replace(Box::new(agent)).is_some() {
                        tracing::warn!(
                            "A second objective-check Agent config replaces the first: {}",
                            config.name
                        );
                    }
                }
                "options" => {
                    let agent = OptionsGeneratorAgent::new(Arc::clone(&recorder));
                    if runner.end_of_job.replace(Box::new(agent)).is_some() {
                        tracing::warn!(
                            "A second end-of-Job Agent config replaces the first: {}",
                            config.name
                        );
                    }
                }
                other => {
                    tracing::warn!(
                        "Unknown agent type '{other}', skipping Agent '{}'",
                        config.name
                    );
                }
            }
        }
        runner
    }

    pub fn after_narration(&self, input: &HookInput, settings: &AgentSettings) -> QuantifierResult {
        let Some(agent) = self.after_narration.as_ref() else {
            return QuantifierResult::keeping_present(&input.world.present);
        };
        agent.run(input, settings).unwrap_or_else(|e| {
            tracing::warn!("Agent {} failed: {e}", agent.name());
            QuantifierResult::keeping_present(&input.world.present)
        })
    }

    pub fn check_objectives(
        &self,
        input: &ObjectiveCheckHookInput,
        preset: &PromptPreset,
        call: &CallSettings,
    ) -> ObjectiveCheckResult {
        let Some(agent) = self.objective_check.as_ref() else {
            return ObjectiveCheckResult::default();
        };
        agent.run(input, preset, call).unwrap_or_else(|e| {
            tracing::warn!("Agent {} failed: {e}", agent.name());
            ObjectiveCheckResult::default()
        })
    }

    pub fn end_of_job(
        &self,
        input: &OptionsHookInput,
        preset: &PromptPreset,
        call: &CallSettings,
    ) -> Result<Option<Vec<String>>, EngineError> {
        let Some(agent) = self.end_of_job.as_ref() else {
            return Ok(None);
        };
        match agent.run(input, preset, call) {
            Ok(offered) => Ok(Some(offered.0)),
            Err(e) => {
                tracing::warn!("Agent {} failed: {e}", agent.name());
                Err(e)
            }
        }
    }

    pub fn is_empty(&self) -> bool {
        self.after_narration.is_none()
            && self.objective_check.is_none()
            && self.end_of_job.is_none()
    }
}
