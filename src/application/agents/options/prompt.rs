//! [DOC: docs/diataxis/reference/narrative/agent_system.md]
//! Options prompt construction

use crate::domain::model::template::TemplateVars;
use crate::application::agents::options::types::OptionsPromptContext;

/// Used when the active options preset is unreadable so the agent still
/// produces parseable output instead of a bare scene dump.
const FALLBACK_SYSTEM_PROMPT: &str = "You are an options generator for a text adventure game. \
You produce pickable next-action suggestions the player can choose from. Provide \
{{option_count}} brief distinct single-sentence suggestions for the next story beat on \
{{user}} perspective. Each suggestion surrounded by `<suggestion>` tags. Do not include \
any other content in your response.";

pub struct OptionsPromptBuilder<'a> {
    context: OptionsPromptContext<'a>,
}

impl<'a> OptionsPromptBuilder<'a> {
    pub fn new(context: OptionsPromptContext<'a>) -> Self {
        Self { context }
    }

    // jscpd:ignore-start only the shape matches: each Agent has its own system prompt and its own question
    pub fn build(&self) -> (String, String) {
        let vars = TemplateVars::from_persona(self.context.room_context.persona)
            .with_option_count(self.context.option_count);
        (
            self.build_system_prompt(&vars),
            self.build_user_prompt(&vars),
        )
    }
    // jscpd:ignore-end

    fn build_system_prompt(&self, vars: &TemplateVars) -> String {
        let base = self
            .context
            .options_prompt_override
            .as_deref()
            .filter(|text| !text.trim().is_empty())
            .unwrap_or(FALLBACK_SYSTEM_PROMPT);
        vars.render(base)
    }

    fn build_user_prompt(&self, vars: &TemplateVars) -> String {
        let mut prompt = self.context.room_context.render("CharactersPresent", vars);

        prompt.push_str(&format!(
            "Based on the scene above, respond with options in the format the system \
instructions specify. Each option is a possible player action — something {} could do next — \
not a story outcome.\n",
            self.context.room_context.persona.sheet.name
        ));

        prompt
    }
}
