//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use std::collections::HashMap;

use askama::Template;

use crate::adapters::driving::http::utils::template_helpers::{select_options_html, truncated_preview};
use crate::adapters::driving::http::view_models::{SafeHtml, SelectOptionView};
use crate::adapters::driving::http::worlds::selection::{WorldGroupKind, WorldsSelection};
use crate::application::utils::card_copy::persona_place_label;
use crate::domain::model::character::{CharacterCard, CharacterSheet, Persona};
use crate::domain::model::map::MapDef;
use crate::domain::model::scenario::StartingScenario;
use crate::domain::model::trigger::{ComparisonOperator, Trigger};
use crate::domain::model::world::{WorldCard, WorldDetails};

pub struct TreeThumbView {
    pub src: Option<String>,
    pub initials: String,
}

pub struct TreeLeafView {
    pub key: String,
    pub name: String,
    pub selection: String,
    pub selected: bool,
    pub thumb: TreeThumbView,
}

pub struct TriggerLeafView {
    pub key: String,
    pub name: String,
    pub selection: String,
    pub selected: bool,
    pub flagged: bool,
}

pub struct WorldGroupSelections {
    pub characters: String,
    pub personas: String,
    pub triggers: String,
}

impl WorldGroupSelections {
    fn for_world(world_key: &str) -> Self {
        let group = |group| {
            WorldsSelection::WorldGroup {
                world_key: world_key.to_string(),
                group,
            }
            .encode()
        };
        Self {
            characters: group(WorldGroupKind::Characters),
            personas: group(WorldGroupKind::Personas),
            triggers: group(WorldGroupKind::Triggers),
        }
    }
}

pub struct WorldTreeNodeView {
    pub key: String,
    pub node_key: String,
    pub name: String,
    pub selection: String,
    pub group_selections: WorldGroupSelections,
    pub expanded: bool,
    pub selected: bool,
    pub characters_selected: bool,
    pub personas_selected: bool,
    pub triggers_selected: bool,
    pub characters: Vec<TreeLeafView>,
    pub personas: Vec<TreeLeafView>,
    pub triggers: Vec<TriggerLeafView>,
}

pub struct FreePersonasNodeView {
    pub node_key: &'static str,
    pub selection: String,
    pub expanded: bool,
    pub selected: bool,
    pub personas: Vec<TreeLeafView>,
}

pub struct WorldPreviewView {
    pub key: String,
    pub node_key: String,
    pub group_selections: WorldGroupSelections,
    pub name: String,
    pub description: String,
    pub game_count: usize,
    pub character_count: usize,
    pub persona_count: usize,
    pub trigger_count: usize,
    pub room_count: usize,
    pub global_rules_count: usize,
}

pub struct CardListItemView {
    pub name: String,
    pub short_description: String,
    pub selection: String,
    pub parent_node: String,
    pub thumb: TreeThumbView,
}

pub struct CardNewButtonView {
    pub id: String,
    pub hx_get: String,
    pub label: &'static str,
}

pub enum CardDeleteAction {
    /// Opens a delete impact confirmation dialog before posting.
    DialogGet(String),
    /// Confirms in the browser and posts directly.
    ConfirmPost { url: String, confirm: String },
}

pub struct CardEditActionsView {
    pub edit_id: String,
    pub edit_get: String,
    pub copy_id: String,
    pub copy_get: String,
    pub delete_id: String,
    pub delete_action: CardDeleteAction,
}

pub struct CardListPreviewView {
    pub title: String,
    pub subtitle: String,
    pub empty_text: &'static str,
    pub new_button: Option<CardNewButtonView>,
    pub items: Vec<CardListItemView>,
}

/// The meeting condition of a Trigger that names a Character and a count.
pub struct TriggerConditionView {
    pub character_label: String,
    pub character_missing: bool,
    pub comparison_text: String,
}

pub struct TriggerSentenceView {
    pub room_label: Option<String>,
    pub room_missing: bool,
    pub condition: Option<TriggerConditionView>,
    pub trigger_name: String,
    pub repeat: bool,
}

pub struct TriggerFlagView {
    pub kind_label: &'static str,
    pub missing_key: String,
    pub place_label: &'static str,
}

pub struct TriggerListItemView {
    pub key: String,
    pub name: String,
    pub selection: String,
    pub parent_node: String,
    pub sentence: TriggerSentenceView,
    pub flags: Vec<TriggerFlagView>,
    pub can_move_up: bool,
    pub can_move_down: bool,
}

pub struct TriggersGroupPreviewView {
    pub world_key: String,
    pub world_name: String,
    pub triggers: Vec<TriggerListItemView>,
}

pub struct RelationshipPreviewView {
    pub target_label: String,
    pub missing: bool,
    pub static_text: String,
}

pub struct TriggerLinkView {
    pub name: String,
    pub selection: String,
    pub parent_node: String,
}

pub struct CardPreviewView {
    pub name: String,
    pub place_line: String,
    pub profile_image: Option<String>,
    pub headshot_image: Option<String>,
    pub description: String,
    pub personality: String,
    pub scenario: String,
    pub example_dialogue: String,
    pub secrets: String,
    pub show_relationships: bool,
    pub relationships: Vec<RelationshipPreviewView>,
    pub inventory: Vec<String>,
    pub show_triggers: bool,
    pub trigger_links: Vec<TriggerLinkView>,
    pub edit_actions: Option<CardEditActionsView>,
}

pub struct TriggerPreviewView {
    pub world_key: String,
    pub name: String,
    pub world_name: String,
    pub position: usize,
    pub total: usize,
    pub key: String,
    pub direction: String,
    pub sentence: TriggerSentenceView,
    pub flags: Vec<TriggerFlagView>,
}

pub enum WorldsPreviewView {
    /// No Worlds exist and no Free node is selected.
    Empty,
    /// A World overview.
    World(WorldPreviewView),
    /// A list of Characters, World Personas, or Free Personas.
    CardList(CardListPreviewView),
    /// The ordered list of Triggers in a World.
    TriggersGroup(TriggersGroupPreviewView),
    /// A full Character or Persona card.
    Card(CardPreviewView),
    /// A single Trigger.
    Trigger(TriggerPreviewView),
}

#[derive(Template)]
#[template(
    source = r##"
{% macro leaf_thumb(thumb) %}{% if let Some(src) = thumb.src %}<span class="world-thumb world-thumb-s"><img src="{{ src }}" alt="" loading="lazy" /></span>{% else %}<span class="world-thumb world-thumb-s world-thumb-none" aria-hidden="true">{{ thumb.initials }}</span>{% endif %}{% endmacro %}
{% macro trigger_sentence(s) %}When {% if s.room_label.is_none() && s.condition.is_none() %}the Trigger matches{% else %}the player {% if let Some(room) = s.room_label %}is in {% if s.room_missing %}<code>{{ room }}</code>{% else %}<b>{{ room }}</b>{% endif %}{% if s.condition.is_some() %} and {% endif %}{% endif %}{% if let Some(c) = s.condition %}has met {% if c.character_missing %}<code>{{ c.character_label }}</code>{% else %}<b>{{ c.character_label }}</b>{% endif %} {{ c.comparison_text }}{% endif %}{% endif %} → <b>{{ s.trigger_name }}</b>, {% if s.repeat %}every time{% else %}once{% endif %}{% endmacro %}
{% macro text_block(label, text, hint) %}<section class="world-block"><h4>{{ label }}{% if !hint.is_empty() %} <span class="muted">{{ hint }}</span>{% endif %}</h4>{% if text.is_empty() %}<p class="muted">Empty.</p>{% else %}<p>{{ text }}</p>{% endif %}</section>{% endmacro %}
<div class="worlds-layout">
    <nav class="worlds-rail" aria-label="Worlds, Characters, Personas and Triggers">
        <div class="worlds-rail-top">
            <button type="button" class="btn-primary btn-new-world" id="world-new-open" hx-get="/fragment/worlds/new" hx-target="#edit-dialog-body" hx-swap="innerHTML">Create New World</button>
        </div>
        {% if !worlds.is_empty() %}
        <ul class="world-tree">
            {% for world in worlds %}
            <li class="world-tree-world" id="world-{{ world.key }}">
                <div class="world-tree-node{% if world.selected %} is-selected{% endif %}">
                    <button type="button" class="world-tree-label" data-worlds-sel="{{ world.selection }}"{% if world.selected %} aria-current="true"{% endif %}>{{ world.name }}</button>
                </div>
                <details class="world-tree-details" data-tree-node="{{ world.node_key }}" data-keep="open"{% if world.expanded %} open{% endif %}>
                    <summary class="world-tree-chev" aria-label="Toggle {{ world.name }}"><svg class="icon world-tree-chevron" aria-hidden="true"><use href="#i-chevron-right"/></svg></summary>
                    <ul class="world-tree-children">
                        <li class="world-tree-group">
                            <button type="button" class="world-tree-group-label{% if world.characters_selected %} is-selected{% endif %}" data-worlds-sel="{{ world.group_selections.characters }}"{% if world.characters_selected %} aria-current="true"{% endif %}>Characters <span class="world-tree-count">{{ world.characters.len() }}</span></button>
                            <ul class="world-tree-leaves">
                                {% for c in world.characters %}
                                <li><button type="button" class="world-tree-leaf{% if c.selected %} is-selected{% endif %}" data-worlds-sel="{{ c.selection }}"{% if c.selected %} aria-current="true"{% endif %}>{{ leaf_thumb(c.thumb) }}<span class="world-tree-leaf-name">{{ c.name }}</span></button></li>
                                {% endfor %}
                            </ul>
                        </li>
                        <li class="world-tree-group">
                            <button type="button" class="world-tree-group-label{% if world.personas_selected %} is-selected{% endif %}" data-worlds-sel="{{ world.group_selections.personas }}"{% if world.personas_selected %} aria-current="true"{% endif %}>World Personas <span class="world-tree-count">{{ world.personas.len() }}</span></button>
                            <ul class="world-tree-leaves">
                                {% for p in world.personas %}
                                <li><button type="button" class="world-tree-leaf{% if p.selected %} is-selected{% endif %}" data-worlds-sel="{{ p.selection }}"{% if p.selected %} aria-current="true"{% endif %}>{{ leaf_thumb(p.thumb) }}<span class="world-tree-leaf-name">{{ p.name }}</span></button></li>
                                {% endfor %}
                            </ul>
                        </li>
                        <li class="world-tree-group">
                            <button type="button" class="world-tree-group-label{% if world.triggers_selected %} is-selected{% endif %}" data-worlds-sel="{{ world.group_selections.triggers }}"{% if world.triggers_selected %} aria-current="true"{% endif %}>Triggers <span class="world-tree-count">{{ world.triggers.len() }}</span></button>
                            <ul class="world-tree-leaves">
                                {% for t in world.triggers %}
                                <li><button type="button" class="world-tree-leaf{% if t.selected %} is-selected{% endif %}" data-worlds-sel="{{ t.selection }}"{% if t.selected %} aria-current="true"{% endif %}><span class="world-tree-num">{{ loop.index }}</span><span class="world-tree-leaf-name">{{ t.name }}</span>{% if t.flagged %}<span class="world-tree-flag" title="Never fires"><svg class="icon" aria-hidden="true"><use href="#i-triangle-alert"/></svg></span>{% endif %}</button></li>
                                {% endfor %}
                            </ul>
                        </li>
                    </ul>
                </details>
            </li>
            {% endfor %}
        </ul>
        <div class="worlds-rail-sep"></div>
        {% endif %}
        <ul class="world-tree">
            <li class="world-tree-world world-tree-free" id="world-free-personas">
                <div class="world-tree-node{% if free_node.selected %} is-selected{% endif %}">
                    <button type="button" class="world-tree-label" data-worlds-sel="{{ free_node.selection }}"{% if free_node.selected %} aria-current="true"{% endif %}>Free Personas <span class="world-tree-count">{{ free_node.personas.len() }}</span></button>
                </div>
                <details class="world-tree-details" data-tree-node="{{ free_node.node_key }}" data-keep="open"{% if free_node.expanded %} open{% endif %}>
                    <summary class="world-tree-chev" aria-label="Toggle Free Personas"><svg class="icon world-tree-chevron" aria-hidden="true"><use href="#i-chevron-right"/></svg></summary>
                    <ul class="world-tree-children">
                        {% for p in free_node.personas %}
                        <li><button type="button" class="world-tree-leaf{% if p.selected %} is-selected{% endif %}" data-worlds-sel="{{ p.selection }}"{% if p.selected %} aria-current="true"{% endif %}>{{ leaf_thumb(p.thumb) }}<span class="world-tree-leaf-name">{{ p.name }}</span></button></li>
                        {% endfor %}
                    </ul>
                </details>
            </li>
        </ul>
    </nav>
    <section class="world-pane" aria-live="polite">
        {% match preview %}
        {% when WorldsPreviewView::Empty %}
        <div class="world-pane-body">
            <p class="world-empty-state">No worlds defined. Create your first world to get started.</p>
        </div>
        {% when WorldsPreviewView::World(w) %}
        <header class="world-pane-head">
            <div>
                <h2>{{ w.name }}</h2>
                <div class="world-pane-sub">World · {{ w.game_count }} {% if w.game_count == 1 %}Game{% else %}Games{% endif %}</div>
            </div>
            <div class="world-pane-actions">
                <button type="button" class="btn-cyan" id="world-edit-open-{{ w.key }}" hx-get="/worlds/{{ w.key }}/edit" hx-target="#edit-dialog-body" hx-swap="innerHTML">Edit World</button>
                <button type="button" class="btn-danger" id="world-delete-{{ w.key }}" hx-post="/worlds/{{ w.key }}/delete" hx-confirm="Delete this world? This cannot be undone." hx-swap="none">Delete</button>
            </div>
        </header>
        <div class="world-pane-body world-card">
            {{ text_block("Description", w.description, "") }}
            <div class="world-tiles">
                <button type="button" class="world-tile" data-worlds-sel="{{ w.group_selections.characters }}" data-worlds-parent-node="{{ w.node_key }}"><strong>{{ w.character_count }}</strong><span>Characters</span></button>
                <button type="button" class="world-tile" data-worlds-sel="{{ w.group_selections.personas }}" data-worlds-parent-node="{{ w.node_key }}"><strong>{{ w.persona_count }}</strong><span>World Personas</span></button>
                <button type="button" class="world-tile" data-worlds-sel="{{ w.group_selections.triggers }}" data-worlds-parent-node="{{ w.node_key }}"><strong>{{ w.trigger_count }}</strong><span>Triggers</span></button>
                <div class="world-tile world-tile-static"><strong>{{ w.room_count }}</strong><span>Rooms</span></div>
            </div>
            <section class="world-block">
                <h4>Global Rules</h4>
                <p class="muted">{{ w.global_rules_count }} {% if w.global_rules_count == 1 %}rule{% else %}rules{% endif %}. Edit them in Edit World.</p>
            </section>
        </div>
        {% when WorldsPreviewView::CardList(list) %}
        <header class="world-pane-head">
            <div>
                <h2>{{ list.title }}</h2>
                <div class="world-pane-sub">{{ list.subtitle }}</div>
            </div>
            {% if let Some(btn) = list.new_button %}
            <div class="world-pane-actions">
                <button type="button" class="btn-primary" id="{{ btn.id }}" hx-get="{{ btn.hx_get }}" hx-target="#edit-dialog-body" hx-swap="innerHTML">{{ btn.label }}</button>
            </div>
            {% endif %}
        </header>
        <div class="world-pane-body">
            {% if list.items.is_empty() %}
            <p class="muted world-empty-state">{{ list.empty_text }}</p>
            {% else %}
            <ul class="world-cardlist">
                {% for item in list.items %}
                <li>
                    {{ leaf_thumb(item.thumb) }}
                    <div class="world-cardlist-main">
                        <strong>{{ item.name }}</strong>
                        <div class="world-cardlist-line">{{ item.short_description }}</div>
                    </div>
                    <button type="button" class="btn-cyan" data-worlds-sel="{{ item.selection }}" data-worlds-parent-node="{{ item.parent_node }}">Preview</button>
                </li>
                {% endfor %}
            </ul>
            {% endif %}
        </div>
        {% when WorldsPreviewView::TriggersGroup(tg) %}
        <header class="world-pane-head">
            <div>
                <h2>Triggers of {{ tg.world_name }}</h2>
                <div class="world-pane-sub">{{ tg.triggers.len() }} {% if tg.triggers.len() == 1 %}Trigger{% else %}Triggers{% endif %} in order</div>
            </div>
            <div class="world-pane-actions">
                <button type="button" class="btn-primary" id="trigger-new-open-{{ tg.world_key }}" hx-get="/fragment/worlds/{{ tg.world_key }}/triggers/new" hx-target="#edit-dialog-body" hx-swap="innerHTML">New Trigger</button>
            </div>
        </header>
        <div class="world-pane-body">
            <p class="muted world-hint">The first matching Trigger in this order fires.</p>
            {% if tg.triggers.is_empty() %}
            <p class="muted world-empty-state">No Triggers yet.</p>
            {% else %}
            <ol class="world-triggers-list">
                {% for t in tg.triggers %}
                <li id="world-trigger-row-{{ tg.world_key }}-{{ t.key }}" class="{% if !t.flags.is_empty() %}is-flagged{% endif %}">
                    <span class="world-trigger-order">
                        <button type="button" class="icon-btn" hx-post="/worlds/{{ tg.world_key }}/triggers/{{ t.key }}/move" hx-vals='{"direction":"up"}' hx-swap="none" aria-label="Move up" title="Move up"{% if !t.can_move_up %} disabled{% endif %}><svg class="icon" aria-hidden="true"><use href="#i-chevron-up"/></svg></button>
                        <button type="button" class="icon-btn" hx-post="/worlds/{{ tg.world_key }}/triggers/{{ t.key }}/move" hx-vals='{"direction":"down"}' hx-swap="none" aria-label="Move down" title="Move down"{% if !t.can_move_down %} disabled{% endif %}><svg class="icon" aria-hidden="true"><use href="#i-chevron-down"/></svg></button>
                    </span>
                    <span class="world-trigger-num">{{ loop.index }}</span>
                    <div class="world-trigger-main">
                        <strong>{{ t.name }}</strong>
                        {% for flag in t.flags %}
                        <span class="world-flag-chip"><svg class="icon" aria-hidden="true"><use href="#i-triangle-alert"/></svg> never fires: {{ flag.kind_label }} <code>{{ flag.missing_key }}</code> {{ flag.place_label }}</span>
                        {% endfor %}
                        <div class="muted">{{ trigger_sentence(t.sentence) }}</div>
                    </div>
                    <div class="world-pane-actions">
                        <button type="button" class="btn-cyan" data-worlds-sel="{{ t.selection }}" data-worlds-parent-node="{{ t.parent_node }}">Preview</button>
                        <button type="button" class="btn-cyan" id="trigger-row-edit-open-{{ tg.world_key }}-{{ t.key }}" hx-get="/fragment/worlds/{{ tg.world_key }}/triggers/{{ t.key }}/edit" hx-target="#edit-dialog-body" hx-swap="innerHTML">Edit</button>
                    </div>
                </li>
                {% endfor %}
            </ol>
            {% endif %}
        </div>
        {% when WorldsPreviewView::Card(card) %}
        <header class="world-pane-head">
            <div>
                <h2>{{ card.name }}</h2>
                <div class="world-pane-sub">{{ card.place_line }}</div>
            </div>
            {% if let Some(actions) = card.edit_actions %}
            <div class="world-pane-actions">
                <button type="button" class="btn-cyan" id="{{ actions.edit_id }}" hx-get="{{ actions.edit_get }}" hx-target="#edit-dialog-body" hx-swap="innerHTML">Edit</button>
                <button type="button" class="btn-cyan" id="{{ actions.copy_id }}" hx-get="{{ actions.copy_get }}" hx-target="#edit-dialog-body" hx-swap="innerHTML">Copy…</button>
                {% match actions.delete_action %}
                {% when CardDeleteAction::DialogGet with (url) %}
                <button type="button" class="btn-danger" id="{{ actions.delete_id }}" hx-get="{{ url }}" hx-target="#edit-dialog-body" hx-swap="innerHTML">Delete</button>
                {% when CardDeleteAction::ConfirmPost with { url, confirm } %}
                <button type="button" class="btn-danger" id="{{ actions.delete_id }}" hx-post="{{ url }}" hx-confirm="{{ confirm }}" hx-swap="none">Delete</button>
                {% endmatch %}
            </div>
            {% endif %}
        </header>
        <div class="world-pane-body world-preview">
            <aside class="world-portraits">
                <figure class="world-fig world-fig-prof">
                    {% if let Some(src) = card.profile_image %}
                    <img src="{{ src }}" alt="" />
                    {% else %}
                    <span class="world-noimg"><svg class="icon" aria-hidden="true"><use href="#i-user-round"/></svg>No profile picture</span>
                    {% endif %}
                    <figcaption>Profile picture</figcaption>
                </figure>
                <figure class="world-fig world-fig-head">
                    {% if let Some(src) = card.headshot_image %}
                    <img src="{{ src }}" alt="" />
                    {% else %}
                    <span class="world-noimg"><svg class="icon" aria-hidden="true"><use href="#i-user-round"/></svg>No headshot</span>
                    {% endif %}
                    <figcaption>Headshot</figcaption>
                </figure>
                <p class="muted world-hint">The portrait strip in play shows the headshot, else the profile picture.</p>
            </aside>
            <div class="world-card">
                {{ text_block("Description", card.description, "") }}
                {{ text_block("Personality", card.personality, "") }}
                {{ text_block("Scenario", card.scenario, "") }}
                {{ text_block("Example dialogue", card.example_dialogue, "") }}
                {{ text_block("Secrets", card.secrets, "— hidden from the other Characters at the start") }}
                {% if card.show_relationships %}
                <section class="world-block">
                    <h4>Relationships</h4>
                    {% if card.relationships.is_empty() %}
                    <p class="muted">None.</p>
                    {% else %}
                    <ul class="world-rels">
                        {% for rel in card.relationships %}
                        <li class="{% if rel.missing %}is-flagged{% endif %}">
                            <b>→ {{ rel.target_label }}</b>
                            {% if rel.missing %}<span class="world-flag-chip"><svg class="icon" aria-hidden="true"><use href="#i-triangle-alert"/></svg> names nobody: not in this World</span>{% endif %}
                            <span class="world-rel-text">{{ rel.static_text }}</span>
                        </li>
                        {% endfor %}
                    </ul>
                    {% endif %}
                </section>
                {% endif %}
                <section class="world-block">
                    <h4>Inventory</h4>
                    {% if card.inventory.is_empty() %}
                    <p class="muted">Nothing carried.</p>
                    {% else %}
                    <div class="world-chips">
                        {% for item in card.inventory %}
                        <span class="world-chip">{{ item }}</span>
                        {% endfor %}
                    </div>
                    {% endif %}
                </section>
                {% if card.show_triggers %}
                <section class="world-block">
                    <h4>Triggers naming {{ card.name }}</h4>
                    {% if card.trigger_links.is_empty() %}
                    <p class="muted">None.</p>
                    {% else %}
                    <ul class="world-links">
                        {% for link in card.trigger_links %}
                        <li><button type="button" class="link-btn" data-worlds-sel="{{ link.selection }}" data-worlds-parent-node="{{ link.parent_node }}">{{ link.name }}</button></li>
                        {% endfor %}
                    </ul>
                    {% endif %}
                </section>
                {% endif %}
            </div>
        </div>
        {% when WorldsPreviewView::Trigger(t) %}
        <header class="world-pane-head">
            <div>
                <h2>{{ t.name }}</h2>
                <div class="world-pane-sub">Trigger of {{ t.world_name }} · position {{ t.position }} of {{ t.total }}</div>
            </div>
            <div class="world-pane-actions">
                <button type="button" class="btn-cyan" id="trigger-edit-open-{{ t.world_key }}-{{ t.key }}" hx-get="/fragment/worlds/{{ t.world_key }}/triggers/{{ t.key }}/edit" hx-target="#edit-dialog-body" hx-swap="innerHTML">Edit</button>
                <button type="button" class="btn-danger" id="trigger-delete-{{ t.world_key }}-{{ t.key }}" hx-post="/worlds/{{ t.world_key }}/triggers/{{ t.key }}/delete" hx-confirm="Delete Trigger &quot;{{ t.name }}&quot;? Games keep the story it already told. Its fired marks are ignored from now on." hx-swap="none">Delete</button>
            </div>
        </header>
        <div class="world-pane-body world-card">
            {% for flag in t.flags %}
            <p class="world-flag-banner"><svg class="icon" aria-hidden="true"><use href="#i-triangle-alert"/></svg> <span>Kept, but never fires: {{ flag.kind_label }} <code>{{ flag.missing_key }}</code> {{ flag.place_label }}.</span></p>
            {% endfor %}
            <section class="world-block">
                <h4>Condition</h4>
                <p>{{ trigger_sentence(t.sentence) }}</p>
            </section>
            {{ text_block("Direction", t.direction, "") }}
            <section class="world-block">
                <h4>Key</h4>
                <p><code>{{ t.key }}</code></p>
            </section>
        </div>
        {% endmatch %}
    </section>
</div>
"##,
    ext = "html"
)]
pub struct WorldsPanelTemplate {
    pub worlds: Vec<WorldTreeNodeView>,
    pub free_node: FreePersonasNodeView,
    pub preview: WorldsPreviewView,
}

struct PreparedWorld<'a> {
    world: &'a WorldCard,
    map: &'a MapDef,
    characters: Vec<&'a CharacterCard>,
    personas: Vec<&'a Persona>,
}

impl WorldsPanelTemplate {
    pub fn from_details(
        details: &[WorldDetails],
        personas: &[Persona],
        games_per_world: &HashMap<String, usize>,
        requested_selection: Option<&WorldsSelection>,
    ) -> Self {
        let prepared: Vec<PreparedWorld<'_>> = details
            .iter()
            .map(|entry| Self::prepare_world(entry, personas))
            .collect();
        let mut free_personas: Vec<&Persona> = personas
            .iter()
            .filter(|persona| persona.is_free())
            .collect();
        free_personas.sort_by(|left, right| {
            (left.card.sheet.name.to_lowercase(), &left.card.key)
                .cmp(&(right.card.sheet.name.to_lowercase(), &right.card.key))
        });

        let resolved = Self::resolve_selection(&prepared, &free_personas, requested_selection);
        let worlds = prepared
            .iter()
            .map(|entry| Self::build_world_node(entry, resolved.as_ref()))
            .collect();
        let free_node = Self::build_free_node(&free_personas, resolved.as_ref());
        let preview = Self::build_preview(
            &prepared,
            &free_personas,
            games_per_world,
            resolved.as_ref(),
        );

        Self {
            worlds,
            free_node,
            preview,
        }
    }

    fn prepare_world<'a>(entry: &'a WorldDetails, personas: &'a [Persona]) -> PreparedWorld<'a> {
        let mut characters: Vec<&CharacterCard> = entry.characters.iter().collect();
        characters.sort_by(|left, right| {
            (left.sheet.name.to_lowercase(), &left.id)
                .cmp(&(right.sheet.name.to_lowercase(), &right.id))
        });
        let mut world_personas: Vec<&Persona> = personas
            .iter()
            .filter(|persona| persona.belongs_to_world(&entry.world.key))
            .collect();
        world_personas.sort_by(|left, right| {
            (left.card.sheet.name.to_lowercase(), &left.card.key)
                .cmp(&(right.card.sheet.name.to_lowercase(), &right.card.key))
        });
        PreparedWorld {
            world: &entry.world,
            map: &entry.map,
            characters,
            personas: world_personas,
        }
    }

    fn resolve_selection(
        worlds: &[PreparedWorld<'_>],
        free_personas: &[&Persona],
        requested: Option<&WorldsSelection>,
    ) -> Option<WorldsSelection> {
        let first_world = || {
            worlds
                .first()
                .map(|entry| WorldsSelection::World(entry.world.key.clone()))
        };
        let Some(selection) = requested else {
            return first_world();
        };
        match selection {
            WorldsSelection::FreePersonas => Some(WorldsSelection::FreePersonas),
            WorldsSelection::FreePersona(key) => {
                if free_personas.iter().any(|persona| persona.card.key == *key) {
                    Some(WorldsSelection::FreePersona(key.clone()))
                } else {
                    Some(WorldsSelection::FreePersonas)
                }
            }
            _ => Self::resolve_world_selection(worlds, selection).or_else(first_world),
        }
    }

    fn resolve_world_selection(
        worlds: &[PreparedWorld<'_>],
        selection: &WorldsSelection,
    ) -> Option<WorldsSelection> {
        let world_key = selection.world_key()?;
        let entry = worlds.iter().find(|entry| entry.world.key == world_key)?;
        let fallback = || WorldsSelection::World(entry.world.key.clone());
        match selection {
            WorldsSelection::World(_) | WorldsSelection::WorldGroup { .. } => {
                Some(selection.clone())
            }
            WorldsSelection::Character { character_id, .. } => {
                let exists = entry.characters.iter().any(|c| c.id == *character_id);
                Some(if exists {
                    selection.clone()
                } else {
                    fallback()
                })
            }
            WorldsSelection::WorldPersona { persona_key, .. } => {
                let exists = entry.personas.iter().any(|p| p.card.key == *persona_key);
                Some(if exists {
                    selection.clone()
                } else {
                    fallback()
                })
            }
            WorldsSelection::Trigger { trigger_key, .. } => {
                let exists = entry.world.triggers.iter().any(|t| t.key == *trigger_key);
                Some(if exists {
                    selection.clone()
                } else {
                    fallback()
                })
            }
            WorldsSelection::FreePersonas | WorldsSelection::FreePersona(_) => None,
        }
    }

    fn build_world_node(
        entry: &PreparedWorld<'_>,
        resolved: Option<&WorldsSelection>,
    ) -> WorldTreeNodeView {
        let world_key = &entry.world.key;
        let is_this_world =
            resolved.and_then(WorldsSelection::world_key) == Some(world_key.as_str());
        let characters = entry
            .characters
            .iter()
            .map(|c| TreeLeafView {
                key: c.id.clone(),
                name: c.sheet.name.clone(),
                selection: WorldsSelection::Character {
                    world_key: world_key.clone(),
                    character_id: c.id.clone(),
                }
                .encode(),
                selected: matches!(
                    resolved,
                    Some(WorldsSelection::Character { world_key: wk, character_id })
                    if wk == world_key && character_id == &c.id
                ),
                thumb: Self::thumb(&c.sheet),
            })
            .collect();
        let personas = entry
            .personas
            .iter()
            .map(|p| TreeLeafView {
                key: p.card.key.clone(),
                name: p.card.sheet.name.clone(),
                selection: WorldsSelection::WorldPersona {
                    world_key: world_key.clone(),
                    persona_key: p.card.key.clone(),
                }
                .encode(),
                selected: matches!(
                    resolved,
                    Some(WorldsSelection::WorldPersona { world_key: wk, persona_key })
                    if wk == world_key && persona_key == &p.card.key
                ),
                thumb: Self::thumb(&p.card.sheet),
            })
            .collect();
        let triggers = entry
            .world
            .triggers
            .iter()
            .map(|t| TriggerLeafView {
                key: t.key.clone(),
                name: t.display_name().to_string(),
                selection: Self::trigger_selection(world_key, &t.key),
                selected: matches!(
                    resolved,
                    Some(WorldsSelection::Trigger { world_key: wk, trigger_key })
                    if wk == world_key && trigger_key == &t.key
                ),
                flagged: !Self::trigger_flags(entry, t).is_empty(),
            })
            .collect();

        WorldTreeNodeView {
            key: world_key.clone(),
            node_key: WorldsSelection::world_node_key(world_key),
            name: entry.world.name.clone(),
            selection: WorldsSelection::World(world_key.clone()).encode(),
            group_selections: WorldGroupSelections::for_world(world_key),
            expanded: is_this_world,
            selected: matches!(resolved, Some(WorldsSelection::World(wk)) if wk == world_key),
            characters_selected: matches!(
                resolved,
                Some(WorldsSelection::WorldGroup { world_key: wk, group: WorldGroupKind::Characters })
                if wk == world_key
            ),
            personas_selected: matches!(
                resolved,
                Some(WorldsSelection::WorldGroup { world_key: wk, group: WorldGroupKind::Personas })
                if wk == world_key
            ),
            triggers_selected: matches!(
                resolved,
                Some(WorldsSelection::WorldGroup { world_key: wk, group: WorldGroupKind::Triggers })
                if wk == world_key
            ),
            characters,
            personas,
            triggers,
        }
    }

    fn build_free_node(
        free_personas: &[&Persona],
        resolved: Option<&WorldsSelection>,
    ) -> FreePersonasNodeView {
        let personas = free_personas
            .iter()
            .map(|p| TreeLeafView {
                key: p.card.key.clone(),
                name: p.card.sheet.name.clone(),
                selection: WorldsSelection::FreePersona(p.card.key.clone()).encode(),
                selected: matches!(
                    resolved,
                    Some(WorldsSelection::FreePersona(key)) if key == &p.card.key
                ),
                thumb: Self::thumb(&p.card.sheet),
            })
            .collect();

        FreePersonasNodeView {
            node_key: WorldsSelection::FREE_NODE_KEY,
            selection: WorldsSelection::FreePersonas.encode(),
            expanded: resolved.is_some_and(WorldsSelection::is_free),
            selected: matches!(resolved, Some(WorldsSelection::FreePersonas)),
            personas,
        }
    }

    fn build_preview(
        worlds: &[PreparedWorld<'_>],
        free_personas: &[&Persona],
        games_per_world: &HashMap<String, usize>,
        resolved: Option<&WorldsSelection>,
    ) -> WorldsPreviewView {
        let Some(selection) = resolved else {
            return WorldsPreviewView::Empty;
        };
        match selection {
            WorldsSelection::FreePersonas => Self::free_personas_preview(free_personas),
            WorldsSelection::FreePersona(key) => free_personas
                .iter()
                .find(|p| p.card.key == *key)
                .map(|p| Self::persona_preview(p, None))
                .unwrap_or_else(|| Self::free_personas_preview(free_personas)),
            _ => Self::build_world_item_preview(worlds, games_per_world, selection),
        }
    }

    fn build_world_item_preview(
        worlds: &[PreparedWorld<'_>],
        games_per_world: &HashMap<String, usize>,
        selection: &WorldsSelection,
    ) -> WorldsPreviewView {
        let Some(world_key) = selection.world_key() else {
            return WorldsPreviewView::Empty;
        };
        let Some(entry) = worlds.iter().find(|entry| entry.world.key == world_key) else {
            return WorldsPreviewView::Empty;
        };
        match selection {
            WorldsSelection::World(_) => Self::world_preview(entry, games_per_world),
            WorldsSelection::WorldGroup { group, .. } => Self::group_preview(entry, *group),
            WorldsSelection::Character { character_id, .. } => entry
                .characters
                .iter()
                .find(|c| c.id == *character_id)
                .map(|c| Self::character_preview(entry, c))
                .unwrap_or_else(|| Self::world_preview(entry, games_per_world)),
            WorldsSelection::WorldPersona { persona_key, .. } => entry
                .personas
                .iter()
                .find(|p| p.card.key == *persona_key)
                .map(|p| Self::persona_preview(p, Some((&entry.world.key, &entry.world.name))))
                .unwrap_or_else(|| Self::world_preview(entry, games_per_world)),
            WorldsSelection::Trigger { trigger_key, .. } => entry
                .world
                .triggers
                .iter()
                .enumerate()
                .find(|(_, t)| t.key == *trigger_key)
                .map(|(index, t)| Self::trigger_preview(entry, index, t))
                .unwrap_or_else(|| Self::world_preview(entry, games_per_world)),
            WorldsSelection::FreePersonas | WorldsSelection::FreePersona(_) => {
                WorldsPreviewView::Empty
            }
        }
    }

    fn world_preview(
        entry: &PreparedWorld<'_>,
        games_per_world: &HashMap<String, usize>,
    ) -> WorldsPreviewView {
        let world_key = &entry.world.key;
        WorldsPreviewView::World(WorldPreviewView {
            key: world_key.clone(),
            node_key: WorldsSelection::world_node_key(world_key),
            group_selections: WorldGroupSelections::for_world(world_key),
            name: entry.world.name.clone(),
            description: entry.world.description.clone(),
            game_count: games_per_world.get(world_key).copied().unwrap_or(0),
            character_count: entry.characters.len(),
            persona_count: entry.personas.len(),
            trigger_count: entry.world.triggers.len(),
            room_count: entry.map.rooms().count(),
            global_rules_count: entry.world.global_rules.len(),
        })
    }

    fn group_preview(entry: &PreparedWorld<'_>, group: WorldGroupKind) -> WorldsPreviewView {
        let world_key = &entry.world.key;
        let parent_node = WorldsSelection::world_node_key(world_key);
        match group {
            WorldGroupKind::Characters => {
                let count = entry.characters.len();
                let items = entry
                    .characters
                    .iter()
                    .map(|c| CardListItemView {
                        name: c.sheet.name.clone(),
                        short_description: truncated_preview(&c.sheet.description),
                        selection: WorldsSelection::Character {
                            world_key: world_key.clone(),
                            character_id: c.id.clone(),
                        }
                        .encode(),
                        parent_node: parent_node.clone(),
                        thumb: Self::thumb(&c.sheet),
                    })
                    .collect();
                WorldsPreviewView::CardList(CardListPreviewView {
                    title: format!("Characters of {}", entry.world.name),
                    subtitle: Self::plural(count, "Character", "Characters"),
                    empty_text: "No Characters yet.",
                    new_button: Some(CardNewButtonView {
                        id: format!("character-new-open-{world_key}"),
                        hx_get: format!("/fragment/worlds/{world_key}/characters/new"),
                        label: "New Character",
                    }),
                    items,
                })
            }
            WorldGroupKind::Personas => {
                let count = entry.personas.len();
                let items = entry
                    .personas
                    .iter()
                    .map(|p| CardListItemView {
                        name: p.card.sheet.name.clone(),
                        short_description: truncated_preview(&p.card.sheet.description),
                        selection: WorldsSelection::WorldPersona {
                            world_key: world_key.clone(),
                            persona_key: p.card.key.clone(),
                        }
                        .encode(),
                        parent_node: parent_node.clone(),
                        thumb: Self::thumb(&p.card.sheet),
                    })
                    .collect();
                WorldsPreviewView::CardList(CardListPreviewView {
                    title: format!("World Personas of {}", entry.world.name),
                    subtitle: Self::plural(count, "World Persona", "World Personas"),
                    empty_text: "No World Personas yet.",
                    new_button: Some(CardNewButtonView {
                        id: format!("world-persona-new-open-{world_key}"),
                        hx_get: format!("/fragment/worlds/{world_key}/personas/new"),
                        label: "New World Persona",
                    }),
                    items,
                })
            }
            WorldGroupKind::Triggers => {
                let total = entry.world.triggers.len();
                let triggers = entry
                    .world
                    .triggers
                    .iter()
                    .enumerate()
                    .map(|(index, t)| TriggerListItemView {
                        key: t.key.clone(),
                        name: t.display_name().to_string(),
                        selection: Self::trigger_selection(world_key, &t.key),
                        parent_node: parent_node.clone(),
                        sentence: Self::trigger_sentence(entry, t),
                        flags: Self::trigger_flags(entry, t),
                        can_move_up: index > 0,
                        can_move_down: index + 1 < total,
                    })
                    .collect();
                WorldsPreviewView::TriggersGroup(TriggersGroupPreviewView {
                    world_key: world_key.clone(),
                    world_name: entry.world.name.clone(),
                    triggers,
                })
            }
        }
    }

    fn free_personas_preview(free_personas: &[&Persona]) -> WorldsPreviewView {
        let count = free_personas.len();
        let items = free_personas
            .iter()
            .map(|p| CardListItemView {
                name: p.card.sheet.name.clone(),
                short_description: truncated_preview(&p.card.sheet.description),
                selection: WorldsSelection::FreePersona(p.card.key.clone()).encode(),
                parent_node: WorldsSelection::FREE_NODE_KEY.to_string(),
                thumb: Self::thumb(&p.card.sheet),
            })
            .collect();
        WorldsPreviewView::CardList(CardListPreviewView {
            title: "Free Personas".to_string(),
            subtitle: format!(
                "{} that belong to no World and can play in any World",
                Self::plural(count, "Persona", "Personas")
            ),
            empty_text: "No Free Personas yet.",
            new_button: Some(CardNewButtonView {
                id: "free-persona-new-open".to_string(),
                hx_get: "/fragment/personas/new".to_string(),
                label: "New Free Persona",
            }),
            items,
        })
    }

    fn character_preview(entry: &PreparedWorld<'_>, card: &CharacterCard) -> WorldsPreviewView {
        let relationships = card
            .relationships
            .iter()
            .map(|rel| {
                let target = entry.characters.iter().find(|other| other.id == rel.with);
                RelationshipPreviewView {
                    target_label: target
                        .map(|other| other.sheet.name.clone())
                        .unwrap_or_else(|| rel.with.clone()),
                    missing: target.is_none(),
                    static_text: rel.static_text.clone(),
                }
            })
            .collect();
        let parent_node = WorldsSelection::world_node_key(&entry.world.key);
        let trigger_links = entry
            .world
            .triggers
            .iter()
            .filter(|t| t.character_id.as_deref() == Some(card.id.as_str()))
            .map(|t| TriggerLinkView {
                name: t.display_name().to_string(),
                selection: WorldsSelection::Trigger {
                    world_key: entry.world.key.clone(),
                    trigger_key: t.key.clone(),
                }
                .encode(),
                parent_node: parent_node.clone(),
            })
            .collect();

        WorldsPreviewView::Card(CardPreviewView {
            name: card.sheet.name.clone(),
            place_line: format!("Character of {}", entry.world.name),
            profile_image: card.sheet.profile_image.as_deref().map(Self::image_url),
            headshot_image: card.sheet.headshot_image.as_deref().map(Self::image_url),
            description: card.sheet.description.clone(),
            personality: card.sheet.personality.clone(),
            scenario: card.sheet.scenario.clone(),
            example_dialogue: card.sheet.example_dialogue.clone(),
            secrets: card.sheet.secrets.clone(),
            show_relationships: true,
            relationships,
            inventory: card.inventory.clone(),
            show_triggers: true,
            trigger_links,
            edit_actions: Some(CardEditActionsView {
                edit_id: format!("character-edit-open-{}-{}", entry.world.key, card.id),
                edit_get: WorldsSelection::character_edit_url(&entry.world.key, &card.id),
                copy_id: format!("character-copy-open-{}-{}", entry.world.key, card.id),
                copy_get: format!(
                    "/fragment/worlds/{}/characters/{}/copy",
                    entry.world.key, card.id
                ),
                delete_id: format!("character-delete-open-{}-{}", entry.world.key, card.id),
                delete_action: CardDeleteAction::DialogGet(format!(
                    "/fragment/worlds/{}/characters/{}/delete",
                    entry.world.key, card.id
                )),
            }),
        })
    }

    fn persona_preview(persona: &Persona, world: Option<(&str, &str)>) -> WorldsPreviewView {
        let key = &persona.card.key;
        let place_line = persona_place_label(world.map(|(_, world_name)| world_name));
        let (edit_id, copy_id, copy_get, delete_id, delete_url) = match world {
            Some((world_key, _)) => (
                format!("world-persona-edit-open-{world_key}-{key}"),
                format!("world-persona-copy-open-{world_key}-{key}"),
                format!("/fragment/worlds/{world_key}/personas/{key}/copy"),
                format!("world-persona-delete-{world_key}-{key}"),
                format!("/worlds/{world_key}/personas/{key}/delete"),
            ),
            None => (
                format!("free-persona-edit-open-{key}"),
                format!("free-persona-copy-open-{key}"),
                format!("/fragment/personas/{key}/copy"),
                format!("free-persona-delete-{key}"),
                format!("/personas/{key}/delete"),
            ),
        };
        let edit_get =
            WorldsSelection::persona_edit_url(world.map(|(world_key, _)| world_key), key);
        let edit_actions = CardEditActionsView {
            edit_id,
            edit_get,
            copy_id,
            copy_get,
            delete_id,
            delete_action: CardDeleteAction::ConfirmPost {
                url: delete_url,
                confirm: format!(
                    "Delete Persona \"{}\"? This cannot be undone.",
                    persona.card.sheet.name
                ),
            },
        };
        WorldsPreviewView::Card(CardPreviewView {
            name: persona.card.sheet.name.clone(),
            place_line,
            profile_image: persona
                .card
                .sheet
                .profile_image
                .as_deref()
                .map(Self::image_url),
            headshot_image: persona
                .card
                .sheet
                .headshot_image
                .as_deref()
                .map(Self::image_url),
            description: persona.card.sheet.description.clone(),
            personality: persona.card.sheet.personality.clone(),
            scenario: persona.card.sheet.scenario.clone(),
            example_dialogue: persona.card.sheet.example_dialogue.clone(),
            secrets: persona.card.sheet.secrets.clone(),
            show_relationships: false,
            relationships: Vec::new(),
            inventory: persona.card.inventory.clone(),
            show_triggers: false,
            trigger_links: Vec::new(),
            edit_actions: Some(edit_actions),
        })
    }

    fn trigger_preview(
        entry: &PreparedWorld<'_>,
        index: usize,
        trigger: &Trigger,
    ) -> WorldsPreviewView {
        WorldsPreviewView::Trigger(TriggerPreviewView {
            world_key: entry.world.key.clone(),
            name: trigger.display_name().to_string(),
            world_name: entry.world.name.clone(),
            position: index + 1,
            total: entry.world.triggers.len(),
            key: trigger.key.clone(),
            direction: trigger
                .narration
                .as_ref()
                .map(|narration| narration.narration_prompt.clone())
                .unwrap_or_default(),
            sentence: Self::trigger_sentence(entry, trigger),
            flags: Self::trigger_flags(entry, trigger),
        })
    }

    fn trigger_flags(entry: &PreparedWorld<'_>, trigger: &Trigger) -> Vec<TriggerFlagView> {
        let mut flags = Vec::new();
        if let Some(character_id) = trigger.character_id.as_deref()
            && !entry.characters.iter().any(|c| c.id == character_id)
        {
            flags.push(TriggerFlagView {
                kind_label: "Character",
                missing_key: character_id.to_string(),
                place_label: "is not in this World",
            });
        }
        if let Some(room_id) = trigger.room_id.as_deref()
            && entry.map.get_room_by_id(room_id).is_none()
        {
            flags.push(TriggerFlagView {
                kind_label: "Room",
                missing_key: room_id.to_string(),
                place_label: "is not on this World’s map",
            });
        }
        flags
    }

    fn trigger_sentence(entry: &PreparedWorld<'_>, trigger: &Trigger) -> TriggerSentenceView {
        let (room_label, room_missing) = match trigger.room_id.as_deref() {
            Some(room_id) => match entry.map.get_room_by_id(room_id) {
                Some(room) => (Some(room.name.clone()), false),
                None => (Some(room_id.to_string()), true),
            },
            None => (None, false),
        };
        let condition = match (
            trigger.character_id.as_deref(),
            trigger.requirement.as_ref(),
        ) {
            (Some(character_id), Some(requirement)) => {
                let (character_label, character_missing) =
                    match entry.characters.iter().find(|c| c.id == character_id) {
                        Some(character) => (character.sheet.name.clone(), false),
                        None => (character_id.to_string(), true),
                    };
                let times = Self::plural(requirement.threshold as usize, "time", "times");
                let comparison_text = match requirement.operator {
                    ComparisonOperator::Eq => times,
                    ComparisonOperator::Lt => format!("fewer than {times}"),
                    ComparisonOperator::Gte => format!("at least {times}"),
                };
                Some(TriggerConditionView {
                    character_label,
                    character_missing,
                    comparison_text,
                })
            }
            _ => None,
        };
        TriggerSentenceView {
            room_label,
            room_missing,
            condition,
            trigger_name: trigger.display_name().to_string(),
            repeat: trigger.repeat,
        }
    }

    fn trigger_selection(world_key: &str, trigger_key: &str) -> String {
        WorldsSelection::Trigger {
            world_key: world_key.to_string(),
            trigger_key: trigger_key.to_string(),
        }
        .encode()
    }

    fn thumb(sheet: &CharacterSheet) -> TreeThumbView {
        let src = sheet.preferred_image().map(Self::image_url);
        let initials = Self::initials(&sheet.name);
        TreeThumbView { src, initials }
    }

    fn image_url(path: &str) -> String {
        if path.starts_with('/') || path.starts_with("http://") || path.starts_with("https://") {
            path.to_string()
        } else {
            format!("/{path}")
        }
    }

    fn initials(name: &str) -> String {
        let collected: String = name
            .split_whitespace()
            .filter_map(|word| word.chars().next())
            .take(2)
            .flat_map(char::to_uppercase)
            .collect();
        if collected.is_empty() {
            "?".to_string()
        } else {
            collected
        }
    }

    fn plural(count: usize, singular: &str, plural: &str) -> String {
        if count == 1 {
            format!("1 {singular}")
        } else {
            format!("{count} {plural}")
        }
    }
}

#[derive(Template)]
#[template(
    source = r##"
<div class="world-form-container" id="world-form-container" data-dialog-form>
    <h2 id="edit-dialog-title">{% if is_edit %}Edit World{% else %}Create New World{% endif %}</h2>

    <form hx-post="{{ form_action }}" hx-swap="none" enctype="application/x-www-form-urlencoded">
        <label>Key: <input type="text" name="key" value="{{ key }}" {% if is_readonly %}readonly{% endif %} required /></label>

        <label>Name: <input type="text" name="name" value="{{ name }}" required /></label>

        <label>Description: <textarea name="description">{{ description }}</textarea></label>

        <label>Global Rules (one per line): <textarea name="global_rules">{{ global_rules }}</textarea></label>

        <label>Default Room Image: <input type="text" name="default_room_image" value="{{ default_room_image }}" /></label>

        <label>Narrator Mode:
            <select name="narrator_mode" aria-describedby="world-mode-perspective-tense-hint">
                {{ narrator_options }}
            </select>
        </label>
        <label>Perspective:
            <select name="narrative_perspective" aria-describedby="world-mode-perspective-tense-hint">
                {{ perspective_options }}
            </select>
        </label>
        <label>Tense:
            <select name="narrative_tense" aria-describedby="world-mode-perspective-tense-hint">
                {{ tense_options }}
            </select>
        </label>
        <p class="form-field-hint" id="world-mode-perspective-tense-hint">New Games in this World start with this Narrator Mode, Perspective and Tense.</p>

        <div class="form-group">
            <label class="checkbox-label"><input type="checkbox" name="options_always_on" value="true" {% if options_always_on %}checked{% endif %} /> Generate options after each narration</label>
        </div>

        <label>Map JSON:
            <textarea name="map_json" class="json-editor" placeholder="{{ map_placeholder }}">{{ map_json }}</textarea>
        </label>

        <label>Scenarios JSON:
            <textarea name="scenarios_json" class="json-editor" placeholder="{{ scenarios_placeholder }}">{{ scenarios_json }}</textarea>
        </label>

        <div class="inline-error-slot" data-error-slot="world-form" hidden></div>
        <div class="form-actions">
            <button type="submit" class="btn-primary">{{ submit_text }}</button>
            <button type="button" class="btn-cyan" data-close-dialog>Cancel</button>
        </div>
    </form>
</div>
"##,
    ext = "html"
)]
pub struct WorldFormTemplate {
    pub is_edit: bool,
    pub key: String,
    pub name: String,
    pub description: String,
    pub global_rules: String,
    pub default_room_image: String,
    pub map_json: String,
    pub scenarios_json: String,
    pub narrator_options: SafeHtml,
    pub perspective_options: SafeHtml,
    pub tense_options: SafeHtml,
    pub options_always_on: bool,
    pub form_action: String,
    pub is_readonly: bool,
    pub map_placeholder: String,
    pub scenarios_placeholder: String,
    pub submit_text: String,
}

impl WorldFormTemplate {
    pub fn from_world_data(
        world: Option<&WorldCard>,
        map: Option<&MapDef>,
        scenarios: &[StartingScenario],
    ) -> Self {
        let is_edit = world.is_some();
        let default_world = WorldCard::default();
        let w = world.unwrap_or(&default_world);

        let map_json_str = map
            .map(|m| serde_json::to_string_pretty(m).unwrap_or_default())
            .unwrap_or_default();

        let scenarios_json_str = if scenarios.is_empty() {
            String::new()
        } else {
            serde_json::to_string_pretty(scenarios).unwrap_or_default()
        };

        let (map_placeholder, scenarios_placeholder) = if is_edit {
            (String::new(), String::new())
        } else {
            (
                r##"Example: {"overworld":{"id":"overworld","name":"Overworld","regions":[]}}"##
                    .to_string(),
                "Example: []".to_string(),
            )
        };

        Self {
            is_edit,
            key: w.key.clone(),
            name: w.name.clone(),
            description: w.description.clone(),
            global_rules: w.global_rules.join("\n"),
            default_room_image: w.default_room_image.clone().unwrap_or_default(),
            map_json: map_json_str,
            scenarios_json: scenarios_json_str,
            narrator_options: select_options_html(SelectOptionView::narrator_modes(
                w.narrator_mode,
            )),
            perspective_options: select_options_html(SelectOptionView::perspectives(
                w.narrative_perspective,
            )),
            tense_options: select_options_html(SelectOptionView::tenses(w.narrative_tense)),
            options_always_on: w.options_always_on,
            form_action: if is_edit {
                format!("/worlds/{}", w.key)
            } else {
                "/worlds".to_string()
            },
            is_readonly: is_edit,
            map_placeholder,
            scenarios_placeholder,
            submit_text: if is_edit {
                "Update World"
            } else {
                "Create World"
            }
            .to_string(),
        }
    }
}
