//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;
use axum::{
    Form,
    body::Body,
    extract::{Path, State},
    response::Response,
};
use serde::Deserialize;

use crate::adapters::driving::http::AppState;
use crate::adapters::driving::http::triggers::templates::triggers::TriggerFormTemplate;
use crate::adapters::driving::http::utils::answer_words::item_named;
use crate::adapters::driving::http::utils::error::{
    answer_for_editor_error, answer_for_error, not_found_answer,
};
use crate::adapters::driving::http::utils::fragment::rendered_response;
use crate::adapters::driving::http::utils::response::ok;
use crate::application::errors::{ApplicationError, MissingRecord};
use crate::application::world_catalogue::{TriggerEdit, TriggerMoveDirection};
use crate::domain::model::trigger::{
    ComparisonOperator, Trigger, TriggerLoads, TriggerNarration, TriggerRequirement,
};

#[derive(Debug, Default, Deserialize)]
pub struct TriggerForm {
    #[serde(default)]
    pub key: String,
    #[serde(default)]
    pub name: String,
    #[serde(default)]
    pub character_id: String,
    #[serde(default)]
    pub operator: String,
    #[serde(default)]
    pub threshold: String,
    #[serde(default)]
    pub room_id: String,
    #[serde(default)]
    pub repeat: bool,
    #[serde(default)]
    pub narration_prompt: String,
}

impl TriggerForm {
    fn parse_operator(&self) -> Result<ComparisonOperator, String> {
        match self.operator.as_str() {
            "Eq" => Ok(ComparisonOperator::Eq),
            "Lt" => Ok(ComparisonOperator::Lt),
            "Gte" => Ok(ComparisonOperator::Gte),
            "" => Err("Trigger comparison operator is required.".to_string()),
            other => Err(format!("Unknown Trigger comparison operator '{other}'.")),
        }
    }

    fn parse_threshold(&self) -> Result<u32, String> {
        let trimmed = self.threshold.trim();
        if trimmed.is_empty() {
            return Err("Trigger meeting count is required.".to_string());
        }
        trimmed
            .parse::<u32>()
            .map_err(|_| "Trigger meeting count must be a whole number of at least 0.".to_string())
    }

    fn optional_room_id(&self) -> Option<String> {
        let trimmed = self.room_id.trim();
        (!trimmed.is_empty()).then(|| trimmed.to_string())
    }

    fn into_trigger(self) -> Result<Trigger, String> {
        let operator = self.parse_operator()?;
        let threshold = self.parse_threshold()?;
        let room_id = self.optional_room_id();
        Ok(Trigger {
            key: self.key,
            character_id: Some(self.character_id),
            requirement: Some(TriggerRequirement {
                operator,
                threshold,
            }),
            narration: Some(TriggerNarration {
                name: self.name,
                narration_prompt: self.narration_prompt,
            }),
            repeat: self.repeat,
            room_id,
            region_id: None,
            loads: TriggerLoads::default(),
        })
    }

    fn into_edit(self) -> Result<TriggerEdit, String> {
        let operator = self.parse_operator()?;
        let threshold = self.parse_threshold()?;
        let room_id = self.optional_room_id();
        Ok(TriggerEdit {
            character_id: self.character_id,
            operator,
            threshold,
            room_id,
            repeat: self.repeat,
            name: self.name,
            narration_prompt: self.narration_prompt,
        })
    }
}

#[derive(Debug, Default, Deserialize)]
pub struct MoveTriggerForm {
    #[serde(default)]
    pub direction: String,
}

impl MoveTriggerForm {
    fn parse_direction(&self) -> Result<TriggerMoveDirection, String> {
        match self.direction.as_str() {
            "up" => Ok(TriggerMoveDirection::Up),
            "down" => Ok(TriggerMoveDirection::Down),
            _ => Err("Move direction must be 'up' or 'down'.".to_string()),
        }
    }
}

fn stored_trigger_name(state: &AppState, world_key: &str, trigger_key: &str) -> Option<String> {
    state
        .world_catalogue
        .get_world(world_key)
        .ok()
        .flatten()
        .and_then(|(_, card, _)| {
            card.triggers
                .into_iter()
                .find(|t| t.key == trigger_key)
                .and_then(|t| t.narration.and_then(|n| item_named(&n.name)))
        })
}

pub async fn new_trigger_form_handler(
    State(state): State<AppState>,
    Path(world_key): Path<String>,
) -> Response<Body> {
    let details = match state.world_catalogue.get_world_details(&world_key) {
        Ok(Some(details)) => details,
        Ok(None) => return not_found_answer(MissingRecord::World(Some(world_key))),
        Err(e) => return answer_for_error(e, None),
    };

    rendered_response(
        TriggerFormTemplate::from_world_details(&details, None)
            .and_then(|template| template.render()),
    )
}

pub async fn edit_trigger_form_handler(
    State(state): State<AppState>,
    Path((world_key, trigger_key)): Path<(String, String)>,
) -> Response<Body> {
    let details = match state.world_catalogue.get_world_details(&world_key) {
        Ok(Some(details)) => details,
        Ok(None) => return not_found_answer(MissingRecord::World(Some(world_key))),
        Err(e) => return answer_for_error(e, None),
    };

    let Some(trigger) = details.world.triggers.iter().find(|t| t.key == trigger_key) else {
        return not_found_answer(MissingRecord::Trigger(Some(trigger_key)));
    };

    rendered_response(
        TriggerFormTemplate::from_world_details(&details, Some(trigger))
            .and_then(|template| template.render()),
    )
}

pub async fn create_trigger_handler(
    State(state): State<AppState>,
    Path(world_key): Path<String>,
    Form(form): Form<TriggerForm>,
) -> Response<Body> {
    let name = item_named(&form.name);
    let trigger = match form.into_trigger() {
        Ok(trigger) => trigger,
        Err(message) => return answer_for_editor_error(ApplicationError::invalid(message), name),
    };

    match state.world_catalogue.create_trigger(&world_key, trigger) {
        Ok(()) => ok(""),
        Err(e) => answer_for_editor_error(e, name),
    }
}

pub async fn update_trigger_handler(
    State(state): State<AppState>,
    Path((world_key, trigger_key)): Path<(String, String)>,
    Form(form): Form<TriggerForm>,
) -> Response<Body> {
    let name = item_named(&form.name);
    let edit = match form.into_edit() {
        Ok(edit) => edit,
        Err(message) => return answer_for_editor_error(ApplicationError::invalid(message), name),
    };

    match state
        .world_catalogue
        .update_trigger(&world_key, &trigger_key, edit)
    {
        Ok(()) => ok(""),
        Err(e) => answer_for_editor_error(e, name),
    }
}

fn respond_trigger_action(
    state: &AppState,
    world_key: &str,
    trigger_key: &str,
    result: Result<(), ApplicationError>,
) -> Response<Body> {
    match result {
        Ok(()) => ok(""),
        Err(e) => {
            let name = stored_trigger_name(state, world_key, trigger_key);
            answer_for_editor_error(e, name)
        }
    }
}

pub async fn delete_trigger_handler(
    State(state): State<AppState>,
    Path((world_key, trigger_key)): Path<(String, String)>,
) -> Response<Body> {
    let result = state
        .world_catalogue
        .delete_trigger(&world_key, &trigger_key);
    respond_trigger_action(&state, &world_key, &trigger_key, result)
}

pub async fn move_trigger_handler(
    State(state): State<AppState>,
    Path((world_key, trigger_key)): Path<(String, String)>,
    Form(form): Form<MoveTriggerForm>,
) -> Response<Body> {
    let result = form
        .parse_direction()
        .map_err(ApplicationError::invalid)
        .and_then(|direction| {
            state
                .world_catalogue
                .move_trigger(&world_key, &trigger_key, direction)
        });
    respond_trigger_action(&state, &world_key, &trigger_key, result)
}
