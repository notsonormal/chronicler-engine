//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use std::sync::Arc;

use crate::application::agents::memory::parser::MemoryEntriesAnswer;
use crate::application::agents::memory::prompt::StoryMemoryPrompt;
use crate::application::agents::trait_def::BeforeNarrationAgent;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::ports::llm_provider::AGENT_STORY_MEMORY;
use crate::application::prompting::token_budget::{message_tokens, TokenBudget};
use crate::domain::model::agent::StoryMemoryHookInput;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_message::CallKind;
use crate::domain::model::memory_entry::MemoryEntry;
use crate::domain::model::prompt_part::PromptPart;
use crate::error::EngineError;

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
    ) -> Result<Vec<MemoryEntry>, EngineError> {
        let (system_prompt, user_prompt) = StoryMemoryPrompt::new(input).build();
        let call = CallSettings {
            max_tokens: budget
                .response_tokens(message_tokens(&system_prompt), message_tokens(&user_prompt))?,
            ..call.clone()
        };
        let prompt = PromptPart::system_and_user(system_prompt, user_prompt);
        let answer = MemoryEntriesAnswer::new(input);
        tracing::info!(
            "[Memory] Calling provider: {} for Messages #{} to #{}",
            self.recorder.provider_label(),
            input.oldest(),
            input.newest()
        );
        self.recorder.complete_and_read(
            AGENT_STORY_MEMORY,
            CallKind::StoryMemory,
            &prompt,
            &call,
            |result| answer.read(result),
        )
    }
}
