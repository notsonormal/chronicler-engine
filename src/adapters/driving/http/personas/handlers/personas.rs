//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::body::Body;
use axum::extract::{Form, Path, State};
use axum::response::Response;
use serde::Deserialize;

use crate::adapters::driving::http::AppState;
use crate::adapters::driving::http::builders::forms::{CardSheetForm, render_card_dialog_form};
use crate::adapters::driving::http::personas::templates::personas::PersonaFormTemplate;
use crate::adapters::driving::http::utils::answer_words::item_named;
use crate::adapters::driving::http::utils::error::answer_for_editor_error;
use crate::adapters::driving::http::utils::response::ok;
use crate::application::errors::ApplicationError;
use crate::application::persona_catalogue::PersonaFormContext;
use crate::domain::model::character::{Persona, PersonaCard};

#[derive(Debug, Default, Deserialize)]
#[serde(default)]
pub struct PersonaForm {
    pub key: String,
    #[serde(flatten)]
    pub card: CardSheetForm,
}

impl PersonaForm {
    fn into_card(self) -> PersonaCard {
        let (sheet, inventory) = self.card.into_sheet_and_inventory();
        PersonaCard {
            key: self.key,
            sheet,
            inventory,
            ..Default::default()
        }
    }
}

pub async fn new_world_persona_form_handler(
    State(state): State<AppState>,
    Path(world_key): Path<String>,
) -> Response<Body> {
    render_persona_form(
        state
            .persona_catalogue
            .new_world_persona_context(&world_key),
        &state.seed_dirs,
    )
}

pub async fn new_free_persona_form_handler(State(state): State<AppState>) -> Response<Body> {
    render_persona_form(
        Ok(state.persona_catalogue.new_free_persona_context()),
        &state.seed_dirs,
    )
}

pub async fn create_world_persona_handler(
    State(state): State<AppState>,
    Path(world_key): Path<String>,
    Form(form): Form<PersonaForm>,
) -> Response<Body> {
    save_persona_form(form, |card| {
        state
            .persona_catalogue
            .create_persona(Some(&world_key), card)
    })
}

pub async fn create_free_persona_handler(
    State(state): State<AppState>,
    Form(form): Form<PersonaForm>,
) -> Response<Body> {
    save_persona_form(form, |card| {
        state.persona_catalogue.create_persona(None, card)
    })
}

pub async fn edit_world_persona_form_handler(
    State(state): State<AppState>,
    Path((world_key, key)): Path<(String, String)>,
) -> Response<Body> {
    render_persona_form(
        state
            .persona_catalogue
            .edit_world_persona_context(&world_key, &key),
        &state.seed_dirs,
    )
}

pub async fn edit_free_persona_form_handler(
    State(state): State<AppState>,
    Path(key): Path<String>,
) -> Response<Body> {
    render_persona_form(
        state.persona_catalogue.edit_free_persona_context(&key),
        &state.seed_dirs,
    )
}

pub async fn update_world_persona_handler(
    State(state): State<AppState>,
    Path((world_key, key)): Path<(String, String)>,
    Form(form): Form<PersonaForm>,
) -> Response<Body> {
    save_persona_form(form, |card| {
        state
            .persona_catalogue
            .update_persona(Some(&world_key), &key, card)
    })
}

pub async fn update_free_persona_handler(
    State(state): State<AppState>,
    Path(key): Path<String>,
    Form(form): Form<PersonaForm>,
) -> Response<Body> {
    save_persona_form(form, |card| {
        state.persona_catalogue.update_persona(None, &key, card)
    })
}

pub async fn delete_world_persona_handler(
    State(state): State<AppState>,
    Path((world_key, key)): Path<(String, String)>,
) -> Response<Body> {
    delete_persona_action(&state, Some(&world_key), &key)
}

pub async fn delete_free_persona_handler(
    State(state): State<AppState>,
    Path(key): Path<String>,
) -> Response<Body> {
    delete_persona_action(&state, None, &key)
}

fn render_persona_form(
    result: Result<PersonaFormContext, ApplicationError>,
    seed_dirs: &[std::path::PathBuf],
) -> Response<Body> {
    render_card_dialog_form(result, seed_dirs, PersonaFormTemplate::from_context)
}

fn save_persona_form(
    form: PersonaForm,
    save: impl FnOnce(PersonaCard) -> Result<Persona, ApplicationError>,
) -> Response<Body> {
    let name = item_named(&form.card.name);
    let card = form.into_card();
    match save(card) {
        Ok(_) => ok(""),
        Err(err) => answer_for_editor_error(err, name),
    }
}

fn delete_persona_action(state: &AppState, world_key: Option<&str>, key: &str) -> Response<Body> {
    let name = state
        .persona_catalogue
        .get_persona(key)
        .ok()
        .flatten()
        .filter(|p| p.world_key.as_deref() == world_key)
        .and_then(|p| item_named(&p.card.sheet.name));
    match state.persona_catalogue.delete_persona(world_key, key) {
        Ok(()) => ok(""),
        Err(err) => answer_for_editor_error(err, name),
    }
}
