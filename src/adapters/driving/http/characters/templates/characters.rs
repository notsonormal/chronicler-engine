//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;

use crate::adapters::driving::http::builders::forms::{CardPortraitSlotView, dialog_form_actions};
use crate::adapters::driving::http::utils::data_files::SeedImage;
use crate::adapters::driving::http::view_models::SafeHtml;
use crate::application::character_catalogue::{CharacterDeleteImpact, CharacterFormContext};
use crate::domain::model::character::{CharacterCard, CharacterSheet};

#[derive(Debug, Clone)]
pub struct RelationshipRowView {
    pub with_key: String,
    pub static_text: String,
    pub missing: bool,
}

#[derive(Template)]
#[template(
    source = r##"
<div class="editor-form-container world-form-container" data-dialog-form>
    <h2 id="edit-dialog-title">{% if is_edit %}Edit {{ sheet.name }}{% else %}New Character in {{ world_name }}{% endif %}</h2>
    <p class="editor-dialog-sub muted">{% if is_edit %}Key: <code>{{ key }}</code> · World: {{ world_name }}{% else %}World: {{ world_name }}{% endif %}</p>

    <form hx-post="{{ form_action }}" hx-swap="none" enctype="application/x-www-form-urlencoded" novalidate data-card-editor-form>
        <div class="editor-tabs" role="tablist" aria-label="Character sections">
            <button type="button" class="editor-subtab" id="char-tab-btn-card" role="tab" aria-selected="true" aria-controls="char-tab-card" data-dialog-tab="card">Card</button>
            <button type="button" class="editor-subtab" id="char-tab-btn-rel" role="tab" aria-selected="false" aria-controls="char-tab-rel" data-dialog-tab="rel">Relationships &amp; Inventory</button>
            <button type="button" class="editor-subtab" id="char-tab-btn-portrait" role="tab" aria-selected="false" aria-controls="char-tab-portrait" data-dialog-tab="portrait">Portrait</button>
            <button type="button" class="editor-subtab" id="char-tab-btn-triggers" role="tab" aria-selected="false" aria-controls="char-tab-triggers" data-dialog-tab="triggers">Triggers{% if !triggers.is_empty() %} ({{ triggers.len() }}){% endif %}</button>
        </div>

        <div class="editor-tabpanel" id="char-tab-card" role="tabpanel" aria-labelledby="char-tab-btn-card" data-dialog-tabpanel="card">
            <div class="field-row">
                <label for="character-name">Name
                    <input id="character-name" type="text" name="name" value="{{ sheet.name }}" {% if !is_edit %}data-autokey-src="character-key"{% endif %} required />
                </label>
                <label for="character-key">Key{% if is_edit %} (read-only){% endif %}
                    <input id="character-key" type="text" name="id" value="{{ key }}" {% if is_edit %}readonly{% else %}data-autokey{% endif %} maxlength="64" required aria-describedby="character-key-hint" />
                </label>
            </div>
            <p class="form-field-hint" id="character-key-hint">Lowercase letters, digits, underscores, starting with a letter. Cannot change after create.</p>
            <label for="character-description">Description
                <textarea id="character-description" name="description" rows="4">{{ sheet.description }}</textarea>
            </label>
            <label for="character-personality">Personality
                <textarea id="character-personality" name="personality" rows="3">{{ sheet.personality }}</textarea>
            </label>
            <label for="character-scenario">Scenario
                <textarea id="character-scenario" name="scenario" rows="3">{{ sheet.scenario }}</textarea>
            </label>
            <label for="character-example-dialogue">Example dialogue
                <textarea id="character-example-dialogue" name="example_dialogue" rows="3">{{ sheet.example_dialogue }}</textarea>
            </label>
            <label for="character-secrets">Secrets
                <textarea id="character-secrets" name="secrets" rows="3">{{ sheet.secrets }}</textarea>
            </label>
        </div>

        <div class="editor-tabpanel" id="char-tab-rel" role="tabpanel" aria-labelledby="char-tab-btn-rel" data-dialog-tabpanel="rel" hidden>
            <div class="rel-section" data-rel-editor>
                <div class="rel-section-head">
                    <h3>Relationships</h3>
                    <button type="button" class="btn-cyan" data-rel-add>Add relationship</button>
                </div>
                <input type="hidden" name="relationships_json" value="{{ relationships_json }}" data-rel-json />
                <template data-rel-row-template>
                    <div class="rel-row" data-rel-row>
                        <select data-rel-with aria-label="Related Character">
                            <option value="">Choose Character…</option>
                            {% for other in other_characters %}
                            <option value="{{ other.0 }}">{{ other.1 }}</option>
                            {% endfor %}
                        </select>
                        <textarea rows="2" data-rel-text aria-label="Relationship description" placeholder="How they treat or know this Character"></textarea>
                        <button type="button" class="btn-danger" data-rel-remove>Remove</button>
                    </div>
                </template>
                <div class="rel-rows" data-rel-rows>
                    {% for row in relationships %}
                    <div class="rel-row{% if row.missing %} is-flagged{% endif %}" data-rel-row>
                        {% if row.missing %}
                        <span class="row-flag"><svg class="icon" aria-hidden="true"><use href="#i-triangle-alert"/></svg> Character <code>{{ row.with_key }}</code> is not in this World</span>
                        {% endif %}
                        <select data-rel-with aria-label="Related Character">
                            <option value="">Choose Character…</option>
                            {% if row.missing %}
                            <option value="{{ row.with_key }}" selected>{{ row.with_key }} (missing Character)</option>
                            {% endif %}
                            {% for other in other_characters %}
                            <option value="{{ other.0 }}"{% if other.0 == row.with_key %} selected{% endif %}>{{ other.1 }}</option>
                            {% endfor %}
                        </select>
                        <textarea rows="2" data-rel-text aria-label="Relationship description" placeholder="How they treat or know this Character">{{ row.static_text }}</textarea>
                        <button type="button" class="btn-danger" data-rel-remove>Remove</button>
                    </div>
                    {% endfor %}
                </div>
                <p class="muted rel-empty-hint" data-rel-empty{% if !relationships.is_empty() %} hidden{% endif %}>No relationships yet. Click Add relationship to add one.</p>
            </div>
            <label for="character-inventory">Inventory (one item per line)
                <textarea id="character-inventory" name="inventory" rows="5">{{ inventory_text }}</textarea>
            </label>
            <p class="form-field-hint">Blank lines are dropped when saved.</p>
        </div>

        <div class="editor-tabpanel" id="char-tab-portrait" role="tabpanel" aria-labelledby="char-tab-btn-portrait" data-dialog-tabpanel="portrait" hidden>
            <p class="form-field-hint">The play portrait strip shows the headshot if set, otherwise the profile picture.</p>
            {% for slot in portrait_slots %}
            <section class="slot" data-slot="{{ slot.field_name }}">
                <input type="hidden" name="{{ slot.field_name }}" value="{{ slot.stored_path }}" data-slot-input />
                <div class="slot-head">
                    <strong>{{ slot.label }}</strong>
                    <div class="slot-actions">
                        <button type="button" class="btn-cyan" data-slot-pick aria-expanded="false">Pick existing…</button>
                        <button type="button" class="btn-danger" data-slot-clear aria-disabled="{% if slot.stored_path.is_empty() %}true{% else %}false{% endif %}">Remove</button>
                    </div>
                </div>
                <div class="slot-preview" data-slot-preview>
                    <img src="{{ slot.preview_url }}" alt="" data-slot-img{% if slot.stored_path.is_empty() %} hidden{% endif %} />
                    <span class="slot-empty muted" data-slot-empty{% if !slot.stored_path.is_empty() %} hidden{% endif %}>No image chosen</span>
                    <code class="slot-path" data-slot-path>{{ slot.stored_path }}</code>
                </div>
                <div class="slot-picker-grid" data-slot-grid hidden>
                    {% if seed_images.is_empty() %}
                    <p class="muted">No seed images found.</p>
                    {% else %}
                    {% for img in seed_images %}
                    <button type="button" class="pick{% if slot.stored_path == img.path %} is-picked{% endif %}" data-slot-choose data-path="{{ img.path }}" data-src="{{ img.url }}">
                        <img src="{{ img.url }}" alt="" loading="lazy" />
                        <span>{{ img.label }}</span>
                    </button>
                    {% endfor %}
                    {% endif %}
                </div>
            </section>
            {% endfor %}
        </div>

        <div class="editor-tabpanel" id="char-tab-triggers" role="tabpanel" aria-labelledby="char-tab-btn-triggers" data-dialog-tabpanel="triggers" hidden>
            {% if !is_edit %}
            <p class="muted">Save this Character first. World Triggers naming her can then be edited in the World's Triggers group.</p>
            {% else if triggers.is_empty() %}
            <p class="muted">No Triggers name this Character. Edit them in the World's Triggers group.</p>
            {% else %}
            <ul class="editor-trigger-list">
                {% for trigger_name in triggers %}
                <li><span class="editor-trigger-name">{{ trigger_name }}</span></li>
                {% endfor %}
            </ul>
            <p class="muted">Edit them in the World's Triggers group.</p>
            {% endif %}
        </div>

        <div class="inline-error-slot" data-error-slot="character-form" hidden></div>
        {{ form_actions }}
    </form>
</div>
"##,
    ext = "html"
)]
pub struct CharacterFormTemplate {
    pub is_edit: bool,
    pub world_name: String,
    pub form_action: String,
    pub key: String,
    pub sheet: CharacterSheet,
    pub inventory_text: String,
    pub relationships_json: String,
    pub relationships: Vec<RelationshipRowView>,
    pub other_characters: Vec<(String, String)>,
    pub portrait_slots: [CardPortraitSlotView; 2],
    pub seed_images: Vec<SeedImage>,
    pub triggers: Vec<String>,
    pub form_actions: SafeHtml,
}

impl CharacterFormTemplate {
    pub fn from_context(ctx: CharacterFormContext, seed_images: Vec<SeedImage>) -> Self {
        let is_edit = ctx.character.is_some();
        let form_actions = dialog_form_actions(
            "btn-primary",
            if is_edit { "Save" } else { "Create Character" },
        );
        let default_card = CharacterCard::default();
        let card = ctx.character.as_ref().unwrap_or(&default_card);
        let form_action = match &ctx.character {
            Some(c) => format!("/worlds/{}/characters/{}", ctx.world_key, c.id),
            None => format!("/worlds/{}/characters", ctx.world_key),
        };
        let relationships = card
            .relationships
            .iter()
            .map(|rel| RelationshipRowView {
                with_key: rel.with.clone(),
                static_text: rel.static_text.clone(),
                missing: !ctx.other_characters.iter().any(|(id, _)| id == &rel.with),
            })
            .collect();
        let relationships_json =
            serde_json::to_string(&card.relationships).unwrap_or_else(|_| "[]".to_string());
        let portrait_slots = [
            CardPortraitSlotView::new(
                "headshot_image",
                "Headshot",
                card.sheet.headshot_image.as_deref(),
            ),
            CardPortraitSlotView::new(
                "profile_image",
                "Profile picture",
                card.sheet.profile_image.as_deref(),
            ),
        ];

        Self {
            is_edit,
            world_name: ctx.world_name,
            form_action,
            key: card.id.clone(),
            sheet: card.sheet.clone(),
            inventory_text: card.inventory.join("\n"),
            relationships_json,
            relationships,
            other_characters: ctx.other_characters,
            portrait_slots,
            seed_images,
            triggers: ctx.triggers,
            form_actions,
        }
    }
}

#[derive(Template)]
#[template(
    source = r##"
<div class="editor-form-container world-form-container confirm-delete" data-dialog-form>
    <h2 id="edit-dialog-title">Delete {{ character_name }}?</h2>
    <p class="muted">Key: <code>{{ character_key }}</code> · World: {{ world_name }}</p>
    <ul class="effects">
        {% if game_count == 0 %}
        <li>No Games in {{ world_name }} yet.</li>
        {% else if game_count == 1 %}
        <li><strong>1 Game</strong> in {{ world_name }} keeps playing without {{ character_name }}.</li>
        {% else %}
        <li><strong>{{ game_count }} Games</strong> in {{ world_name }} keep playing without {{ character_name }}.</li>
        {% endif %}
        {% if trigger_names.is_empty() && relationship_owners.is_empty() %}
        <li>Nothing else names this Character.</li>
        {% else %}
        {% if !trigger_names.is_empty() %}
        <li>These Triggers stay and will no longer fire: {% for t in trigger_names %}{% if !loop.first %}, {% endif %}<strong>{{ t }}</strong>{% endfor %}.</li>
        {% endif %}
        {% if !relationship_owners.is_empty() %}
        <li>These Characters' relationships keep a missing Character name: {% for owner in relationship_owners %}{% if !loop.first %}, {% endif %}<strong>{{ owner }}</strong>{% endfor %}.</li>
        {% endif %}
        {% endif %}
    </ul>
    <form hx-post="{{ delete_action }}" hx-swap="none" enctype="application/x-www-form-urlencoded">
        <input type="hidden" name="name" value="{{ character_name }}" />
        <div class="inline-error-slot" data-error-slot="character-delete-form" hidden></div>
        {{ form_actions }}
    </form>
</div>
"##,
    ext = "html"
)]
pub struct CharacterDeleteConfirmTemplate {
    pub world_name: String,
    pub character_key: String,
    pub character_name: String,
    pub game_count: usize,
    pub trigger_names: Vec<String>,
    pub relationship_owners: Vec<String>,
    pub delete_action: String,
    pub form_actions: SafeHtml,
}

impl CharacterDeleteConfirmTemplate {
    pub fn from_impact(impact: CharacterDeleteImpact) -> Self {
        let delete_action = format!(
            "/worlds/{}/characters/{}/delete",
            impact.world_key, impact.character_key
        );
        let form_actions =
            dialog_form_actions("btn-danger", &format!("Delete {}", impact.character_name));
        Self {
            world_name: impact.world_name,
            character_key: impact.character_key,
            character_name: impact.character_name,
            game_count: impact.game_count,
            trigger_names: impact.trigger_names,
            relationship_owners: impact.relationship_owners,
            delete_action,
            form_actions,
        }
    }
}
