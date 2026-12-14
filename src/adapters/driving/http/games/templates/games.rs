//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;

pub const RESET_CONFIRMATION: &str = "Reset this Game? The story so far is deleted, and the story starts again from the opening. The Display name and the Game settings are kept.";

pub struct GameRowView {
    pub id: u64,
    pub display_name: String,
    pub world_name: String,
    pub persona_name: String,
    pub run_held: bool,
    pub settings_held: bool,
}

pub struct GamesPagerView {
    pub page: u64,
    pub page_count: u64,
    pub previous_page: u64,
    pub next_page: u64,
    pub previous_disabled: bool,
    pub next_disabled: bool,
}

impl GamesPagerView {
    pub fn new(page: u64, page_count: u64) -> Option<Self> {
        (page_count > 1).then(|| Self {
            page,
            page_count,
            previous_page: page.saturating_sub(1).max(1),
            next_page: (page + 1).min(page_count),
            previous_disabled: page <= 1,
            next_disabled: page >= page_count,
        })
    }
}

#[derive(Template)]
#[template(
    source = r##"
{% macro run_badge(run_held) %}{% if run_held %}<span class="run-badge" title="An Autoplay run holds this game"><svg class="icon icon-spin" aria-hidden="true"><use href="#i-loader-circle"/></svg> Autoplay</span>{% endif %}{% endmacro %}
{% macro saved_flag(id) %}<span class="saved-flag game-saved-flag" id="game-row-saved-{{ id }}" data-keep="data-saved"></span>{% endmacro %}
{% macro settings_buttons(id) %}<button type="button" class="btn-cyan" id="game-rename-open-{{ id }}" data-select-text hx-get="/fragment/games/{{ id }}/settings" hx-target="#edit-dialog-body" hx-swap="innerHTML">Rename</button>
            <button type="button" class="btn-cyan" id="game-settings-open-{{ id }}" hx-get="/fragment/games/{{ id }}/settings" hx-target="#edit-dialog-body" hx-swap="innerHTML">Settings</button>{% endmacro %}
<div class="games-section">
    <h2>Active Game</h2>
    {% match active_game %}
    {% when Some(game) %}
    <div class="game-item active" id="game-row-{{ game.id }}"{% if game.run_held %} data-run-held{% endif %}{% if game.settings_held %} data-settings-held{% endif %}>
        <div class="active-game-info">
            <span class="game-name">{{ game.display_name }}</span>
            <span class="world-badge">{{ game.world_name }}</span>
            <span class="persona-badge">{{ game.persona_name }}</span>{{ run_badge(game.run_held) }}
            {{ saved_flag(game.id) }}
        </div>
        <div class="game-actions">
            {{ settings_buttons(game.id) }}
            <button class="btn-reset-small" data-shows-game-tab hx-post="/reset" hx-confirm="{{ RESET_CONFIRMATION }}" hx-swap="none" title="Reset game" aria-label="Reset game"><svg class="icon" aria-hidden="true"><use href="#i-rotate-ccw"/></svg></button>
        </div>
    </div>
    {% when None %}
    <div class="game-item"><span class="game-name">No active game</span></div>
    {% endmatch %}
</div>

<div class="games-section new-game-section">
    {% if !has_worlds %}
    <h2>New Game</h2>
    <div class="games-empty">No worlds available. Create a world first.</div>
    {% else %}
    <button type="button" class="btn-cyan" id="game-new-open" hx-get="/fragment/games/new" hx-target="#edit-dialog-body" hx-swap="innerHTML">New Game</button>
    {% endif %}
</div>

<div class="games-section">
    <h2>Saved Games</h2>
    <div class="games-list">
        {% if saved_games.is_empty() %}
        <div class="games-empty">No other saved games.</div>
        {% else %}
        {% for game in saved_games %}
        <div class="game-item" id="game-row-{{ game.id }}" data-id="{{ game.id }}"{% if game.run_held %} data-run-held{% endif %}{% if game.settings_held %} data-settings-held{% endif %}>
            <span class="game-name">{{ game.display_name }}</span>
            <span class="world-badge">{{ game.world_name }}</span>
            <span class="persona-badge">{{ game.persona_name }}</span>{{ run_badge(game.run_held) }}
            {{ saved_flag(game.id) }}
            <div class="game-actions">
                {{ settings_buttons(game.id) }}
                <button class="btn-primary" data-shows-game-tab hx-post="/games/{{ game.id }}/switch" hx-swap="none">Switch</button>
                <button class="btn-danger" hx-post="/games/{{ game.id }}/delete" hx-swap="none" hx-confirm="Delete this Game? This cannot be undone.">Delete</button>
            </div>
        </div>
        {% endfor %}
        {% endif %}
    </div>
    {% if let Some(pager) = pager %}
    <nav class="games-pager" aria-label="Saved Games pages">
        <button type="button" class="btn-cyan games-page-previous" data-page="{{ pager.previous_page }}"{% if pager.previous_disabled %} aria-disabled="true"{% endif %}>Previous</button>
        <span class="games-page-position">Page {{ pager.page }} of {{ pager.page_count }}</span>
        <button type="button" class="btn-cyan games-page-next" data-page="{{ pager.next_page }}"{% if pager.next_disabled %} aria-disabled="true"{% endif %}>Next</button>
    </nav>
    {% endif %}
</div>
"##,
    ext = "html"
)]
pub struct GamesPanelTemplate {
    pub active_game: Option<GameRowView>,
    pub saved_games: Vec<GameRowView>,
    pub pager: Option<GamesPagerView>,
    pub has_worlds: bool,
}
