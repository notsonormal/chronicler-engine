//! [DOC: docs/diataxis/reference/storage.md]

use chrono::Utc;

use crate::adapters::driven::storage::models::character::DbCharacterSheet;
use crate::adapters::driven::storage::models::persona::DbPersona;
use crate::adapters::driven::storage::{DeletedSeedKey, Storage, StorageCall};
use crate::domain::model::character::{Persona, PersonaCard};
use crate::domain::model::stored_image::StoredImage;
use crate::error::{DatabaseContext, EngineError};

const PERSONA_SELECT: &str = "SELECT p.id, p.key, w.key, p.name, p.description, p.personality, \
     p.scenario, p.example_dialogue, p.secrets, p.profile_image, p.headshot_image, p.inventory \
     FROM personas p LEFT JOIN worlds w ON p.world_id = w.id";

impl Storage {
    /// NOCASE folds A–Z only. The key breaks a tie, because Persona names are not unique.
    pub fn list_personas(&self) -> Result<Vec<Persona>, EngineError> {
        self.with_conn(StorageCall::ListPersonas, |conn| {
            let mut stmt = conn
                .prepare(&format!(
                    "{PERSONA_SELECT} ORDER BY p.name COLLATE NOCASE, p.key"
                ))
                .db_context("Failed to prepare the personas query")?;
            let rows = stmt
                .query_map([], DbPersona::from_row)
                .db_context("Failed to query the personas")?
                .collect::<Result<Vec<_>, _>>()
                .db_context("Failed to read a persona row")?;
            Ok(rows.into_iter().map(DbPersona::into_persona).collect())
        })
    }

    pub fn get_persona(&self, key: &str) -> Result<Option<Persona>, EngineError> {
        self.with_conn(StorageCall::GetPersona, |conn| {
            let mut stmt = conn
                .prepare(&format!("{PERSONA_SELECT} WHERE p.key = ?"))
                .db_context("Failed to prepare the persona read")?;
            let result = stmt.query_row([key], DbPersona::from_row);
            match result {
                Ok(db_persona) => Ok(Some(db_persona.into_persona())),
                Err(rusqlite::Error::QueryReturnedNoRows) => Ok(None),
                Err(e) => Err(e).db_context("Failed to read the persona"),
            }
        })
    }

    pub fn require_persona(&self, key: &str) -> Result<Persona, EngineError> {
        self.get_persona(key)?
            .ok_or_else(|| EngineError::PersonaNotFound(key.to_string()))
    }

    pub fn seed_persona(
        &self,
        key: &str,
        world_id: Option<i64>,
        card: &PersonaCard,
    ) -> Result<(), EngineError> {
        self.with_conn(StorageCall::SeedPersona, |conn| {
            Self::insert_persona_row(conn, key, world_id, card, true)
        })
    }

    /// The new images and the card are one transaction, so a refused create stores no image.
    pub fn create_persona(
        &self,
        world_id: Option<i64>,
        card: &PersonaCard,
        images: &[StoredImage],
    ) -> Result<(), EngineError> {
        self.with_conn(StorageCall::CreatePersona, |conn| {
            let tx = conn
                .unchecked_transaction()
                .db_context("Failed to begin the persona create")?;
            Self::insert_images_in(&tx, images)?;
            Self::require_named_uploads_in(&tx, &card.sheet)?;
            Self::insert_persona_row(&tx, &card.key, world_id, card, false)?;
            tx.commit()
                .db_context("Failed to commit the persona create")
        })
    }

    pub fn update_persona(
        &self,
        world_id: Option<i64>,
        card: &PersonaCard,
        images: &[StoredImage],
    ) -> Result<bool, EngineError> {
        self.with_conn(StorageCall::UpdatePersona, |conn| {
            let tx = conn
                .unchecked_transaction()
                .db_context("Failed to begin the persona update")?;
            Self::insert_images_in(&tx, images)?;
            Self::require_named_uploads_in(&tx, &card.sheet)?;
            let now = Utc::now().to_rfc3339();
            let inventory_json = Self::serialize_persona_inventory(card)?;
            let updated = DbCharacterSheet::with_params(&card.sheet, |sheet_params| {
                let mut params: Vec<&dyn rusqlite::ToSql> =
                    Vec::with_capacity(DbCharacterSheet::COLUMN_COUNT + 4);
                params.extend_from_slice(sheet_params);
                params.push(&inventory_json);
                params.push(&now);
                params.push(&card.key);
                let sql = match world_id {
                    Some(ref wid) => {
                        params.push(wid);
                        format!(
                            "UPDATE personas SET {}, inventory = ?, updated_at = ?
                             WHERE key = ? AND world_id = ?",
                            DbCharacterSheet::UPDATE_ASSIGNMENTS
                        )
                    }
                    None => format!(
                        "UPDATE personas SET {}, inventory = ?, updated_at = ?
                         WHERE key = ? AND world_id IS NULL",
                        DbCharacterSheet::UPDATE_ASSIGNMENTS
                    ),
                };
                tx.execute(&sql, params.as_slice())
            })
            .db_context("Failed to update the persona")?;
            if updated == 0 {
                return Ok(false);
            }
            Self::delete_unused_images_in(&tx)?;
            tx.commit()
                .db_context("Failed to commit the persona update")?;
            Ok(true)
        })
    }

    pub fn delete_persona(&self, world_id: Option<i64>, key: &str) -> Result<bool, EngineError> {
        self.with_conn(StorageCall::DeletePersona, |conn| {
            let exists = Self::persona_exists_in_place(conn, world_id, key)?;
            if !exists {
                return Ok(false);
            }
            let game_names = Self::game_names_using_persona_in(conn, key)?;
            if !game_names.is_empty() {
                return Err(EngineError::PersonaHasGames { game_names });
            }
            let tx = conn
                .unchecked_transaction()
                .db_context("Failed to begin the persona delete")?;
            let deleted = match world_id {
                Some(wid) => tx.execute(
                    "DELETE FROM personas WHERE key = ?1 AND world_id = ?2",
                    rusqlite::params![key, wid],
                ),
                None => tx.execute(
                    "DELETE FROM personas WHERE key = ?1 AND world_id IS NULL",
                    [key],
                ),
            }
            .db_context("Failed to delete the persona")?;
            if deleted > 0 {
                DeletedSeedKey::Persona(key).record_in(&tx)?;
                Self::delete_unused_images_in(&tx)?;
            }
            tx.commit()
                .db_context("Failed to commit the persona delete")?;
            Ok(deleted > 0)
        })
    }

    fn persona_exists_in_place(
        conn: &rusqlite::Connection,
        world_id: Option<i64>,
        key: &str,
    ) -> Result<bool, EngineError> {
        let found: i64 = match world_id {
            Some(wid) => conn.query_row(
                "SELECT EXISTS(SELECT 1 FROM personas WHERE key = ?1 AND world_id = ?2)",
                rusqlite::params![key, wid],
                |row| row.get(0),
            ),
            None => conn.query_row(
                "SELECT EXISTS(SELECT 1 FROM personas WHERE key = ?1 AND world_id IS NULL)",
                [key],
                |row| row.get(0),
            ),
        }
        .db_context("Failed to check whether the persona exists")?;
        Ok(found != 0)
    }

    fn game_names_using_persona_in(
        conn: &rusqlite::Connection,
        key: &str,
    ) -> Result<Vec<String>, EngineError> {
        let mut stmt = conn
            .prepare(
                "SELECT display_name FROM games WHERE persona_key = ?1
                 ORDER BY updated_at DESC, id DESC",
            )
            .db_context("Failed to prepare the persona usage query")?;
        stmt.query_map([key], |row| row.get(0))
            .db_context("Failed to query the games using the persona")?
            .collect::<Result<Vec<String>, _>>()
            .db_context("Failed to read a game name")
    }

    fn insert_persona_row(
        conn: &rusqlite::Connection,
        key: &str,
        world_id: Option<i64>,
        card: &PersonaCard,
        ignore_existing: bool,
    ) -> Result<(), EngineError> {
        let inventory_json = Self::serialize_persona_inventory(card)?;
        let context = if ignore_existing {
            "Failed to seed the persona"
        } else {
            "Failed to create the persona"
        };
        Self::insert_card_row(
            conn,
            "personas",
            key,
            &world_id,
            &card.sheet,
            "inventory",
            &[&inventory_json],
            ignore_existing,
            || EngineError::PersonaAlreadyExists(key.to_string()),
            context,
        )
    }

    fn serialize_persona_inventory(card: &PersonaCard) -> Result<String, EngineError> {
        serde_json::to_string(&card.inventory)
            .map_err(|e| EngineError::Parse(format!("Failed to serialize inventory: {e}")))
    }
}
