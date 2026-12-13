//! The scene a prompt-assembly test renders from: one World with a rule, a
//! one-room Map, the standard Persona, one Character and a history, beside the
//! System preset those tests render.
#![allow(clippy::expect_used)]

use crate::application::prompting::{CharacterContext, PromptContext};
use crate::domain::model::character::{CharacterCard, PersonaCard};
use crate::domain::model::map::{MapDef, Room};
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense};
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::domain::model::world::WorldCard;
use crate::test_support::fixtures::{default_story_row, TestCharacter, TestMap, TestPersona, TestWorld};

const WRITING_STYLE: &str = "{{narrative_perspective}}-person limited perspective, {{narrative_tense}} tense narrative prose.";
const OUTPUT_FORMAT: &str = "Write one paragraph.\n\nResponse Length:\nShort";

pub fn prompt_preset() -> PromptPreset {
    PromptPreset {
        id: "system_test".to_string(),
        name: "Test System".to_string(),
        role: Some("You are a test narrator.".to_string()),
        instructions: Some("Follow the world's rules.".to_string()),
        writing_style: Some(WRITING_STYLE.to_string()),
        output_format: Some(OUTPUT_FORMAT.to_string()),
        allowed_modes: vec![],
        is_default: true,
        preset_type: PresetType::System,
        ..PromptPreset::default()
    }
}

pub struct TestPromptScene {
    pub world: WorldCard,
    pub map: MapDef,
    pub persona: PersonaCard,
    pub characters: Vec<CharacterCard>,
    pub present: Vec<CharacterCard>,
    pub history: Vec<StoryRow>,
}

impl TestPromptScene {
    pub fn standard() -> Self {
        let characters = vec![TestCharacter::named("character_1", "Test Character")];
        Self {
            world: TestWorld::with_rule("No fast travel."),
            map: TestMap::single_room("room_1"),
            persona: TestPersona::standard(),
            present: characters.clone(),
            characters,
            history: vec![StoryRow {
                id: 1,
                text: "You enter the inn.".to_string(),
                message_type: MessageType::Narration,
                timestamp: chrono::Utc::now(),
                ..default_story_row(MessageType::Narration)
            }],
        }
    }

    pub fn with_characters(
        mut self,
        characters: Vec<CharacterCard>,
        present: Vec<CharacterCard>,
    ) -> Self {
        self.characters = characters;
        self.present = present;
        self
    }

    pub fn room(&self) -> &Room {
        self.map
            .get_room_by_id("room_1")
            .expect("the scene's room exists")
    }

    pub fn history_of(&self, count: usize) -> Vec<StoryRow> {
        (0..count)
            .map(|index| StoryRow {
                id: index as u64,
                text: format!("Entry {index} of the story, told at length so it spends tokens."),
                message_type: MessageType::Narration,
                timestamp: chrono::Utc::now(),
                ..default_story_row(MessageType::Narration)
            })
            .collect()
    }

    pub fn multiline_history_of(&self, count: usize) -> Vec<StoryRow> {
        self.history_of(count)
            .into_iter()
            .map(|mut row| {
                row.text = format!(
                    "Entry {} first line.\nEntry {} second line.",
                    row.id, row.id
                );
                row
            })
            .collect()
    }

    pub fn prompt_context<'a>(
        &'a self,
        history: &'a [StoryRow],
        user_message: &'a str,
    ) -> PromptContext<'a> {
        PromptContext::new(
            &self.world,
            NarrativePerspective::Second,
            NarrativeTense::Present,
            self.room(),
            CharacterContext {
                all_characters: &self.characters,
                characters_present: &self.present,
            },
            &self.persona,
            user_message,
            history,
        )
    }
}
