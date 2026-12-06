//! [DOC: docs/diataxis/reference/frontend/dashboard.md]
//!
//! The Game settings form: one dialog for New Game and for the Game settings of a Game.

use askama::Template;

use crate::adapters::driving::http::view_models::SelectOptionView;
use crate::domain::model::game::{GameSettings, GameSettingsDefaults};
use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::settings::NarratorMode;
use crate::domain::model::world::WorldCard;

/// One option of a preset select. `modes` names the Narrator Modes that show the option,
/// and the dialog script hides the option under any other Narrator Mode.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PresetOptionView {
    pub value: String,
    pub label: String,
    pub selected: bool,
    pub modes: String,
    pub hidden: bool,
}

impl PresetOptionView {
    /// The options of a System, Quantifier or Impersonate select. Every preset is listed,
    /// and a preset that `mode` does not allow is hidden. The selected preset shows under
    /// `mode` as well, so the form never drops the Game's own choice. A selected id that
    /// no preset has comes first, as "(missing) {id}".
    pub fn mode_tagged(
        presets: &[PromptPreset],
        mode: NarratorMode,
        selected_id: &str,
    ) -> Vec<Self> {
        let mut options: Vec<Self> = presets
            .iter()
            .map(|preset| {
                let selected = preset.id == selected_id;
                let shows = |each: NarratorMode| preset.allows(each) || (selected && each == mode);
                Self {
                    value: preset.id.clone(),
                    label: preset.name.clone(),
                    selected,
                    modes: Self::modes_text(shows),
                    hidden: !shows(mode),
                }
            })
            .collect();
        if !options.iter().any(|option| option.selected) {
            options.insert(
                0,
                Self::missing(selected_id, Self::modes_text(|each| each == mode)),
            );
        }
        options
    }

    /// The options of the Options select, which no Narrator Mode limits.
    pub fn every_mode(presets: &[PromptPreset], selected_id: &str) -> Vec<Self> {
        let mut options: Vec<Self> = presets
            .iter()
            .map(|preset| Self {
                value: preset.id.clone(),
                label: preset.name.clone(),
                selected: preset.id == selected_id,
                modes: String::new(),
                hidden: false,
            })
            .collect();
        if !options.iter().any(|option| option.selected) {
            options.insert(0, Self::missing(selected_id, String::new()));
        }
        options
    }

    fn missing(selected_id: &str, modes: String) -> Self {
        Self {
            value: selected_id.to_string(),
            label: format!("(missing) {selected_id}"),
            selected: true,
            modes,
            hidden: false,
        }
    }

    fn modes_text(shows: impl Fn(NarratorMode) -> bool) -> String {
        NarratorMode::ALL
            .into_iter()
            .filter(|mode| shows(*mode))
            .map(|mode| mode.as_str())
            .collect::<Vec<_>>()
            .join(" ")
    }
}

#[derive(Debug, Clone)]
pub struct PresetLibraries {
    pub system: Vec<PromptPreset>,
    pub quantifier: Vec<PromptPreset>,
    pub impersonate: Vec<PromptPreset>,
    pub options: Vec<PromptPreset>,
}

struct GameSettingsFieldsView {
    mode_options: Vec<SelectOptionView>,
    perspective: String,
    tense: String,
    options_always_on: bool,
    system_options: Vec<PresetOptionView>,
    quantifier_options: Vec<PresetOptionView>,
    impersonate_options: Vec<PresetOptionView>,
    options_options: Vec<PresetOptionView>,
}

impl GameSettingsFieldsView {
    fn new(settings: &GameSettings, libraries: &PresetLibraries) -> Self {
        let mode = settings.narrator_mode;
        let presets = &settings.presets;
        Self {
            mode_options: SelectOptionView::narrator_modes(mode),
            perspective: settings.narrative_perspective.as_str().to_string(),
            tense: settings.narrative_tense.as_str().to_string(),
            options_always_on: settings.options_always_on,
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
            impersonate_options: PresetOptionView::mode_tagged(
                &libraries.impersonate,
                mode,
                &presets.impersonate_id,
            ),
            options_options: PresetOptionView::every_mode(&libraries.options, &presets.options_id),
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

    /// The field names and values of a set of Game settings, as the form posts them.
    /// The dialog script writes them into the fields when the World changes.
    fn settings_json(settings: &GameSettings) -> String {
        serde_json::json!({
            "narrator_mode": settings.narrator_mode.as_str(),
            "narrative_perspective": settings.narrative_perspective.as_str(),
            "narrative_tense": settings.narrative_tense.as_str(),
            "options_always_on": settings.options_always_on,
            "system_preset_id": settings.presets.system_id,
            "quantifier_preset_id": settings.presets.quantifier_id,
            "impersonate_preset_id": settings.presets.impersonate_id,
            "options_preset_id": settings.presets.options_id,
        })
        .to_string()
    }
}

pub struct PersonaChoiceView {
    pub key: String,
    pub name: String,
    pub description: String,
}

/// The fields that differ between New Game and the Game settings of a Game.
pub enum GameSettingsFormKind {
    /// The New Game form: the player chooses the World and the Persona.
    New {
        worlds: Vec<WorldChoiceView>,
        personas: Vec<PersonaChoiceView>,
    },
    /// The Game settings of a Game: its World and Persona show as text.
    Edit {
        game_id: u64,
        world_name: String,
        persona_name: String,
        /// An Autoplay run holds the Game, so the Save is disabled.
        held: bool,
    },
}

#[derive(Template)]
#[template(
    source = r##"
{% macro preset_options(options) %}{% for opt in options %}<option value="{{ opt.value }}" data-modes="{{ opt.modes }}"{% if opt.selected %} selected{% endif %}{% if opt.hidden %} hidden{% endif %}>{{ opt.label }}</option>{% endfor %}{% endmacro %}
<div class="game-settings-form" data-dialog-form>
    {% match kind %}
    {% when GameSettingsFormKind::New with { worlds, personas } %}
    <h2 id="edit-dialog-title">New Game</h2>
    <form hx-post="/games" hx-swap="none" data-mode-defaults="{{ mode_defaults_json }}">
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
            {% if let Some(first) = worlds.first() %}<p class="game-settings-description" id="game-settings-world-description">{{ first.description }}</p>{% endif %}
        </div>
        <div class="form-group">
            {% if personas.is_empty() %}
            <div class="games-empty">No personas available. Create a persona first.</div>
            {% else %}
            <label for="game-settings-persona">Persona</label>
            <select id="game-settings-persona" name="persona_key" required aria-describedby="game-settings-persona-description">
                {% for persona in personas %}
                <option value="{{ persona.key }}" data-description="{{ persona.description }}">{{ persona.name }}</option>
                {% endfor %}
            </select>
            {% if let Some(first) = personas.first() %}<p class="game-settings-description" id="game-settings-persona-description">{{ first.description }}</p>{% endif %}
            {% endif %}
        </div>
    {% when GameSettingsFormKind::Edit with { game_id, world_name, persona_name, .. } %}
    <h2 id="edit-dialog-title">Game settings</h2>
    <form hx-post="/games/{{ game_id }}/settings" hx-swap="none" data-mode-defaults="{{ mode_defaults_json }}">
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
            <select id="game-settings-mode" name="narrator_mode">
                {% for opt in fields.mode_options %}<option value="{{ opt.value }}"{% if opt.selected %} selected{% endif %}>{{ opt.label }}</option>{% endfor %}
            </select>
        </div>
        <div class="game-settings-pair">
            <div class="form-group">
                <label for="game-settings-perspective">Perspective</label>
                <select id="game-settings-perspective" name="narrative_perspective">
                    <option value="second"{% if fields.perspective == "second" %} selected{% endif %}>Second person</option>
                    <option value="third"{% if fields.perspective == "third" %} selected{% endif %}>Third person</option>
                </select>
            </div>
            <div class="form-group">
                <label for="game-settings-tense">Tense</label>
                <select id="game-settings-tense" name="narrative_tense">
                    <option value="past"{% if fields.tense == "past" %} selected{% endif %}>Past</option>
                    <option value="present"{% if fields.tense == "present" %} selected{% endif %}>Present</option>
                </select>
            </div>
        </div>
        <div class="game-settings-check">
            <label class="checkbox-label"><input type="checkbox" id="game-settings-options-always-on" name="options_always_on" value="true"{% if fields.options_always_on %} checked{% endif %}> Generate options after each narration</label>
        </div>
        <details class="game-settings-advanced">
            <summary>Advanced: prompt presets</summary>
            <div class="game-settings-pair">
                <div class="form-group">
                    <label for="game-settings-system">System</label>
                    <select id="game-settings-system" name="system_preset_id">{{ preset_options(fields.system_options) }}</select>
                </div>
                <div class="form-group">
                    <label for="game-settings-quantifier">Quantifier</label>
                    <select id="game-settings-quantifier" name="quantifier_preset_id">{{ preset_options(fields.quantifier_options) }}</select>
                </div>
                <div class="form-group">
                    <label for="game-settings-impersonate">Impersonate</label>
                    <select id="game-settings-impersonate" name="impersonate_preset_id">{{ preset_options(fields.impersonate_options) }}</select>
                </div>
                <div class="form-group">
                    <label for="game-settings-options">Options</label>
                    <select id="game-settings-options" name="options_preset_id">{{ preset_options(fields.options_options) }}</select>
                </div>
            </div>
        </details>
        <div class="inline-error-slot" data-error-slot="game-settings" hidden></div>
        {% match kind %}
        {% when GameSettingsFormKind::New with { personas, .. } %}
        <div class="form-actions">
            <button type="submit" class="btn-primary"{% if personas.is_empty() %} disabled{% endif %}>Start New Game</button>
            <button type="button" class="btn-cyan" data-close-dialog>Cancel</button>
        </div>
        {% when GameSettingsFormKind::Edit with { held, .. } %}
        {% if held %}<p class="game-settings-held" id="game-settings-held">An Autoplay run is playing this Game. Stop it to save.</p>{% endif %}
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
    display_name: String,
    fields: GameSettingsFieldsView,
    mode_defaults_json: String,
}

impl GameSettingsFormTemplate {
    /// `display_name` is empty in a New Game form. `settings` fill the fields.
    pub fn new(
        kind: GameSettingsFormKind,
        display_name: String,
        settings: &GameSettings,
        libraries: &PresetLibraries,
        defaults: &GameSettingsDefaults,
    ) -> Self {
        Self {
            kind,
            display_name,
            fields: GameSettingsFieldsView::new(settings, libraries),
            mode_defaults_json: Self::mode_defaults_json(defaults),
        }
    }

    fn mode_defaults_json(defaults: &GameSettingsDefaults) -> String {
        let modes: serde_json::Map<String, serde_json::Value> = NarratorMode::ALL
            .into_iter()
            .map(|mode| {
                let bundle = defaults.mode_presets(mode);
                let values = serde_json::json!({
                    "narrative_perspective": mode.default_perspective().as_str(),
                    "system_preset_id": bundle.system_prompt_preset_id,
                    "quantifier_preset_id": bundle.quantifier_prompt_preset_id,
                    "impersonate_preset_id": bundle.impersonate_prompt_preset_id,
                });
                (mode.as_str().to_string(), values)
            })
            .collect();
        serde_json::Value::Object(modes).to_string()
    }
}

/// The New Game body when no World exists: there is nothing to start a Game from.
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
