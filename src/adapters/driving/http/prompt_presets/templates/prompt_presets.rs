//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;

use crate::adapters::driving::http::builders::presets::preset_card_view;
use crate::adapters::driving::http::utils::template_helpers::select_options_html;
use crate::adapters::driving::http::view_models::{PresetLibraries, SafeHtml, SelectOptionView};
use crate::domain::model::game::PresetSelection;
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::settings::{AppSettings, ResponseLength};

#[derive(Template)]
#[template(
    source = r##"
    <div class="preset-section">
        <h2>System Prompts</h2>
        <p class="preset-section-desc">These prompts are sent as the system message to the narration LLM.</p>
        {% for card in system_cards %}
        {{ card }}
        {% endfor %}

        <button type="button" class="btn-cyan" id="preset-add-open-system" hx-get="/fragment/prompt-presets/new?type=system" hx-target="#edit-dialog-body" hx-swap="innerHTML">Add System Prompt Preset</button>
    </div>

    <div class="preset-section">
        <h2>Quantifier Prompts</h2>
        <p class="preset-section-desc">These prompts guide the quantifier LLM that determines which Characters are present and player movement.</p>
        {% for card in quantifier_cards %}
        {{ card }}
        {% endfor %}

        <button type="button" class="btn-cyan" id="preset-add-open-quantifier" hx-get="/fragment/prompt-presets/new?type=quantifier" hx-target="#edit-dialog-body" hx-swap="innerHTML">Add Quantifier Prompt Preset</button>
    </div>

    <div class="preset-section">
        <h2>Objective Check Prompts</h2>
        <p class="preset-section-desc">These prompts guide the Objective check call that reads the narrator's story to decide whether each askable Objective has happened.</p>
        {% for card in objective_check_cards %}
        {{ card }}
        {% endfor %}

        <button type="button" class="btn-cyan" id="preset-add-open-objective_check" hx-get="/fragment/prompt-presets/new?type=objective_check" hx-target="#edit-dialog-body" hx-swap="innerHTML">Add Objective Check Prompt Preset</button>
    </div>

    <div class="preset-section">
        <h2>Impersonate Prompts</h2>
        <p class="preset-section-desc">These prompts replace the narrator voice when the AI writes as the player's persona via /impersonate. Use the user and persona (persona_description, persona_personality, persona_background) macros to inject persona data.</p>
        {% for card in impersonate_cards %}
        {{ card }}
        {% endfor %}

        <button type="button" class="btn-cyan" id="preset-add-open-impersonate" hx-get="/fragment/prompt-presets/new?type=impersonate" hx-target="#edit-dialog-body" hx-swap="innerHTML">Add Impersonate Prompt Preset</button>
    </div>

    <div class="preset-section">
        <h2>Options Prompts</h2>
        <p class="preset-section-desc">These prompts guide the options LLM that generates the Options to pick from. Making one a Mode default sets the starting preset for new Games and Mode switches; a Game that chose its own Options preset keeps it.</p>
        {% for card in options_cards %}
        {{ card }}
        {% endfor %}

        <button type="button" class="btn-cyan" id="preset-add-open-options" hx-get="/fragment/prompt-presets/new?type=options" hx-target="#edit-dialog-body" hx-swap="innerHTML">Add Options Prompt Preset</button>
    </div>
"##,
    ext = "html"
)]
pub struct PromptPresetsTemplate {
    system_cards: Vec<SafeHtml>,
    quantifier_cards: Vec<SafeHtml>,
    objective_check_cards: Vec<SafeHtml>,
    impersonate_cards: Vec<SafeHtml>,
    options_cards: Vec<SafeHtml>,
}

impl PromptPresetsTemplate {
    /// Renders the cards before the panel, so a card that fails to render fails the panel.
    pub fn new(
        libraries: &PresetLibraries,
        settings: &AppSettings,
        active_game_presets: Option<&PresetSelection>,
    ) -> Result<Self, askama::Error> {
        let cards = |presets: &[PromptPreset]| {
            presets
                .iter()
                .map(|preset| preset_card_view(preset, settings, active_game_presets))
                .collect::<Result<Vec<_>, _>>()
        };
        Ok(Self {
            system_cards: cards(&libraries.system)?,
            quantifier_cards: cards(&libraries.quantifier)?,
            objective_check_cards: cards(&libraries.objective_check)?,
            impersonate_cards: cards(&libraries.impersonate)?,
            options_cards: cards(&libraries.options)?,
        })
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
            PresetType::ObjectiveCheck => "Objective Check Prompt",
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
