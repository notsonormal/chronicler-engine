//! [DOC: docs/diataxis/reference/narrative/narration_system.md]

use std::sync::{Arc, LazyLock};

use regex::Regex;

use crate::application::ports::llm_provider::{CallPurpose, LlmCallFailure, LlmCallResult, LlmProvider};
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::prompt_part::{PromptPart, PromptRole};
use crate::domain::model::settings::LlmConnection;

/// What the model of one Connection needs done to a call, so that the application sends a
/// plain prompt and reads clean text. This is the one home of the model workarounds: a new one
/// goes here, and the application never learns which model needed it.
///
/// Every Connection's answers get the same cleaning. The prompt side differs per Connection.
#[derive(Debug, Clone, Copy)]
pub struct ModelWorkarounds {
    merge_into_one_user_message: bool,
    close_gemma4_thinking_channel: bool,
}

impl ModelWorkarounds {
    pub fn for_connection(connection: &LlmConnection) -> Self {
        let model = connection.model.to_lowercase();
        let is_gemma4 = model.contains("gemma-4") || model.contains("gemma4");
        Self {
            merge_into_one_user_message: connection.single_user_message,
            // Ollama runs a `{{ .Prompt }}` passthrough template, so the engine owns turn
            // structure there. Gemma 4 can loop in its thinking channel until it spends
            // `max_tokens`; the closed channel stops that.
            close_gemma4_thinking_channel: connection.provider == LlmBackendType::Ollama
                && is_gemma4,
        }
    }

    pub fn shape_prompt(&self, prompt: &[PromptPart]) -> Vec<PromptPart> {
        let mut parts = if self.merge_into_one_user_message {
            vec![Self::merged_into_one_user_message(prompt)]
        } else {
            prompt.to_vec()
        };
        if self.close_gemma4_thinking_channel {
            if let Some(last) = parts.last_mut() {
                last.text
                    .push_str("\n<|turn>model\n<|channel>thought\n<channel|>");
            }
        }
        parts
    }

    /// Takes out what a model's chat template leaks into an answer: Gemma 4 channel, thought and
    /// turn markers, and the line-break tags that deepseek-v4.1-flash wrote once. A tag becomes a
    /// space, because a space is safe in prose and inside a JSON string.
    #[allow(clippy::expect_used)]
    pub fn clean_answer(text: &str) -> String {
        static RE_LEADING_CHANNEL: LazyLock<Regex> =
            LazyLock::new(|| Regex::new(r"^\s*<channel\|>").expect("valid regex"));
        static RE_THOUGHT_BLOCK: LazyLock<Regex> =
            LazyLock::new(|| Regex::new(r"(?s)<thought>.*?</thought>").expect("valid regex"));
        static RE_CHANNEL_THOUGHT: LazyLock<Regex> = LazyLock::new(|| {
            Regex::new(r"(?s)<\|channel>thought.*?<channel\|>").expect("valid regex")
        });
        static RE_TURN_MARKERS: LazyLock<Regex> =
            LazyLock::new(|| Regex::new(r"<\|turn>model|<turn\|>|<\|turn>").expect("valid regex"));
        static RE_LINE_BREAK_TAG: LazyLock<Regex> =
            LazyLock::new(|| Regex::new(r"(?i)<\s*/?\s*br\s*/?\s*>").expect("valid regex"));

        let result = RE_LEADING_CHANNEL.replace(text, "");
        let result = RE_THOUGHT_BLOCK.replace_all(&result, "");
        let result = RE_CHANNEL_THOUGHT.replace_all(&result, "");
        let result = RE_TURN_MARKERS.replace_all(&result, "");
        let result = RE_LINE_BREAK_TAG.replace_all(&result, " ");

        result
            .lines()
            .map(|line| line.trim_start())
            .collect::<Vec<_>>()
            .join("\n")
            .trim()
            .to_string()
    }

    fn merged_into_one_user_message(parts: &[PromptPart]) -> PromptPart {
        let text = parts
            .iter()
            .filter(|part| !part.text.is_empty())
            .map(|part| match part.role {
                PromptRole::System => format!("[SYSTEM]\n{}", part.text),
                PromptRole::Assistant => format!("[ASSISTANT]\n{}", part.text),
                PromptRole::User => part.text.clone(),
            })
            .collect::<Vec<_>>()
            .join("\n\n");
        PromptPart::user(text)
    }
}

/// The provider of one Connection: a transport with the workarounds of its model around it.
/// `LlmCallResult::text` leaves it clean, and `raw_response_json` stays as the wire sent it.
pub struct ProviderWithWorkarounds {
    transport: Arc<dyn LlmProvider>,
    workarounds: ModelWorkarounds,
}

impl ProviderWithWorkarounds {
    pub fn new(transport: Arc<dyn LlmProvider>, connection: &LlmConnection) -> Self {
        Self {
            transport,
            workarounds: ModelWorkarounds::for_connection(connection),
        }
    }
}

impl LlmProvider for ProviderWithWorkarounds {
    fn model(&self) -> &str {
        self.transport.model()
    }

    fn name(&self) -> &str {
        self.transport.name()
    }

    // jscpd:ignore-start the `LlmProvider::complete` signature that every provider repeats
    fn complete(
        &self,
        purpose: CallPurpose,
        prompt: &[PromptPart],
        settings: &CallSettings,
    ) -> Result<LlmCallResult, LlmCallFailure> {
        let shaped = self.workarounds.shape_prompt(prompt);
        let mut result = self.transport.complete(purpose, &shaped, settings)?;
        result.text = ModelWorkarounds::clean_answer(&result.text);
        Ok(result)
    }
    // jscpd:ignore-end
}
