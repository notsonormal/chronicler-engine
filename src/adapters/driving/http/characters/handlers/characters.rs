//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::body::Body;
use axum::extract::{Form, Path, State};
use axum::response::Response;
use serde::Deserialize;

use crate::adapters::driving::http::AppState;
use crate::adapters::driving::http::characters::templates::characters::{
    CharacterDeleteConfirmTemplate, CharacterFormTemplate,
};
use crate::adapters::driving::http::utils::answer_words::item_named;
use crate::adapters::driving::http::utils::data_files::list_seed_images;
use crate::adapters::driving::http::utils::error::{
    answer_for_editor_error, answer_for_error, not_found_answer,
};
use crate::adapters::driving::http::utils::fragment::render_response;
use crate::adapters::driving::http::utils::response::ok;
use crate::application::character_catalogue::CharacterFormContext;
use crate::application::errors::{ApplicationError, Refusal};
use crate::domain::model::character::{CharacterCard, CharacterSheet};
use crate::domain::model::utils::card_validation::{clean_inventory, parse_relationships_json};

#[derive(Debug, Default, Deserialize)]
#[serde(default)]
pub struct CharacterForm {
    pub id: String,
    pub name: String,
    pub description: String,
    pub personality: String,
    pub scenario: String,
    pub example_dialogue: String,
    pub secrets: String,
    pub inventory: String,
    pub relationships_json: String,
    pub headshot_image: String,
    pub profile_image: String,
}

impl CharacterForm {
    fn into_card(self) -> Result<CharacterCard, String> {
        let relationships = parse_relationships_json(&self.relationships_json)?;
        Ok(CharacterCard {
            id: self.id,
            sheet: CharacterSheet {
                name: self.name,
                description: self.description,
                personality: self.personality,
                scenario: self.scenario,
                example_dialogue: self.example_dialogue,
                secrets: self.secrets,
                profile_image: (!self.profile_image.is_empty()).then_some(self.profile_image),
                headshot_image: (!self.headshot_image.is_empty()).then_some(self.headshot_image),
            },
            inventory: clean_inventory(&self.inventory),
            relationships,
        })
    }
}

#[derive(Debug, Default, Deserialize)]
#[serde(default)]
pub struct DeleteCharacterForm {
    pub name: String,
}

pub async fn new_character_form_handler(
    State(state): State<AppState>,
    Path(world_key): Path<String>,
) -> Response<Body> {
    render_character_form(
        state.character_catalogue.new_character_context(&world_key),
        &state.seed_dirs,
    )
}

pub async fn create_character_handler(
    State(state): State<AppState>,
    Path(world_key): Path<String>,
    Form(form): Form<CharacterForm>,
) -> Response<Body> {
    save_character_form(form, |card| {
        state.character_catalogue.create_character(&world_key, card)
    })
}

pub async fn edit_character_form_handler(
    State(state): State<AppState>,
    Path((world_key, key)): Path<(String, String)>,
) -> Response<Body> {
    render_character_form(
        state
            .character_catalogue
            .edit_character_context(&world_key, &key),
        &state.seed_dirs,
    )
}

pub async fn update_character_handler(
    State(state): State<AppState>,
    Path((world_key, key)): Path<(String, String)>,
    Form(form): Form<CharacterForm>,
) -> Response<Body> {
    save_character_form(form, |card| {
        state
            .character_catalogue
            .update_character(&world_key, &key, card)
    })
}

pub async fn delete_character_confirm_handler(
    State(state): State<AppState>,
    Path((world_key, key)): Path<(String, String)>,
) -> Response<Body> {
    let impact = match state.character_catalogue.delete_impact(&world_key, &key) {
        Ok(impact) => impact,
        Err(err) => return dialog_open_error(err),
    };
    let template = CharacterDeleteConfirmTemplate::from_impact(impact);
    render_response(&template)
}

pub async fn delete_character_handler(
    State(state): State<AppState>,
    Path((world_key, key)): Path<(String, String)>,
    Form(form): Form<DeleteCharacterForm>,
) -> Response<Body> {
    let name = item_named(&form.name);
    match state.character_catalogue.delete_character(&world_key, &key) {
        Ok(()) => ok(""),
        Err(err) => answer_for_editor_error(err, name),
    }
}

fn render_character_form(
    result: Result<CharacterFormContext, ApplicationError>,
    seed_dirs: &[std::path::PathBuf],
) -> Response<Body> {
    let context = match result {
        Ok(ctx) => ctx,
        Err(err) => return dialog_open_error(err),
    };
    let template = CharacterFormTemplate::from_context(context, list_seed_images(seed_dirs));
    render_response(&template)
}

fn save_character_form(
    form: CharacterForm,
    save: impl FnOnce(CharacterCard) -> Result<CharacterCard, ApplicationError>,
) -> Response<Body> {
    let name = item_named(&form.name);
    let card = match form.into_card() {
        Ok(card) => card,
        Err(msg) => return answer_for_error(ApplicationError::invalid(msg), name),
    };
    match save(card) {
        Ok(_) => ok(""),
        Err(err) => answer_for_editor_error(err, name),
    }
}

fn dialog_open_error(error: ApplicationError) -> Response<Body> {
    match error {
        ApplicationError::Refused(Refusal::NotFound(record)) => not_found_answer(record),
        other => answer_for_error(other, None),
    }
}
