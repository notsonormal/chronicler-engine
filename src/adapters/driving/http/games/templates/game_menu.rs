//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;

use crate::domain::model::game::Game;
use crate::error::EngineError;

/// The number of saved Games in the Switch Game section of the Game menu.
pub const GAME_MENU_SAVED_GAMES: u64 = 3;

pub struct GameMenuSwitchView {
    pub id: u64,
    pub display_name: String,
    pub world_name: String,
}

impl GameMenuSwitchView {
    pub fn of_game(game: &Game) -> Self {
        Self {
            id: game.id,
            display_name: game.display_name.clone(),
            world_name: game.world_name.clone(),
        }
    }
}

pub struct GameMenuView {
    pub id: u64,
    pub display_name: String,
    pub world_name: String,
    pub persona_name: String,
    pub narrator_mode: &'static str,
    pub perspective: &'static str,
    pub tense: &'static str,
    pub saved_games: Vec<GameMenuSwitchView>,
}

impl GameMenuView {
    pub fn new(game: &Game, saved_games: &[Game]) -> Self {
        Self {
            id: game.id,
            display_name: game.display_name.clone(),
            world_name: game.world_name.clone(),
            persona_name: game.persona_name.clone(),
            narrator_mode: game.narrator_mode.display_label(),
            perspective: game.narrative_perspective.display_label(),
            tense: game.narrative_tense.display_label(),
            saved_games: saved_games
                .iter()
                .map(GameMenuSwitchView::of_game)
                .collect(),
        }
    }
}

pub enum HeaderView {
    /// A line in place of the menu: no active Game, or one that could not be read.
    Plain(String),
    /// The Game menu of the active Game.
    Game(GameMenuView),
}

impl HeaderView {
    pub fn render_html(self) -> Result<String, EngineError> {
        HeaderTemplate { header: self }
            .render()
            .map_err(|e| EngineError::Template(e.to_string()))
    }
}

// The menu is open while it lacks `hidden`. A screen load keeps `hidden` on the menu
// and `aria-expanded` on the button through `data-keep`, so a load does not close an
// open menu. Each item that opens the edit dialog names `#game-menu-button` in
// `data-return-focus`, because the item is hidden when the dialog it opened closes.
#[derive(Template)]
#[template(
    source = r##"<span class="game-title">Chronicler Engine</span>
{%- match header %}
{%- when HeaderView::Plain with (name) %}<span class="game-name">{{ name }}</span>
{%- when HeaderView::Game with (menu) %}
<div class="game-menu-anchor">
<button type="button" class="game-menu-button" id="game-menu-button" aria-haspopup="menu" aria-controls="game-menu" aria-expanded="false" data-keep="aria-expanded"><span class="game-name">{{ menu.display_name }}</span><svg class="icon" aria-hidden="true"><use href="#i-chevron-down"/></svg></button>
<div class="game-menu" id="game-menu" role="menu" aria-labelledby="game-menu-button" aria-describedby="game-menu-head" hidden data-keep="hidden">
    <div class="game-menu-head" id="game-menu-head" role="presentation">
        <div class="game-menu-place" id="game-menu-place">{{ menu.world_name }} · {{ menu.persona_name }}</div>
        <div class="game-menu-narration-line" id="game-menu-narration-line">{{ menu.narrator_mode }} · {{ menu.perspective }} · {{ menu.tense }}</div>
    </div>
    <button type="button" role="menuitem" tabindex="-1" class="game-menu-item" id="game-menu-rename" data-select-text data-return-focus="game-menu-button" hx-get="/fragment/games/{{ menu.id }}/settings" hx-target="#edit-dialog-body" hx-swap="innerHTML"><svg class="icon" aria-hidden="true"><use href="#i-pencil"/></svg><span>Rename</span></button>
    <button type="button" role="menuitem" tabindex="-1" class="game-menu-item" id="game-menu-settings" data-return-focus="game-menu-button" hx-get="/fragment/games/{{ menu.id }}/settings" hx-target="#edit-dialog-body" hx-swap="innerHTML"><svg class="icon" aria-hidden="true"><use href="#i-sliders"/></svg><span>Game settings…</span></button>
    <div class="game-menu-separator" role="separator"></div>
    <button type="button" role="menuitem" tabindex="-1" class="game-menu-item" id="game-menu-new" data-return-focus="game-menu-button" hx-get="/fragment/games/new" hx-target="#edit-dialog-body" hx-swap="innerHTML"><svg class="icon" aria-hidden="true"><use href="#i-plus"/></svg><span>New Game…</span></button>
    {%- if !menu.saved_games.is_empty() %}
    <div class="game-menu-label" id="game-menu-switch-label" role="presentation">Switch Game</div>
    <div role="group" id="game-menu-switch-group" aria-labelledby="game-menu-switch-label">
    {%- for game in menu.saved_games %}
    <button type="button" role="menuitem" tabindex="-1" class="game-menu-item game-menu-switch" id="game-menu-switch-{{ game.id }}" data-shows-game-tab hx-post="/games/{{ game.id }}/switch" hx-swap="none"><span class="game-menu-switch-name">{{ game.display_name }}</span> <span class="game-menu-sub">{{ game.world_name }}</span> <span class="game-menu-go">Switch</span></button>
    {%- endfor %}
    </div>
    {%- endif %}
    <button type="button" role="menuitem" tabindex="-1" class="game-menu-item game-menu-all" id="game-menu-all-games" data-opens-tab="games"><span>All saved Games…</span></button>
    <div class="game-menu-separator" role="separator"></div>
    <button type="button" role="menuitem" tabindex="-1" class="game-menu-item game-menu-danger" id="game-menu-reset" data-shows-game-tab hx-post="/reset" hx-confirm="{{ crate::adapters::driving::http::games::templates::games::RESET_CONFIRMATION }}" hx-swap="none"><svg class="icon" aria-hidden="true"><use href="#i-rotate-ccw"/></svg><span>Reset Game…</span> <span class="game-menu-sub">Start the story again. Keeps the name and the settings.</span></button>
</div>
</div>
{%- endmatch %}"##,
    ext = "html"
)]
struct HeaderTemplate {
    header: HeaderView,
}
