//! [DOC: docs/diataxis/reference/storage.md]

use serde::{Deserialize, Serialize};

use crate::domain::model::character::CharacterCard;
use crate::domain::model::lorebook::Lorebook;
use crate::domain::model::map::MapDef;
use crate::domain::model::objective::Objective;
use crate::domain::model::scenario::StartingScenario;
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense, NarratorMode};
use crate::domain::model::trigger::Trigger;
use crate::domain::model::utils::world_defaults;

#[derive(Debug, Clone)]
pub struct WorldDetails {
    pub world: WorldCard,
    pub map: MapDef,
    pub characters: Vec<CharacterCard>,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct WorldCard {
    #[serde(default)]
    pub key: String,
    pub name: String,
    pub description: String,
    pub global_rules: Vec<String>,
    #[serde(default)]
    pub story_frame: String,
    #[serde(default)]
    pub writing_style: String,
    #[serde(default)]
    pub scenarios: Vec<StartingScenario>,
    #[serde(default)]
    pub triggers: Vec<Trigger>,
    #[serde(default)]
    pub objectives: Vec<Objective>,
    #[serde(default)]
    pub lorebook: Lorebook,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub default_scenario_id: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub default_room_image: Option<String>,
    #[serde(default = "world_defaults::default_world_narrator_mode")]
    pub narrator_mode: NarratorMode,
    #[serde(default = "world_defaults::default_world_narrative_perspective")]
    pub narrative_perspective: NarrativePerspective,
    #[serde(default = "world_defaults::default_world_narrative_tense")]
    pub narrative_tense: NarrativeTense,
    #[serde(default = "world_defaults::default_options_always_on")]
    pub options_always_on: bool,
}

/// The `world.json` manifest; its file-pointer fields are read only during seeding in
/// `bootstrap/load.rs`.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct WorldManifest {
    // jscpd:ignore-start WorldManifest mirrors the shared WorldCard fields for world.json deserialization
    pub id: String,
    pub name: String,
    pub description: String,
    pub global_rules: Vec<String>,
    #[serde(default)]
    pub story_frame: String,
    #[serde(default)]
    pub writing_style: String,
    // jscpd:ignore-end
    #[serde(default = "world_defaults::default_map_file")]
    pub map_file: String,
    #[serde(default)]
    pub characters_dir: String,
    #[serde(default)]
    pub scenarios: Vec<StartingScenario>,
    #[serde(default)]
    pub default_scenario_id: Option<String>,
    #[serde(default)]
    pub default_room_image: Option<String>,
    #[serde(default = "world_defaults::default_world_narrator_mode")]
    pub narrator_mode: NarratorMode,
    #[serde(default = "world_defaults::default_world_narrative_perspective")]
    pub narrative_perspective: NarrativePerspective,
    #[serde(default = "world_defaults::default_world_narrative_tense")]
    pub narrative_tense: NarrativeTense,
    #[serde(default = "world_defaults::default_options_always_on")]
    pub options_always_on: bool,
}

impl WorldCard {
    pub fn default_scenario_index(&self) -> usize {
        self.default_scenario_id
            .as_ref()
            .and_then(|id| {
                self.scenarios
                    .iter()
                    .position(|scenario| &scenario.id == id)
            })
            .unwrap_or(0)
    }
}

impl From<WorldManifest> for WorldCard {
    fn from(manifest: WorldManifest) -> Self {
        WorldCard {
            key: manifest.id.clone(),
            name: manifest.name,
            description: manifest.description,
            global_rules: manifest.global_rules,
            story_frame: manifest.story_frame,
            writing_style: manifest.writing_style,
            scenarios: manifest.scenarios,
            triggers: Vec::new(),
            objectives: Vec::new(),
            lorebook: Lorebook::default(),
            default_scenario_id: manifest.default_scenario_id,
            default_room_image: manifest.default_room_image,
            narrator_mode: manifest.narrator_mode,
            narrative_perspective: manifest.narrative_perspective,
            narrative_tense: manifest.narrative_tense,
            options_always_on: manifest.options_always_on,
        }
    }
}
