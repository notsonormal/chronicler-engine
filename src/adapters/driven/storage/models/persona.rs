//! [DOC: docs/diataxis/reference/storage.md]
//! Persona database model

use crate::error::EngineError;
use crate::domain::model::character::PersonaCard;
use crate::adapters::driven::storage::models::character::DbCharacterSheet;

pub struct DbPersona {
    pub id: i64,
    pub key: String,
    pub sheet: DbCharacterSheet,
    pub inventory: String, // JSON: Vec<String>
    pub created_at: String,
    pub updated_at: String,
}

impl DbPersona {
    pub fn from_row(row: &rusqlite::Row<'_>) -> rusqlite::Result<Self> {
        const SHEET_START: usize = 2;
        const AFTER_SHEET: usize = SHEET_START + DbCharacterSheet::COLUMN_COUNT;
        Ok(DbPersona {
            id: row.get(0)?,
            key: row.get(1)?,
            sheet: DbCharacterSheet::from_row(row, SHEET_START)?,
            inventory: row.get(AFTER_SHEET)?,
            created_at: row.get(AFTER_SHEET + 1)?,
            updated_at: row.get(AFTER_SHEET + 2)?,
        })
    }

    pub(crate) fn to_card(&self) -> Result<PersonaCard, EngineError> {
        let inventory: Vec<String> = serde_json::from_str(&self.inventory)
            .map_err(|e| EngineError::Parse(format!("Failed to deserialize inventory: {e}")))?;

        Ok(PersonaCard {
            key: self.key.clone(),
            sheet: self.sheet.to_sheet(),
            inventory,
        })
    }
}
