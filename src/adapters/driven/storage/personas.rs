//! [DOC: docs/diataxis/reference/storage.md]

use chrono::Utc;

use crate::error::{DatabaseContext, EngineError};
use crate::domain::model::character::{Persona, PersonaCard};
use crate::adapters::driven::storage::{Backend, Storage, StorageCall};
use crate::adapters::driven::storage::models::character::DbCharacterSheet;
use crate::adapters::driven::storage::models::persona::DbPersona;

const PERSONA_SELECT: &str = "SELECT p.id, p.key, w.key, p.name, p.description, p.personality, \
     p.scenario, p.example_dialogue, p.secrets, p.profile_image, p.headshot_image, p.inventory \
     FROM personas p LEFT JOIN worlds w ON p.world_id = w.id";

impl Storage {
    /// NOCASE folds A–Z only. The key breaks a tie, because Persona names are not unique.
    pub fn list_personas(&self) -> Result<Vec<Persona>, EngineError> {
        self.with_backend_mut(StorageCall::ListPersonas, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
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
                rows.iter().map(DbPersona::to_persona).collect()
            }
        })
    }

    pub fn get_persona(&self, key: &str) -> Result<Option<Persona>, EngineError> {
        self.with_backend_mut(StorageCall::GetPersona, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                let mut stmt = conn
                    .prepare(&format!("{PERSONA_SELECT} WHERE p.key = ?"))
                    .db_context("Failed to prepare the persona read")?;
                let result = stmt.query_row([key], DbPersona::from_row);
                match result {
                    Ok(db_persona) => Ok(Some(db_persona.to_persona()?)),
                    Err(rusqlite::Error::QueryReturnedNoRows) => Ok(None),
                    Err(e) => Err(e).db_context("Failed to read the persona"),
                }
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
        self.with_backend_mut(StorageCall::SeedPersona, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                let now = Utc::now().to_rfc3339();
                let inventory_json = serde_json::to_string(&card.inventory)
                    .map_err(|e| EngineError::Parse(format!("Failed to serialize inventory: {e}")))?;

                DbCharacterSheet::with_params(&card.sheet, |sheet_params| {
                    let mut params: Vec<&dyn rusqlite::ToSql> = vec![&key, &world_id];
                    params.extend_from_slice(sheet_params);
                    params.extend([&inventory_json as &dyn rusqlite::ToSql, &now, &now]);
                    conn.execute(
                        &format!(
                            "INSERT OR IGNORE INTO personas (key, world_id, {}, inventory, created_at, updated_at)
                             VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
                            DbCharacterSheet::COLUMNS
                        ),
                        params.as_slice(),
                    )
                })
                .db_context("Failed to seed the persona")?;
                Ok(())
            }
        })
    }
}
