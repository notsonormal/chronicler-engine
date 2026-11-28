//! [DOC: docs/diataxis/reference/narrative/agent_system.md]
//! The room context of an Agent prompt: the current Room, the Characters present and the recent history

use crate::domain::model::character::{CharacterCard, PersonaCard};
use crate::domain::model::map::Room;
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::domain::model::template::TemplateVars;

/// What the Options Agent and the Quantifier read of the Game before their
/// question. The Quantifier reads `characters_present` as the Characters present
/// before the latest Message.
#[derive(Clone, Copy)]
pub struct AgentRoomContext<'a> {
    pub room: &'a Room,
    pub characters_present: &'a [CharacterCard],
    pub recent_history: &'a [StoryRow],
    pub persona: &'a PersonaCard,
}

impl AgentRoomContext<'_> {
    /// `characters_tag` names the Characters block, so each Agent says what the
    /// list means to its question.
    pub(crate) fn render(&self, characters_tag: &'static str, vars: &TemplateVars) -> String {
        let mut context = self.render_current_room();
        context.push_str(&self.render_characters(characters_tag, vars));
        context.push_str(&self.render_recent_history());
        context
    }

    fn render_current_room(&self) -> String {
        let room = self.room;
        let mut block = String::from("<CurrentRoom>\n");
        block.push_str(&format!("  <Name>{}</Name>\n", room.name));
        block.push_str(&format!(
            "  <Description>{}</Description>\n",
            room.description
        ));
        if let Some(navigation) = &room.navigation_description {
            block.push_str(&format!("  <Navigation>{navigation}</Navigation>\n"));
        }
        block.push_str("</CurrentRoom>\n\n");
        block
    }

    fn render_characters(&self, tag: &str, vars: &TemplateVars) -> String {
        if self.characters_present.is_empty() {
            return String::new();
        }
        let mut block = format!("<{tag}>\n");
        for character in CharacterCard::in_id_order(self.characters_present) {
            block.push_str(&format!(
                "  <Character id=\"{}\" name=\"{}\">{}</Character>\n",
                character.id,
                character.sheet.name,
                vars.render(&character.sheet.description)
            ));
        }
        block.push_str(&format!("</{tag}>\n\n"));
        block
    }

    /// An Input entry is sent by the Persona, and a Persona with an empty name
    /// leaves the entry without a sender.
    fn render_recent_history(&self) -> String {
        if self.recent_history.is_empty() {
            return String::new();
        }
        let mut block = String::from("<RecentHistory>\n");
        for entry in self.recent_history {
            let sender_label = match entry.message_type {
                MessageType::Narration => "Narrator",
                MessageType::Input => &self.persona.sheet.name,
                MessageType::System => "System",
            };
            if sender_label.is_empty() {
                block.push_str(&format!("  <Entry>{}</Entry>\n", entry.text));
            } else {
                block.push_str(&format!(
                    "  <Entry sender=\"{}\">{}</Entry>\n",
                    sender_label, entry.text
                ));
            }
        }
        block.push_str("</RecentHistory>\n\n");
        block
    }
}
