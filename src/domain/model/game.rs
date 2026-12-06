//! [DOC: docs/diataxis/reference/game_flow.md]

use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};

use crate::domain::model::prompt_preset::PresetType;
use crate::domain::model::settings::{
    ModePresetBundle, ModePresetRegistry, NarrativePerspective, NarrativeTense, NarratorMode,
};
use crate::domain::model::state::generation_status::GenerationFailure;
use crate::domain::model::utils::game_name::default_display_name;
use crate::domain::model::world::WorldCard;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, PartialOrd, Ord, Serialize, Deserialize)]
#[serde(transparent)]
pub struct GameId(pub u64);

impl std::fmt::Display for GameId {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(f, "{}", self.0)
    }
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq, Default)]
pub struct Game {
    pub id: u64,
    pub world_name: String,
    pub world_key: String,
    pub persona_key: String,
    pub persona_name: String,
    pub name: String,
    /// Display names may collide, unlike the unique `name`.
    pub display_name: String,
    pub created_at: DateTime<Utc>,
    pub updated_at: DateTime<Utc>,
    pub narrator_mode: NarratorMode,
    pub narrative_perspective: NarrativePerspective,
    pub narrative_tense: NarrativeTense,
    pub active_system_prompt_preset_id: String,
    pub active_quantifier_prompt_preset_id: String,
    pub active_impersonate_prompt_preset_id: String,
    /// Mode-agnostic options preset; inherited from `AppSettings` at creation.
    pub active_options_prompt_preset_id: String,
    pub options_always_on: bool,
    pub failure: Option<GenerationFailure>,
}

impl Game {
    pub fn active_preset_id(&self, preset_type: PresetType) -> &str {
        match preset_type {
            PresetType::System => &self.active_system_prompt_preset_id,
            PresetType::Quantifier => &self.active_quantifier_prompt_preset_id,
            PresetType::Impersonate => &self.active_impersonate_prompt_preset_id,
            PresetType::Options => &self.active_options_prompt_preset_id,
        }
    }

    pub fn set_active_preset_id(&mut self, preset_type: PresetType, id: String) {
        match preset_type {
            PresetType::System => self.active_system_prompt_preset_id = id,
            PresetType::Quantifier => self.active_quantifier_prompt_preset_id = id,
            PresetType::Impersonate => self.active_impersonate_prompt_preset_id = id,
            PresetType::Options => self.active_options_prompt_preset_id = id,
        }
    }
}

/// The one rule for a Display name: surrounding whitespace is cut, and a blank text is no
/// name. A form that requires a name refuses `None`; a form that may leave it out takes
/// `None` as "no name chosen".
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct DisplayName(String);

impl DisplayName {
    pub fn parse(text: &str) -> Option<Self> {
        let trimmed = text.trim();
        (!trimmed.is_empty()).then(|| Self(trimmed.to_string()))
    }

    pub fn as_str(&self) -> &str {
        &self.0
    }

    pub fn into_string(self) -> String {
        self.0
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PresetSelection {
    pub system_id: String,
    pub quantifier_id: String,
    pub impersonate_id: String,
    pub options_id: String,
}

impl PresetSelection {
    pub fn new(
        system_id: impl Into<String>,
        quantifier_id: impl Into<String>,
        impersonate_id: impl Into<String>,
        options_id: impl Into<String>,
    ) -> Self {
        Self {
            system_id: system_id.into(),
            quantifier_id: quantifier_id.into(),
            impersonate_id: impersonate_id.into(),
            options_id: options_id.into(),
        }
    }

    pub fn of_game(game: &Game) -> Self {
        Self::new(
            game.active_system_prompt_preset_id.clone(),
            game.active_quantifier_prompt_preset_id.clone(),
            game.active_impersonate_prompt_preset_id.clone(),
            game.active_options_prompt_preset_id.clone(),
        )
    }

    pub fn slots(&self) -> [(PresetType, &str); 4] {
        [
            (PresetType::System, self.system_id.as_str()),
            (PresetType::Quantifier, self.quantifier_id.as_str()),
            (PresetType::Impersonate, self.impersonate_id.as_str()),
            (PresetType::Options, self.options_id.as_str()),
        ]
    }
}

/// The Save of the Game settings form: the Display name and every Game setting, written
/// together in one write.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct GameSettingsSave {
    pub display_name: DisplayName,
    pub settings: GameSettings,
}

impl GameSettingsSave {
    /// Keeps the Game a caller renders equal to the Game the save leaves.
    pub fn apply_to(&self, game: &mut Game) {
        let settings = &self.settings;
        game.display_name = self.display_name.as_str().to_string();
        game.narrator_mode = settings.narrator_mode;
        game.narrative_perspective = settings.narrative_perspective;
        game.narrative_tense = settings.narrative_tense;
        for (preset_type, id) in settings.presets.slots() {
            game.set_active_preset_id(preset_type, id.to_string());
        }
        game.options_always_on = settings.options_always_on;
    }
}

/// The settings of one Game that a reset carries over.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct GameSettings {
    pub narrator_mode: NarratorMode,
    pub narrative_perspective: NarrativePerspective,
    pub narrative_tense: NarrativeTense,
    pub presets: PresetSelection,
    pub options_always_on: bool,
}

impl GameSettings {
    /// The preset ids are copied as they are, without a check against storage, as
    /// `save_game_settings` does for an unchanged id: a reset must not fail on a preset
    /// that was deleted after the Game chose it.
    pub fn of_game(game: &Game) -> Self {
        Self {
            narrator_mode: game.narrator_mode,
            narrative_perspective: game.narrative_perspective,
            narrative_tense: game.narrative_tense,
            presets: PresetSelection::of_game(game),
            options_always_on: game.options_always_on,
        }
    }
}

#[derive(Debug, Clone)]
pub struct NewGame {
    pub world_name: String,
    pub world_key: String,
    pub persona_key: String,
    pub persona_name: String,
    pub name: String,
    /// `None` derives the Display name from `name`.
    pub chosen_display_name: Option<String>,
    pub settings: GameSettings,
}

impl NewGame {
    pub fn display_name(&self) -> String {
        self.chosen_display_name
            .clone()
            .unwrap_or_else(|| default_display_name(&self.name))
    }
}

/// What a new Game and a Narrator Mode change start from: the preset bundle of each
/// Narrator Mode and the active Options preset.
#[derive(Debug, Clone)]
pub struct GameSettingsDefaults {
    registry: ModePresetRegistry,
    options_preset_id: String,
}

impl GameSettingsDefaults {
    pub fn new(registry: ModePresetRegistry, options_preset_id: String) -> Self {
        Self {
            registry,
            options_preset_id,
        }
    }

    pub fn of_world(&self, world_card: &WorldCard) -> GameSettings {
        let bundle = self.mode_presets(world_card.narrator_mode);
        GameSettings {
            narrator_mode: world_card.narrator_mode,
            narrative_perspective: world_card.narrative_perspective,
            narrative_tense: world_card.narrative_tense,
            presets: PresetSelection::new(
                bundle.system_prompt_preset_id,
                bundle.quantifier_prompt_preset_id,
                bundle.impersonate_prompt_preset_id,
                self.options_preset_id.clone(),
            ),
            options_always_on: world_card.options_always_on,
        }
    }

    pub fn mode_presets(&self, mode: NarratorMode) -> ModePresetBundle {
        self.registry.bundle_for(mode)
    }
}
