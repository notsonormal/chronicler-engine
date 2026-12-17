//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::{
    body::Body,
    extract::{Form, Multipart, Path, State},
    response::Response,
};
use serde::Deserialize;

use crate::adapters::driving::http::{
    AppState,
    builders::{
        card_submission::{CardSubmission, read_card_submission},
        copy_dialog::CopyDialogTemplate,
        forms::{CardSheetForm, render_card_dialog_form},
    },
    characters::templates::characters::{CharacterDeleteConfirmTemplate, CharacterFormTemplate},
    utils::{
        answer_words::item_named,
        error::{answer_for_editor_error, answer_for_error, dialog_open_error},
        fragment::render_response,
        response::{ok, ok_with_copy},
    },
    worlds::selection::WorldsSelection,
};
use crate::application::{
    character_catalogue::CharacterFormContext, errors::ApplicationError,
    portrait_upload::PortraitUploads,
};
use crate::domain::model::{character::CharacterCard, utils::card_validation::parse_relationships_json};

#[derive(Debug, Default, Deserialize)]
#[serde(default)]
pub struct CharacterForm {
    pub id: String,
    #[serde(flatten)]
    pub card: CardSheetForm,
    pub relationships_json: String,
}

impl CharacterForm {
    fn into_card(self) -> Result<CharacterCard, String> {
        let relationships = parse_relationships_json(&self.relationships_json)?;
        let (sheet, inventory) = self.card.into_sheet_and_inventory();
        Ok(CharacterCard {
            id: self.id,
            sheet,
            inventory,
            relationships,
        })
    }
}

#[derive(Debug, Default, Deserialize)]
#[serde(default)]
pub struct CharacterCopyForm {
    pub source_world_key: String,
    pub source_key: String,
    pub target_world_key: String,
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
        &state,
    )
}

pub async fn create_character_handler(
    State(state): State<AppState>,
    Path(world_key): Path<String>,
    multipart: Multipart,
) -> Response<Body> {
    save_character_form(multipart, |card, uploads| {
        state
            .character_catalogue
            .create_character(&world_key, card, uploads)
    })
    .await
}

pub async fn copy_character_form_handler(
    State(state): State<AppState>,
    Path((world_key, key)): Path<(String, String)>,
) -> Response<Body> {
    match state
        .character_catalogue
        .character_copy_context(&world_key, &key)
    {
        Ok(ctx) => render_response(&CopyDialogTemplate::character(ctx)),
        Err(err) => dialog_open_error(err),
    }
}

pub async fn copy_character_handler(
    State(state): State<AppState>,
    Form(form): Form<CharacterCopyForm>,
) -> Response<Body> {
    match state.character_catalogue.copy_character(
        &form.source_world_key,
        &form.source_key,
        &form.target_world_key,
    ) {
        Ok(card) => {
            let selection = WorldsSelection::Character {
                world_key: form.target_world_key.clone(),
                character_id: card.id.clone(),
            }
            .encode();
            let edit = WorldsSelection::character_edit_url(&form.target_world_key, &card.id);
            ok_with_copy(&selection, &edit)
        }
        Err(err) => answer_for_editor_error(err, None),
    }
}

pub async fn edit_character_form_handler(
    State(state): State<AppState>,
    Path((world_key, key)): Path<(String, String)>,
) -> Response<Body> {
    render_character_form(
        state
            .character_catalogue
            .edit_character_context(&world_key, &key),
        &state,
    )
}

pub async fn update_character_handler(
    State(state): State<AppState>,
    Path((world_key, key)): Path<(String, String)>,
    multipart: Multipart,
) -> Response<Body> {
    save_character_form(multipart, |card, uploads| {
        state
            .character_catalogue
            .update_character(&world_key, &key, card, uploads)
    })
    .await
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
    state: &AppState,
) -> Response<Body> {
    render_card_dialog_form(result, state, CharacterFormTemplate::from_context)
}

async fn save_character_form(
    multipart: Multipart,
    save: impl FnOnce(CharacterCard, PortraitUploads) -> Result<CharacterCard, ApplicationError>,
) -> Response<Body> {
    let CardSubmission { form, uploads } =
        match read_card_submission::<CharacterForm>(multipart).await {
            Ok(submission) => submission,
            Err(answer) => return answer,
        };
    let name = item_named(&form.card.name);
    let card = match form.into_card() {
        Ok(card) => card,
        Err(msg) => return answer_for_error(ApplicationError::invalid(msg), name),
    };
    match save(card, uploads) {
        Ok(_) => ok(""),
        Err(err) => answer_for_editor_error(err, name),
    }
}
