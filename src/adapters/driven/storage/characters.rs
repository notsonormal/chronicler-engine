//! [DOC: docs/diataxis/reference/storage.md]

use chrono::Utc;
use rusqlite::OptionalExtension;

use crate::adapters::driven::storage::models::character::{DbCharacter, DbCharacterSheet};
use crate::adapters::driven::storage::{DeletedSeedKey, Storage, StorageCall};
use crate::domain::model::character::CharacterCard;
use crate::domain::model::stored_image::StoredImage;
use crate::error::{DatabaseContext, EngineError};

const SELECT_COLUMNS: &str = "id, key, world_id, name, description, personality, scenario, example_dialogue, secrets, profile_image, headshot_image, inventory, relationships";

impl Storage {
    pub fn list_characters(&self, world_id: i64) -> Result<Vec<CharacterCard>, EngineError> {
        self.with_conn(StorageCall::ListCharacters, |conn| {
            let sql = format!("SELECT {SELECT_COLUMNS} FROM characters WHERE world_id = ?");
            let mut stmt = conn
                .prepare(&sql)
                .db_context("Failed to prepare the characters query")?;
            let rows = stmt
                .query_map([world_id], DbCharacter::from_row)
                .db_context("Failed to query the characters")?
                .collect::<Result<Vec<_>, _>>()
                .db_context("Failed to read a character row")?;
            Ok(rows.into_iter().map(DbCharacter::into_card).collect())
        })
    }

    pub fn get_character(
        &self,
        world_id: i64,
        key: &str,
    ) -> Result<Option<CharacterCard>, EngineError> {
        self.with_conn(StorageCall::GetCharacter, |conn| {
            let sql =
                format!("SELECT {SELECT_COLUMNS} FROM characters WHERE world_id = ?1 AND key = ?2");
            let row = conn
                .query_row(
                    &sql,
                    rusqlite::params![world_id, key],
                    DbCharacter::from_row,
                )
                .optional()
                .db_context("Failed to query the character")?;
            Ok(row.map(DbCharacter::into_card))
        })
    }

    pub fn seed_character(&self, world_id: i64, card: &CharacterCard) -> Result<(), EngineError> {
        self.with_conn(StorageCall::SeedCharacter, |conn| {
            Self::insert_character_row(conn, world_id, card, true)
        })
    }

    /// The new images and the card are one transaction, so a refused create stores no image.
    pub fn create_character(
        &self,
        world_id: i64,
        card: &CharacterCard,
        images: &[StoredImage],
    ) -> Result<(), EngineError> {
        self.with_conn(StorageCall::CreateCharacter, |conn| {
            let tx = conn
                .unchecked_transaction()
                .db_context("Failed to begin the character create")?;
            Self::insert_images_in(&tx, images)?;
            Self::require_named_uploads_in(&tx, &card.sheet)?;
            Self::insert_character_row(&tx, world_id, card, false)?;
            tx.commit()
                .db_context("Failed to commit the character create")
        })
    }

    pub fn update_character(
        &self,
        world_id: i64,
        card: &CharacterCard,
        images: &[StoredImage],
    ) -> Result<bool, EngineError> {
        self.with_conn(StorageCall::UpdateCharacter, |conn| {
            let tx = conn
                .unchecked_transaction()
                .db_context("Failed to begin the character update")?;
            Self::insert_images_in(&tx, images)?;
            Self::require_named_uploads_in(&tx, &card.sheet)?;
            let now = Utc::now().to_rfc3339();
            let (inventory_json, relationships_json) = Self::serialize_card_lists(card)?;
            let updated = DbCharacterSheet::with_params(&card.sheet, |sheet_params| {
                let mut params: Vec<&dyn rusqlite::ToSql> =
                    Vec::with_capacity(DbCharacterSheet::COLUMN_COUNT + 5);
                params.extend_from_slice(sheet_params);
                params.extend([
                    &inventory_json as &dyn rusqlite::ToSql,
                    &relationships_json,
                    &now,
                    &world_id,
                    &card.id,
                ]);
                tx.execute(
                    &format!(
                        "UPDATE characters SET {}, inventory = ?, relationships = ?, updated_at = ?
                         WHERE world_id = ? AND key = ?",
                        DbCharacterSheet::UPDATE_ASSIGNMENTS
                    ),
                    params.as_slice(),
                )
            })
            .db_context("Failed to update the character")?;
            if updated == 0 {
                return Ok(false);
            }
            Self::delete_unused_images_in(&tx)?;
            tx.commit()
                .db_context("Failed to commit the character update")?;
            Ok(true)
        })
    }

    pub fn delete_character(
        &self,
        world_id: i64,
        world_key: &str,
        character_key: &str,
    ) -> Result<bool, EngineError> {
        self.with_conn(StorageCall::DeleteCharacter, |conn| {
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
                tx.execute(
                    "DELETE FROM card_changes
                     WHERE card_kind = 'character'
                       AND card_character_id = ?1
                       AND game_id IN (SELECT id FROM games WHERE world_key = ?2)",
                    rusqlite::params![character_key, world_key],
                )
                .db_context("Failed to delete the character's card changes")?;
                DeletedSeedKey::Character {
                    world_key,
                    character_key,
                }
                .record_in(&tx)?;
                Self::delete_unused_images_in(&tx)?;
            }
            tx.commit()
                .db_context("Failed to commit the character delete")?;
            Ok(deleted > 0)
        })
    }

    fn insert_character_row(
        conn: &rusqlite::Connection,
        world_id: i64,
        card: &CharacterCard,
        ignore_existing: bool,
    ) -> Result<(), EngineError> {
        let (inventory_json, relationships_json) = Self::serialize_card_lists(card)?;
        let context = if ignore_existing {
            "Failed to seed the character"
        } else {
            "Failed to create the character"
        };
        Self::insert_card_row(
            conn,
            "characters",
            &card.id,
            &world_id,
            &card.sheet,
            "inventory, relationships",
            &[&inventory_json, &relationships_json],
            ignore_existing,
            || EngineError::CharacterAlreadyExists(card.id.clone()),
            context,
        )
    }

    fn serialize_card_lists(card: &CharacterCard) -> Result<(String, String), EngineError> {
        let inventory_json = serde_json::to_string(&card.inventory)
            .map_err(|e| EngineError::Parse(format!("Failed to serialize inventory: {e}")))?;
        let relationships_json = serde_json::to_string(&card.relationships)
            .map_err(|e| EngineError::Parse(format!("Failed to serialize relationships: {e}")))?;
        Ok((inventory_json, relationships_json))
    }
}
