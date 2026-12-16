//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;

use crate::adapters::driving::http::builders::forms::{
    input_field_readonly, textarea_field, textarea_field_readonly,
};
use crate::adapters::driving::http::utils::fragment::render_or_error_fragment;
use crate::adapters::driving::http::utils::template_helpers::{select_options_html, truncated_preview};
use crate::adapters::driving::http::view_models::{SafeHtml, SelectOptionView};
use crate::domain::model::game::PresetSelection;
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::settings::{AppSettings, NarratorMode};

#[derive(Template)]
#[template(
    source = r##"<div class="preset-form view-form" data-dialog-form>
    <h2 id="edit-dialog-title">View {{ name }}</h2>
    <div class="form-group">
        <label>Name</label>
        <input type="text" value="{{ name }}" readonly />
    </div>
    {{ role_field }}
    {{ instructions_field }}
    {{ writing_style_field }}
    {{ output_format_field }}
    {{ response_length_field }}
    <div class="form-actions">
        <button type="button" class="btn-cyan" data-close-dialog>Close</button>
    </div>
</div>"##,
    ext = "html"
)]
struct PresetViewFormTemplate {
    name: String,
    role_field: SafeHtml,
    instructions_field: SafeHtml,
    writing_style_field: SafeHtml,
    output_format_field: SafeHtml,
    response_length_field: SafeHtml,
}

pub fn preset_view_form_html(preset: &PromptPreset) -> String {
    let response_length_html = if preset.preset_type == PresetType::System {
        input_field_readonly(
            "Response Length",
            preset.response_length.unwrap_or_default().display_label(),
        )
    } else {
        String::new()
    };
    render_or_error_fragment(&PresetViewFormTemplate {
        name: preset.name.clone(),
        role_field: SafeHtml::new(textarea_field_readonly("Role", preset.role.as_deref(), 4)),
        instructions_field: SafeHtml::new(textarea_field_readonly(
            "Instructions",
            preset.instructions.as_deref(),
            10,
        )),
        writing_style_field: SafeHtml::new(textarea_field_readonly(
            "Writing Style",
            preset.writing_style.as_deref(),
            4,
        )),
        output_format_field: SafeHtml::new(textarea_field_readonly(
            "Output Format",
            preset.output_format.as_deref(),
            6,
        )),
        response_length_field: SafeHtml::new(response_length_html),
    })
}

#[derive(Template)]
#[template(
    source = r##"<div class="preset-form edit-form" data-dialog-form>
    <h2 id="edit-dialog-title">Edit {{ name }}</h2>
    <form hx-post="/prompt-presets/{{ id }}" hx-swap="none">
        <input type="hidden" name="preset_type" value="{{ preset_type }}" />
        <div class="form-group">
            <label for="edit-name-{{ id }}">Name</label>
            <input type="text" id="edit-name-{{ id }}" name="name" value="{{ name }}" required />
        </div>
        {{ role_field }}
        {{ instructions_field }}
        {{ writing_style_field }}
        {{ output_format_field }}
        {% if has_response_length %}
        <div class="form-group">
            <label for="edit-response-length-{{ id }}">Response Length</label>
            <select id="edit-response-length-{{ id }}" name="response_length">
                {{ response_length_options }}
            </select>
        </div>
        {% endif %}
        <div class="form-group">
            <label>Allowed Modes</label>
            <label class="checkbox-label"><input type="checkbox" name="allowed_mode_novel" value="true"{% if novel_checked %} checked{% endif %} /> {{ novel_label }}</label>
            <label class="checkbox-label"><input type="checkbox" name="allowed_mode_if" value="true"{% if interactive_fiction_checked %} checked{% endif %} /> {{ interactive_fiction_label }}</label>
        </div>
        <div class="inline-error-slot" data-error-slot="preset-edit-{{ id }}" hidden></div>
        <div class="form-actions">
            <button type="submit" class="btn-primary">Save</button>
            <button type="button" class="btn-cyan" data-close-dialog>Cancel</button>
        </div>
    </form>
</div>"##,
    ext = "html"
)]
struct PresetEditFormTemplate {
    id: String,
    name: String,
    preset_type: String,
    role_field: SafeHtml,
    instructions_field: SafeHtml,
    writing_style_field: SafeHtml,
    output_format_field: SafeHtml,
    has_response_length: bool,
    response_length_options: SafeHtml,
    novel_checked: bool,
    interactive_fiction_checked: bool,
    novel_label: &'static str,
    interactive_fiction_label: &'static str,
}

pub fn preset_edit_form_html(preset: &PromptPreset, preset_type: &str) -> String {
    let field = |label_id: &str, label: &str, name: &str, value: &Option<String>, rows: usize| {
        SafeHtml::new(textarea_field(
            &format!("{label_id}-{}", preset.id),
            label,
            name,
            value.as_deref(),
            rows,
        ))
    };
    render_or_error_fragment(&PresetEditFormTemplate {
        id: preset.id.clone(),
        name: preset.name.clone(),
        preset_type: preset_type.to_string(),
        role_field: field("edit-role", "Role", "role", &preset.role, 4),
        instructions_field: field(
            "edit-instructions",
            "Instructions",
            "instructions",
            &preset.instructions,
            10,
        ),
        writing_style_field: field(
            "edit-style",
            "Writing Style",
            "writing_style",
            &preset.writing_style,
            4,
        ),
        output_format_field: field(
            "edit-output",
            "Output Format",
            "output_format",
            &preset.output_format,
            6,
        ),
        has_response_length: preset.preset_type == PresetType::System,
        response_length_options: select_options_html(SelectOptionView::response_lengths(
            preset.response_length.unwrap_or_default(),
        )),
        novel_checked: preset.allows(NarratorMode::Novel),
        interactive_fiction_checked: preset.allows(NarratorMode::InteractiveFiction),
        novel_label: NarratorMode::Novel.display_label(),
        interactive_fiction_label: NarratorMode::InteractiveFiction.display_label(),
    })
}

#[derive(Template)]
#[template(
    source = r##"<div class="preset-card{% if preset.is_default %} default{% endif %}{% if !self.mode_default_badges.is_empty() %} mode-default{% endif %}{% if self.used_by_game %} used{% endif %}" id="preset-card-{{ preset.id }}"><div class="card-header"><span class="card-title">{{ preset.name }}</span><div class="card-badges">{% if preset.is_default %}<span class="badge">Built-in</span>{% endif %}{% for badge in self.mode_default_badges %}<span class="badge primary" title="{{ badge.tooltip }}">{{ badge.label }}</span>{% endfor %}{% if self.used_by_game %}<span class="badge used">Used by this Game</span>{% endif %}</div></div><div class="card-details preset-preview">{{ preview }}</div><div class="card-actions">{% for button in self.mode_default_buttons %}<button hx-post="/prompt-presets/{{ preset.id }}/mode-default{{ button.mode_query }}" hx-swap="none" class="btn-primary">{{ button.label }}</button>{% endfor %}{% if preset.is_default %}<button id="preset-view-open-{{ preset.id }}" hx-get="/fragment/prompt-presets/{{ preset.id }}/view" hx-target="#edit-dialog-body" hx-swap="innerHTML" class="btn-cyan">View</button>{% else %}<button id="preset-edit-open-{{ preset.id }}" hx-get="/fragment/prompt-presets/{{ preset.id }}/edit" hx-target="#edit-dialog-body" hx-swap="innerHTML" class="btn-cyan">Edit</button><button hx-post="/prompt-presets/{{ preset.id }}/delete" hx-confirm="Delete this preset?" hx-swap="none" class="btn-danger">Delete</button>{% endif %}<button hx-post="/prompt-presets/{{ preset.id }}/duplicate" hx-swap="none" class="btn-cyan">Duplicate</button></div></div>"##,
    ext = "html"
)]
pub struct PresetCardTemplate {
    pub preset: PromptPreset,
    pub preview: String,
    pub mode_default_badges: Vec<ModeDefaultBadge>,
    pub mode_default_buttons: Vec<ModeDefaultButton>,
    pub used_by_game: bool,
}

pub struct ModeDefaultBadge {
    pub label: String,
    pub tooltip: String,
}

pub struct ModeDefaultButton {
    pub label: String,
    pub mode_query: String,
}

impl PresetCardTemplate {
    pub fn from_settings(
        preset: &PromptPreset,
        settings: &AppSettings,
        active_game_presets: Option<&PresetSelection>,
    ) -> Self {
        let (mode_default_badges, mode_default_buttons) =
            mode_default_actions(preset, preset.preset_type, settings);
        let used_by_game = active_game_presets
            .is_some_and(|selection| selection.preset_id(preset.preset_type) == preset.id);
        Self {
            preset: preset.clone(),
            preview: truncated_preview(preset.preview_text()),
            mode_default_badges,
            mode_default_buttons,
            used_by_game,
        }
    }
}

fn mode_default_actions(
    preset: &PromptPreset,
    preset_type: PresetType,
    settings: &AppSettings,
) -> (Vec<ModeDefaultBadge>, Vec<ModeDefaultButton>) {
    let mut mode_default_badges = Vec::new();
    let mut mode_default_buttons = Vec::new();
    for mode in NarratorMode::ALL {
        let mode_label = mode.display_label();
        let is_mode_default = settings.mode_default_preset_id(preset_type, mode) == preset.id;
        if is_mode_default {
            mode_default_badges.push(ModeDefaultBadge {
                label: format!("{mode_label} default"),
                tooltip: format!(
                    "New {mode_label} Games, and Games switched to {mode_label}, start with this preset."
                ),
            });
        } else if preset.allows(mode) {
            mode_default_buttons.push(ModeDefaultButton {
                label: format!("Make {mode_label} default"),
                mode_query: format!("?mode={}", mode.as_str()),
            });
        }
    }
    (mode_default_badges, mode_default_buttons)
}

pub(crate) fn preset_card_html(
    preset: &PromptPreset,
    settings: &AppSettings,
    active_game_presets: Option<&PresetSelection>,
) -> String {
    render_or_error_fragment(&PresetCardTemplate::from_settings(
        preset,
        settings,
        active_game_presets,
    ))
}

pub(crate) fn preset_card_view(
    preset: &PromptPreset,
    settings: &AppSettings,
    active_game_presets: Option<&PresetSelection>,
) -> SafeHtml {
    SafeHtml::new(preset_card_html(preset, settings, active_game_presets))
}
