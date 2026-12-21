//! [DOC: docs/diataxis/reference/storage.md]

use crate::domain::model::agent::AgentConfig;
use crate::domain::model::settings::{
    AppSettings, LlmConnection, ModePresetRegistry, TextCheckSettings,
};
use crate::adapters::driven::storage::utils::json_column::Json;

pub struct DbSettings {
    pub id: i64,
    pub connections: Json<Vec<LlmConnection>>,
    pub narration_connection_id: String,
    pub quantifier_connection_id: String,
    pub text_check: Json<TextCheckSettings>,
    pub agents: Json<Vec<AgentConfig>>,
    pub mode_preset_registry: Json<ModePresetRegistry>,
    pub created_at: String,
    pub updated_at: String,
    pub objective_check_connection_id: Option<String>,
    pub impersonate_connection_id: Option<String>,
    pub options_connection_id: Option<String>,
}

impl DbSettings {
    pub fn from_row(row: &rusqlite::Row<'_>) -> rusqlite::Result<Self> {
        Ok(DbSettings {
            id: row.get(0)?,
            connections: row.get(1)?,
            narration_connection_id: row.get(2)?,
            quantifier_connection_id: row.get(3)?,
            text_check: row.get(4)?,
            agents: row.get(5)?,
            mode_preset_registry: row.get(6)?,
            created_at: row.get(7)?,
            updated_at: row.get(8)?,
            objective_check_connection_id: row.get(9)?,
            impersonate_connection_id: row.get(10)?,
            options_connection_id: row.get(11)?,
        })
    }

    pub(crate) fn into_settings(self) -> AppSettings {
        AppSettings {
            connections: self.connections.0,
            narration_connection_id: self.narration_connection_id,
            quantifier_connection_id: self.quantifier_connection_id,
            objective_check_connection_id: self.objective_check_connection_id,
            impersonate_connection_id: self.impersonate_connection_id,
            options_connection_id: self.options_connection_id,
            text_check: self.text_check.0,
            agents: self.agents.0,
            mode_preset_registry: self.mode_preset_registry.0,
        }
    }
}
