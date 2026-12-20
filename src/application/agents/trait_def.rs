//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use crate::domain::model::agent::{
    AgentSettings, HookInput, ObjectiveCheckHookInput, OfferedSet, OptionsHookInput,
    StoryMemoryHookInput,
};
use crate::domain::model::card_change::MemoryWrite;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::objective::ObjectiveCheckResult;
use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::quantifier::QuantifierResult;
use crate::error::EngineError;

pub trait BeforeNarrationAgent: Send + Sync + std::fmt::Debug {
    fn name(&self) -> &str;
    /// On `Ok` the entries are never empty, and they carry the ranges the engine set:
    /// together they cover the Messages of the input with no gap. Card changes carry
    /// the valid changes applied in order, or an empty list if none apply or try 2 refused
    /// only card changes.
    fn run(
        &self,
        input: &StoryMemoryHookInput,
        call: &CallSettings,
    ) -> Result<MemoryWrite, EngineError>;
}

pub trait AfterNarrationAgent: Send + Sync + std::fmt::Debug {
    fn name(&self) -> &str;
    fn run(
        &self,
        input: &HookInput,
        settings: &AgentSettings,
    ) -> Result<QuantifierResult, EngineError>;
}

pub trait ObjectiveCheckAgent: Send + Sync + std::fmt::Debug {
    fn name(&self) -> &str;
    fn run(
        &self,
        input: &ObjectiveCheckHookInput,
        preset: &PromptPreset,
        call: &CallSettings,
    ) -> Result<ObjectiveCheckResult, EngineError>;
}

pub trait EndOfJobAgent: Send + Sync + std::fmt::Debug {
    fn name(&self) -> &str;
    fn run(
        &self,
        input: &OptionsHookInput,
        preset: &PromptPreset,
        call: &CallSettings,
    ) -> Result<OfferedSet, EngineError>;
}
