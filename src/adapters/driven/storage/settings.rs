//! [DOC: docs/diataxis/reference/storage.md]

use chrono::Utc;

use crate::adapters::driven::storage::models::settings::DbSettings;
use crate::adapters::driven::storage::{Storage, StorageCall};
use crate::domain::model::settings::AppSettings;
use crate::error::{DatabaseContext, EngineError};

/// [TRIVIAL_ENUM]
#[derive(Clone, Copy)]
enum SettingsWrite {
    Replace,
    OnlyIfAbsent,
}

impl Storage {
    /// Reused by `update_settings` so the read-modify-write path takes the connection lock once.
    fn read_settings(conn: &rusqlite::Connection) -> Result<AppSettings, EngineError> {
        let mut stmt = conn.prepare(
            "SELECT id, connections, narration_connection_id, quantifier_connection_id, text_check, agents, mode_preset_registry, created_at, updated_at, objective_check_connection_id, impersonate_connection_id, options_connection_id FROM settings WHERE id = 1",
        ).db_context("Failed to prepare the settings read")?;
        let result = stmt.query_row([], DbSettings::from_row);
        match result {
            Ok(db_settings) => Ok(db_settings.into_settings()),
            Err(rusqlite::Error::QueryReturnedNoRows) => Ok(AppSettings::default()),
            Err(e) => Err(e).db_context("Failed to read the settings"),
        }
    }

    fn write_settings(
        conn: &rusqlite::Connection,
        settings: &AppSettings,
        mode: SettingsWrite,
    ) -> Result<(), EngineError> {
        let now = Utc::now().to_rfc3339();
        let connections_json = serde_json::to_string(&settings.connections)
            .map_err(|e| EngineError::Parse(format!("Failed to serialize connections: {e}")))?;
        let text_check_json = serde_json::to_string(&settings.text_check)
            .map_err(|e| EngineError::Parse(format!("Failed to serialize text_check: {e}")))?;
        let agents_json = serde_json::to_string(&settings.agents)
            .map_err(|e| EngineError::Parse(format!("Failed to serialize agents: {e}")))?;
        let mode_preset_registry_json = serde_json::to_string(&settings.mode_preset_registry)
            .map_err(|e| {
                EngineError::Parse(format!("Failed to serialize mode_preset_registry: {e}"))
            })?;

        let verb = match mode {
            SettingsWrite::Replace => "REPLACE",
            SettingsWrite::OnlyIfAbsent => "IGNORE",
        };
        conn.execute(
            &format!(
                "INSERT OR {verb} INTO settings (id, connections, narration_connection_id, quantifier_connection_id, text_check, agents, mode_preset_registry, created_at, updated_at, objective_check_connection_id, impersonate_connection_id, options_connection_id)
                 VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"
            ),
            rusqlite::params![
                &connections_json,
                &settings.narration_connection_id,
                &settings.quantifier_connection_id,
                &text_check_json,
                &agents_json,
                &mode_preset_registry_json,
                &now,
                &now,
                &settings.objective_check_connection_id,
                &settings.impersonate_connection_id,
                &settings.options_connection_id,
            ],
        )
        .db_context("Failed to write the settings")?;
        Ok(())
    }

    pub fn get_settings(&self) -> Result<AppSettings, EngineError> {
        self.with_conn(StorageCall::GetSettings, Self::read_settings)
    }

    #[cfg(feature = "testing")]
    pub fn save_settings(&self, settings: &AppSettings) -> Result<(), EngineError> {
        self.with_conn(StorageCall::SaveSettings, |conn| {
            Self::write_settings(conn, settings, SettingsWrite::Replace)
        })
    }

    /// Read-modify-write under a single connection acquisition keeps concurrent edits atomic;
    /// an `Err` from `f` aborts before any write.
    pub fn update_settings<T, F>(&self, f: F) -> Result<T, EngineError>
    where
        F: FnOnce(&mut AppSettings) -> Result<T, EngineError>,
    {
        self.with_conn(StorageCall::UpdateSettings, |conn| {
            let mut settings = Self::read_settings(conn)?;
            let out = f(&mut settings)?;
            Self::write_settings(conn, &settings, SettingsWrite::Replace)?;
            Ok(out)
        })
    }

    /// After the first run the database outranks `data/settings.json`.
    pub fn seed_settings(&self, settings: &AppSettings) -> Result<(), EngineError> {
        self.with_conn(StorageCall::SeedSettings, |conn| {
            Self::write_settings(conn, settings, SettingsWrite::OnlyIfAbsent)
        })
    }
}
