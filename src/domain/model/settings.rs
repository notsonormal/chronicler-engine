//! [DOC: docs/diataxis/reference/architecture_system.md]

use std::str::FromStr;

use serde::{Deserialize, Serialize};

use crate::domain::model::agent::{AgentConfig, Role};
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::prompt_preset::PresetType;
use crate::domain::model::utils::settings_defaults;
use crate::error::EngineError;

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize, Default)]
pub enum TextCheckMode {
    #[default]
    Disabled,
    Spell,
    Grammar,
    SpellGrammar,
}

impl TextCheckMode {
    pub const ALL: [Self; 4] = [
        Self::Disabled,
        Self::Spell,
        Self::Grammar,
        Self::SpellGrammar,
    ];

    pub fn as_str(&self) -> &'static str {
        match self {
            Self::Disabled => "disabled",
            Self::Spell => "spell",
            Self::Grammar => "grammar",
            Self::SpellGrammar => "spell_grammar",
        }
    }

    pub fn display_label(&self) -> &'static str {
        match self {
            Self::Disabled => "Disabled",
            Self::Spell => "Spell Check Only",
            Self::Grammar => "Grammar Check Only",
            Self::SpellGrammar => "Spell + Grammar",
        }
    }

    pub fn enabled(&self) -> Option<EnabledTextCheck> {
        match self {
            Self::Disabled => None,
            Self::Spell => Some(EnabledTextCheck::Spell),
            Self::Grammar => Some(EnabledTextCheck::Grammar),
            Self::SpellGrammar => Some(EnabledTextCheck::SpellGrammar),
        }
    }
}

/// `TextCheckMode::Disabled` has no value of this type, so a checker never decides
/// whether to check.
/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum EnabledTextCheck {
    Spell,
    Grammar,
    SpellGrammar,
}

impl FromStr for TextCheckMode {
    type Err = String;

    fn from_str(s: &str) -> Result<Self, Self::Err> {
        Self::ALL
            .into_iter()
            .find(|mode| mode.as_str() == s)
            .ok_or_else(|| format!("Unknown text check mode: {s}"))
    }
}

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
#[serde(rename_all = "snake_case")]
pub enum NarratorMode {
    #[default]
    Novel,
    InteractiveFiction,
}

impl NarratorMode {
    pub const ALL: [Self; 2] = [Self::Novel, Self::InteractiveFiction];

    pub fn as_str(&self) -> &'static str {
        match self {
            Self::Novel => "novel",
            Self::InteractiveFiction => "interactive_fiction",
        }
    }

    pub fn display_label(&self) -> &'static str {
        match self {
            Self::Novel => "Novel",
            Self::InteractiveFiction => "Interactive Fiction",
        }
    }

    pub fn description(&self) -> &'static str {
        match self {
            Self::Novel => {
                "You write what your Persona does and says. The narrator plays the World and \
                 every Character."
            }
            Self::InteractiveFiction => {
                "You type short Actions. The narrator turns them into what your Persona does \
                 and says."
            }
        }
    }

    pub fn parse_or_default(s: &str) -> Self {
        Self::from_str(s).unwrap_or_else(|e| {
            tracing::warn!("Invalid narrator mode '{s}', falling back to Novel: {e}");
            Self::Novel
        })
    }

    pub fn default_perspective(&self) -> NarrativePerspective {
        match self {
            Self::Novel => NarrativePerspective::Third,
            Self::InteractiveFiction => NarrativePerspective::Second,
        }
    }
}

impl FromStr for NarratorMode {
    type Err = String;

    fn from_str(s: &str) -> Result<Self, Self::Err> {
        match s {
            "novel" => Ok(Self::Novel),
            "interactive_fiction" => Ok(Self::InteractiveFiction),
            _ => Err(format!("Unknown narrator mode: {s}")),
        }
    }
}

/// OpenRouter's `reasoning_effort` values.
/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum ReasoningEffort {
    #[serde(rename = "none")]
    Off,
    Minimal,
    Low,
    Medium,
    High,
    XHigh,
    Max,
}

impl ReasoningEffort {
    pub const ALL: [Self; 7] = [
        Self::Off,
        Self::Minimal,
        Self::Low,
        Self::Medium,
        Self::High,
        Self::XHigh,
        Self::Max,
    ];

    pub fn as_str(&self) -> &'static str {
        match self {
            Self::Off => "none",
            Self::Minimal => "minimal",
            Self::Low => "low",
            Self::Medium => "medium",
            Self::High => "high",
            Self::XHigh => "xhigh",
            Self::Max => "max",
        }
    }
}

impl FromStr for ReasoningEffort {
    type Err = String;

    fn from_str(s: &str) -> Result<Self, Self::Err> {
        Self::ALL
            .into_iter()
            .find(|effort| effort.as_str() == s)
            .ok_or_else(|| format!("Unknown reasoning effort: {s}"))
    }
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize, Default)]
pub struct ModePresetBundle {
    #[serde(default = "settings_defaults::default_narrator_mode")]
    pub mode: NarratorMode,
    #[serde(default = "settings_defaults::default_active_system_prompt_preset_id")]
    pub system_prompt_preset_id: String,
    #[serde(default = "settings_defaults::default_active_quantifier_prompt_preset_id")]
    pub quantifier_prompt_preset_id: String,
    #[serde(default = "settings_defaults::default_active_objective_check_prompt_preset_id")]
    pub objective_check_prompt_preset_id: String,
    #[serde(default = "settings_defaults::default_active_impersonate_prompt_preset_id")]
    pub impersonate_prompt_preset_id: String,
    #[serde(default = "settings_defaults::default_active_options_prompt_preset_id")]
    pub options_prompt_preset_id: String,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct ModePresetRegistry(pub Vec<ModePresetBundle>);

impl ModePresetBundle {
    pub fn slot(&self, preset_type: PresetType) -> &str {
        match preset_type {
            PresetType::System => &self.system_prompt_preset_id,
            PresetType::Quantifier => &self.quantifier_prompt_preset_id,
            PresetType::ObjectiveCheck => &self.objective_check_prompt_preset_id,
            PresetType::Impersonate => &self.impersonate_prompt_preset_id,
            PresetType::Options => &self.options_prompt_preset_id,
        }
    }

    pub fn slot_mut(&mut self, preset_type: PresetType) -> &mut String {
        match preset_type {
            PresetType::System => &mut self.system_prompt_preset_id,
            PresetType::Quantifier => &mut self.quantifier_prompt_preset_id,
            PresetType::ObjectiveCheck => &mut self.objective_check_prompt_preset_id,
            PresetType::Impersonate => &mut self.impersonate_prompt_preset_id,
            PresetType::Options => &mut self.options_prompt_preset_id,
        }
    }
}

impl Default for ModePresetRegistry {
    fn default() -> Self {
        Self(vec![
            settings_defaults::default_bundle_for_mode(NarratorMode::Novel),
            settings_defaults::default_bundle_for_mode(NarratorMode::InteractiveFiction),
        ])
    }
}

impl ModePresetRegistry {
    pub fn stored_bundle(&self, mode: NarratorMode) -> Option<&ModePresetBundle> {
        self.0.iter().find(|bundle| bundle.mode == mode)
    }

    pub fn bundle_for(&self, mode: NarratorMode) -> ModePresetBundle {
        self.stored_bundle(mode)
            .cloned()
            .unwrap_or_else(|| settings_defaults::default_bundle_for_mode(mode))
    }

    pub fn set_bundle(&mut self, bundle: ModePresetBundle) {
        match self.0.iter_mut().find(|b| b.mode == bundle.mode) {
            Some(slot) => *slot = bundle,
            None => self.0.push(bundle),
        }
    }

    pub fn references(&self, id: &str) -> bool {
        self.0.iter().any(|b| {
            b.system_prompt_preset_id == id
                || b.quantifier_prompt_preset_id == id
                || b.objective_check_prompt_preset_id == id
                || b.impersonate_prompt_preset_id == id
                || b.options_prompt_preset_id == id
        })
    }
}

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
#[serde(rename_all = "lowercase")]
pub enum NarrativePerspective {
    Second,
    #[default]
    Third,
}

impl NarrativePerspective {
    pub const ALL: [Self; 2] = [Self::Second, Self::Third];

    pub fn as_str(&self) -> &'static str {
        match self {
            Self::Second => "second",
            Self::Third => "third",
        }
    }

    pub fn display_label(&self) -> &'static str {
        match self {
            Self::Second => "Second person",
            Self::Third => "Third person",
        }
    }

    pub fn parse_or_default(s: &str) -> Self {
        Self::from_str(s).unwrap_or_else(|e| {
            tracing::warn!("Invalid narrative perspective '{s}', falling back to Third: {e}");
            Self::Third
        })
    }
}

impl FromStr for NarrativePerspective {
    type Err = String;

    fn from_str(s: &str) -> Result<Self, Self::Err> {
        match s {
            "second" => Ok(Self::Second),
            "third" => Ok(Self::Third),
            _ => Err(format!("Unknown narrative perspective: {s}")),
        }
    }
}

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
#[serde(rename_all = "lowercase")]
pub enum NarrativeTense {
    Present,
    #[default]
    Past,
}

impl NarrativeTense {
    pub const ALL: [Self; 2] = [Self::Past, Self::Present];

    pub fn as_str(&self) -> &'static str {
        match self {
            Self::Present => "present",
            Self::Past => "past",
        }
    }

    pub fn display_label(&self) -> &'static str {
        match self {
            Self::Present => "Present",
            Self::Past => "Past",
        }
    }

    pub fn parse_or_default(s: &str) -> Self {
        Self::from_str(s).unwrap_or_else(|e| {
            tracing::warn!("Invalid narrative tense '{s}', falling back to Past: {e}");
            Self::Past
        })
    }
}

impl FromStr for NarrativeTense {
    type Err = String;

    fn from_str(s: &str) -> Result<Self, Self::Err> {
        match s {
            "present" => Ok(Self::Present),
            "past" => Ok(Self::Past),
            _ => Err(format!("Unknown narrative tense: {s}")),
        }
    }
}

// jscpd:ignore-start standard enum derives and serde attribute match sibling setting enums
/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
#[serde(rename_all = "lowercase")]
pub enum ResponseLength {
    #[default]
    Flexible,
    Short,
    Moderate,
    Long,
}
// jscpd:ignore-end

impl ResponseLength {
    pub const ALL: [Self; 4] = [Self::Flexible, Self::Short, Self::Moderate, Self::Long];

    pub fn as_str(&self) -> &'static str {
        match self {
            Self::Flexible => "flexible",
            Self::Short => "short",
            Self::Moderate => "moderate",
            Self::Long => "long",
        }
    }

    pub fn display_label(&self) -> &'static str {
        match self {
            Self::Flexible => "Flexible",
            Self::Short => "Short (under 150 words)",
            Self::Moderate => "Moderate (150–300 words)",
            Self::Long => "Long (above 300 words)",
        }
    }

    pub fn prompt_text(&self) -> &'static str {
        match self {
            Self::Flexible => {
                "flexible, based on the current scene. During a conversation, keep it concise \
                 (under 150 words) to allow back-and-forth. For scene transitions, travel, or \
                 plot developments, build content (above 150 words), but allow the player to react."
            }
            Self::Short => "Keep your response length under 150 words.",
            Self::Moderate => "Keep your response length between 150–300 words.",
            Self::Long => "Keep your response length above 300 words.",
        }
    }

    pub fn parse_or_default(s: &str) -> Self {
        Self::from_str(s).unwrap_or_else(|e| {
            tracing::warn!("Invalid response length '{s}', falling back to Flexible: {e}");
            Self::Flexible
        })
    }
}

impl FromStr for ResponseLength {
    type Err = String;

    fn from_str(s: &str) -> Result<Self, Self::Err> {
        match s {
            "flexible" => Ok(Self::Flexible),
            "short" => Ok(Self::Short),
            "moderate" => Ok(Self::Moderate),
            "long" => Ok(Self::Long),
            _ => Err(format!("Unknown response length: {s}")),
        }
    }
}

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
pub struct TextCheckSettings {
    pub mode: TextCheckMode,
    #[serde(default)]
    pub ignored_words: Vec<String>,
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct LlmConnection {
    pub id: String,
    pub name: String,
    pub provider: LlmBackendType,
    pub model: String,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub api_key: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub base_url: Option<String>,
    #[serde(default)]
    pub single_user_message: bool,
    /// Caps the model's output, reasoning included, as a guard against runaway
    /// replies; answer length is set separately.
    #[serde(
        default,
        alias = "max_tokens_ceiling",
        skip_serializing_if = "Option::is_none"
    )]
    pub max_output_tokens: Option<u32>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub max_context_tokens: Option<u32>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub max_history_tokens: Option<u32>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub reasoning_effort: Option<ReasoningEffort>,
    /// Chronicler does not stream, so a reply arrives only when the model has finished.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub call_timeout_secs: Option<u32>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub provider_order: Vec<String>,
    #[serde(default, skip_serializing_if = "std::ops::Not::not")]
    pub pin_provider_order: bool,
}

/// Keeps a whole narration prompt near 32,768 tokens. The part of a narration prompt that is not
/// history (instructions, World and Characters, story memory, game state) measured a median of
/// 5,465 and a p90 of 7,520 tokens over the 602 newest narration calls (all `deepseek-v4.1-flash`,
/// trials of 2026-12-16 and 2026-12-17), so 32,768 less 8,192 leaves this value.
pub const DEFAULT_MAX_HISTORY_TOKENS: u32 = 24_576;

/// Providers expect large output limits for reasoning models, and none of the tested providers
/// refused this one.
pub const DEFAULT_MAX_OUTPUT_TOKENS: u32 = 32_768;

/// The slowest successful calls in the logs took 94-143 s.
pub const DEFAULT_CALL_TIMEOUT_SECS: u32 = 180;

impl LlmConnection {
    pub fn new(id: impl Into<String>, name: impl Into<String>, provider: LlmBackendType) -> Self {
        Self {
            id: id.into(),
            name: name.into(),
            provider,
            model: "openai/gpt-4o-mini".into(),
            api_key: None,
            base_url: None,
            single_user_message: false,
            max_output_tokens: None,
            max_context_tokens: None,
            max_history_tokens: None,
            reasoning_effort: None,
            call_timeout_secs: None,
            provider_order: Vec::new(),
            pin_provider_order: false,
        }
    }

    pub fn provider_and_model(&self) -> String {
        format!("{} {}", self.provider.display_label(), self.model)
    }

    pub fn resolve_api_key(&self) -> Option<String> {
        let non_blank = |key: String| (!key.trim().is_empty()).then_some(key);
        self.api_key.clone().and_then(non_blank).or_else(|| {
            self.api_key_env_var_at_default_address()
                .and_then(|name| std::env::var(name).ok())
                .and_then(non_blank)
        })
    }

    fn api_key_env_var_at_default_address(&self) -> Option<&'static str> {
        self.provider
            .api_key_env_var()
            .filter(|_| self.has_default_base_url())
    }

    fn has_default_base_url(&self) -> bool {
        self.resolve_base_url() == self.provider.default_base_url()
    }

    pub fn check_api_key_available(&self) -> Result<(), EngineError> {
        let Some(env_var) = self.provider.api_key_env_var() else {
            return Ok(());
        };
        if self.resolve_api_key().is_some() {
            return Ok(());
        }
        let label = if self.name.trim().is_empty() {
            &self.id
        } else {
            &self.name
        };
        let provider = self.provider.display_label();
        let missing = format!(
            "{provider} connection '{label}' has no API key: set one on the connection in Settings"
        );
        let env_var_at_default = self.api_key_env_var_at_default_address();
        let detail = if env_var_at_default.is_some() {
            format!("{missing}, or export {env_var}")
        } else {
            format!(
                "{missing}. {env_var} goes only to the default address {}",
                self.provider.default_base_url(),
            )
        };
        Err(EngineError::MissingApiKey {
            connection: label.to_string(),
            env_var: env_var_at_default.map(str::to_string),
            detail,
        })
    }

    pub fn resolve_base_url(&self) -> String {
        if let Some(url) = &self.base_url {
            return url.clone();
        }
        self.provider.default_base_url().to_string()
    }

    pub fn resolve_max_context_tokens(&self) -> u32 {
        self.max_context_tokens
            .unwrap_or(self.provider.default_max_context_tokens())
    }

    pub fn resolve_max_history_tokens(&self) -> u32 {
        self.max_history_tokens
            .unwrap_or(DEFAULT_MAX_HISTORY_TOKENS)
    }

    pub fn resolve_max_output_tokens(&self) -> u32 {
        self.max_output_tokens.unwrap_or(DEFAULT_MAX_OUTPUT_TOKENS)
    }

    pub fn resolve_call_timeout_secs(&self) -> u32 {
        self.call_timeout_secs.unwrap_or(DEFAULT_CALL_TIMEOUT_SECS)
    }
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct AppSettings {
    pub connections: Vec<LlmConnection>,
    pub narration_connection_id: String,
    pub quantifier_connection_id: String,
    /// `None` uses the Quantifier Connection.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub objective_check_connection_id: Option<String>,
    /// `None` uses the Narration Connection.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub impersonate_connection_id: Option<String>,
    /// `None` uses the Narration Connection.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub options_connection_id: Option<String>,
    #[serde(default)]
    pub text_check: TextCheckSettings,
    #[serde(default = "AgentConfig::defaults")]
    pub agents: Vec<AgentConfig>,
    #[serde(default)]
    pub mode_preset_registry: ModePresetRegistry,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum RemoveConnectionError {
    /// No stored Connection has the id.
    NotFound,
    /// The settings keep at least one Connection.
    LastConnection,
    /// The Roles whose required slot names the Connection.
    InUse(Vec<Role>),
}

/// [TRIVIAL_ENUM]
enum SlotFallback {
    Narration,
    Quantifier,
}

/// [TRIVIAL_ENUM]
enum SlotKind {
    Required(Role),
    Optional {
        slot_mut: fn(&mut AppSettings) -> &mut Option<String>,
        fallback: SlotFallback,
    },
}

struct ConnectionSlot {
    preset_type: PresetType,
    field: &'static str,
    id: fn(&AppSettings) -> Option<&str>,
    kind: SlotKind,
}

const NARRATION_SLOT_FIELD: &str = "narration_connection_id";
const QUANTIFIER_SLOT_FIELD: &str = "quantifier_connection_id";

/// The Python scripts read the same five fields
/// (`scripts/validate_data.py`, `scripts/trial.py`).
const CONNECTION_SLOTS: [ConnectionSlot; 5] = [
    ConnectionSlot {
        preset_type: PresetType::System,
        field: NARRATION_SLOT_FIELD,
        id: |settings| Some(settings.narration_connection_id.as_str()),
        kind: SlotKind::Required(Role::Narrator),
    },
    ConnectionSlot {
        preset_type: PresetType::Impersonate,
        field: "impersonate_connection_id",
        id: |settings| settings.impersonate_connection_id.as_deref(),
        kind: SlotKind::Optional {
            slot_mut: |settings| &mut settings.impersonate_connection_id,
            fallback: SlotFallback::Narration,
        },
    },
    ConnectionSlot {
        preset_type: PresetType::Quantifier,
        field: QUANTIFIER_SLOT_FIELD,
        id: |settings| Some(settings.quantifier_connection_id.as_str()),
        kind: SlotKind::Required(Role::Quantifier),
    },
    ConnectionSlot {
        preset_type: PresetType::ObjectiveCheck,
        field: "objective_check_connection_id",
        id: |settings| settings.objective_check_connection_id.as_deref(),
        kind: SlotKind::Optional {
            slot_mut: |settings| &mut settings.objective_check_connection_id,
            fallback: SlotFallback::Quantifier,
        },
    },
    ConnectionSlot {
        preset_type: PresetType::Options,
        field: "options_connection_id",
        id: |settings| settings.options_connection_id.as_deref(),
        kind: SlotKind::Optional {
            slot_mut: |settings| &mut settings.options_connection_id,
            fallback: SlotFallback::Narration,
        },
    },
];

impl Default for AppSettings {
    fn default() -> Self {
        let gpt4o = LlmConnection::new(
            "openrouter-gpt-4o-mini",
            "openrouter-gpt-4o-mini",
            LlmBackendType::OpenRouter,
        );
        let euryale = LlmConnection {
            model: "sao10k/l3.3-euryale-70b".into(),
            ..LlmConnection::new(
                "openrouter-euryale",
                "openrouter-euryale",
                LlmBackendType::OpenRouter,
            )
        };
        Self {
            connections: vec![gpt4o, euryale],
            narration_connection_id: "openrouter-gpt-4o-mini".into(),
            quantifier_connection_id: "openrouter-gpt-4o-mini".into(),
            objective_check_connection_id: None,
            impersonate_connection_id: None,
            options_connection_id: None,
            text_check: TextCheckSettings::default(),
            agents: AgentConfig::defaults(),
            mode_preset_registry: ModePresetRegistry::default(),
        }
    }
}

impl AppSettings {
    pub fn mode_default_preset_id(&self, preset_type: PresetType, mode: NarratorMode) -> String {
        self.mode_preset_registry
            .bundle_for(mode)
            .slot(preset_type)
            .to_string()
    }

    pub fn set_mode_default(&mut self, preset_type: PresetType, mode: NarratorMode, id: String) {
        let mut bundle = self.mode_preset_registry.bundle_for(mode);
        *bundle.slot_mut(preset_type) = id;
        self.mode_preset_registry.set_bundle(bundle);
    }

    pub fn find_connection(&self, id: &str) -> Option<&LlmConnection> {
        self.connections.iter().find(|c| c.id == id)
    }

    pub fn find_connection_mut(&mut self, id: &str) -> Option<&mut LlmConnection> {
        self.connections.iter_mut().find(|c| c.id == id)
    }

    pub fn connection_for(&self, preset_type: PresetType) -> crate::error::Result<LlmConnection> {
        let (field, id) = self.slot_reference(preset_type);
        self.find_connection(id).cloned().ok_or_else(|| {
            EngineError::Config(format!("{field} '{id}' is not in the connections list"))
        })
    }

    fn slot_reference(&self, preset_type: PresetType) -> (&'static str, &str) {
        let Some(slot) = CONNECTION_SLOTS
            .iter()
            .find(|slot| slot.preset_type == preset_type)
        else {
            return (NARRATION_SLOT_FIELD, &self.narration_connection_id);
        };
        if let Some(id) = (slot.id)(self) {
            return (slot.field, id);
        }
        match &slot.kind {
            SlotKind::Optional {
                fallback: SlotFallback::Quantifier,
                ..
            } => (QUANTIFIER_SLOT_FIELD, &self.quantifier_connection_id),
            SlotKind::Optional {
                fallback: SlotFallback::Narration,
                ..
            }
            | SlotKind::Required(_) => (NARRATION_SLOT_FIELD, &self.narration_connection_id),
        }
    }

    pub fn check_connection_slots(&self) -> crate::error::Result<()> {
        for slot in &CONNECTION_SLOTS {
            self.connection_for(slot.preset_type)?;
        }
        Ok(())
    }

    pub fn slot_connections_missing_api_key(&self) -> Vec<(LlmConnection, EngineError)> {
        let mut missing: Vec<(LlmConnection, EngineError)> = Vec::new();
        for slot in &CONNECTION_SLOTS {
            let Ok(connection) = self.connection_for(slot.preset_type) else {
                continue;
            };
            if missing.iter().any(|(seen, _)| seen.id == connection.id) {
                continue;
            }
            if let Err(failure) = connection.check_api_key_available() {
                missing.push((connection, failure));
            }
        }
        missing
    }

    fn connection_delete_index(&self, id: &str) -> Result<usize, RemoveConnectionError> {
        let Some(index) = self.connections.iter().position(|c| c.id == id) else {
            return Err(RemoveConnectionError::NotFound);
        };
        if self.connections.len() <= 1 {
            return Err(RemoveConnectionError::LastConnection);
        }
        let roles: Vec<Role> = CONNECTION_SLOTS
            .iter()
            .filter_map(|slot| match slot.kind {
                SlotKind::Required(role) if (slot.id)(self) == Some(id) => Some(role),
                _ => None,
            })
            .collect();
        if !roles.is_empty() {
            return Err(RemoveConnectionError::InUse(roles));
        }
        Ok(index)
    }

    pub fn connection_delete_refusal(&self, id: &str) -> Option<RemoveConnectionError> {
        self.connection_delete_index(id).err()
    }

    pub fn remove_connection(&mut self, id: &str) -> Result<(), RemoveConnectionError> {
        let index = self.connection_delete_index(id)?;
        self.clear_optional_slots_naming(id);
        self.connections.remove(index);
        Ok(())
    }

    fn clear_optional_slots_naming(&mut self, connection_id: &str) {
        for slot in &CONNECTION_SLOTS {
            if let SlotKind::Optional { slot_mut, .. } = slot.kind
                && (slot.id)(self) == Some(connection_id)
            {
                *slot_mut(self) = None;
            }
        }
    }
}
