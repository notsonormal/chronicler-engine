//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use crate::domain::model::template::TemplateVars;
use crate::application::agents::options::types::OptionsPromptContext;
use crate::application::prompting::builders::sections::{
    render_authors_note, render_non_blank_layer, sanitize_for_prompt,
};

/// Used when the active options preset is unreadable so the agent still
/// produces parseable output instead of a bare scene dump.
const FALLBACK_SYSTEM_PROMPT: &str = "You write pickable next-turn options for {{user}} in a \
story. Offer exactly {{option_count}} distinct, grounded options for what {{user}} can say or \
do next in the current scene. Write only what {{user}} says, thinks, or does, in \
{{narrative_perspective}} person and {{narrative_tense}} tense. Output ONLY exactly \
{{option_count}} `<suggestion>...</suggestion>` blocks, one per option, with no wrapper tags, \
preamble, or extra commentary.";

/// The persona's name stays out of this line: the system prompt already names the protagonist.
const CLOSING_LINE: &str = "Based on the scene above, respond with options in the format the \
system instructions specify. Each option is a possible player move — something the protagonist \
could say or do next — not a story outcome or another character's reaction.\n";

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
            .with_perspective_and_tense(
                self.context.narrative_perspective,
                self.context.narrative_tense,
            )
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
        let authors_note = render_authors_note(self.context.authors_note, vars);
        if !authors_note.is_empty() {
            prompt.push_str(&authors_note);
            prompt.push('\n');
        }
        let direction = self.render_direction();
        if !direction.is_empty() {
            prompt.push_str(&direction);
            prompt.push('\n');
        }

        prompt.push_str(CLOSING_LINE);

        prompt
    }

    fn render_direction(&self) -> String {
        let sanitized = sanitize_for_prompt(self.context.direction.unwrap_or_default().trim());
        render_non_blank_layer(
            "<Direction>",
            "Take the following into special consideration for these options: ",
            sanitized.trim(),
            "</Direction>",
        )
    }
}
