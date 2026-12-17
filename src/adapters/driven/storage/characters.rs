//! [DOC: docs/diataxis/reference/storage.md]

use chrono::Utc;
use rusqlite::OptionalExtension;

use crate::adapters::driven::storage::models::character::{DbCharacter, DbCharacterSheet};
use crate::adapters::driven::storage::{Backend, DeletedSeedKey, Storage, StorageCall};
use crate::domain::model::character::CharacterCard;
use crate::error::{DatabaseContext, EngineError};

const SELECT_COLUMNS: &str = "id, key, world_id, name, description, personality, scenario, example_dialogue, secrets, profile_image, headshot_image, inventory, relationships";

impl Storage {
    pub fn list_characters(&self, world_id: i64) -> Result<Vec<CharacterCard>, EngineError> {
        self.with_backend_mut(StorageCall::ListCharacters, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                let sql = format!("SELECT {SELECT_COLUMNS} FROM characters WHERE world_id = ?");
                let mut stmt = conn
                    .prepare(&sql)
                    .db_context("Failed to prepare the characters query")?;
                let rows = stmt
                    .query_map([world_id], DbCharacter::from_row)
                    .db_context("Failed to query the characters")?
                    .collect::<Result<Vec<_>, _>>()
                    .db_context("Failed to read a character row")?;
                rows.iter().map(DbCharacter::to_card).collect()
            }
        })
    }

    pub fn get_character(
        &self,
        world_id: i64,
        key: &str,
    ) -> Result<Option<CharacterCard>, EngineError> {
        self.with_backend_mut(StorageCall::GetCharacter, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                let sql = format!(
                    "SELECT {SELECT_COLUMNS} FROM characters WHERE world_id = ?1 AND key = ?2"
                );
                let row = conn
                    .query_row(
                        &sql,
                        rusqlite::params![world_id, key],
                        DbCharacter::from_row,
                    )
                    .optional()
                    .db_context("Failed to query the character")?;
                row.map(|db| db.to_card()).transpose()
            }
        })
    }

    pub fn seed_character(&self, world_id: i64, card: &CharacterCard) -> Result<(), EngineError> {
        self.with_backend_mut(StorageCall::SeedCharacter, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                Self::insert_character_row(&conn, world_id, card, true)
            }
        })
    }

    pub fn create_character(&self, world_id: i64, card: &CharacterCard) -> Result<(), EngineError> {
        self.with_backend_mut(StorageCall::CreateCharacter, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                Self::insert_character_row(&conn, world_id, card, false)
            }
        })
    }

    pub fn update_character(
        &self,
        world_id: i64,
        card: &CharacterCard,
    ) -> Result<bool, EngineError> {
        self.with_backend_mut(StorageCall::UpdateCharacter, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                let now = Utc::now().to_rfc3339();
                let (inventory_json, relationships_json) = Self::serialize_card_lists(card)?;
                let updated = DbCharacterSheet::with_params(&card.sheet, |sheet_params| {
                    let mut params: Vec<&dyn rusqlite::ToSql> = Vec::with_capacity(
                        DbCharacterSheet::COLUMN_COUNT + 5,
                    );
                    params.extend_from_slice(sheet_params);
                    params.extend([
                        &inventory_json as &dyn rusqlite::ToSql,
                        &relationships_json,
                        &now,
                        &world_id,
                        &card.id,
                    ]);
                    conn.execute(
                        &format!(
                            "UPDATE characters SET {}, inventory = ?, relationships = ?, updated_at = ?
                             WHERE world_id = ? AND key = ?",
                            DbCharacterSheet::UPDATE_ASSIGNMENTS
                        ),
                        params.as_slice(),
                    )
                })
                .db_context("Failed to update the character")?;
                Ok(updated > 0)
            }
        })
    }

    pub fn delete_character(
        &self,
        world_id: i64,
        world_key: &str,
        character_key: &str,
    ) -> Result<bool, EngineError> {
        self.with_backend_mut(StorageCall::DeleteCharacter, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                let tx = conn
                    .unchecked_transaction()
                    .db_context("Failed to begin the character delete")?;
                let deleted = tx
                    .execute(
                        "DELETE FROM characters WHERE world_id = ?1 AND key = ?2",
                        rusqlite::params![world_id, character_key],
                    )
                    .db_context("Failed to delete the character")?;
                if deleted > 0 {
                    DeletedSeedKey::Character {
                        world_key,
                        character_key,
                    }
                    .record_in(&tx)?;
                }
                tx.commit()
                    .db_context("Failed to commit the character delete")?;
                Ok(deleted > 0)
            }
        })
    }

    fn insert_character_row(
        conn: &rusqlite::Connection,
        world_id: i64,
        card: &CharacterCard,
        ignore_existing: bool,
    ) -> Result<(), EngineError> {
        let now = Utc::now().to_rfc3339();
        let (inventory_json, relationships_json) = Self::serialize_card_lists(card)?;
        let verb = if ignore_existing {
            "INSERT OR IGNORE INTO"
        } else {
            "INSERT INTO"
        };
        let result = DbCharacterSheet::with_params(&card.sheet, |sheet_params| {
            let mut params: Vec<&dyn rusqlite::ToSql> = vec![&card.id, &world_id];
            params.extend_from_slice(sheet_params);
            params.extend([
                &inventory_json as &dyn rusqlite::ToSql,
                &relationships_json,
                &now,
                &now,
            ]);
            conn.execute(
                &format!(
                    "{verb} characters (key, world_id, {}, inventory, relationships, created_at, updated_at)
                     VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
                    DbCharacterSheet::COLUMNS
                ),
                params.as_slice(),
            )
        });
        result.map_err(|e| {
            if !ignore_existing && Self::is_unique_violation(&e) {
                EngineError::CharacterAlreadyExists(card.id.clone())
            } else {
                EngineError::Database {
                    context: if ignore_existing {
                        "Failed to seed the character"
                    } else {
                        "Failed to create the character"
                    },
                    source: e,
                }
            }
        })?;
        Ok(())
    }

    fn serialize_card_lists(card: &CharacterCard) -> Result<(String, String), EngineError> {
        let inventory_json = serde_json::to_string(&card.inventory)
            .map_err(|e| EngineError::Parse(format!("Failed to serialize inventory: {e}")))?;
        let relationships_json = serde_json::to_string(&card.relationships)
            .map_err(|e| EngineError::Parse(format!("Failed to serialize relationships: {e}")))?;
        Ok((inventory_json, relationships_json))
    }
}
