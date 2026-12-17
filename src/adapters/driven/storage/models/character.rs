//! [DOC: docs/diataxis/reference/storage.md]

use crate::domain::model::character::{CharacterSheet, CharacterCard, Relationship};
use crate::adapters::driven::storage::utils::json_column::Json;

/// Positional columns (`from_row`): callers' SELECT must list them in this order.
pub struct DbCharacterSheet {
    pub name: String,
    pub description: String,
    pub personality: String,
    pub scenario: String,
    pub example_dialogue: String,
    pub secrets: String,
    pub profile_image: Option<String>,
    pub headshot_image: Option<String>,
}

impl DbCharacterSheet {
    pub const COLUMN_COUNT: usize = 8;
    pub(crate) const COLUMNS: &str = "name, description, personality, scenario, example_dialogue, secrets, profile_image, headshot_image";
    pub(crate) const UPDATE_ASSIGNMENTS: &str = "name = ?, description = ?, personality = ?, scenario = ?, example_dialogue = ?, secrets = ?, profile_image = ?, headshot_image = ?";

    pub(crate) fn with_params<R>(
        sheet: &CharacterSheet,
        f: impl FnOnce(&[&dyn rusqlite::ToSql]) -> R,
    ) -> R {
        let profile = sheet.profile_image.as_deref().filter(|s| !s.is_empty());
        let headshot = sheet.headshot_image.as_deref().filter(|s| !s.is_empty());
        let params: [&dyn rusqlite::ToSql; Self::COLUMN_COUNT] = [
            &sheet.name,
            &sheet.description,
            &sheet.personality,
            &sheet.scenario,
            &sheet.example_dialogue,
            &sheet.secrets,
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
            secrets: row.get(first_column + 5)?,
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
            secrets: self.secrets.clone(),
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
    pub inventory: Json<Vec<String>>,
    pub relationships: Json<Vec<Relationship>>,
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
            relationships: row.get(AFTER_SHEET + 1)?,
        })
    }

    pub(crate) fn into_card(self) -> CharacterCard {
        CharacterCard {
            id: self.key,
            sheet: self.sheet.to_sheet(),
            inventory: self.inventory.0,
            relationships: self.relationships.0,
        }
    }
}
