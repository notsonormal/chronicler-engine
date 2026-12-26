//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use std::str::FromStr;

use askama::Template;

use axum::{extract::Path, extract::State, response::Response, Form};
use serde::Deserialize;

use crate::domain::model::lorebook::Lorebook;
use crate::domain::model::map::MapDef;
use crate::domain::model::scenario::StartingScenario;
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense, NarratorMode};
use crate::domain::model::world::WorldCard;
use crate::adapters::driving::http::AppState;

use crate::adapters::driving::http::utils::answer_words::item_named;
use crate::adapters::driving::http::utils::error::{answer_for_error, not_found_answer};
use crate::adapters::driving::http::utils::fragment::render_response;
use crate::application::errors::{ApplicationError, MissingRecord};
use crate::error::EngineError;
use crate::adapters::driving::http::utils::response::ok;
use crate::adapters::driving::http::utils::view_mappers::games_per_world;
use crate::adapters::driving::http::worlds::selection::WorldsSelection;
use crate::adapters::driving::http::worlds::templates::worlds::{
    WorldFormTemplate, WorldsPanelTemplate,
};

#[derive(Debug, Deserialize)]
pub struct WorldForm {
    pub key: String,
    pub name: String,
    pub description: String,
    pub global_rules: String,
    #[serde(default)]
    pub story_frame: String,
    #[serde(default)]
    pub writing_style: String,
    pub default_room_image: Option<String>,
    pub map_json: String,
    pub scenarios_json: String,
    pub narrator_mode: Option<String>,
    pub narrative_perspective: Option<String>,
    pub narrative_tense: Option<String>,
    #[serde(default)]
    pub options_always_on: bool,
}

impl WorldForm {
    fn parse_map(&self) -> Result<MapDef, String> {
        serde_json::from_str(&self.map_json).map_err(|e| format!("Invalid map JSON: {e}"))
    }

    fn parse_scenarios(&self) -> Result<Vec<StartingScenario>, String> {
        serde_json::from_str(&self.scenarios_json)
            .map_err(|e| format!("Invalid scenarios JSON: {e}"))
    }

    fn parse_mode_perspective_tense(
        &self,
    ) -> Result<(NarratorMode, NarrativePerspective, NarrativeTense), String> {
        let missing = || "Narrator Mode, Perspective and Tense are required".to_string();
        let mode = NarratorMode::from_str(self.narrator_mode.as_deref().ok_or_else(missing)?)?;
        let perspective = NarrativePerspective::from_str(
            self.narrative_perspective.as_deref().ok_or_else(missing)?,
        )?;
        let tense = NarrativeTense::from_str(self.narrative_tense.as_deref().ok_or_else(missing)?)?;
        Ok((mode, perspective, tense))
    }

    fn global_rules_list(&self) -> Vec<String> {
        self.global_rules
            .lines()
            .filter(|l| !l.trim().is_empty())
            .map(|l| l.trim().to_string())
            .collect()
    }

    fn into_world_card(self) -> Result<(WorldCard, MapDef), String> {
        let map = self.parse_map()?;

        let scenarios = self.parse_scenarios()?;

        let (narrator_mode, narrative_perspective, narrative_tense) =
            self.parse_mode_perspective_tense()?;

        let global_rules = self.global_rules_list();

        let world_card = WorldCard {
            key: self.key,
            name: self.name,
            description: self.description,
            global_rules,
            story_frame: self.story_frame,
            writing_style: self.writing_style,
            scenarios,
            triggers: Vec::new(),
            objectives: Vec::new(),
            lorebook: Lorebook::default(),
            default_scenario_id: None,
            default_room_image: self.default_room_image.filter(|s| !s.is_empty()),
            narrator_mode,
            narrative_perspective,
            narrative_tense,
            options_always_on: self.options_always_on,
        };

        Ok((world_card, map))
    }
}

pub fn render_worlds_panel(
    state: &AppState,
    selection: Option<&WorldsSelection>,
) -> Result<String, ApplicationError> {
    let details = state.world_catalogue.list_world_details()?;
    let personas = state.persona_catalogue.list_personas()?;
    let games = state.game_catalogue.list_games()?;
    let games_per_world = games_per_world(&games);

    WorldsPanelTemplate::from_details(&details, &personas, &games_per_world, selection)
        .render()
        .map_err(|e| EngineError::Template(e.to_string()).into())
}

pub async fn create_world_handler(
    State(state): State<AppState>,
    Form(form): Form<WorldForm>,
) -> Response<axum::body::Body> {
    let name = item_named(&form.name);
    let (world_card, map) = match form.into_world_card() {
        Ok(w) => w,
        Err(message) => {
            return answer_for_error(ApplicationError::invalid(message), name);
        }
    };

    match state.world_catalogue.create_world(world_card, map) {
        Ok(_) => ok(""),
        Err(e) => answer_for_error(e, name),
    }
}

pub async fn new_world_form_handler(State(_state): State<AppState>) -> Response<axum::body::Body> {
    render_response(&WorldFormTemplate::from_world_data(None, None, &[]))
}

pub async fn edit_world_form_handler(
    State(state): State<AppState>,
    Path(key): Path<String>,
) -> Response<axum::body::Body> {
    let (_, world_card, map) = match state.world_catalogue.get_world(&key) {
        Ok(Some(w)) => w,
        Ok(None) => return not_found_answer(MissingRecord::World(Some(key))),
        Err(e) => return answer_for_error(e, None),
    };

    render_response(&WorldFormTemplate::from_world_data(
        Some(&world_card),
        Some(&map),
        &world_card.scenarios,
    ))
}

pub async fn update_world_handler(
    State(state): State<AppState>,
    Path(key): Path<String>,
    Form(form): Form<WorldForm>,
) -> Response<axum::body::Body> {
    let name = item_named(&form.name);
    let invalid =
        |message: String| answer_for_error(ApplicationError::invalid(message), name.clone());
    let (world_id, mut world_card, _) = match state.world_catalogue.get_world(&key) {
        Ok(Some(w)) => w,
        Ok(None) => {
            return answer_for_error(
                ApplicationError::not_found(MissingRecord::World(Some(key))),
                name,
            );
        }
        Err(e) => return answer_for_error(e, name),
    };

    let map = match form.parse_map() {
        Ok(m) => m,
        Err(e) => return invalid(e),
    };
    let scenarios = match form.parse_scenarios() {
        Ok(s) => s,
        Err(e) => return invalid(e),
    };
    let (narrator_mode, narrative_perspective, narrative_tense) =
        match form.parse_mode_perspective_tense() {
            Ok(fields) => fields,
            Err(e) => return invalid(e),
        };

    world_card.default_scenario_id = world_card
        .default_scenario_id
        .filter(|id| scenarios.iter().any(|s| &s.id == id));
    world_card.scenarios = scenarios;
    world_card.global_rules = form.global_rules_list();
    world_card.story_frame = form.story_frame;
    world_card.writing_style = form.writing_style;
    world_card.name = form.name;
    world_card.description = form.description;
    world_card.default_room_image = form.default_room_image.filter(|s| !s.is_empty());
    world_card.narrator_mode = narrator_mode;
    world_card.narrative_perspective = narrative_perspective;
    world_card.narrative_tense = narrative_tense;
    world_card.options_always_on = form.options_always_on;

    match state
        .world_catalogue
        .update_world(world_id, world_card, map)
    {
        Ok(()) => ok(""),
        Err(e) => answer_for_error(e, name),
    }
}

pub async fn delete_world_handler(
    State(state): State<AppState>,
    Path(key): Path<String>,
) -> Response<axum::body::Body> {
    match state.world_catalogue.delete_world(&key) {
        Ok(()) => ok(""),
        Err(e) => {
            let name = state
                .world_catalogue
                .get_world(&key)
                .ok()
                .flatten()
                .and_then(|(_, card, _)| item_named(&card.name));
            answer_for_error(e, name)
        }
    }
}
