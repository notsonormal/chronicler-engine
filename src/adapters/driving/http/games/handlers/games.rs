//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;
use axum::{
    extract::{Form, Path, State},
    response::Response,
};

use crate::adapters::driving::http::AppState;
use crate::application::errors::{ApplicationError, MissingRecord};
use crate::application::generation::gate::{Busy, BusySnapshot};
use crate::domain::model::game::{DisplayName, Game, GameId, GameSettingsDefaults};
use crate::domain::model::prompt_preset::PresetType;
use crate::domain::model::world::WorldCard;
use crate::error::EngineError;

use crate::adapters::driving::http::games::forms::GameSettingsFields;
use crate::adapters::driving::http::utils::current_game::ActiveGameOfRequest;
use crate::adapters::driving::http::games::templates::game_settings::{
    GameSettingsFormKind, GameSettingsFormTemplate, NoWorldTemplate, PersonaChoiceView,
    PersonaPickerView, WorldChoiceView,
};
use crate::adapters::driving::http::view_models::PresetLibraries;
use crate::adapters::driving::http::games::templates::games::{GamesPagerView, GamesPanelTemplate};
use crate::adapters::driving::http::games::templates::header::HeaderTemplate;
use crate::adapters::driving::http::utils::fragment::render_response;
use crate::adapters::driving::http::utils::error::{answer_for_error, not_found_answer};
use crate::adapters::driving::http::utils::response::ok;
use crate::adapters::driving::http::utils::view_mappers::game_to_view;

const NO_ACTIVE_GAME: &str = "No active game";
const UNREADABLE_GAME: &str = "Unknown";

/// Falls back to `Unknown` on read failure so the rest of the screen still loads.
pub fn render_header(
    active_id: Option<GameId>,
    active_game: Option<&Result<Option<Game>, ApplicationError>>,
) -> Result<String, ApplicationError> {
    let line = match (active_id, active_game) {
        (None, _) => NO_ACTIVE_GAME.to_string(),
        (_, Some(Ok(Some(game)))) => game.display_name.clone(),
        (Some(game_id), None | Some(Ok(None))) => {
            tracing::warn!("header: the active Game {} is missing", game_id.0);
            UNREADABLE_GAME.to_string()
        }
        (Some(game_id), Some(Err(error))) => {
            tracing::warn!(
                "header: the active Game {} could not be read: {error}",
                game_id.0
            );
            UNREADABLE_GAME.to_string()
        }
    };
    HeaderTemplate { line }
        .render()
        .map_err(|e| EngineError::Template(e.to_string()).into())
}

pub fn render_games_panel(
    state: &AppState,
    active_id: Option<GameId>,
    active_game: Option<&Result<Option<Game>, ApplicationError>>,
    requested_page: u64,
    busy: &BusySnapshot,
) -> Result<String, String> {
    let active_game = match active_game {
        None => None,
        Some(Ok(game)) => game.clone(),
        Some(Err(error)) => return Err(error.to_string()),
    };
    let saved = state
        .game_catalogue
        .saved_games_page(active_id, requested_page)
        .map_err(|e| e.to_string())?;

    let view_of = |game: Game| {
        let game_id = GameId(game.id);
        let run_held = busy.autoplay_holds(game_id);
        let settings_held = busy
            .of(Some(game_id))
            .is_some_and(Busy::locks_game_settings);
        game_to_view(game, run_held, settings_held)
    };
    let active_game = active_game.map(view_of);
    let saved_games: Vec<_> = saved.games.into_iter().map(view_of).collect();

    let has_worlds = !state
        .world_catalogue
        .list_worlds()
        .map_err(|e| e.to_string())?
        .is_empty();

    GamesPanelTemplate {
        active_game,
        saved_games,
        pager: GamesPagerView::new(saved.page, saved.page_count),
        has_worlds,
    }
    .render()
    .map_err(|e| format!("Template error: {e}"))
}

fn persona_choices(state: &AppState) -> Result<Vec<PersonaChoiceView>, ApplicationError> {
    Ok(state
        .persona_catalogue
        .list_personas()?
        .into_iter()
        .map(|persona| PersonaChoiceView {
            key: persona.card.key,
            world_key: persona.world_key,
            name: persona.card.sheet.name,
            description: persona.card.sheet.description,
        })
        .collect())
}

fn presets_and_defaults(
    state: &AppState,
) -> Result<(PresetLibraries, GameSettingsDefaults), ApplicationError> {
    let presets = &state.prompt_preset_service;
    let libraries = PresetLibraries {
        system: presets.list_presets(PresetType::System)?,
        quantifier: presets.list_presets(PresetType::Quantifier)?,
        objective_check: presets.list_presets(PresetType::ObjectiveCheck)?,
        impersonate: presets.list_presets(PresetType::Impersonate)?,
        options: presets.list_presets(PresetType::Options)?,
    };
    Ok((libraries, state.game_catalogue.settings_defaults()?))
}

fn game_settings_form(
    state: &AppState,
    game: Game,
) -> Result<GameSettingsFormTemplate, ApplicationError> {
    let (libraries, defaults) = presets_and_defaults(state)?;
    let held = state
        .game_view_query
        .busy(GameId(game.id))
        .is_some_and(|busy| busy.locks_game_settings());
    let settings = game.settings.clone();
    let kind = GameSettingsFormKind::Edit {
        game_id: game.id,
        display_name: game.display_name,
        world_name: game.world_name,
        persona_name: game.persona_name,
        held,
    };
    Ok(GameSettingsFormTemplate::new(
        kind, &settings, &libraries, &defaults,
    ))
}

fn new_game_form(
    state: &AppState,
    worlds: &[WorldCard],
) -> Result<Option<GameSettingsFormTemplate>, ApplicationError> {
    let Some(first_world) = worlds.first() else {
        return Ok(None);
    };
    let (libraries, defaults) = presets_and_defaults(state)?;
    let kind = GameSettingsFormKind::New {
        worlds: worlds
            .iter()
            .map(|world| WorldChoiceView::new(world, &defaults))
            .collect(),
        first_world_description: first_world.description.clone(),
        persona_picker: PersonaPickerView::from_choices(&persona_choices(state)?, &first_world.key),
    };
    Ok(Some(GameSettingsFormTemplate::new(
        kind,
        &defaults.of_world(first_world),
        &libraries,
        &defaults,
    )))
}

pub async fn game_settings_form_handler(
    State(state): State<AppState>,
    Path(id): Path<u64>,
) -> Response<axum::body::Body> {
    let game = match state.game_catalogue.game(GameId(id)) {
        Ok(Some(game)) => game,
        Ok(None) => return not_found_answer(MissingRecord::Game),
        Err(e) => return answer_for_error(e, None),
    };
    match game_settings_form(&state, game) {
        Ok(template) => render_response(&template),
        Err(e) => answer_for_error(e, None),
    }
}

pub async fn new_game_form_handler(
    State(state): State<AppState>,
    active: ActiveGameOfRequest,
) -> Response<axum::body::Body> {
    let form = state
        .game_catalogue
        .worlds_for_new_game(active.game())
        .and_then(|worlds| new_game_form(&state, &worlds));
    match form {
        Ok(Some(template)) => render_response(&template),
        Ok(None) => render_response(&NoWorldTemplate),
        Err(e) => answer_for_error(e, None),
    }
}

#[derive(Debug, serde::Deserialize)]
pub struct CreateGameForm {
    #[serde(default)]
    pub world_key: String,
    #[serde(default)]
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
    let settings = form.settings.read()?;
    state.game_catalogue.create_game(
        &form.world_key,
        &form.persona_key,
        form.display_name.as_deref().and_then(DisplayName::parse),
        Some(settings),
    )?;
    Ok(ok(""))
}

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
        Err(e) => answer_for_error(e, display_name_of_game(&state, id)),
    }
}

pub async fn delete_game_handler(State(state): State<AppState>, Path(id): Path<u64>) -> Response {
    match state.game_catalogue.delete_game(id) {
        Ok(()) => ok(""),
        Err(e) => answer_for_error(e, display_name_of_game(&state, id)),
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
    match result {
        Ok(()) => ok(""),
        Err(e) => answer_for_error(e, None),
    }
}
