//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use std::collections::BTreeMap;

use askama::Template;

use crate::adapters::driving::http::games::forms::{GameSettingsFields, ModeDefaultFields};
use crate::adapters::driving::http::view_models::{PresetLibraries, SelectOptionView};
use crate::domain::model::game::{GameSettings, GameSettingsDefaults};
use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::settings::NarratorMode;
use crate::domain::model::world::WorldCard;

/// `modes` is space-separated allowed Narrator Modes for the dialog script (`data-modes`).
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PresetOptionView {
    pub value: String,
    pub label: String,
    pub selected: bool,
    pub modes: String,
    pub hidden: bool,
}

impl PresetOptionView {
    /// Keep a disallowed preset visible when selected so the form preserves the Game's stored choice.
    pub fn mode_tagged(
        presets: &[PromptPreset],
        mode: NarratorMode,
        selected_id: &str,
    ) -> Vec<Self> {
        let options = presets
            .iter()
            .map(|preset| {
                let selected = preset.id == selected_id;
                Self {
                    value: preset.id.clone(),
                    label: preset.name.clone(),
                    selected,
                    modes: Self::modes_text(|each| preset.allows(each)),
                    hidden: !selected && !preset.allows(mode),
                }
            })
            .collect();
        Self::with_missing_first(options, selected_id, mode.as_str())
    }

    /// Prevents `<select>` from submitting an empty or wrong preset when `selected_id` is missing.
    fn with_missing_first(mut options: Vec<Self>, selected_id: &str, modes: &str) -> Vec<Self> {
        if !options.iter().any(|option| option.selected) {
            options.insert(
                0,
                Self {
                    value: selected_id.to_string(),
                    label: format!("(missing) {selected_id}"),
                    selected: true,
                    modes: modes.to_string(),
                    hidden: false,
                },
            );
        }
        options
    }

    fn modes_text(allows: impl Fn(NarratorMode) -> bool) -> String {
        NarratorMode::ALL
            .into_iter()
            .filter(|mode| allows(*mode))
            .map(|mode| mode.as_str())
            .collect::<Vec<_>>()
            .join(" ")
    }
}

struct GameSettingsFieldsView {
    mode_options: Vec<SelectOptionView>,
    mode_description: String,
    perspective_options: Vec<SelectOptionView>,
    tense_options: Vec<SelectOptionView>,
    options_always_on: bool,
    authors_note: String,
    system_options: Vec<PresetOptionView>,
    quantifier_options: Vec<PresetOptionView>,
    objective_check_options: Vec<PresetOptionView>,
    impersonate_options: Vec<PresetOptionView>,
    options_options: Vec<PresetOptionView>,
}

impl GameSettingsFieldsView {
    fn new(settings: &GameSettings, libraries: &PresetLibraries) -> Self {
        let mode = settings.narrator_mode;
        let presets = &settings.presets;
        Self {
            mode_options: SelectOptionView::narrator_modes(mode),
            mode_description: mode.description().to_string(),
            perspective_options: SelectOptionView::perspectives(settings.narrative_perspective),
            tense_options: SelectOptionView::tenses(settings.narrative_tense),
            options_always_on: settings.options_always_on,
            authors_note: settings.authors_note.clone(),
            system_options: PresetOptionView::mode_tagged(
                &libraries.system,
                mode,
                &presets.system_id,
            ),
            quantifier_options: PresetOptionView::mode_tagged(
                &libraries.quantifier,
                mode,
                &presets.quantifier_id,
            ),
            objective_check_options: PresetOptionView::mode_tagged(
                &libraries.objective_check,
                mode,
                &presets.objective_check_id,
            ),
            impersonate_options: PresetOptionView::mode_tagged(
                &libraries.impersonate,
                mode,
                &presets.impersonate_id,
            ),
            options_options: PresetOptionView::mode_tagged(
                &libraries.options,
                mode,
                &presets.options_id,
            ),
        }
    }
}

pub struct WorldChoiceView {
    pub key: String,
    pub name: String,
    pub description: String,
    pub settings_json: String,
}

impl WorldChoiceView {
    pub fn new(world: &WorldCard, defaults: &GameSettingsDefaults) -> Self {
        Self {
            key: world.key.clone(),
            name: world.name.clone(),
            description: world.description.clone(),
            settings_json: Self::settings_json(&defaults.of_world(world)),
        }
    }

    /// The dialog script writes these fields into the form when the World changes.
    fn settings_json(settings: &GameSettings) -> String {
        serde_json::to_string(&GameSettingsFields::from(settings)).unwrap_or_default()
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PersonaChoiceView {
    pub key: String,
    pub world_key: Option<String>,
    pub name: String,
    pub description: String,
}

struct PersonaOptionView {
    key: String,
    world_key: String,
    name: String,
    description: String,
    hidden: bool,
    selected: bool,
}

pub struct PersonaPickerView {
    world_options: Vec<PersonaOptionView>,
    world_group_hidden: bool,
    free_options: Vec<PersonaOptionView>,
    first_description: String,
    has_visible: bool,
    has_any: bool,
}

impl PersonaPickerView {
    pub fn from_choices(personas: &[PersonaChoiceView], first_world_key: &str) -> Self {
        let mut matching_world = Vec::new();
        let mut other_world = Vec::new();
        let mut free_options = Vec::new();
        for persona in personas {
            let option = PersonaOptionView {
                key: persona.key.clone(),
                world_key: persona.world_key.clone().unwrap_or_default(),
                name: persona.name.clone(),
                description: persona.description.clone(),
                hidden: persona
                    .world_key
                    .as_deref()
                    .is_some_and(|key| key != first_world_key),
                selected: false,
            };
            match persona.world_key.as_deref() {
                Some(key) if key == first_world_key => matching_world.push(option),
                Some(_) => other_world.push(option),
                None => free_options.push(option),
            }
        }
        matching_world.extend(other_world);
        let world_options = matching_world;
        let world_group_hidden = !world_options.iter().any(|opt| !opt.hidden);
        let mut picker = Self {
            world_options,
            world_group_hidden,
            free_options,
            first_description: String::new(),
            has_visible: false,
            has_any: !personas.is_empty(),
        };
        if let Some(first) = picker
            .world_options
            .iter_mut()
            .chain(&mut picker.free_options)
            .find(|opt| !opt.hidden)
        {
            first.selected = true;
            picker.first_description = first.description.clone();
            picker.has_visible = true;
        }
        picker
    }
}

pub enum GameSettingsFormKind {
    /// The New Game form: the player chooses the World and the Persona.
    New {
        worlds: Vec<WorldChoiceView>,
        first_world_description: String,
        persona_picker: PersonaPickerView,
    },
    /// The Game settings of a Game: its World and Persona show as text.
    Edit {
        game_id: u64,
        display_name: String,
        world_name: String,
        persona_name: String,
        held: bool,
    },
}

#[derive(Template)]
#[template(
    source = r##"
{% macro select_options(options) %}{% for opt in options %}<option value="{{ opt.value }}"{% if let Some(description) = opt.description %} data-description="{{ description }}"{% endif %}{% if opt.selected %} selected{% endif %}>{{ opt.label }}</option>{% endfor %}{% endmacro %}
{% macro preset_options(options) %}{% for opt in options %}<option value="{{ opt.value }}" data-modes="{{ opt.modes }}"{% if opt.selected %} selected{% endif %}{% if opt.hidden %} hidden{% endif %}>{{ opt.label }}</option>{% endfor %}{% endmacro %}
<div class="game-settings-form" data-dialog-form>
    {% match kind %}
    {% when GameSettingsFormKind::New with { worlds, first_world_description, persona_picker } %}
    <h2 id="edit-dialog-title">New Game</h2>
    <form hx-post="/games" hx-swap="none" data-shows-game-tab data-mode-defaults="{{ mode_defaults_json }}">
        <div class="form-group">
            <label for="game-settings-name">Display name</label>
            <input type="text" id="game-settings-name" name="display_name" maxlength="120" placeholder="Leave empty for a generated name" aria-describedby="game-settings-name-hint">
            <p class="game-settings-hint" id="game-settings-name-hint">Empty gives a name made of the World and today's date.</p>
        </div>
        <div class="form-group">
            <label for="game-settings-world">World</label>
            <select id="game-settings-world" name="world_key" required aria-describedby="game-settings-world-description">
                {% for world in worlds %}
                <option value="{{ world.key }}" data-description="{{ world.description }}" data-settings="{{ world.settings_json }}">{{ world.name }}</option>
                {% endfor %}
            </select>
            <p class="game-settings-description" id="game-settings-world-description">{{ first_world_description }}</p>
        </div>
        <div class="form-group">
            {% if !persona_picker.has_any %}
            <div class="games-empty">No personas available. Create a persona first.</div>
            {% else %}
            <div class="game-settings-persona-empty games-empty"{% if persona_picker.has_visible %} hidden{% endif %}>No personas available. Create a persona first.</div>
            <div class="game-settings-persona-picker"{% if !persona_picker.has_visible %} hidden{% endif %}>
                <label for="game-settings-persona">Persona</label>
                <select id="game-settings-persona" name="persona_key" required aria-describedby="game-settings-persona-description"{% if !persona_picker.has_visible %} disabled{% endif %}>
                    {% if !persona_picker.world_options.is_empty() %}
                    <optgroup label="World Personas"{% if persona_picker.world_group_hidden %} hidden{% endif %}>
                        {% for persona in persona_picker.world_options %}
                        <option value="{{ persona.key }}" data-world="{{ persona.world_key }}" data-description="{{ persona.description }}"{% if persona.selected %} selected{% endif %}{% if persona.hidden %} hidden{% endif %}>{{ persona.name }}</option>
                        {% endfor %}
                    </optgroup>
                    {% endif %}
                    {% if !persona_picker.free_options.is_empty() %}
                    <optgroup label="Free Personas">
                        {% for persona in persona_picker.free_options %}
                        <option value="{{ persona.key }}" data-world="" data-description="{{ persona.description }}"{% if persona.selected %} selected{% endif %}>{{ persona.name }}</option>
                        {% endfor %}
                    </optgroup>
                    {% endif %}
                </select>
                <p class="game-settings-description" id="game-settings-persona-description">{{ persona_picker.first_description }}</p>
            </div>
            {% endif %}
        </div>
    {% when GameSettingsFormKind::Edit with { game_id, display_name, world_name, persona_name, .. } %}
    <h2 id="edit-dialog-title">Game settings</h2>
    <form hx-post="/games/{{ game_id }}/settings" hx-swap="none" data-game-id="{{ game_id }}" data-saved-flag="game-row-saved-{{ game_id }}" data-mode-defaults="{{ mode_defaults_json }}">
        <div class="form-group">
            <label for="game-settings-name">Display name</label>
            <input type="text" id="game-settings-name" name="display_name" value="{{ display_name }}" maxlength="120" required>
        </div>
        <div class="game-settings-pair">
            <div class="form-group">
                <span class="game-settings-label">World</span>
                <span class="game-settings-fixed">{{ world_name }}</span>
            </div>
            <div class="form-group">
                <span class="game-settings-label">Persona</span>
                <span class="game-settings-fixed">{{ persona_name }}</span>
            </div>
        </div>
        <p class="game-settings-hint game-settings-fixed-hint">The World and the Persona are fixed once the Game exists.</p>
    {% endmatch %}
        <div class="form-group">
            <label for="game-settings-mode">Narrator Mode</label>
            <select id="game-settings-mode" name="narrator_mode" aria-describedby="game-settings-mode-description game-settings-mode-hint">
                {{ select_options(fields.mode_options) }}
            </select>
            <p class="game-settings-description" id="game-settings-mode-description">{{ fields.mode_description }}</p>
            <p class="game-settings-hint" id="game-settings-mode-hint">Changing the Mode also sets the Perspective and the prompt presets to that Mode's defaults.</p>
        </div>
        <div class="game-settings-pair">
            <div class="form-group">
                <label for="game-settings-perspective">Perspective</label>
                <select id="game-settings-perspective" name="narrative_perspective">
                    {{ select_options(fields.perspective_options) }}
                </select>
            </div>
            <div class="form-group">
                <label for="game-settings-tense">Tense</label>
                <select id="game-settings-tense" name="narrative_tense">
                    {{ select_options(fields.tense_options) }}
                </select>
            </div>
        </div>
        <div class="game-settings-check">
            <label class="checkbox-label"><input type="checkbox" id="game-settings-options-always-on" name="options_always_on" value="true"{% if fields.options_always_on %} checked{% endif %}> Generate options after each narration</label>
        </div>
        <div class="form-group">
            <label for="game-settings-authors-note">Author's Note</label>
            <textarea id="game-settings-authors-note" name="authors_note" rows="4" aria-describedby="game-settings-authors-note-hint">
{{ fields.authors_note }}</textarea>
            <p class="game-settings-hint" id="game-settings-authors-note-hint">The narrator and the Options read this text near the end of every prompt, until you change it.</p>
        </div>
        <details class="game-settings-advanced">
            <summary>Advanced: prompt presets</summary>
            <div class="game-settings-pair">
                <div class="form-group">
                    <label for="game-settings-system">System</label>
                    <select id="game-settings-system" name="system_preset_id" data-mode-tagged>{{ preset_options(fields.system_options) }}</select>
                </div>
                <div class="form-group">
                    <label for="game-settings-quantifier">Quantifier</label>
                    <select id="game-settings-quantifier" name="quantifier_preset_id" data-mode-tagged>{{ preset_options(fields.quantifier_options) }}</select>
                </div>
                <div class="form-group">
                    <label for="game-settings-objective-check">Objective check</label>
                    <select id="game-settings-objective-check" name="objective_check_preset_id" data-mode-tagged>{{ preset_options(fields.objective_check_options) }}</select>
                </div>
                <div class="form-group">
                    <label for="game-settings-impersonate">Impersonate</label>
                    <select id="game-settings-impersonate" name="impersonate_preset_id" data-mode-tagged>{{ preset_options(fields.impersonate_options) }}</select>
                </div>
                <div class="form-group">
                    <label for="game-settings-options">Options</label>
                    <select id="game-settings-options" name="options_preset_id" data-mode-tagged>{{ preset_options(fields.options_options) }}</select>
                </div>
            </div>
        </details>
        <div class="inline-error-slot" data-error-slot="game-settings" hidden></div>
        {% match kind %}
        {% when GameSettingsFormKind::New with { persona_picker, .. } %}
        <div class="form-actions">
            <button type="submit" class="btn-primary"{% if !persona_picker.has_visible %} disabled{% endif %}>Start New Game</button>
            <button type="button" class="btn-cyan" data-close-dialog>Cancel</button>
        </div>
        {% when GameSettingsFormKind::Edit with { held, .. } %}
        {# The dialog is outside every part, so a load cannot re-render it: the line stays in the
           markup for the script that shows it again when a run starts while the dialog is open. #}
        <p class="game-settings-held" id="game-settings-held"{% if !held %} hidden{% endif %}>A generation or an Autoplay run holds this Game. Stop it to save.</p>
        <div class="form-actions">
            <button type="submit" class="btn-primary"{% if held %} disabled aria-describedby="game-settings-held"{% endif %}>Save</button>
            <button type="button" class="btn-cyan" data-close-dialog>Cancel</button>
        </div>
        {% endmatch %}
    </form>
</div>
"##,
    ext = "html"
)]
pub struct GameSettingsFormTemplate {
    kind: GameSettingsFormKind,
    fields: GameSettingsFieldsView,
    mode_defaults_json: String,
}

impl GameSettingsFormTemplate {
    pub fn new(
        kind: GameSettingsFormKind,
        settings: &GameSettings,
        libraries: &PresetLibraries,
        defaults: &GameSettingsDefaults,
    ) -> Self {
        Self {
            kind,
            fields: GameSettingsFieldsView::new(settings, libraries),
            mode_defaults_json: Self::mode_defaults_json(defaults),
        }
    }

    fn mode_defaults_json(defaults: &GameSettingsDefaults) -> String {
        let modes: BTreeMap<&str, ModeDefaultFields> = NarratorMode::ALL
            .into_iter()
            .map(|mode| (mode.as_str(), ModeDefaultFields::of(mode, defaults)))
            .collect();
        serde_json::to_string(&modes).unwrap_or_default()
    }
}

#[derive(Template)]
#[template(
    source = r##"
<div class="game-settings-form" data-dialog-form>
    <h2 id="edit-dialog-title">New Game</h2>
    <div class="games-empty">No worlds available. Create a world first.</div>
    <div class="form-actions">
        <button type="button" class="btn-cyan" data-close-dialog>Close</button>
    </div>
</div>
"##,
    ext = "html"
)]
pub struct NoWorldTemplate;
