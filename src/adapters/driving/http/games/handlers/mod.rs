//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

mod games;

pub use self::games::{
    render_games_panel, render_header, create_game_handler, delete_game_handler,
    game_settings_form_handler, new_game_form_handler, save_game_settings_handler,
    switch_game_handler, CreateGameForm, GameSettingsFields, SaveGameSettingsForm,
};
