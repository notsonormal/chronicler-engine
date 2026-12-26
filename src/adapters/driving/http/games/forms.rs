//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use std::str::FromStr;

use serde::{Deserialize, Serialize};

use crate::application::errors::ApplicationError;
use crate::domain::model::game::{GameSettings, GameSettingsDefaults, PresetSelection};
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense, NarratorMode};
use crate::domain::model::utils::settings_defaults;

#[derive(Debug, Default, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct GameSettingsFields {
    #[serde(default)]
    pub narrator_mode: Option<String>,
    #[serde(default)]
    pub narrative_perspective: Option<String>,
    #[serde(default)]
    pub narrative_tense: Option<String>,
    #[serde(default)]
    pub system_preset_id: Option<String>,
    #[serde(default)]
    pub quantifier_preset_id: Option<String>,
    #[serde(default)]
    pub objective_check_preset_id: Option<String>,
    #[serde(default)]
    pub impersonate_preset_id: Option<String>,
    #[serde(default)]
    pub options_preset_id: Option<String>,
    #[serde(default)]
    pub options_always_on: Option<String>,
    /// Omitted from JSON when empty so a World change in New Game keeps the player's note.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub authors_note: Option<String>,
}

impl From<&GameSettings> for GameSettingsFields {
    fn from(settings: &GameSettings) -> Self {
        Self {
            narrator_mode: Some(settings.narrator_mode.as_str().to_string()),
            narrative_perspective: Some(settings.narrative_perspective.as_str().to_string()),
            narrative_tense: Some(settings.narrative_tense.as_str().to_string()),
            system_preset_id: Some(settings.presets.system_id.clone()),
            quantifier_preset_id: Some(settings.presets.quantifier_id.clone()),
            objective_check_preset_id: Some(settings.presets.objective_check_id.clone()),
            impersonate_preset_id: Some(settings.presets.impersonate_id.clone()),
            options_preset_id: Some(settings.presets.options_id.clone()),
            options_always_on: settings.options_always_on.then(|| true.to_string()),
            authors_note: (!settings.authors_note.is_empty())
                .then(|| settings.authors_note.clone()),
        }
    }
}

impl GameSettingsFields {
    pub fn has_objective_check_preset_id(&self) -> bool {
        self.objective_check_preset_id
            .as_deref()
            .is_some_and(|id| !id.trim().is_empty())
    }

    pub fn read(self) -> Result<GameSettings, ApplicationError> {
        self.read_with_objective_check_fallback(
            settings_defaults::default_active_objective_check_prompt_preset_id(),
        )
    }

    pub fn read_for_edit(self, existing: &GameSettings) -> Result<GameSettings, ApplicationError> {
        self.read_with_objective_check_fallback(existing.presets.objective_check_id.clone())
    }

    fn read_with_objective_check_fallback(
        self,
        fallback_objective_check_id: String,
    ) -> Result<GameSettings, ApplicationError> {
        let incomplete = || ApplicationError::invalid("The Game settings are incomplete");
        let parse_failure = |e: String| ApplicationError::invalid(e);
        let narrator_mode = NarratorMode::from_str(&self.narrator_mode.ok_or_else(incomplete)?)
            .map_err(parse_failure)?;
        let narrative_perspective =
            NarrativePerspective::from_str(&self.narrative_perspective.ok_or_else(incomplete)?)
                .map_err(parse_failure)?;
        let narrative_tense =
            NarrativeTense::from_str(&self.narrative_tense.ok_or_else(incomplete)?)
                .map_err(parse_failure)?;
        let presets = PresetSelection::new(
            self.system_preset_id.ok_or_else(incomplete)?,
            self.quantifier_preset_id.ok_or_else(incomplete)?,
            self.objective_check_preset_id
                .filter(|id| !id.trim().is_empty())
                .unwrap_or(fallback_objective_check_id),
            self.impersonate_preset_id.ok_or_else(incomplete)?,
            self.options_preset_id.ok_or_else(incomplete)?,
        );
        let options_always_on = match self.options_always_on {
            None => false,
            Some(value) => value.parse::<bool>().map_err(|_| {
                ApplicationError::invalid(format!(
                    "Invalid value for Generate options after each narration: {value}"
                ))
            })?,
        };
        Ok(GameSettings {
            narrator_mode,
            narrative_perspective,
            narrative_tense,
            presets,
            options_always_on,
            authors_note: self.authors_note.unwrap_or_default(),
        })
    }
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct ModeDefaultFields {
    pub narrative_perspective: &'static str,
    pub system_preset_id: String,
    pub quantifier_preset_id: String,
    pub objective_check_preset_id: String,
    pub impersonate_preset_id: String,
    pub options_preset_id: String,
}

impl ModeDefaultFields {
    pub fn of(mode: NarratorMode, defaults: &GameSettingsDefaults) -> Self {
        let bundle = defaults.mode_presets(mode);
        Self {
            narrative_perspective: mode.default_perspective().as_str(),
            system_preset_id: bundle.system_prompt_preset_id,
            quantifier_preset_id: bundle.quantifier_prompt_preset_id,
            objective_check_preset_id: bundle.objective_check_prompt_preset_id,
            impersonate_preset_id: bundle.impersonate_prompt_preset_id,
            options_preset_id: bundle.options_prompt_preset_id,
        }
    }
}
