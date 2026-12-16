//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use crate::application::agents::options::types::OptionsPromptContext;
use crate::application::prompting::builders::sections::{
    render_authors_note, render_characters_present_names, render_named_description_layer,
    render_non_blank_layer, render_persona_block, sanitize_for_prompt, LAYER_SEPARATOR,
};
use crate::domain::model::template::TemplateVars;
use crate::domain::model::utils::xml::render_global_rules_xml;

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
        let mut system = vars.render(base);
        if let Some(rules_block) =
            render_global_rules_xml(&self.context.world.global_rules, Some(vars))
        {
            system.push_str(LAYER_SEPARATOR);
            system.push_str(&rules_block);
        }
        system
    }

    fn build_user_prompt(&self, vars: &TemplateVars) -> String {
        let world = self.context.world;
        let room_context = &self.context.room_context;
        let sections = [
            render_persona_block(room_context.persona, vars),
            render_named_description_layer(
                "WorldLore",
                "World",
                &world.name,
                &world.description,
                vars,
            ),
            room_context.render_current_room(),
            render_characters_present_names(room_context.characters_present),
            room_context.render_recent_history(),
            render_authors_note(self.context.authors_note, vars),
            self.render_direction(),
        ];
        let mut prompt = sections
            .into_iter()
            .filter(|section| !section.is_empty())
            .map(|section| section.trim_end_matches('\n').to_string())
            .collect::<Vec<_>>()
            .join(LAYER_SEPARATOR);
        prompt.push_str(LAYER_SEPARATOR);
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
