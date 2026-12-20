//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use crate::domain::model::character::PersonaCard;
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense, ResponseLength};

pub const DEFAULT_OPTION_COUNT: u32 = 3;
pub const STORY_FRAME_LEAD_IN: &str = "Follow this World's story frame:";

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
    pub story_frame: String,
    pub writing_style: String,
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
            story_frame: String::new(),
            writing_style: String::new(),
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

    pub fn with_story_frame_and_writing_style(
        mut self,
        story_frame: impl Into<String>,
        writing_style: impl Into<String>,
    ) -> Self {
        self.story_frame = story_frame.into();
        self.writing_style = writing_style.into();
        self
    }

    pub fn render(&self, text: &str) -> String {
        let story_frame = self.render_story_frame_block();
        let writing_style = self.render_writing_style_block();
        let with_story_frame = Self::replace_optional_block(text, "{{story_frame}}", &story_frame);
        let with_world_blocks =
            Self::replace_optional_block(&with_story_frame, "{{writing_style}}", &writing_style);
        self.render_base(&with_world_blocks)
    }

    fn render_base(&self, text: &str) -> String {
        text.replace("{{user}}", &self.user)
            .replace("{{persona_description}}", &self.persona_description)
            .replace("{{persona_personality}}", &self.persona_personality)
            .replace("{{persona_background}}", &self.persona_background)
            .replace("{{narrative_perspective}}", &self.narrative_perspective)
            .replace("{{narrative_tense}}", &self.narrative_tense)
            .replace("{{option_count}}", &self.option_count)
            .replace("{{response_length}}", &self.response_length)
    }

    fn render_story_frame_block(&self) -> String {
        let trimmed = self.story_frame.trim();
        if trimmed.is_empty() {
            return String::new();
        }
        format!(
            "{STORY_FRAME_LEAD_IN}\n<StoryFrame>\n{}\n</StoryFrame>",
            self.render_base(trimmed)
        )
    }

    fn render_writing_style_block(&self) -> String {
        let trimmed = self.writing_style.trim();
        if trimmed.is_empty() {
            return String::new();
        }
        format!(
            "<WorldWritingStyle>\n{}\n</WorldWritingStyle>",
            self.render_base(trimmed)
        )
    }

    fn replace_optional_block(text: &str, placeholder: &str, block: &str) -> String {
        if !text.contains(placeholder) {
            return text.to_string();
        }
        if !block.is_empty() {
            return text.replace(placeholder, block);
        }
        // Drop standalone placeholder lines and any extra blank line created beside them.
        let mut out: Vec<String> = Vec::new();
        let mut skip_following_blank = false;
        let mut removed_trailing_line = false;
        for line in text.lines() {
            if line.trim() == placeholder {
                skip_following_blank = true;
                removed_trailing_line = true;
                continue;
            }
            if skip_following_blank && line.is_empty() {
                skip_following_blank = false;
                continue;
            }
            skip_following_blank = false;
            removed_trailing_line = false;
            if line.contains(placeholder) {
                out.push(line.replace(placeholder, ""));
            } else {
                out.push(line.to_string());
            }
        }
        if removed_trailing_line {
            while out.last().is_some_and(String::is_empty) {
                out.pop();
            }
        }
        out.join("\n")
    }

    pub fn replace_user_placeholder(text: &str, persona_name: &str) -> String {
        if persona_name.trim().is_empty() {
            return text.to_string();
        }
        text.replace("{{user}}", persona_name)
    }
}
