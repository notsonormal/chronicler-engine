//! [DOC: docs/diataxis/reference/narrative/narration_system.md]

use serde::{Deserialize, Serialize};

use crate::domain::model::generation_parameters::GenerationParameters;
use crate::domain::model::settings::{NarratorMode, DEFAULT_AGENT_MAX_TOKENS, DEFAULT_MAX_TOKENS};
use crate::domain::model::template::TemplateVars;
use crate::domain::model::utils::settings_defaults;
use crate::domain::model::utils::xml::wrap_xml;
use crate::error::EngineError;

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum PresetType {
    #[default]
    System,
    Quantifier,
    Impersonate,
    Options,
}

impl PresetType {
    pub fn as_str(&self) -> &'static str {
        match self {
            PresetType::System => "system",
            PresetType::Quantifier => "quantifier",
            PresetType::Impersonate => "impersonate",
            PresetType::Options => "options",
        }
    }

    pub fn default_max_tokens(self) -> u32 {
        match self {
            PresetType::System | PresetType::Impersonate => DEFAULT_MAX_TOKENS,
            PresetType::Quantifier | PresetType::Options => DEFAULT_AGENT_MAX_TOKENS,
        }
    }

    /// Options presets serve both narrator modes from one settings-level slot,
    /// so `allowed_modes` does not gate them and no Mode names their default.
    pub fn mode_tagged(self) -> Option<ModeTaggedPresetType> {
        match self {
            PresetType::System => Some(ModeTaggedPresetType::System),
            PresetType::Quantifier => Some(ModeTaggedPresetType::Quantifier),
            PresetType::Impersonate => Some(ModeTaggedPresetType::Impersonate),
            PresetType::Options => None,
        }
    }

    pub fn is_mode_tagged(self) -> bool {
        self.mode_tagged().is_some()
    }
}

/// A preset type whose default is chosen per Narrator Mode.
/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ModeTaggedPresetType {
    System,
    Quantifier,
    Impersonate,
}

impl From<ModeTaggedPresetType> for PresetType {
    fn from(preset_type: ModeTaggedPresetType) -> Self {
        match preset_type {
            ModeTaggedPresetType::System => PresetType::System,
            ModeTaggedPresetType::Quantifier => PresetType::Quantifier,
            ModeTaggedPresetType::Impersonate => PresetType::Impersonate,
        }
    }
}

impl TryFrom<&str> for PresetType {
    type Error = String;

    fn try_from(s: &str) -> Result<Self, Self::Error> {
        match s {
            "system" => Ok(PresetType::System),
            "quantifier" => Ok(PresetType::Quantifier),
            "impersonate" => Ok(PresetType::Impersonate),
            "options" => Ok(PresetType::Options),
            other => Err(format!("unknown preset type: {other}")),
        }
    }
}

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum PresetField {
    Role,
    Instructions,
    WritingStyle,
    GlobalRules,
    OutputFormat,
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct PromptPreset {
    pub id: String,
    pub name: String,
    pub role: Option<String>,
    pub instructions: Option<String>,
    pub writing_style: Option<String>,
    pub output_format: Option<String>,
    #[serde(default = "settings_defaults::default_allowed_modes")]
    pub allowed_modes: Vec<NarratorMode>,
    pub is_default: bool,
    pub preset_type: PresetType,
    #[serde(default)]
    pub parameters: GenerationParameters,
    #[serde(default)]
    pub option_count: Option<u32>,
}

impl Default for PromptPreset {
    fn default() -> Self {
        Self {
            id: String::new(),
            name: String::new(),
            role: None,
            instructions: None,
            writing_style: None,
            output_format: None,
            allowed_modes: settings_defaults::default_allowed_modes(),
            is_default: false,
            preset_type: PresetType::default(),
            parameters: GenerationParameters::default(),
            option_count: None,
        }
    }
}

impl PromptPreset {
    pub fn validate(&self) -> Result<(), EngineError> {
        if let Some(key) = self.parameters.refused_custom_key() {
            return Err(EngineError::Validation(format!(
                "Preset '{}' cannot set `{key}` in its custom parameters: the engine or a field of the preset sets it",
                self.id
            )));
        }
        match self.option_count {
            Some(0) => Err(EngineError::Validation(format!(
                "Preset '{}' cannot offer 0 Options",
                self.id
            ))),
            Some(_) if self.preset_type != PresetType::Options => {
                Err(EngineError::Validation(format!(
                    "Preset '{}' is not an Options preset and cannot set an Options count",
                    self.id
                )))
            }
            _ => Ok(()),
        }
    }

    pub fn allows(&self, mode: NarratorMode) -> bool {
        self.allowed_modes.contains(&mode)
    }

    pub fn preview_text(&self) -> &str {
        self.role
            .as_deref()
            .or(self.instructions.as_deref())
            .or(self.writing_style.as_deref())
            .or(self.output_format.as_deref())
            .unwrap_or("")
    }

    pub fn assemble_text(
        &self,
        global_rules: &[String],
        template_vars: Option<&TemplateVars>,
    ) -> String {
        self.render_field_parts(global_rules, template_vars)
            .into_iter()
            .map(|(_, rendered)| rendered)
            .collect::<Vec<_>>()
            .join("\n\n")
    }

    pub(crate) fn render_field_parts(
        &self,
        global_rules: &[String],
        template_vars: Option<&TemplateVars>,
    ) -> Vec<(PresetField, String)> {
        let render_text = |source: &str| -> String {
            match template_vars {
                Some(template_vars) => template_vars.render(source),
                None => source.to_string(),
            }
        };
        let mut parts = Vec::new();
        if let Some(role) = self.role.as_deref() {
            parts.push((PresetField::Role, wrap_xml(&render_text(role), "role")));
        }
        if let Some(instructions) = self.instructions.as_deref() {
            parts.push((
                PresetField::Instructions,
                wrap_xml(&render_text(instructions), "instructions"),
            ));
        }
        if let Some(writing_style) = self.writing_style.as_deref() {
            parts.push((
                PresetField::WritingStyle,
                wrap_xml(&render_text(writing_style), "writing_style"),
            ));
        }
        if !global_rules.is_empty() {
            let rules_text = global_rules
                .iter()
                .map(|global_rule| format!("- {}", render_text(global_rule)))
                .collect::<Vec<_>>()
                .join("\n");
            parts.push((
                PresetField::GlobalRules,
                wrap_xml(&rules_text, "global_rules"),
            ));
        }
        if let Some(output_format) = &self.output_format {
            parts.push((
                PresetField::OutputFormat,
                wrap_xml(&render_text(output_format), "output_format"),
            ));
        }
        parts
    }
}
