//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use crate::application::prompting::token_budget::TokenBudget;
use crate::domain::model::agent::{AgentSettings, HookInput, OfferedSet, StoryMemoryHookInput};
use crate::domain::model::card_change::MemoryWrite;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::quantifier::QuantifierResult;
use crate::error::EngineError;

pub trait BeforeNarrationAgent: Send + Sync + std::fmt::Debug {
    fn name(&self) -> &str;
    /// On `Ok` the entries are never empty, and they carry the ranges the engine set:
    /// together they cover the Messages of the input with no gap. Card changes carry
    /// the valid changes applied in order, or an empty list if none apply or try 2 refused
    /// only card changes. The call asks for no more tokens than the window of `budget` leaves.
    fn run(
        &self,
        input: &StoryMemoryHookInput,
        call: &CallSettings,
        budget: TokenBudget,
    ) -> Result<MemoryWrite, EngineError>;
}

/// The call of an Agent asks for no more tokens than the window of `budget` leaves after its prompt.
pub trait AfterNarrationAgent: Send + Sync + std::fmt::Debug {
    fn name(&self) -> &str;
    // jscpd:ignore-start the two hook traits differ only in their result
    fn run(
        &self,
        input: &HookInput,
        settings: &AgentSettings,
        budget: TokenBudget,
    ) -> Result<QuantifierResult, EngineError>;
    // jscpd:ignore-end
}

/// The call of an Agent asks for no more tokens than the window of `budget` leaves after its prompt.
pub trait EndOfJobAgent: Send + Sync + std::fmt::Debug {
    fn name(&self) -> &str;
    fn run(
        &self,
        input: &HookInput,
        settings: &AgentSettings,
        budget: TokenBudget,
    ) -> Result<OfferedSet, EngineError>;
}
