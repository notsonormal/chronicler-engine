//! [DOC: docs/diataxis/reference/storage.md]

use crate::domain::model::lorebook::Lorebook;
use crate::domain::model::objective::Objective;
use crate::domain::model::scenario::StartingScenario;
use crate::domain::model::trigger::Trigger;
use crate::domain::model::world::WorldCard;
use crate::adapters::driven::storage::utils::json_column::Json;

pub struct DbWorld {
    pub id: i64,
    pub key: String,
    pub name: String,
    pub description: String,
    pub global_rules: Json<Vec<String>>,
    pub story_frame: String,
    pub writing_style: String,
    pub scenarios: Json<Vec<StartingScenario>>,
    pub triggers: Json<Vec<Trigger>>,
    pub lorebook: Json<Lorebook>,
    pub objectives: Json<Vec<Objective>>,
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
            story_frame: row.get("story_frame")?,
            writing_style: row.get("writing_style")?,
            scenarios: row.get("scenarios")?,
            triggers: row.get("triggers")?,
            lorebook: row.get("lorebook")?,
            objectives: row.get("objectives")?,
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

    pub(crate) fn into_card(self) -> WorldCard {
        WorldCard {
            key: self.key,
            name: self.name,
            description: self.description,
            global_rules: self.global_rules.0,
            story_frame: self.story_frame,
            writing_style: self.writing_style,
            scenarios: self.scenarios.0,
            triggers: self.triggers.0,
            lorebook: self.lorebook.0,
            objectives: self.objectives.0,
            default_scenario_id: self.default_scenario_id.filter(|s| !s.is_empty()),
            default_room_image: self.default_room_image.filter(|s| !s.is_empty()),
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
        }
    }
}
