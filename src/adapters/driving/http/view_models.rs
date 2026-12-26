//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use std::fmt;

use crate::adapters::driving::http::builders::headers::role_name_shown;
use crate::domain::model::dock::OptionsFailure;
use crate::domain::model::game::GameId;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::llm_message::{CallKind, LlmMessage, LlmMessagesFilter};
use crate::domain::model::lorebook::UnpromptedEntry;
use crate::domain::model::prompt_part::{PromptPart, PromptRole};
use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::settings::{
    NarrativePerspective, NarrativeTense, NarratorMode, ReasoningEffort, ResponseLength,
    TextCheckMode,
};
use crate::application::generation::gate::PendingRow;
use crate::domain::model::state::message_types::MessageType;
use crate::domain::model::story_window::StoryWindowEntry;
use crate::domain::model::tail::LastMessageControls;
use crate::application::ports::text_checker::CheckResult;
use crate::adapters::driving::http::utils::template_helpers::truncated_preview;
use crate::adapters::driving::http::utils::view_models::{
    markdown_to_html, markdown_to_inline_html, ImagesShown,
};

#[derive(Debug, Clone)]
pub struct SafeHtml(String);

impl SafeHtml {
    pub(crate) fn new(html: String) -> Self {
        Self(html)
    }
}

impl askama::filters::HtmlSafe for SafeHtml {}

#[derive(Debug, Clone)]
pub struct PresetLibraries {
    pub system: Vec<PromptPreset>,
    pub quantifier: Vec<PromptPreset>,
    pub objective_check: Vec<PromptPreset>,
    pub impersonate: Vec<PromptPreset>,
    pub options: Vec<PromptPreset>,
}

impl PresetLibraries {
    pub fn load(
        presets: &crate::application::prompt_preset_service::PromptPresetService,
    ) -> Result<Self, crate::application::errors::ApplicationError> {
        use crate::domain::model::prompt_preset::PresetType;
        Ok(Self {
            system: presets.list_presets(PresetType::System)?,
            quantifier: presets.list_presets(PresetType::Quantifier)?,
            objective_check: presets.list_presets(PresetType::ObjectiveCheck)?,
            impersonate: presets.list_presets(PresetType::Impersonate)?,
            options: presets.list_presets(PresetType::Options)?,
        })
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SelectOptionView {
    pub value: String,
    pub label: String,
    pub selected: bool,
    pub description: Option<String>,
}

impl SelectOptionView {
    pub fn narrator_modes(selected: NarratorMode) -> Vec<Self> {
        NarratorMode::ALL
            .into_iter()
            .map(|mode| Self {
                value: mode.as_str().to_string(),
                label: mode.display_label().to_string(),
                selected: mode == selected,
                description: Some(mode.description().to_string()),
            })
            .collect()
    }

    pub fn perspectives(selected: NarrativePerspective) -> Vec<Self> {
        NarrativePerspective::ALL
            .into_iter()
            .map(|perspective| Self {
                value: perspective.as_str().to_string(),
                label: perspective.display_label().to_string(),
                selected: perspective == selected,
                description: None,
            })
            .collect()
    }

    pub fn tenses(selected: NarrativeTense) -> Vec<Self> {
        NarrativeTense::ALL
            .into_iter()
            .map(|tense| Self {
                value: tense.as_str().to_string(),
                label: tense.display_label().to_string(),
                selected: tense == selected,
                description: None,
            })
            .collect()
    }

    pub fn response_lengths(selected: ResponseLength) -> Vec<Self> {
        ResponseLength::ALL
            .into_iter()
            .map(|length| Self {
                value: length.as_str().to_string(),
                label: length.display_label().to_string(),
                selected: length == selected,
                description: None,
            })
            .collect()
    }

    pub fn text_check_modes(selected: &TextCheckMode) -> Vec<Self> {
        TextCheckMode::ALL
            .into_iter()
            .map(|mode| Self {
                value: mode.as_str().to_string(),
                label: mode.display_label().to_string(),
                selected: &mode == selected,
                description: None,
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
                description: None,
            })
            .collect()
    }

    pub fn reasoning_efforts(selected: Option<ReasoningEffort>) -> Vec<Self> {
        std::iter::once(Self {
            value: String::new(),
            label: "Provider default".to_string(),
            selected: selected.is_none(),
            description: None,
        })
        .chain(ReasoningEffort::ALL.into_iter().map(|effort| Self {
            value: effort.as_str().to_string(),
            label: Self::reasoning_effort_label(effort).to_string(),
            selected: selected == Some(effort),
            description: None,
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

    pub fn llm_message_games(
        games: &[(GameId, &str)],
        active_game: Option<GameId>,
        filter: LlmMessagesFilter,
    ) -> Vec<Self> {
        let mut options = vec![Self {
            value: "all".to_string(),
            label: "All Games".to_string(),
            selected: filter == LlmMessagesFilter::All,
            description: None,
        }];
        if let Some((id, name)) =
            active_game.and_then(|active| games.iter().find(|(id, _)| *id == active))
        {
            options.push(Self {
                value: id.to_string(),
                label: format!("{name} (active)"),
                selected: filter == LlmMessagesFilter::Game(*id),
                description: None,
            });
        }
        for (id, name) in games {
            if Some(*id) == active_game {
                continue;
            }
            options.push(Self {
                value: id.to_string(),
                label: (*name).to_string(),
                selected: filter == LlmMessagesFilter::Game(*id),
                description: None,
            });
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
    pub controls: Option<LastMessageControls>,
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
            controls: None,
        }
    }
}

#[derive(Debug, Clone)]
pub struct PendingInputView {
    pub timestamp: String,
    pub text: SafeHtml,
}

impl PendingInputView {
    pub fn of(row: &PendingRow) -> Self {
        Self {
            timestamp: row.timestamp.format("%H:%M").to_string(),
            text: SafeHtml::new(markdown_to_html(&row.text, ImagesShown::None)),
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

#[derive(Debug, Clone)]
pub struct UnpromptedEntryView {
    pub kind: &'static str,
    pub kind_label: &'static str,
    pub key: String,
    pub name: String,
}

impl From<&UnpromptedEntry> for UnpromptedEntryView {
    fn from(entry: &UnpromptedEntry) -> Self {
        Self {
            kind: entry.kind.as_str(),
            kind_label: entry.kind.label(),
            key: entry.key.clone(),
            name: entry.name.clone(),
        }
    }
}

#[derive(Debug, Clone)]
pub struct LlmMessageRowView {
    pub id: i64,
    pub role_name: String,
    pub call_kind: Option<&'static str>,
    pub backend_name: String,
    pub model_name: String,
    pub timestamp: String,
    pub error_summary: Option<String>,
    pub unprompted_entries: Vec<UnpromptedEntryView>,
}

impl From<&LlmMessage> for LlmMessageRowView {
    fn from(msg: &LlmMessage) -> Self {
        Self {
            id: msg.id,
            role_name: role_name_shown(&msg.agent_name),
            call_kind: msg.call_kind.map(CallKind::label),
            backend_name: msg.backend_name.clone(),
            model_name: msg.model_name.clone(),
            timestamp: msg.created_at.format("%H:%M:%S").to_string(),
            error_summary: msg.error_message.as_deref().map(truncated_preview),
            unprompted_entries: msg
                .unprompted_entries
                .iter()
                .map(UnpromptedEntryView::from)
                .collect(),
        }
    }
}

#[derive(Debug, Clone)]
pub struct LlmMessageRecordView {
    pub role_name: String,
    pub call_kind: Option<&'static str>,
    pub backend_name: String,
    pub model_name: String,
    pub timestamp: String,
    pub sent_parts: Vec<SentPartView>,
    pub parsed_response: String,
    pub error_message: Option<String>,
    pub unprompted_entries: Vec<UnpromptedEntryView>,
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
            role_name: role_name_shown(&msg.agent_name),
            call_kind: msg.call_kind.map(CallKind::label),
            backend_name: msg.backend_name.clone(),
            model_name: msg.model_name.clone(),
            timestamp: msg.created_at.format("%H:%M:%S").to_string(),
            sent_parts: msg.sent_parts().iter().map(SentPartView::from).collect(),
            parsed_response: msg.parsed_response.clone(),
            error_message: msg.error_message.clone(),
            unprompted_entries: msg
                .unprompted_entries
                .iter()
                .map(UnpromptedEntryView::from)
                .collect(),
            raw_request_json: pretty_json(&msg.raw_request_json),
            raw_response_json: pretty_json(&msg.raw_response_json),
        }
    }
}

#[derive(Debug, Clone)]
pub struct OptionsDockViewModel {
    pub options: Vec<OptionView>,
    pub is_busy: bool,
    pub failure: Option<OptionsFailureView>,
}

#[derive(Debug, Clone)]
pub struct OptionView {
    pub text: SafeHtml,
    pub raw_text: String,
}

impl OptionView {
    fn new(raw_text: String) -> Self {
        Self {
            text: SafeHtml::new(markdown_to_inline_html(&raw_text)),
            raw_text,
        }
    }
}

#[derive(Debug, Clone)]
pub struct OptionsFailureView {
    pub reason: String,
    pub raw: String,
}

impl OptionsDockViewModel {
    pub fn new(options: Vec<String>, is_busy: bool, failure: Option<OptionsFailure>) -> Self {
        Self {
            options: options.into_iter().map(OptionView::new).collect(),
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
