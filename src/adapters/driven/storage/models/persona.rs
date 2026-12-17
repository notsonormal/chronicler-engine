//! [DOC: docs/diataxis/reference/storage.md]

use crate::error::EngineError;
use crate::domain::model::character::{Persona, PersonaCard};
use crate::adapters::driven::storage::models::character::DbCharacterSheet;

pub struct DbPersona {
    pub id: i64,
    pub key: String,
    pub world_key: Option<String>,
    pub sheet: DbCharacterSheet,
    pub inventory: String, // JSON: Vec<String>
}

impl DbPersona {
    pub fn from_row(row: &rusqlite::Row<'_>) -> rusqlite::Result<Self> {
        const SHEET_START: usize = 3;
        const AFTER_SHEET: usize = SHEET_START + DbCharacterSheet::COLUMN_COUNT;
        Ok(DbPersona {
            id: row.get(0)?,
            key: row.get(1)?,
            world_key: row.get(2)?,
            sheet: DbCharacterSheet::from_row(row, SHEET_START)?,
            inventory: row.get(AFTER_SHEET)?,
        })
    }

    pub(crate) fn to_persona(&self) -> Result<Persona, EngineError> {
        let inventory: Vec<String> = serde_json::from_str(&self.inventory)
            .map_err(|e| EngineError::Parse(format!("Failed to deserialize inventory: {e}")))?;

        Ok(Persona {
            card: PersonaCard {
                key: self.key.clone(),
                sheet: self.sheet.to_sheet(),
                inventory,
                relationships: Vec::new(),
            },
            world_key: self.world_key.clone(),
        })
    }
}
