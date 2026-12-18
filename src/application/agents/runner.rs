//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use std::sync::Arc;

use crate::application::agents::options::agent::OptionsGeneratorAgent;
use crate::application::agents::quantifier::agent::QuantifierAgent;
use crate::application::agents::trait_def::{AfterNarrationAgent, EndOfJobAgent};
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::prompting::token_budget::TokenBudget;
use crate::domain::model::agent::{AgentConfig, AgentSettings, HookInput};
use crate::domain::model::quantifier::QuantifierResult;
use crate::error::EngineError;

#[derive(Debug, Default)]
pub struct AgentRunner {
    after_narration: Option<Box<dyn AfterNarrationAgent>>,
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

    pub fn after_narration(
        &self,
        input: &HookInput,
        settings: &AgentSettings,
        budget: TokenBudget,
    ) -> QuantifierResult {
        let Some(agent) = self.after_narration.as_ref() else {
            return QuantifierResult::keeping_present(&input.world.present);
        };
        agent.run(input, settings, budget).unwrap_or_else(|e| {
            tracing::warn!("Agent {} failed: {e}", agent.name());
            QuantifierResult::keeping_present(&input.world.present)
        })
    }

    pub fn end_of_job(
        &self,
        input: &HookInput,
        settings: &AgentSettings,
        budget: TokenBudget,
    ) -> Result<Option<Vec<String>>, EngineError> {
        let Some(agent) = self.end_of_job.as_ref() else {
            return Ok(None);
        };
        match agent.run(input, settings, budget) {
            Ok(offered) => Ok(Some(offered.0)),
            Err(e) => {
                tracing::warn!("Agent {} failed: {e}", agent.name());
                Err(e)
            }
        }
    }

    pub fn is_empty(&self) -> bool {
        self.after_narration.is_none() && self.end_of_job.is_none()
    }
}
