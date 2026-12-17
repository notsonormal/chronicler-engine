//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use std::sync::{Arc, Mutex};

use crate::application::agents::memory::parser::{MemoryEntriesAnswer, CARD_CHANGES_FORMAT};
use crate::application::agents::memory::prompt::StoryMemoryPrompt;
use crate::application::agents::trait_def::BeforeNarrationAgent;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::ports::llm_provider::AGENT_STORY_MEMORY;
use crate::application::prompting::token_budget::{message_tokens, TokenBudget};
use crate::domain::model::agent::StoryMemoryHookInput;
use crate::domain::model::card_change::MemoryWrite;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_message::CallKind;
use crate::domain::model::prompt_part::PromptPart;
use crate::error::{EngineError, LlmFailure};

#[derive(Debug)]
pub struct StoryMemoryWriter {
    recorder: Arc<LlmCallRecorder>,
}

impl StoryMemoryWriter {
    pub fn new(recorder: Arc<LlmCallRecorder>) -> Self {
        Self { recorder }
    }
}

impl BeforeNarrationAgent for StoryMemoryWriter {
    fn name(&self) -> &str {
        AGENT_STORY_MEMORY
    }

    fn run(
        &self,
        input: &StoryMemoryHookInput,
        call: &CallSettings,
        budget: TokenBudget,
    ) -> Result<MemoryWrite, EngineError> {
        let (system_prompt, user_prompt) = StoryMemoryPrompt::new(input).build();
        let call = CallSettings {
            max_tokens: budget
                .response_tokens(message_tokens(&system_prompt), message_tokens(&user_prompt))?,
            ..call.clone()
        };
        let prompt = PromptPart::system_and_user(system_prompt, user_prompt);
        let answer = MemoryEntriesAnswer::new(input);
        let valid_entries = Mutex::new(None);
        tracing::info!(
            "[Memory] Calling provider: {} for Messages #{} to #{}",
            self.recorder.provider_label(),
            input.oldest(),
            input.newest()
        );
        match self.recorder.complete_and_read(
            AGENT_STORY_MEMORY,
            CallKind::StoryMemory,
            &prompt,
            &call,
            |result| answer.read(result, &valid_entries),
        ) {
            Ok(outcome) => Ok(outcome),
            Err(error) => Self::recover_entries_after_card_refusal(error, &valid_entries),
        }
    }
}

impl StoryMemoryWriter {
    /// Preserves valid scene entries and drops card changes when try 2 fails only on card changes;
    /// `LlmCallRecorder` already persisted the refusal text on the try-2 `llm_messages` row.
    fn recover_entries_after_card_refusal(
        error: EngineError,
        valid_entries: &Mutex<Option<Vec<crate::domain::model::memory_entry::MemoryEntry>>>,
    ) -> Result<MemoryWrite, EngineError> {
        let is_card_refusal = matches!(
            &error,
            EngineError::Llm(LlmFailure::ParseError {
                expected_format,
                ..
            }) if *expected_format == CARD_CHANGES_FORMAT
        );
        if is_card_refusal {
            if let Some(entries) = valid_entries.lock().ok().and_then(|mut guard| guard.take()) {
                tracing::warn!(
                    "Dropping refused card changes after retry while keeping scene entries: {error}"
                );
                return Ok(MemoryWrite {
                    entries,
                    card_changes: Vec::new(),
                });
            }
        }
        Err(error)
    }
}
