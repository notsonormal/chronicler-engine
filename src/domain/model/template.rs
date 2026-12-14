//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use crate::domain::model::character::PersonaCard;
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense};

/// Default number of generated options substituted for `{{option_count}}`.
pub const DEFAULT_OPTION_COUNT: u32 = 3;

/// Known template variables available for substitution.
#[derive(Debug, Clone)]
pub struct TemplateVars {
    /// `{{user}}` — the player character's name.
    pub user: String,
    /// `{{persona_description}}` — the player character's description.
    pub persona_description: String,
    /// `{{persona_personality}}` — the player character's personality.
    pub persona_personality: String,
    /// `{{persona_background}}` — the player character's background/scenario.
    pub persona_background: String,
    /// `{{narrative_perspective}}` — the configured narrative point of view (`second` / `third`).
    pub narrative_perspective: String,
    /// `{{narrative_tense}}` — the configured narrative tense (`past` / `present`).
    pub narrative_tense: String,
    /// `{{option_count}}` — how many options the options prompts request.
    pub option_count: String,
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

    pub fn render(&self, text: &str) -> String {
        text.replace("{{user}}", &self.user)
            .replace("{{persona_description}}", &self.persona_description)
            .replace("{{persona_personality}}", &self.persona_personality)
            .replace("{{persona_background}}", &self.persona_background)
            .replace("{{narrative_perspective}}", &self.narrative_perspective)
            .replace("{{narrative_tense}}", &self.narrative_tense)
            .replace("{{option_count}}", &self.option_count)
    }

    pub fn replace_user_placeholder(text: &str, persona_name: &str) -> String {
        // A blank Persona name must not silently erase `{{user}}` from player text.
        if persona_name.trim().is_empty() {
            return text.to_string();
        }
        text.replace("{{user}}", persona_name)
    }
}
