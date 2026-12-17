//! [DOC: docs/diataxis/reference/storage.md]

use crate::error::EngineError;
use crate::domain::model::world::WorldCard;

pub struct DbWorld {
    pub id: i64,
    pub key: String,
    pub name: String,
    pub description: String,
    pub global_rules: String, // JSON: Vec<String>
    pub scenarios: String,    // JSON: Vec<StartingScenario>
    pub triggers: String,     // JSON: Vec<Trigger>
    pub lorebook: String,     // JSON: Lorebook
    pub default_scenario_id: Option<String>,
    pub default_room_image: Option<String>,
    pub narrator_mode: String,
    pub narrative_perspective: String,
    pub narrative_tense: String,
    pub created_at: String,
    pub updated_at: String,
    pub options_always_on: bool,
}

impl DbWorld {
    pub fn from_row(row: &rusqlite::Row<'_>) -> rusqlite::Result<Self> {
        Ok(DbWorld {
            id: row.get("id")?,
            key: row.get("key")?,
            name: row.get("name")?,
            description: row.get("description")?,
            global_rules: row.get("global_rules")?,
            scenarios: row.get("scenarios")?,
            triggers: row.get("triggers")?,
            lorebook: row.get("lorebook")?,
            default_scenario_id: row.get("default_scenario_id")?,
            default_room_image: row.get("default_room_image")?,
            narrator_mode: row.get("narrator_mode")?,
            narrative_perspective: row.get("narrative_perspective")?,
            narrative_tense: row.get("narrative_tense")?,
            created_at: row.get("created_at")?,
            updated_at: row.get("updated_at")?,
            options_always_on: row.get::<_, i64>("options_always_on")? != 0,
        })
    }

    pub(crate) fn to_card(&self) -> Result<WorldCard, EngineError> {
        Ok(WorldCard {
            key: self.key.clone(),
            name: self.name.clone(),
            description: self.description.clone(),
            global_rules: serde_json::from_str(&self.global_rules).map_err(|e| {
                EngineError::Parse(format!("Failed to deserialize global_rules: {e}"))
            })?,
            scenarios: serde_json::from_str(&self.scenarios)
                .map_err(|e| EngineError::Parse(format!("Failed to deserialize scenarios: {e}")))?,
            triggers: serde_json::from_str(&self.triggers)
                .map_err(|e| EngineError::Parse(format!("Failed to deserialize triggers: {e}")))?,
            lorebook: serde_json::from_str(&self.lorebook)
                .map_err(|e| EngineError::Parse(format!("Failed to deserialize lorebook: {e}")))?,
            default_scenario_id: self.default_scenario_id.clone().filter(|s| !s.is_empty()),
            default_room_image: self.default_room_image.clone().filter(|s| !s.is_empty()),
            narrator_mode: crate::domain::model::settings::NarratorMode::parse_or_default(
                &self.narrator_mode,
            ),
            narrative_perspective:
                crate::domain::model::settings::NarrativePerspective::parse_or_default(
                    &self.narrative_perspective,
                ),
            narrative_tense: crate::domain::model::settings::NarrativeTense::parse_or_default(
                &self.narrative_tense,
            ),
            options_always_on: self.options_always_on,
        })
    }
}
