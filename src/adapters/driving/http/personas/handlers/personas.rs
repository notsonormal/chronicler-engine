//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::body::Body;
use axum::extract::{Form, Multipart, Path, State};
use axum::response::Response;
use serde::Deserialize;

use crate::adapters::driving::http::AppState;
use crate::adapters::driving::http::builders::card_submission::{CardSubmission, read_card_submission};
use crate::adapters::driving::http::builders::copy_dialog::{
    CopyDialogTemplate, CopyForm, CopyTargetChoice,
};
use crate::adapters::driving::http::builders::forms::{CardSheetForm, render_card_dialog_form};
use crate::adapters::driving::http::personas::templates::personas::PersonaFormTemplate;
use crate::adapters::driving::http::utils::answer_words::item_named;
use crate::adapters::driving::http::utils::error::{answer_for_editor_error, dialog_open_error};
use crate::adapters::driving::http::utils::fragment::render_response;
use crate::adapters::driving::http::utils::response::{ok, ok_with_copy};
use crate::adapters::driving::http::worlds::selection::WorldsSelection;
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

pub async fn copy_world_persona_form_handler(
    State(state): State<AppState>,
    Path((world_key, key)): Path<(String, String)>,
) -> Response<Body> {
    render_copy_persona_form(
        state
            .persona_catalogue
            .persona_copy_context(Some(&world_key), &key),
    )
}

pub async fn copy_free_persona_form_handler(
    State(state): State<AppState>,
    Path(key): Path<String>,
) -> Response<Body> {
    render_copy_persona_form(state.persona_catalogue.persona_copy_context(None, &key))
}

pub async fn copy_world_persona_handler(
    State(state): State<AppState>,
    Path((world_key, key)): Path<(String, String)>,
    Form(form): Form<CopyForm>,
) -> Response<Body> {
    copy_persona_action(&state, Some(&world_key), &key, &form)
}

pub async fn copy_free_persona_handler(
    State(state): State<AppState>,
    Path(key): Path<String>,
    Form(form): Form<CopyForm>,
) -> Response<Body> {
    copy_persona_action(&state, None, &key, &form)
}

fn copy_persona_action(
    state: &AppState,
    source_world_key: Option<&str>,
    key: &str,
    form: &CopyForm,
) -> Response<Body> {
    let copied = form.target_choice().and_then(|choice| {
        let target_world_key = match &choice {
            CopyTargetChoice::World(world_key) => Some(world_key.as_str()),
            CopyTargetChoice::Free => None,
        };
        state
            .persona_catalogue
            .copy_persona(source_world_key, key, target_world_key)
    });
    match copied {
        Ok(persona) => {
            let selection = match persona.world_key.as_deref() {
                Some(world_key) => WorldsSelection::WorldPersona {
                    world_key: world_key.to_string(),
                    persona_key: persona.card.key.clone(),
                },
                None => WorldsSelection::FreePersona(persona.card.key.clone()),
            }
            .encode();
            let edit =
                WorldsSelection::persona_edit_url(persona.world_key.as_deref(), &persona.card.key);
            ok_with_copy(&selection, &edit)
        }
        Err(err) => answer_for_editor_error(err, None),
    }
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

fn render_copy_persona_form(
    result: Result<crate::application::utils::card_copy::CopyContext, ApplicationError>,
) -> Response<Body> {
    match result {
        Ok(ctx) => render_response(&CopyDialogTemplate::persona(ctx)),
        Err(err) => dialog_open_error(err),
    }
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
