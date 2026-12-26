//! [DOC: docs/diataxis/reference/storage.md]

use rusqlite::types::Value;

use crate::error::EngineError;
use crate::domain::model::game::{Game, GameSettings, PresetSelection};
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense, NarratorMode};
use crate::adapters::driven::storage::utils::json_column::Json;
use crate::adapters::driven::storage::utils::parse_datetime;
use crate::domain::model::state::generation_status::GenerationFailure;

pub struct DbGame {
    pub id: i64,
    pub world_name: String,
    pub name: String,
    pub created_at: String,
    pub updated_at: String,
    pub world_key: String,
    pub persona_key: String,
    pub persona_name: String,
    pub narrator_mode: String,
    pub narrative_perspective: String,
    pub narrative_tense: String,
    pub active_system_prompt_preset_id: String,
    pub active_quantifier_prompt_preset_id: String,
    pub active_objective_check_prompt_preset_id: String,
    pub active_impersonate_prompt_preset_id: String,
    pub active_options_prompt_preset_id: String,
    pub options_always_on: bool,
    pub display_name: String,
    pub failure: Option<Json<GenerationFailure>>,
    pub authors_note: String,
}

impl DbGame {
    pub const COLUMNS: &'static str = "g.id, g.world_name, g.name, g.created_at, g.updated_at, \
        g.world_key, g.persona_key, COALESCE(p.name, '') AS persona_name, g.narrator_mode, \
        g.narrative_perspective, g.narrative_tense, g.active_system_prompt_preset_id, \
        g.active_quantifier_prompt_preset_id, g.active_objective_check_prompt_preset_id, \
        g.active_impersonate_prompt_preset_id, g.active_options_prompt_preset_id, \
        g.options_always_on, g.display_name, g.failure, g.authors_note";

    pub fn from_row(row: &rusqlite::Row<'_>) -> rusqlite::Result<Self> {
        Ok(DbGame {
            id: row.get("id")?,
            world_name: row.get("world_name")?,
            name: row.get("name")?,
            created_at: row.get("created_at")?,
            updated_at: row.get("updated_at")?,
            world_key: row.get("world_key")?,
            persona_key: row.get("persona_key")?,
            persona_name: row.get("persona_name")?,
            narrator_mode: row.get("narrator_mode")?,
            narrative_perspective: row.get("narrative_perspective")?,
            narrative_tense: row.get("narrative_tense")?,
            active_system_prompt_preset_id: row.get("active_system_prompt_preset_id")?,
            active_quantifier_prompt_preset_id: row.get("active_quantifier_prompt_preset_id")?,
            active_objective_check_prompt_preset_id: row
                .get("active_objective_check_prompt_preset_id")?,
            active_impersonate_prompt_preset_id: row.get("active_impersonate_prompt_preset_id")?,
            active_options_prompt_preset_id: row.get("active_options_prompt_preset_id")?,
            options_always_on: row.get::<_, i64>("options_always_on")? != 0,
            display_name: row.get("display_name")?,
            failure: row.get("failure")?,
            authors_note: row.get("authors_note")?,
        })
    }

    pub(crate) fn to_game(&self) -> Result<Game, EngineError> {
        Ok(Game {
            id: self.id as u64,
            world_name: self.world_name.clone(),
            world_key: self.world_key.clone(),
            persona_key: self.persona_key.clone(),
            persona_name: self.persona_name.clone(),
            name: self.name.clone(),
            created_at: parse_datetime(&self.created_at, "created_at")?,
            updated_at: parse_datetime(&self.updated_at, "updated_at")?,
            settings: GameSettings {
                narrator_mode: NarratorMode::parse_or_default(&self.narrator_mode),
                narrative_perspective: NarrativePerspective::parse_or_default(
                    &self.narrative_perspective,
                ),
                narrative_tense: NarrativeTense::parse_or_default(&self.narrative_tense),
                presets: PresetSelection::new(
                    self.active_system_prompt_preset_id.clone(),
                    self.active_quantifier_prompt_preset_id.clone(),
                    self.active_objective_check_prompt_preset_id.clone(),
                    self.active_impersonate_prompt_preset_id.clone(),
                    self.active_options_prompt_preset_id.clone(),
                ),
                options_always_on: self.options_always_on,
                authors_note: self.authors_note.clone(),
            },
            display_name: self.display_name.clone(),
            failure: self.failure.as_ref().map(|failure| failure.0.clone()),
        })
    }

    /// Exhaustive destructure ensures adding a `GameSettings` field fails to compile until mapped here.
    pub(crate) fn settings_columns(settings: &GameSettings) -> [(&'static str, Value); 10] {
        let GameSettings {
            narrator_mode,
            narrative_perspective,
            narrative_tense,
            presets,
            options_always_on,
            authors_note,
        } = settings;
        let PresetSelection {
            system_id,
            quantifier_id,
            objective_check_id,
            impersonate_id,
            options_id,
        } = presets;
        [
            (
                "narrator_mode",
                Value::from(narrator_mode.as_str().to_string()),
            ),
            (
                "narrative_perspective",
                Value::from(narrative_perspective.as_str().to_string()),
            ),
            (
                "narrative_tense",
                Value::from(narrative_tense.as_str().to_string()),
            ),
            (
                "active_system_prompt_preset_id",
                Value::from(system_id.clone()),
            ),
            (
                "active_quantifier_prompt_preset_id",
                Value::from(quantifier_id.clone()),
            ),
            (
                "active_objective_check_prompt_preset_id",
                Value::from(objective_check_id.clone()),
            ),
            (
                "active_impersonate_prompt_preset_id",
                Value::from(impersonate_id.clone()),
            ),
            (
                "active_options_prompt_preset_id",
                Value::from(options_id.clone()),
            ),
            (
                "options_always_on",
                Value::Integer(i64::from(*options_always_on)),
            ),
            ("authors_note", Value::from(authors_note.clone())),
        ]
    }
}
