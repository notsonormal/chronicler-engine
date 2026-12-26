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
        prompt.push_str("<AvailableCharacterIds>\n");
        for character in CharacterCard::in_id_order(self.context.all_known_characters) {
            prompt.push_str(&format!(
                "  <Character id=\"{}\" name=\"{}\"/>\n",
                character.id, character.sheet.name
            ));
        }
        prompt.push_str("</AvailableCharacterIds>\n\n");

        if !self.context.all_regions.is_empty() {
            prompt.push_str("<AvailableRegions>\n");
            for region in self.context.all_regions {
                prompt.push_str(&format!(
                    "  <Region id=\"{}\" name=\"{}\"/>\n",
                    region.id, region.name
                ));
            }
            prompt.push_str("</AvailableRegions>\n\n");
        }

        prompt.push_str("<AvailableRooms>\n");
        for room in self.context.all_rooms {
            let region = room
                .region_id
                .as_ref()
                .map(|region_id| format!(" region=\"{region_id}\""))
                .unwrap_or_default();
            prompt.push_str(&format!(
                "  <Room id=\"{}\" name=\"{}\"{region}/>\n",
                room.id, room.name
            ));
        }

        prompt.push_str("</AvailableRooms>\n");

        prompt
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
