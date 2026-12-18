//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use crate::domain::model::character::CharacterCard;
use crate::domain::model::template::TemplateVars;
use crate::application::agents::quantifier::types::QuantifierPromptContext;

pub struct QuantifierPromptBuilder<'a> {
    context: &'a QuantifierPromptContext<'a>,
}

impl<'a> QuantifierPromptBuilder<'a> {
    pub fn new(context: &'a QuantifierPromptContext<'a>) -> Self {
        Self { context }
    }

    // jscpd:ignore-start only the shape matches: each Agent has its own system prompt and its own question
    pub fn build(&self) -> (String, String) {
        let vars = TemplateVars::from_persona(self.context.room_context.persona);
        (
            self.build_system_prompt(&vars),
            self.build_user_prompt(&vars),
        )
    }
    // jscpd:ignore-end

    fn build_system_prompt(&self, vars: &TemplateVars) -> String {
        let mut prompt = vars.render(
            self.context
                .quantifier_prompt_override
                .as_deref()
                .unwrap_or(""),
        );

        if !prompt.is_empty() {
            prompt.push_str("\n\n");
        }
        prompt.push_str("<available_character_ids>\n");
        for character in CharacterCard::in_id_order(self.context.all_known_characters) {
            prompt.push_str(&format!(
                "  <Character id=\"{}\" name=\"{}\"/>\n",
                character.id, character.sheet.name
            ));
        }
        prompt.push_str("</available_character_ids>\n\n<available_rooms>\n");

        for room in self.context.all_rooms {
            prompt.push_str(&format!(
                "  <Room id=\"{}\" name=\"{}\"/>\n",
                room.id, room.name
            ));
        }

        prompt.push_str("</available_rooms>\n");

        if let Some(done_when) = self.context.objective_done_when {
            prompt.push_str(&Self::objective_question(&vars.render(done_when)));
        }

        prompt
    }

    /// Generated here and not stored in the preset, so a World without Objectives sends no
    /// extra words and no stored preset changes.
    fn objective_question(done_when: &str) -> String {
        format!(
            "\n<objective>\n  <done_when>{done_when}</done_when>\n</objective>\n\n\
             Also add \"objective_done\" to your JSON answer. Set it to true only if what \
             <done_when> says has happened by the end of <LatestMessage>, and to false \
             otherwise.\n"
        )
    }

    fn build_user_prompt(&self, vars: &TemplateVars) -> String {
        let mut prompt = self
            .context
            .room_context
            .render("PreviousCharactersPresent", vars);

        prompt.push_str(&format!(
            "<LatestMessage>\n  {}\n</LatestMessage>\n\n",
            self.context.latest_message
        ));

        prompt.push_str(
            "Base your decision on what happens in <LatestMessage>, not on what the player attempted in <RecentHistory>.\n",
        );

        prompt
    }
}
