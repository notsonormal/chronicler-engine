//! [DOC: docs/diataxis/reference/storage.md]

use chrono::Utc;

use crate::error::{DatabaseContext, EngineError};
use crate::domain::model::character::CharacterCard;
use crate::adapters::driven::storage::{Backend, Storage, StorageCall};
use crate::adapters::driven::storage::models::character::{DbCharacter, DbCharacterSheet};

impl Storage {
    pub fn list_characters(&self, world_id: i64) -> Result<Vec<CharacterCard>, EngineError> {
        self.with_backend_mut(StorageCall::ListCharacters, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                let mut stmt = conn.prepare(
                    "SELECT id, key, world_id, name, description, personality, scenario, example_dialogue, summary, profile_image, headshot_image, inventory, triggers, relationships FROM characters WHERE world_id = ?",
                ).db_context("Failed to prepare the characters query")?;
                let rows = stmt
                    .query_map([world_id], DbCharacter::from_row)
                    .db_context("Failed to query the characters")?
                    .collect::<Result<Vec<_>, _>>()
                    .db_context("Failed to read a character row")?;
                rows.iter().map(DbCharacter::to_card).collect()
            }
        })
    }

    pub fn seed_character(&self, world_id: i64, card: &CharacterCard) -> Result<(), EngineError> {
        self.with_backend_mut(StorageCall::SeedCharacter, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                let now = Utc::now().to_rfc3339();
                let inventory_json = serde_json::to_string(&card.inventory)
                    .map_err(|e| EngineError::Parse(format!("Failed to serialize inventory: {e}")))?;
                let triggers_json = serde_json::to_string(&card.triggers)
                    .map_err(|e| EngineError::Parse(format!("Failed to serialize triggers: {e}")))?;
                let relationships_json = serde_json::to_string(&card.relationships)
                    .map_err(|e| EngineError::Parse(format!("Failed to serialize relationships: {e}")))?;

                DbCharacterSheet::with_params(&card.sheet, |sheet_params| {
                    let mut params: Vec<&dyn rusqlite::ToSql> = vec![&card.id, &world_id];
                    params.extend_from_slice(sheet_params);
                    params.extend([
                        &inventory_json as &dyn rusqlite::ToSql,
                        &triggers_json,
                        &relationships_json,
                        &now,
                        &now,
                    ]);
                    conn.execute(
                        &format!(
                            "INSERT OR IGNORE INTO characters (key, world_id, {}, inventory, triggers, relationships, created_at, updated_at)
                             VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
                            DbCharacterSheet::COLUMNS
                        ),
                        params.as_slice(),
                    )
                })
                .db_context("Failed to seed the character")?;
                Ok(())
            }
        })
    }
}
