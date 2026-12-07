use chronicler_engine::adapters::driving::http::games::templates::game_menu::{
    GameMenuSwitchView, GameMenuView, HeaderView, GAME_MENU_SAVED_GAMES,
};
use chronicler_engine::adapters::driving::http::games::templates::games::{
    GameRowView, GamesPagerView, GamesPanelTemplate,
};
use chronicler_engine::domain::model::saved_games_page::{SavedGamesPage, SAVED_GAMES_PAGE_SIZE};

use super::*;

pub(super) fn header_html(games: &StubGames) -> String {
    let settings = stub_game_settings();
    let menu = GameMenuView {
        id: 1,
        display_name: games.active_name.clone(),
        world_name: STUB_WORLD_NAME.to_string(),
        persona_name: STUB_PERSONA_NAME.to_string(),
        narrator_mode: settings.narrator_mode.display_label(),
        perspective: settings.narrative_perspective.display_label(),
        tense: settings.narrative_tense.display_label(),
        saved_games: games
            .saved
            .iter()
            .take(GAME_MENU_SAVED_GAMES as usize)
            .map(|(id, name)| GameMenuSwitchView {
                id: *id,
                display_name: name.clone(),
                world_name: STUB_WORLD_NAME.to_string(),
            })
            .collect(),
    };
    HeaderView::Game(menu).render_html().expect("render header")
}

pub(super) fn games_html(games: &StubGames, requested_page: u64) -> String {
    use askama::Template;

    let row = |id: u64, display_name: &str| GameRowView {
        id,
        display_name: display_name.to_string(),
        world_name: STUB_WORLD_NAME.to_string(),
        persona_name: STUB_PERSONA_NAME.to_string(),
        run_held: false,
    };
    let total = games.saved.len() as u64;
    let page = SavedGamesPage::clamp_page(requested_page, total);
    GamesPanelTemplate {
        active_game: Some(row(1, &games.active_name)),
        saved_games: games
            .saved
            .iter()
            .skip(((page - 1) * SAVED_GAMES_PAGE_SIZE) as usize)
            .take(SAVED_GAMES_PAGE_SIZE as usize)
            .map(|(id, name)| row(*id, name))
            .collect(),
        pager: GamesPagerView::new(page, SavedGamesPage::page_count_of(total)),
        worlds: new_game_worlds(),
    }
    .render()
    .expect("render the Games panel")
}
