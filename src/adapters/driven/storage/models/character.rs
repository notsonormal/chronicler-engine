//! [DOC: docs/diataxis/reference/storage.md]

use crate::error::EngineError;
use crate::domain::model::character::{CharacterSheet, CharacterCard, Relationship};
use crate::domain::model::trigger::Trigger;

/// The sheet columns that the `characters` and the `personas` rows share, in
/// the order of their SELECT.
pub struct DbCharacterSheet {
    pub name: String,
    pub description: String,
    pub personality: String,
    pub scenario: String,
    pub example_dialogue: String,
    pub summary: Option<String>,
    pub profile_image: Option<String>,
    pub headshot_image: Option<String>,
}

impl DbCharacterSheet {
    /// Equals the number of columns `from_row` reads; the callers place their next column after it.
    pub const COLUMN_COUNT: usize = 8;
    pub(crate) const COLUMNS: &str = "name, description, personality, scenario, example_dialogue, summary, profile_image, headshot_image";

    pub(crate) fn with_params<R>(
        sheet: &CharacterSheet,
        f: impl FnOnce(&[&dyn rusqlite::ToSql]) -> R,
    ) -> R {
        let summary = sheet.summary.as_deref().filter(|s| !s.is_empty());
        let profile = sheet.profile_image.as_deref().filter(|s| !s.is_empty());
        let headshot = sheet.headshot_image.as_deref().filter(|s| !s.is_empty());
        let params: [&dyn rusqlite::ToSql; Self::COLUMN_COUNT] = [
            &sheet.name,
            &sheet.description,
            &sheet.personality,
            &sheet.scenario,
            &sheet.example_dialogue,
            &summary,
            &profile,
            &headshot,
        ];
        f(&params)
    }

    pub fn from_row(row: &rusqlite::Row<'_>, first_column: usize) -> rusqlite::Result<Self> {
        Ok(DbCharacterSheet {
            name: row.get(first_column)?,
            description: row.get(first_column + 1)?,
            personality: row.get(first_column + 2)?,
            scenario: row.get(first_column + 3)?,
            example_dialogue: row.get(first_column + 4)?,
            summary: row.get(first_column + 5)?,
            profile_image: row.get(first_column + 6)?,
            headshot_image: row.get(first_column + 7)?,
        })
    }

    pub fn to_sheet(&self) -> CharacterSheet {
        CharacterSheet {
            name: self.name.clone(),
            description: self.description.clone(),
            personality: self.personality.clone(),
            scenario: self.scenario.clone(),
            example_dialogue: self.example_dialogue.clone(),
            summary: self.summary.clone().filter(|s| !s.is_empty()),
            profile_image: self.profile_image.clone().filter(|s| !s.is_empty()),
            headshot_image: self.headshot_image.clone().filter(|s| !s.is_empty()),
        }
    }
}

pub struct DbCharacter {
    pub id: i64,
    pub key: String,
    pub world_id: i64,
    pub sheet: DbCharacterSheet,
    pub inventory: String,     // JSON: Vec<String>
    pub triggers: String,      // JSON: Vec<Trigger>
    pub relationships: String, // JSON: Vec<Relationship>
}

impl DbCharacter {
    pub fn from_row(row: &rusqlite::Row<'_>) -> rusqlite::Result<Self> {
        const SHEET_START: usize = 3;
        const AFTER_SHEET: usize = SHEET_START + DbCharacterSheet::COLUMN_COUNT;
        Ok(DbCharacter {
            id: row.get(0)?,
            key: row.get(1)?,
            world_id: row.get(2)?,
            sheet: DbCharacterSheet::from_row(row, SHEET_START)?,
            inventory: row.get(AFTER_SHEET)?,
            triggers: row.get(AFTER_SHEET + 1)?,
            relationships: row.get(AFTER_SHEET + 2)?,
        })
    }

    pub(crate) fn to_card(&self) -> Result<CharacterCard, EngineError> {
        let inventory: Vec<String> = serde_json::from_str(&self.inventory)
            .map_err(|e| EngineError::Parse(format!("Failed to deserialize inventory: {e}")))?;
        let triggers: Vec<Trigger> = serde_json::from_str(&self.triggers)
            .map_err(|e| EngineError::Parse(format!("Failed to deserialize triggers: {e}")))?;
        let relationships: Vec<Relationship> = serde_json::from_str(&self.relationships)
            .map_err(|e| EngineError::Parse(format!("Failed to deserialize relationships: {e}")))?;

        Ok(CharacterCard {
            id: self.key.clone(),
            sheet: self.sheet.to_sheet(),
            inventory,
            triggers,
            relationships,
        })
    }
}
