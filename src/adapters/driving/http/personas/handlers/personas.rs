//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::body::Body;
use axum::extract::{Multipart, Path, State};
use axum::response::Response;
use serde::Deserialize;

use crate::adapters::driving::http::AppState;
use crate::adapters::driving::http::builders::card_submission::{CardSubmission, read_card_submission};
use crate::adapters::driving::http::builders::forms::{CardSheetForm, render_card_dialog_form};
use crate::adapters::driving::http::personas::templates::personas::PersonaFormTemplate;
use crate::adapters::driving::http::utils::answer_words::item_named;
use crate::adapters::driving::http::utils::error::answer_for_editor_error;
use crate::adapters::driving::http::utils::response::ok;
use crate::application::errors::ApplicationError;
use crate::application::persona_catalogue::PersonaFormContext;
use crate::application::portrait_upload::PortraitUploads;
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
        &state,
    )
}

pub async fn new_free_persona_form_handler(State(state): State<AppState>) -> Response<Body> {
    render_persona_form(
        Ok(state.persona_catalogue.new_free_persona_context()),
        &state,
    )
}

pub async fn create_world_persona_handler(
    State(state): State<AppState>,
    Path(world_key): Path<String>,
    multipart: Multipart,
) -> Response<Body> {
    save_persona_form(multipart, |card, uploads| {
        state
            .persona_catalogue
            .create_persona(Some(&world_key), card, uploads)
    })
    .await
}

pub async fn create_free_persona_handler(
    State(state): State<AppState>,
    multipart: Multipart,
) -> Response<Body> {
    save_persona_form(multipart, |card, uploads| {
        state.persona_catalogue.create_persona(None, card, uploads)
    })
    .await
}

pub async fn edit_world_persona_form_handler(
    State(state): State<AppState>,
    Path((world_key, key)): Path<(String, String)>,
) -> Response<Body> {
    render_persona_form(
        state
            .persona_catalogue
            .edit_world_persona_context(&world_key, &key),
        &state,
    )
}

pub async fn edit_free_persona_form_handler(
    State(state): State<AppState>,
    Path(key): Path<String>,
) -> Response<Body> {
    render_persona_form(
        state.persona_catalogue.edit_free_persona_context(&key),
        &state,
    )
}

pub async fn update_world_persona_handler(
    State(state): State<AppState>,
    Path((world_key, key)): Path<(String, String)>,
    multipart: Multipart,
) -> Response<Body> {
    save_persona_form(multipart, |card, uploads| {
        state
            .persona_catalogue
            .update_persona(Some(&world_key), &key, card, uploads)
    })
    .await
}

pub async fn update_free_persona_handler(
    State(state): State<AppState>,
    Path(key): Path<String>,
    multipart: Multipart,
) -> Response<Body> {
    save_persona_form(multipart, |card, uploads| {
        state
            .persona_catalogue
            .update_persona(None, &key, card, uploads)
    })
    .await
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
    state: &AppState,
) -> Response<Body> {
    render_card_dialog_form(result, state, PersonaFormTemplate::from_context)
}

async fn save_persona_form(
    multipart: Multipart,
    save: impl FnOnce(PersonaCard, PortraitUploads) -> Result<Persona, ApplicationError>,
) -> Response<Body> {
    let CardSubmission { form, uploads } =
        match read_card_submission::<PersonaForm>(multipart).await {
            Ok(submission) => submission,
            Err(answer) => return answer,
        };
    let name = item_named(&form.card.name);
    let card = form.into_card();
    match save(card, uploads) {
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
