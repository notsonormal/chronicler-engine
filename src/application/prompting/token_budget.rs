//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::settings::LlmConnection;
#[cfg(feature = "testing")]
use crate::domain::model::settings::{DEFAULT_MAX_HISTORY_TOKENS, DEFAULT_MAX_OUTPUT_TOKENS};
use crate::error::EngineError;

pub const MAX_CONTEXT_TOKENS: u32 = 32768;

pub const SAFETY_MARGIN_TOKENS: u32 = 256;

pub const MIN_INPUT_BUDGET_TOKENS: u32 = 512;

/// An estimate: each provider has its own chat template.
pub const MESSAGE_OVERHEAD_TOKENS: usize = 4;

/// The room the history leaves for the Player Input and the Guide, at most.
pub const HISTORY_RESERVE_TOKENS: u32 = 1024;

/// The reserve is at most this part of the window, so a small window keeps its history.
const HISTORY_RESERVE_WINDOW_PART: u32 = 8;

pub fn history_reserve_tokens(max_context_tokens: u32) -> usize {
    HISTORY_RESERVE_TOKENS.min(max_context_tokens / HISTORY_RESERVE_WINDOW_PART) as usize
}

/// Narration keeps at most this part of the window free for its output, so a small window
/// keeps its history.
const OUTPUT_RESERVE_WINDOW_PART: u32 = 4;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct TokenBudget {
    pub max_context_tokens: u32,
    pub max_history_tokens: u32,
    pub max_output_tokens: u32,
}

impl TokenBudget {
    pub fn of(connection: &LlmConnection) -> Self {
        Self {
            max_context_tokens: connection.resolve_max_context_tokens(),
            max_history_tokens: connection.resolve_max_history_tokens(),
            max_output_tokens: connection.resolve_max_output_tokens(),
        }
    }

    #[cfg(feature = "testing")]
    pub const fn fallback() -> Self {
        Self {
            max_context_tokens: MAX_CONTEXT_TOKENS,
            max_history_tokens: DEFAULT_MAX_HISTORY_TOKENS,
            max_output_tokens: DEFAULT_MAX_OUTPUT_TOKENS,
        }
    }

    pub fn input_limit(&self) -> usize {
        let available =
            (self.max_context_tokens as usize).saturating_sub(SAFETY_MARGIN_TOKENS as usize);
        let reserved_for_output =
            self.max_output_tokens
                .min(self.max_context_tokens / OUTPUT_RESERVE_WINDOW_PART) as usize;

        available
            .saturating_sub(reserved_for_output.min(available))
            .max(MIN_INPUT_BUDGET_TOKENS as usize)
    }

    pub fn history_space(&self, system_tokens: usize, fixed_user_tokens: usize) -> usize {
        self.input_limit()
            .saturating_sub(system_tokens)
            .saturating_sub(fixed_user_tokens)
            .saturating_sub(history_reserve_tokens(self.max_context_tokens))
            .min(self.max_history_tokens as usize)
    }

    pub fn response_tokens(
        &self,
        system_tokens: usize,
        tokens_after_system: usize,
    ) -> Result<u32, EngineError> {
        let max_context = self.max_context_tokens as usize;
        let safety_margin = SAFETY_MARGIN_TOKENS as usize;
        let min_input_budget = MIN_INPUT_BUDGET_TOKENS as usize;

        if system_tokens + safety_margin + min_input_budget > max_context {
            return Err(EngineError::ContextOverflow {
                requested: system_tokens,
                max: max_context.saturating_sub(safety_margin + min_input_budget),
            });
        }

        let actual_max_tokens = (self.max_output_tokens as usize)
            .min(max_context.saturating_sub(system_tokens + tokens_after_system + safety_margin))
            .min(max_context.saturating_sub(system_tokens + min_input_budget + safety_margin))
            .max(1) as u32;

        Ok(actual_max_tokens)
    }
}

/// `call` with the output limit that the room left in the window of its Connection by its own
/// prompt allows. A prompt that leaves no room for an answer is `ContextOverflow`: no call is
/// worth sending with a limit of one token.
pub fn call_for_prompt(
    call: &CallSettings,
    system_prompt: &str,
    user_prompt: &str,
) -> Result<CallSettings, EngineError> {
    let budget = TokenBudget::of(&call.connection);
    let system_tokens = message_tokens(system_prompt);
    let user_tokens = message_tokens(user_prompt);
    let window = budget.max_context_tokens as usize;
    let most_input = window.saturating_sub(SAFETY_MARGIN_TOKENS as usize);
    if system_tokens + user_tokens >= most_input {
        return Err(EngineError::ContextOverflow {
            requested: system_tokens + user_tokens,
            max: most_input,
        });
    }
    Ok(CallSettings {
        max_tokens: budget.response_tokens(system_tokens, user_tokens)?,
        ..call.clone()
    })
}

pub const CHARS_PER_TOKEN: usize = 4;

/// Keeps each writer call of a large history cut far inside any context window.
pub const MEMORY_WRITER_CALL_TOKENS: usize = 4_000;

/// Longer than the Persona Inputs of the trials, and far under a quarter of the history space,
/// so the write ahead does not plan a cut on every turn.
pub const STAND_IN_INPUT_TOKENS: usize = 300;

pub fn estimate_tokens(text: &str) -> usize {
    text.chars().count().div_ceil(CHARS_PER_TOKEN)
}

pub fn message_tokens(text: &str) -> usize {
    estimate_tokens(text) + MESSAGE_OVERHEAD_TOKENS
}
