//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use std::str::FromStr;

use askama::Template;
use axum::{
    extract::{Form, Path, State},
    response::Response,
};

use crate::adapters::driving::http::AppState;
use crate::application::errors::ApplicationError;
use crate::domain::model::game::{Game, GameId, GameSettings, PresetSelection};
use crate::domain::model::prompt_preset::PresetType;
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense, NarratorMode};
use crate::domain::model::world::WorldCard;
use crate::error::EngineError;

use crate::adapters::driving::http::games::templates::game_settings::{
    GameSettingsFormKind, GameSettingsFormTemplate, NoWorldTemplate, PersonaChoiceView,
    PresetLibraries, WorldChoiceView,
};
use crate::adapters::driving::http::games::templates::game_menu::{
    GameMenuView, HeaderView, GAME_MENU_SAVED_GAMES,
};
use crate::adapters::driving::http::games::templates::games::{GamesPagerView, GamesPanelTemplate};
use crate::adapters::driving::http::utils::fragment::render_response;
use crate::adapters::driving::http::utils::error::{AnswerPolicy, not_found_answer, answer_for_error};
use crate::adapters::driving::http::utils::response::ok;
use crate::adapters::driving::http::utils::view_mappers::game_to_view;

const NO_ACTIVE_GAME: &str = "No active game";
const UNREADABLE_GAME: &str = "Unknown";

/// A header that cannot read the active Game shows a plain line, so the rest of the
/// screen still loads.
pub fn render_header(state: &AppState, active_id: Option<GameId>) -> Result<String, EngineError> {
    let Some(game_id) = active_id else {
        return HeaderView::Plain(NO_ACTIVE_GAME.to_string()).render_html();
    };
    let header = match game_menu_view(state, game_id) {
        Ok(menu) => HeaderView::Game(menu),
        Err(error) => {
            tracing::warn!("header: the Game menu could not be read: {error}");
            HeaderView::Plain(UNREADABLE_GAME.to_string())
        }
    };
    header.render_html()
}

fn game_menu_view(state: &AppState, game_id: GameId) -> Result<GameMenuView, ApplicationError> {
    let game = state
        .game_catalogue
        .game(game_id)?
        .ok_or(ApplicationError::Engine(EngineError::GameNotFound(
            game_id.0,
        )))?;
    let saved = state
        .game_catalogue
        .newest_saved_games(game_id, GAME_MENU_SAVED_GAMES)?;
    Ok(GameMenuView::new(&game, &saved))
}

pub fn render_games_panel(
    state: &AppState,
    active_id: Option<GameId>,
    requested_page: u64,
) -> Result<String, EngineError> {
    let active_game = match active_id {
        Some(game_id) => state
            .game_catalogue
            .game(game_id)
            .map_err(ApplicationError::into_engine_error)?,
        None => None,
    };
    let saved = state
        .game_catalogue
        .saved_games_page(active_id, requested_page)
        .map_err(ApplicationError::into_engine_error)?;

    let view_of = |game: Game| {
        let run_held = state.game_view_query.autoplay_holds(GameId(game.id));
        game_to_view(game, run_held)
    };
    let active_game = active_game.map(view_of);
    let saved_games: Vec<_> = saved.games.into_iter().map(view_of).collect();

    let worlds = state
        .world_catalogue
        .list_worlds()
        .map_err(ApplicationError::into_engine_error)?;

    GamesPanelTemplate {
        active_game,
        saved_games,
        pager: GamesPagerView::new(saved.page, saved.page_count),
        worlds,
    }
    .render()
    .map_err(|e| EngineError::Template(format!("Template error: {e}")))
}

fn persona_choices(state: &AppState) -> Vec<PersonaChoiceView> {
    match state.persona_catalogue.list_personas() {
        Ok(personas) => personas,
        Err(e) => {
            tracing::warn!("Failed to load personas: {e}");
            Vec::new()
        }
    }
    .into_iter()
    .map(|persona| PersonaChoiceView {
        key: persona.key,
        name: persona.sheet.name,
        description: persona.sheet.description,
    })
    .collect()
}

fn preset_libraries(state: &AppState) -> Result<PresetLibraries, ApplicationError> {
    let presets = &state.prompt_preset_service;
    Ok(PresetLibraries {
        system: presets.list_presets(PresetType::System)?,
        quantifier: presets.list_presets(PresetType::Quantifier)?,
        impersonate: presets.list_presets(PresetType::Impersonate)?,
        options: presets.list_presets(PresetType::Options)?,
    })
}

fn game_settings_form(
    state: &AppState,
    game: Game,
) -> Result<GameSettingsFormTemplate, ApplicationError> {
    let libraries = preset_libraries(state)?;
    let defaults = state.game_catalogue.settings_defaults()?;
    let held = state.game_view_query.autoplay_holds(GameId(game.id));
    let settings = GameSettings::of_game(&game);
    let kind = GameSettingsFormKind::Edit {
        game_id: game.id,
        world_name: game.world_name,
        persona_name: game.persona_name,
        held,
    };
    Ok(GameSettingsFormTemplate::new(
        kind,
        game.display_name,
        &settings,
        &libraries,
        &defaults,
    ))
}

fn new_game_form(
    state: &AppState,
    worlds: &[WorldCard],
    first: &WorldCard,
) -> Result<GameSettingsFormTemplate, ApplicationError> {
    let libraries = preset_libraries(state)?;
    let defaults = state.game_catalogue.settings_defaults()?;
    let kind = GameSettingsFormKind::New {
        worlds: worlds
            .iter()
            .map(|world| WorldChoiceView::new(world, &defaults))
            .collect(),
        personas: persona_choices(state),
    };
    Ok(GameSettingsFormTemplate::new(
        kind,
        String::new(),
        &defaults.of_world(first),
        &libraries,
        &defaults,
    ))
}

pub async fn game_settings_form_handler(
    State(state): State<AppState>,
    Path(id): Path<u64>,
) -> Response<axum::body::Body> {
    let game = match state.game_catalogue.game(GameId(id)) {
        Ok(Some(game)) => game,
        Ok(None) => return not_found_answer("Game not found"),
        Err(e) => return answer_for_error(e, None, AnswerPolicy::EngineText),
    };
    match game_settings_form(&state, game) {
        Ok(template) => render_response(&template),
        Err(e) => answer_for_error(e, None, AnswerPolicy::EngineText),
    }
}

pub async fn new_game_form_handler(State(state): State<AppState>) -> Response<axum::body::Body> {
    let worlds = match state.game_catalogue.worlds_for_new_game() {
        Ok(worlds) => worlds,
        Err(e) => return answer_for_error(e, None, AnswerPolicy::EngineText),
    };
    let Some(first) = worlds.first() else {
        return render_response(&NoWorldTemplate);
    };
    match new_game_form(&state, &worlds, first) {
        Ok(template) => render_response(&template),
        Err(e) => answer_for_error(e, None, AnswerPolicy::EngineText),
    }
}

/// A browser posts the "Generate options after each narration" checkbox only when it is checked.
#[derive(Debug, Default, serde::Deserialize)]
pub struct GameSettingsFields {
    #[serde(default)]
    pub narrator_mode: Option<String>,
    #[serde(default)]
    pub narrative_perspective: Option<String>,
    #[serde(default)]
    pub narrative_tense: Option<String>,
    #[serde(default)]
    pub system_preset_id: Option<String>,
    #[serde(default)]
    pub quantifier_preset_id: Option<String>,
    #[serde(default)]
    pub impersonate_preset_id: Option<String>,
    #[serde(default)]
    pub options_preset_id: Option<String>,
    #[serde(default)]
    pub options_always_on: Option<String>,
}

impl GameSettingsFields {
    fn names_no_setting(&self) -> bool {
        self.narrator_mode.is_none()
            && self.narrative_perspective.is_none()
            && self.narrative_tense.is_none()
            && self.system_preset_id.is_none()
            && self.quantifier_preset_id.is_none()
            && self.impersonate_preset_id.is_none()
            && self.options_preset_id.is_none()
            && self.options_always_on.is_none()
    }

    fn read(self) -> Result<GameSettings, ApplicationError> {
        let incomplete = || ApplicationError::validation("The Game settings are incomplete");
        let parse_failure = |e: String| ApplicationError::validation(e);
        let narrator_mode = NarratorMode::from_str(&self.narrator_mode.ok_or_else(incomplete)?)
            .map_err(parse_failure)?;
        let narrative_perspective =
            NarrativePerspective::from_str(&self.narrative_perspective.ok_or_else(incomplete)?)
                .map_err(parse_failure)?;
        let narrative_tense =
            NarrativeTense::from_str(&self.narrative_tense.ok_or_else(incomplete)?)
                .map_err(parse_failure)?;
        let presets = PresetSelection::new(
            self.system_preset_id.ok_or_else(incomplete)?,
            self.quantifier_preset_id.ok_or_else(incomplete)?,
            self.impersonate_preset_id.ok_or_else(incomplete)?,
            self.options_preset_id.ok_or_else(incomplete)?,
        );
        let options_always_on = match self.options_always_on {
            None => false,
            Some(value) => value.parse::<bool>().map_err(|_| {
                ApplicationError::validation(format!(
                    "Invalid value for Generate options after each narration: {value}"
                ))
            })?,
        };
        Ok(GameSettings {
            narrator_mode,
            narrative_perspective,
            narrative_tense,
            presets,
            options_always_on,
        })
    }
}

#[derive(Debug, serde::Deserialize)]
pub struct CreateGameForm {
    pub world_key: String,
    pub persona_key: String,
    #[serde(default)]
    pub display_name: Option<String>,
    #[serde(flatten)]
    pub settings: GameSettingsFields,
}

pub async fn create_game_handler(
    State(state): State<AppState>,
    Form(form): Form<CreateGameForm>,
) -> Result<Response, ApplicationError> {
    let settings = if form.settings.names_no_setting() {
        None
    } else {
        Some(form.settings.read()?)
    };
    state.game_catalogue.create_game(
        &form.world_key,
        &form.persona_key,
        form.display_name.as_deref(),
        settings,
    )?;
    Ok(ok(""))
}

/// The row button may name a Game that is gone, so a failed read gives `None`.
fn display_name_of_game(state: &AppState, id: u64) -> Option<String> {
    state
        .game_catalogue
        .game(GameId(id))
        .ok()
        .flatten()
        .map(|game| game.display_name)
}

pub async fn switch_game_handler(State(state): State<AppState>, Path(id): Path<u64>) -> Response {
    match state.game_catalogue.switch_game(id) {
        Ok(()) => ok(""),
        Err(e) => answer_for_error(
            e,
            display_name_of_game(&state, id),
            AnswerPolicy::EngineText,
        ),
    }
}

pub async fn delete_game_handler(State(state): State<AppState>, Path(id): Path<u64>) -> Response {
    match state.game_catalogue.delete_game(id) {
        Ok(()) => ok(""),
        Err(e) => answer_for_error(
            e,
            display_name_of_game(&state, id),
            AnswerPolicy::GenericText,
        ),
    }
}

#[derive(Debug, serde::Deserialize)]
pub struct SaveGameSettingsForm {
    #[serde(default)]
    pub display_name: String,
    #[serde(flatten)]
    pub settings: GameSettingsFields,
}

pub async fn save_game_settings_handler(
    State(state): State<AppState>,
    Path(id): Path<u64>,
    Form(form): Form<SaveGameSettingsForm>,
) -> Response {
    let result = form.settings.read().and_then(|settings| {
        state
            .game_catalogue
            .save_game_settings(id, &form.display_name, settings)
    });
    game_settings_save_result(result)
}

/// A saved setting answers nothing, because the Games panel loads the new value.
/// A refusal answers a non-2xx error fragment, which the notice reports.
fn game_settings_save_result(result: Result<Game, ApplicationError>) -> Response {
    match result {
        Ok(_) => ok(""),
        Err(e) => answer_for_error(e, None, AnswerPolicy::EngineText),
    }
}
