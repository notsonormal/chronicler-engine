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
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense, NarratorMode};
use crate::error::EngineError;

use crate::adapters::driving::http::games::templates::games::{
    GamePostureTemplate, GameRenameFormTemplate, GamesPagerView, GamesPanelTemplate,
    NewGameFormTemplate, PersonaRowView,
};
use crate::adapters::driving::http::utils::fragment::render_response;
use crate::adapters::driving::http::utils::error::{AnswerPolicy, not_found_answer, answer_for_error};
use crate::adapters::driving::http::utils::response::ok;
use crate::adapters::driving::http::utils::view_mappers::game_to_view;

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

    let posture_html = match &active_game {
        Some(game) => posture_controls_html(state, game)
            .map_err(|e| EngineError::Template(format!("Template error: {e}")))?,
        None => String::new(),
    };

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
        posture_html,
    }
    .render()
    .map_err(|e| EngineError::Template(format!("Template error: {e}")))
}

fn persona_rows(state: &AppState) -> Vec<PersonaRowView> {
    match state.persona_catalogue.list_personas() {
        Ok(p) => p,
        Err(e) => {
            tracing::warn!("Failed to load personas: {e}");
            Vec::new()
        }
    }
    .into_iter()
    .map(|p| PersonaRowView {
        key: p.key,
        name: p.sheet.name,
    })
    .collect()
}

pub async fn rename_game_form_handler(
    State(state): State<AppState>,
    Path(id): Path<u64>,
) -> Response<axum::body::Body> {
    match state.game_catalogue.game(GameId(id)) {
        Ok(Some(game)) => render_response(&GameRenameFormTemplate {
            id: game.id,
            display_name: game.display_name,
        }),
        Ok(None) => not_found_answer("Game not found"),
        Err(e) => answer_for_error(e, None, AnswerPolicy::EngineText),
    }
}

pub async fn new_game_form_handler(State(state): State<AppState>) -> Response<axum::body::Body> {
    let worlds = match state.world_catalogue.list_worlds() {
        Ok(worlds) => worlds,
        Err(e) => return answer_for_error(e, None, AnswerPolicy::EngineText),
    };
    render_response(&NewGameFormTemplate {
        worlds,
        personas: persona_rows(&state),
    })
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

#[derive(Debug, serde::Deserialize)]
pub struct RenameGameForm {
    pub display_name: String,
}

pub async fn rename_game_handler(
    State(state): State<AppState>,
    Path(id): Path<u64>,
    Form(form): Form<RenameGameForm>,
) -> Result<Response, ApplicationError> {
    state.game_catalogue.rename_game(id, &form.display_name)?;
    Ok(ok(""))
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

#[derive(Debug, serde::Deserialize)]
pub struct GameModeForm {
    pub narrator_mode: String,
}

#[derive(Debug, serde::Deserialize)]
pub struct GamePostureForm {
    pub narrative_perspective: String,
    pub narrative_tense: String,
}

#[derive(Debug, serde::Deserialize)]
pub struct GamePresetsForm {
    pub system_preset_id: String,
    pub quantifier_preset_id: String,
    pub impersonate_preset_id: String,
    pub options_preset_id: String,
}

pub async fn switch_game_mode_handler(
    State(state): State<AppState>,
    Path(id): Path<u64>,
    Form(form): Form<GameModeForm>,
) -> Response {
    let mode = NarratorMode::from_str(&form.narrator_mode);
    let game = match mode {
        Ok(mode) => state.game_catalogue.switch_mode(id, mode),
        Err(e) => Err(ApplicationError::validation(e)),
    };
    game_settings_save_result(game)
}

pub async fn update_game_posture_handler(
    State(state): State<AppState>,
    Path(id): Path<u64>,
    Form(form): Form<GamePostureForm>,
) -> Response {
    let perspective = NarrativePerspective::from_str(&form.narrative_perspective);
    let tense = NarrativeTense::from_str(&form.narrative_tense);
    let result = match (perspective, tense) {
        (Ok(perspective), Ok(tense)) => state.game_catalogue.set_posture(id, perspective, tense),
        (Err(e), _) | (_, Err(e)) => Err(ApplicationError::validation(e)),
    };
    game_settings_save_result(result)
}

pub async fn update_game_presets_handler(
    State(state): State<AppState>,
    Path(id): Path<u64>,
    Form(form): Form<GamePresetsForm>,
) -> Response {
    let result = state.game_catalogue.set_preset_selection(
        id,
        PresetSelection::new(
            form.system_preset_id,
            form.quantifier_preset_id,
            form.impersonate_preset_id,
            form.options_preset_id,
        ),
    );
    game_settings_save_result(result)
}

/// A saved setting answers nothing, because the Games panel loads the new value. A refusal
/// answers a non-2xx error fragment, which the notice reports.
fn game_settings_save_result(result: Result<Game, ApplicationError>) -> Response {
    match result {
        Ok(_) => ok(""),
        Err(e) => answer_for_error(e, None, AnswerPolicy::EngineText),
    }
}

/// The posture controls still render on a preset-load failure, because the
/// auto-saves depend on them.
fn posture_controls_html(state: &AppState, game: &Game) -> askama::Result<String> {
    let (libraries, preset_load_error) = match load_preset_libraries(state) {
        Ok(libraries) => (libraries, None),
        Err(e) => (Default::default(), Some(e.to_string())),
    };
    let [system, quantifier, impersonate, options] = libraries;

    let view_only = state.game_view_query.autoplay_holds(GameId(game.id));
    let mut template = GamePostureTemplate::from_game(
        game,
        &system,
        &quantifier,
        &impersonate,
        &options,
        view_only,
    );
    template.preset_load_error = preset_load_error;
    template.render()
}

/// The order matches the library parameters of [`GamePostureTemplate::from_game`].
const PRESET_PICKER_TYPES: [PresetType; 4] = [
    PresetType::System,
    PresetType::Quantifier,
    PresetType::Impersonate,
    PresetType::Options,
];

fn load_preset_libraries(
    state: &AppState,
) -> Result<[Vec<PromptPreset>; PRESET_PICKER_TYPES.len()], EngineError> {
    let mut libraries: [Vec<PromptPreset>; PRESET_PICKER_TYPES.len()] = Default::default();
    for (slot, preset_type) in libraries.iter_mut().zip(PRESET_PICKER_TYPES) {
        *slot = state.prompt_preset_service.list_presets(preset_type)?;
    }
    Ok(libraries)
}
