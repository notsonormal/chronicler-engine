//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;

use crate::adapters::driving::http::builders::presets::preset_card_view;
use crate::adapters::driving::http::utils::template_helpers::select_options_html;
use crate::adapters::driving::http::view_models::{SafeHtml, SelectOptionView};
use crate::domain::model::game::PresetSelection;
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::settings::{AppSettings, ResponseLength};

#[derive(Template)]
#[template(
    source = r##"
    <div class="preset-section">
        <h2>System Prompts</h2>
        <p class="preset-section-desc">These prompts are sent as the system message to the narration LLM.</p>
        {% for card in self.system_cards() %}
        {{ card }}
        {% endfor %}

        <button type="button" class="btn-cyan" id="preset-add-open-system" hx-get="/fragment/prompt-presets/new?type=system" hx-target="#edit-dialog-body" hx-swap="innerHTML">Add System Prompt Preset</button>
    </div>

    <div class="preset-section">
        <h2>Quantifier Prompts</h2>
        <p class="preset-section-desc">These prompts guide the quantifier LLM that determines which Characters are present and player movement.</p>
        {% for card in self.quantifier_cards() %}
        {{ card }}
        {% endfor %}

        <button type="button" class="btn-cyan" id="preset-add-open-quantifier" hx-get="/fragment/prompt-presets/new?type=quantifier" hx-target="#edit-dialog-body" hx-swap="innerHTML">Add Quantifier Prompt Preset</button>
    </div>

    <div class="preset-section">
        <h2>Impersonate Prompts</h2>
        <p class="preset-section-desc">These prompts replace the narrator voice when the AI writes as the player's persona via /impersonate. Use the user and persona (persona_description, persona_personality, persona_background) macros to inject persona data.</p>
        {% for card in self.impersonate_cards() %}
        {{ card }}
        {% endfor %}

        <button type="button" class="btn-cyan" id="preset-add-open-impersonate" hx-get="/fragment/prompt-presets/new?type=impersonate" hx-target="#edit-dialog-body" hx-swap="innerHTML">Add Impersonate Prompt Preset</button>
    </div>

    <div class="preset-section">
        <h2>Options Prompts</h2>
        <p class="preset-section-desc">These prompts guide the options LLM that generates the Options to pick from. Making one a Mode default sets the starting preset for new Games and Mode switches; a Game that chose its own Options preset keeps it.</p>
        {% for card in self.options_cards() %}
        {{ card }}
        {% endfor %}

        <button type="button" class="btn-cyan" id="preset-add-open-options" hx-get="/fragment/prompt-presets/new?type=options" hx-target="#edit-dialog-body" hx-swap="innerHTML">Add Options Prompt Preset</button>
    </div>
"##,
    ext = "html"
)]
pub struct PromptPresetsTemplate {
    pub system_presets: Vec<PromptPreset>,
    pub quantifier_presets: Vec<PromptPreset>,
    pub impersonate_presets: Vec<PromptPreset>,
    pub options_presets: Vec<PromptPreset>,
    /// The card partial owns the mode-default lookup, so the template needs the
    /// settings the panel was rendered from rather than a pre-resolved ids list.
    pub settings: AppSettings,
    pub active_game_presets: Option<PresetSelection>,
}

impl PromptPresetsTemplate {
    fn cards(&self, presets: &[PromptPreset]) -> Vec<SafeHtml> {
        presets
            .iter()
            .map(|preset| {
                preset_card_view(preset, &self.settings, self.active_game_presets.as_ref())
            })
            .collect()
    }

    pub fn system_cards(&self) -> Vec<SafeHtml> {
        self.cards(&self.system_presets)
    }

    pub fn quantifier_cards(&self) -> Vec<SafeHtml> {
        self.cards(&self.quantifier_presets)
    }

    pub fn impersonate_cards(&self) -> Vec<SafeHtml> {
        self.cards(&self.impersonate_presets)
    }

    pub fn options_cards(&self) -> Vec<SafeHtml> {
        self.cards(&self.options_presets)
    }
}

#[derive(Template)]
#[template(
    source = r##"
<div class="preset-add-form" data-dialog-form>
    <h2 id="edit-dialog-title">Add {{ title }} Preset</h2>
    <form hx-post="/prompt-presets" hx-swap="none">
        <input type="hidden" name="preset_type" value="{{ preset_type }}" />
        <div class="form-group">
            <label for="{{ preset_type }}-preset-name">Name</label>
            <input type="text" id="{{ preset_type }}-preset-name" name="name" placeholder="My Custom {{ title }}" required />
        </div>
        <div class="form-group">
            <label for="{{ preset_type }}-preset-role">Role</label>
            <textarea id="{{ preset_type }}-preset-role" name="role" rows="4" placeholder="Enter role description..."></textarea>
        </div>
        <div class="form-group">
            <label for="{{ preset_type }}-preset-instructions">Instructions</label>
            <textarea id="{{ preset_type }}-preset-instructions" name="instructions" rows="8" placeholder="Enter instructions..."></textarea>
        </div>
        {% if has_writing_style %}
        <div class="form-group">
            <label for="{{ preset_type }}-preset-style">Writing Style</label>
            <textarea id="{{ preset_type }}-preset-style" name="writing_style" rows="4" placeholder="Enter writing style..."></textarea>
        </div>
        {% endif %}
        <div class="form-group">
            <label for="{{ preset_type }}-preset-output">Output Format</label>
            <textarea id="{{ preset_type }}-preset-output" name="output_format" rows="6" placeholder="Enter output format..."></textarea>
        </div>
        {% if has_response_length %}
        <div class="form-group">
            <label for="{{ preset_type }}-preset-response-length">Response Length</label>
            <select id="{{ preset_type }}-preset-response-length" name="response_length">
                {{ response_length_options }}
            </select>
        </div>
        {% endif %}
        <div class="inline-error-slot" data-error-slot="preset-add-{{ preset_type }}" hidden></div>
        <div class="form-actions">
            <button type="submit" class="btn-primary">Add Preset</button>
            <button type="button" class="btn-cyan" data-close-dialog>Cancel</button>
        </div>
    </form>
</div>
"##,
    ext = "html"
)]
pub struct PresetAddFormTemplate {
    preset_type: &'static str,
    title: &'static str,
    has_writing_style: bool,
    has_response_length: bool,
    response_length_options: SafeHtml,
}

impl PresetAddFormTemplate {
    pub fn for_type(preset_type: PresetType) -> Self {
        let title = match preset_type {
            PresetType::System => "System Prompt",
            PresetType::Quantifier => "Quantifier Prompt",
            PresetType::Impersonate => "Impersonate Prompt",
            PresetType::Options => "Options Prompt",
        };
        Self {
            preset_type: preset_type.as_str(),
            title,
            has_writing_style: preset_type != PresetType::Quantifier,
            has_response_length: preset_type == PresetType::System,
            response_length_options: select_options_html(SelectOptionView::response_lengths(
                ResponseLength::default(),
            )),
        }
    }
}
