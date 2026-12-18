//! [DOC: docs/diataxis/reference/narrative/narration_system.md]

use std::sync::{Arc, LazyLock};

use regex::Regex;

use crate::application::ports::llm_provider::{CallPurpose, LlmCallFailure, LlmCallResult, LlmProvider};
use crate::domain::model::generation_parameters::CallSettings;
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
}

impl ModelWorkarounds {
    pub fn for_connection(connection: &LlmConnection) -> Self {
        Self {
            merge_into_one_user_message: connection.single_user_message,
        }
    }

    pub fn shape_prompt(&self, prompt: &[PromptPart]) -> Vec<PromptPart> {
        if self.merge_into_one_user_message {
            vec![Self::merged_into_one_user_message(prompt)]
        } else {
            prompt.to_vec()
        }
    }

    /// Takes out the line-break tags that deepseek-v4.1-flash wrote once, and the leading spaces
    /// of each line. A tag becomes a space, because a space is safe in prose and inside a JSON
    /// string.
    #[allow(clippy::expect_used)]
    pub fn clean_answer(text: &str) -> String {
        static RE_LINE_BREAK_TAG: LazyLock<Regex> =
            LazyLock::new(|| Regex::new(r"(?i)<\s*/?\s*br\s*/?\s*>").expect("valid regex"));

        RE_LINE_BREAK_TAG
            .replace_all(text, " ")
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
