//! [DOC: docs/diataxis/reference/storage.md]

use crate::error::EngineError;
use crate::domain::model::game::Game;
use crate::adapters::driven::storage::utils::parse_datetime;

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
    pub active_impersonate_prompt_preset_id: String,
    pub active_options_prompt_preset_id: String,
    pub options_always_on: bool,
    pub display_name: String,
    pub failure_json: Option<String>,
    pub authors_note: String,
}

impl DbGame {
    pub fn from_row(row: &rusqlite::Row<'_>) -> rusqlite::Result<Self> {
        Ok(DbGame {
            id: row.get(0)?,
            world_name: row.get(1)?,
            name: row.get(2)?,
            created_at: row.get(3)?,
            updated_at: row.get(4)?,
            world_key: row.get(5)?,
            persona_key: row.get(6)?,
            persona_name: row.get(7)?,
            narrator_mode: row.get(8)?,
            narrative_perspective: row.get(9)?,
            narrative_tense: row.get(10)?,
            active_system_prompt_preset_id: row.get(11)?,
            active_quantifier_prompt_preset_id: row.get(12)?,
            active_impersonate_prompt_preset_id: row.get(13)?,
            active_options_prompt_preset_id: row.get(14)?,
            options_always_on: row.get::<_, i64>(15)? != 0,
            display_name: row.get(16)?,
            failure_json: row.get(17)?,
            authors_note: row.get(18)?,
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
            active_system_prompt_preset_id: self.active_system_prompt_preset_id.clone(),
            active_quantifier_prompt_preset_id: self.active_quantifier_prompt_preset_id.clone(),
            active_impersonate_prompt_preset_id: self.active_impersonate_prompt_preset_id.clone(),
            active_options_prompt_preset_id: self.active_options_prompt_preset_id.clone(),
            options_always_on: self.options_always_on,
            display_name: self.display_name.clone(),
            authors_note: self.authors_note.clone(),
            failure: self.failure()?,
        })
    }

    fn failure(
        &self,
    ) -> Result<
        Option<crate::domain::model::state::generation_status::GenerationFailure>,
        EngineError,
    > {
        Ok(self
            .failure_json
            .as_deref()
            .map(serde_json::from_str)
            .transpose()?)
    }
}
