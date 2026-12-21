//! [DOC: docs/diataxis/reference/architecture_system.md]

use crate::domain::model::prompt_preset::PresetType;

pub const DEFAULT_SYSTEM_PROMPT_PRESET_ID: &str = "system_default";
pub const DEFAULT_IF_SYSTEM_PROMPT_PRESET_ID: &str = "system_if_default";
pub const DEFAULT_QUANTIFIER_PROMPT_PRESET_ID: &str = "quantifier_default";
pub const DEFAULT_OBJECTIVE_CHECK_PROMPT_PRESET_ID: &str = "objective_check_default";
pub const DEFAULT_IMPERSONATE_PROMPT_PRESET_ID: &str = "impersonate_default";
pub const DEFAULT_IF_IMPERSONATE_PROMPT_PRESET_ID: &str = "impersonate_if_default";
pub const DEFAULT_OPTIONS_PROMPT_PRESET_ID: &str = "options_default";
pub const DEFAULT_IF_OPTIONS_PROMPT_PRESET_ID: &str = "options_if_default";

pub fn default_active_system_prompt_preset_id() -> String {
    DEFAULT_SYSTEM_PROMPT_PRESET_ID.to_string()
}

pub fn default_active_quantifier_prompt_preset_id() -> String {
    DEFAULT_QUANTIFIER_PROMPT_PRESET_ID.to_string()
}

pub fn default_active_objective_check_prompt_preset_id() -> String {
    DEFAULT_OBJECTIVE_CHECK_PROMPT_PRESET_ID.to_string()
}

pub fn default_active_impersonate_prompt_preset_id() -> String {
    DEFAULT_IMPERSONATE_PROMPT_PRESET_ID.to_string()
}

pub fn default_active_options_prompt_preset_id() -> String {
    DEFAULT_OPTIONS_PROMPT_PRESET_ID.to_string()
}

pub fn default_preset_id(
    preset_type: PresetType,
    mode: crate::domain::model::settings::NarratorMode,
) -> &'static str {
    use crate::domain::model::settings::NarratorMode;
    match preset_type {
        PresetType::System => match mode {
            NarratorMode::Novel => DEFAULT_SYSTEM_PROMPT_PRESET_ID,
            NarratorMode::InteractiveFiction => DEFAULT_IF_SYSTEM_PROMPT_PRESET_ID,
        },
        PresetType::Quantifier => DEFAULT_QUANTIFIER_PROMPT_PRESET_ID,
        PresetType::ObjectiveCheck => DEFAULT_OBJECTIVE_CHECK_PROMPT_PRESET_ID,
        PresetType::Impersonate => match mode {
            NarratorMode::Novel => DEFAULT_IMPERSONATE_PROMPT_PRESET_ID,
            NarratorMode::InteractiveFiction => DEFAULT_IF_IMPERSONATE_PROMPT_PRESET_ID,
        },
        PresetType::Options => match mode {
            NarratorMode::Novel => DEFAULT_OPTIONS_PROMPT_PRESET_ID,
            NarratorMode::InteractiveFiction => DEFAULT_IF_OPTIONS_PROMPT_PRESET_ID,
        },
    }
}

pub fn default_allowed_modes() -> Vec<crate::domain::model::settings::NarratorMode> {
    crate::domain::model::settings::NarratorMode::ALL.to_vec()
}

pub fn default_narrator_mode() -> crate::domain::model::settings::NarratorMode {
    crate::domain::model::settings::NarratorMode::Novel
}

pub fn default_bundle_for_mode(
    mode: crate::domain::model::settings::NarratorMode,
) -> crate::domain::model::settings::ModePresetBundle {
    use crate::domain::model::settings::ModePresetBundle;
    ModePresetBundle {
        mode,
        system_prompt_preset_id: default_preset_id(PresetType::System, mode).to_string(),
        quantifier_prompt_preset_id: default_preset_id(PresetType::Quantifier, mode).to_string(),
        objective_check_prompt_preset_id: default_preset_id(PresetType::ObjectiveCheck, mode)
            .to_string(),
        impersonate_prompt_preset_id: default_preset_id(PresetType::Impersonate, mode).to_string(),
        options_prompt_preset_id: default_preset_id(PresetType::Options, mode).to_string(),
    }
}
