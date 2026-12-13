//! [DOC: docs/diataxis/reference/architecture_system.md]

pub const DEFAULT_SYSTEM_PROMPT_PRESET_ID: &str = "system_default";
pub const DEFAULT_IF_SYSTEM_PROMPT_PRESET_ID: &str = "system_if_default";
pub const DEFAULT_QUANTIFIER_PROMPT_PRESET_ID: &str = "quantifier_default";
pub const DEFAULT_IMPERSONATE_PROMPT_PRESET_ID: &str = "impersonate_default";
pub const DEFAULT_IF_IMPERSONATE_PROMPT_PRESET_ID: &str = "impersonate_if_default";
pub const DEFAULT_OPTIONS_PROMPT_PRESET_ID: &str = "options_default";

pub fn default_active_system_prompt_preset_id() -> String {
    DEFAULT_SYSTEM_PROMPT_PRESET_ID.to_string()
}

pub fn default_active_quantifier_prompt_preset_id() -> String {
    DEFAULT_QUANTIFIER_PROMPT_PRESET_ID.to_string()
}

pub fn default_active_impersonate_prompt_preset_id() -> String {
    DEFAULT_IMPERSONATE_PROMPT_PRESET_ID.to_string()
}

pub fn default_active_options_prompt_preset_id() -> String {
    DEFAULT_OPTIONS_PROMPT_PRESET_ID.to_string()
}

pub fn default_preset_id(
    preset_type: crate::domain::model::prompt_preset::ModeTaggedPresetType,
    mode: crate::domain::model::settings::NarratorMode,
) -> &'static str {
    use crate::domain::model::prompt_preset::ModeTaggedPresetType;
    use crate::domain::model::settings::NarratorMode;
    match preset_type {
        ModeTaggedPresetType::System => match mode {
            NarratorMode::Novel => DEFAULT_SYSTEM_PROMPT_PRESET_ID,
            NarratorMode::InteractiveFiction => DEFAULT_IF_SYSTEM_PROMPT_PRESET_ID,
        },
        ModeTaggedPresetType::Quantifier => DEFAULT_QUANTIFIER_PROMPT_PRESET_ID,
        ModeTaggedPresetType::Impersonate => match mode {
            NarratorMode::Novel => DEFAULT_IMPERSONATE_PROMPT_PRESET_ID,
            NarratorMode::InteractiveFiction => DEFAULT_IF_IMPERSONATE_PROMPT_PRESET_ID,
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
    use crate::domain::model::prompt_preset::ModeTaggedPresetType;
    use crate::domain::model::settings::ModePresetBundle;
    ModePresetBundle {
        mode,
        system_prompt_preset_id: default_preset_id(ModeTaggedPresetType::System, mode).to_string(),
        quantifier_prompt_preset_id: default_preset_id(ModeTaggedPresetType::Quantifier, mode)
            .to_string(),
        impersonate_prompt_preset_id: default_preset_id(ModeTaggedPresetType::Impersonate, mode)
            .to_string(),
    }
}
