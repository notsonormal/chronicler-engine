//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use crate::domain::model::character::PersonaCard;
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense, ResponseLength};

pub const DEFAULT_OPTION_COUNT: u32 = 3;

#[derive(Debug, Clone)]
pub struct TemplateVars {
    pub user: String,
    pub persona_description: String,
    pub persona_personality: String,
    pub persona_background: String,
    pub narrative_perspective: String,
    pub narrative_tense: String,
    pub option_count: String,
    pub response_length: String,
}

impl TemplateVars {
    pub fn new(user: impl Into<String>) -> Self {
        Self {
            user: user.into(),
            persona_description: String::new(),
            persona_personality: String::new(),
            persona_background: String::new(),
            narrative_perspective: "third".to_string(),
            narrative_tense: "past".to_string(),
            option_count: DEFAULT_OPTION_COUNT.to_string(),
            response_length: ResponseLength::Flexible.prompt_text().to_string(),
        }
    }

    pub fn from_persona(persona: &PersonaCard) -> Self {
        Self {
            persona_description: persona.sheet.description.clone(),
            persona_personality: persona.sheet.personality.clone(),
            persona_background: persona.sheet.scenario.clone(),
            ..Self::new(persona.sheet.name.clone())
        }
    }

    pub fn with_perspective_and_tense(
        mut self,
        perspective: NarrativePerspective,
        tense: NarrativeTense,
    ) -> Self {
        self.narrative_perspective = perspective.as_str().to_string();
        self.narrative_tense = tense.as_str().to_string();
        self
    }

    pub fn with_option_count(mut self, count: u32) -> Self {
        self.option_count = count.to_string();
        self
    }

    pub fn with_response_length(mut self, response_length: ResponseLength) -> Self {
        self.response_length = response_length.prompt_text().to_string();
        self
    }

    pub fn render(&self, text: &str) -> String {
        text.replace("{{user}}", &self.user)
            .replace("{{persona_description}}", &self.persona_description)
            .replace("{{persona_personality}}", &self.persona_personality)
            .replace("{{persona_background}}", &self.persona_background)
            .replace("{{narrative_perspective}}", &self.narrative_perspective)
            .replace("{{narrative_tense}}", &self.narrative_tense)
            .replace("{{option_count}}", &self.option_count)
            .replace("{{response_length}}", &self.response_length)
    }

    pub fn replace_user_placeholder(text: &str, persona_name: &str) -> String {
        if persona_name.trim().is_empty() {
            return text.to_string();
        }
        text.replace("{{user}}", persona_name)
    }
}
