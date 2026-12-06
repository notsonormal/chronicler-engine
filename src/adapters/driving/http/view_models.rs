//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use std::fmt;

use crate::domain::model::dock::OptionsFailure;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::llm_message::LlmMessage;
use crate::domain::model::prompt_part::{PromptPart, PromptRole};
use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::settings::{NarratorMode, ReasoningEffort};
use crate::domain::model::state::message_types::MessageType;
use crate::domain::model::story_window::StoryWindowEntry;
use crate::application::ports::text_checker::CheckResult;
use crate::adapters::driving::http::utils::template_helpers::truncated_preview;
use crate::adapters::driving::http::utils::view_models::{markdown_to_html, ImagesShown};

#[derive(Debug, Clone)]
pub struct SafeHtml(String);

impl SafeHtml {
    /// Wrap already-escaped markup so an Askama template renders it verbatim.
    pub(crate) fn new(html: String) -> Self {
        Self(html)
    }
}

impl askama::filters::HtmlSafe for SafeHtml {}

/// `SelectOptionsTemplate` renders it so Askama escapes every value; the
/// constructors here are the single source for which options each select offers.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SelectOptionView {
    pub value: String,
    pub label: String,
    pub selected: bool,
}

impl SelectOptionView {
    pub fn narrator_modes(selected: NarratorMode) -> Vec<Self> {
        [NarratorMode::Novel, NarratorMode::InteractiveFiction]
            .into_iter()
            .map(|mode| Self {
                value: mode.as_str().to_string(),
                label: mode.display_label().to_string(),
                selected: mode == selected,
            })
            .collect()
    }

    pub fn providers(selected: &str) -> Vec<Self> {
        LlmBackendType::SELECTABLE
            .into_iter()
            .map(|provider| Self {
                value: provider.wire_id().to_string(),
                label: provider.display_label().to_string(),
                selected: provider.wire_id() == selected,
            })
            .collect()
    }

    pub fn reasoning_efforts(selected: Option<ReasoningEffort>) -> Vec<Self> {
        std::iter::once(Self {
            value: String::new(),
            label: "Provider default".to_string(),
            selected: selected.is_none(),
        })
        .chain(ReasoningEffort::ALL.into_iter().map(|effort| Self {
            value: effort.as_str().to_string(),
            label: Self::reasoning_effort_label(effort).to_string(),
            selected: selected == Some(effort),
        }))
        .collect()
    }

    fn reasoning_effort_label(effort: ReasoningEffort) -> &'static str {
        match effort {
            ReasoningEffort::Off => "None (reasoning off)",
            ReasoningEffort::Minimal => "Minimal",
            ReasoningEffort::Low => "Low",
            ReasoningEffort::Medium => "Medium",
            ReasoningEffort::High => "High",
            ReasoningEffort::XHigh => "Extra high",
            ReasoningEffort::Max => "Max",
        }
    }

    /// Picker options for one preset slot. A stored selection comes back even when
    /// its preset is disallowed or gone, so the browser never silently substitutes
    /// another preset.
    pub fn presets(presets: &[PromptPreset], mode: NarratorMode, selected_id: &str) -> Vec<Self> {
        Self::from_presets(
            presets
                .iter()
                .filter(|p| p.allows(mode) || p.id == selected_id),
            selected_id,
        )
    }

    pub fn every_preset(presets: &[PromptPreset], selected_id: &str) -> Vec<Self> {
        Self::from_presets(presets.iter(), selected_id)
    }

    fn from_presets<'a>(
        presets: impl Iterator<Item = &'a PromptPreset>,
        selected_id: &str,
    ) -> Vec<Self> {
        let mut options: Vec<Self> = presets
            .map(|p| Self {
                value: p.id.clone(),
                label: p.name.clone(),
                selected: p.id == selected_id,
            })
            .collect();
        if !options.iter().any(|o| o.value == selected_id) {
            options.insert(
                0,
                Self {
                    value: selected_id.to_string(),
                    label: format!("(missing) {selected_id}"),
                    selected: true,
                },
            );
        }
        options
    }
}

impl fmt::Display for SafeHtml {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{}", self.0)
    }
}

#[derive(Debug, Clone)]
pub struct StoryRowView {
    pub id: u64,
    pub timestamp: String,
    pub text: SafeHtml,
    pub raw_text: String,
    pub log_type: String,
    pub room_header: Option<String>,
    pub event_header: Option<String>,
    pub swipe_count: usize,
    pub active_swipe_index: usize,
    pub prev_swipe_index: Option<usize>,
    pub next_swipe_index: Option<usize>,
    pub show_retrigger: bool,
}

impl From<&StoryWindowEntry> for StoryRowView {
    fn from(window_entry: &StoryWindowEntry) -> Self {
        let entry = &window_entry.row;
        let images = if entry.shows_images() {
            ImagesShown::All
        } else {
            ImagesShown::None
        };
        let parsed_text = markdown_to_html(&entry.text, images);
        let active = entry.active_swipe_index;
        let count = entry.swipe_count;
        Self {
            id: entry.id,
            timestamp: entry.timestamp.format("%H:%M").to_string(),
            text: SafeHtml(parsed_text),
            raw_text: entry.text.clone(),
            log_type: match entry.message_type {
                MessageType::Narration => "narration".to_string(),
                MessageType::System => "system".to_string(),
                MessageType::Input => "input".to_string(),
            },
            room_header: window_entry.room_header.clone(),
            event_header: entry.event_header.clone(),
            swipe_count: count,
            active_swipe_index: active,
            prev_swipe_index: if active > 0 { Some(active - 1) } else { None },
            next_swipe_index: if active + 1 < count {
                Some(active + 1)
            } else {
                None
            },
            show_retrigger: false,
        }
    }
}

#[derive(Debug, Clone)]
pub struct PreviewIssueView {
    pub message: String,
    pub kind: String,
}

impl PreviewIssueView {
    pub fn from_check_result(result: &CheckResult) -> Vec<Self> {
        result
            .issues
            .iter()
            .map(|issue| PreviewIssueView {
                message: issue.message.clone(),
                kind: issue.kind.to_string(),
            })
            .collect()
    }
}

/// One row of the LLM Messages list: the header of an attempt, with no text of its
/// prompts or its response.
#[derive(Debug, Clone)]
pub struct LlmMessageRowView {
    pub id: i64,
    pub agent_name: String,
    pub backend_name: String,
    pub model_name: String,
    pub timestamp: String,
    pub error_summary: Option<String>,
}

impl From<&LlmMessage> for LlmMessageRowView {
    fn from(msg: &LlmMessage) -> Self {
        Self {
            id: msg.id,
            agent_name: msg.agent_name.clone(),
            backend_name: msg.backend_name.clone(),
            model_name: msg.model_name.clone(),
            timestamp: msg.created_at.format("%H:%M:%S").to_string(),
            error_summary: msg.error_message.as_deref().map(truncated_preview),
        }
    }
}

#[derive(Debug, Clone)]
pub struct LlmMessageRecordView {
    pub agent_name: String,
    pub backend_name: String,
    pub model_name: String,
    pub timestamp: String,
    pub sent_parts: Vec<SentPartView>,
    pub parsed_response: String,
    pub error_message: Option<String>,
    pub raw_request_json: String,
    pub raw_response_json: String,
}

#[derive(Debug, Clone)]
pub struct SentPartView {
    pub role_label: &'static str,
    pub text: String,
}

impl From<&PromptPart> for SentPartView {
    fn from(part: &PromptPart) -> Self {
        Self {
            role_label: match part.role {
                PromptRole::System => "System",
                PromptRole::User => "User",
                PromptRole::Assistant => "Assistant",
            },
            text: part.text.clone(),
        }
    }
}

impl From<&LlmMessage> for LlmMessageRecordView {
    fn from(msg: &LlmMessage) -> Self {
        let pretty_json = |s: &str| -> String {
            let trimmed = s.trim();
            if trimmed.is_empty() {
                return trimmed.to_string();
            }
            serde_json::from_str::<serde_json::Value>(trimmed)
                .ok()
                .and_then(|v| serde_json::to_string_pretty(&v).ok())
                .unwrap_or_else(|| trimmed.to_string())
        };
        Self {
            agent_name: msg.agent_name.clone(),
            backend_name: msg.backend_name.clone(),
            model_name: msg.model_name.clone(),
            timestamp: msg.created_at.format("%H:%M:%S").to_string(),
            sent_parts: msg.sent_parts().iter().map(SentPartView::from).collect(),
            parsed_response: msg.parsed_response.clone(),
            error_message: msg.error_message.clone(),
            raw_request_json: pretty_json(&msg.raw_request_json),
            raw_response_json: pretty_json(&msg.raw_response_json),
        }
    }
}

#[derive(Debug, Clone)]
pub struct OptionsDockViewModel {
    pub options: Vec<String>,
    pub is_busy: bool,
    pub failure: Option<OptionsFailureView>,
}

#[derive(Debug, Clone)]
pub struct OptionsFailureView {
    pub reason: String,
    pub raw: String,
}

impl OptionsDockViewModel {
    pub fn new(options: Vec<String>, is_busy: bool, failure: Option<OptionsFailure>) -> Self {
        Self {
            options,
            is_busy,
            failure: failure.map(|failure| OptionsFailureView {
                reason: failure.reason,
                raw: failure.raw,
            }),
        }
    }
}

#[derive(Debug, Clone)]
pub struct CharacterPortraitView {
    pub image_path: String,
    pub name: String,
}

#[derive(Debug, Clone)]
pub struct VisualSidebarViewModel {
    pub room_has_image: bool,
    pub room_src: String,
    pub room_alt: String,
    pub characters: Vec<CharacterPortraitView>,
}

impl VisualSidebarViewModel {
    pub fn new(
        room_image_path: Option<String>,
        room_name: String,
        character_data: Vec<CharacterPortraitView>,
    ) -> Self {
        let room_has_image = room_image_path.is_some();
        let room_src = room_image_path.unwrap_or_default();

        Self {
            room_has_image,
            room_src,
            room_alt: room_name,
            characters: character_data,
        }
    }
}
