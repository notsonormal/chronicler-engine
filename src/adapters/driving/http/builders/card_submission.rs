//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::body::Body;
use axum::extract::Multipart;
use axum::extract::multipart::{Field, MultipartError};
use axum::http::StatusCode;
use axum::response::Response;
use serde::de::DeserializeOwned;
use serde_json::{Map, Value};

use crate::adapters::driving::http::utils::answer_words::{ErrorAnswer, answer_response, item_named};
use crate::application::portrait_upload::{MAX_PORTRAIT_BYTES, PortraitUploads};

pub(crate) const HEADSHOT_UPLOAD_FIELD: &str = "headshot_upload";
pub(crate) const PROFILE_UPLOAD_FIELD: &str = "profile_upload";

/// Two images at the size limit and the text fields. A single image over the limit still
/// arrives whole, so the application layer refuses it with its own sentence.
pub(crate) const CARD_FORM_BODY_LIMIT_BYTES: usize = 2 * MAX_PORTRAIT_BYTES + 1024 * 1024;

pub struct CardSubmission<F> {
    pub form: F,
    pub uploads: PortraitUploads,
}

/// The one reader of a card form's parts: text fields fill `F`, and the two upload fields fill
/// the uploads. It answers for a body over the limit and for a form that cannot be read.
pub async fn read_card_submission<F: DeserializeOwned>(
    mut multipart: Multipart,
) -> Result<CardSubmission<F>, Response<Body>> {
    let mut fields = Map::new();
    let mut uploads = PortraitUploads::default();
    loop {
        let field = match multipart.next_field().await {
            Ok(Some(field)) => field,
            Ok(None) => break,
            Err(error) => return Err(unreadable_form(&error, &fields)),
        };
        let Some(name) = field.name().map(str::to_owned) else {
            continue;
        };
        let no_file_chosen = field.file_name().is_some_and(str::is_empty);
        let read = match upload_slot(&mut uploads, &name) {
            Some(slot) => read_upload(field, no_file_chosen, slot).await,
            None => read_text(field, name, &mut fields).await,
        };
        if let Err(error) = read {
            return Err(unreadable_form(&error, &fields));
        }
    }
    let item = item_of(&fields);
    match serde_json::from_value(Value::Object(fields)) {
        Ok(form) => Ok(CardSubmission { form, uploads }),
        Err(_) => Err(answer_response(
            ErrorAnswer::invalid("The form could not be read").with_item(item),
        )),
    }
}

fn upload_slot<'a>(
    uploads: &'a mut PortraitUploads,
    name: &str,
) -> Option<&'a mut Option<Vec<u8>>> {
    match name {
        HEADSHOT_UPLOAD_FIELD => Some(&mut uploads.headshot),
        PROFILE_UPLOAD_FIELD => Some(&mut uploads.profile),
        _ => None,
    }
}

/// A browser sends an empty part with an empty file name for a file input that holds no file.
async fn read_upload(
    field: Field<'_>,
    no_file_chosen: bool,
    slot: &mut Option<Vec<u8>>,
) -> Result<(), MultipartError> {
    let bytes = field.bytes().await?;
    if !(no_file_chosen && bytes.is_empty()) {
        *slot = Some(bytes.to_vec());
    }
    Ok(())
}

async fn read_text(
    field: Field<'_>,
    name: String,
    fields: &mut Map<String, Value>,
) -> Result<(), MultipartError> {
    let text = field.text().await?;
    fields.insert(name, Value::String(text));
    Ok(())
}

fn item_of(fields: &Map<String, Value>) -> Option<String> {
    fields
        .get("name")
        .and_then(Value::as_str)
        .and_then(item_named)
}

fn unreadable_form(error: &MultipartError, fields: &Map<String, Value>) -> Response<Body> {
    let answer = if error.status() == StatusCode::PAYLOAD_TOO_LARGE {
        ErrorAnswer::too_large(format!(
            "The form is larger than {} MB. Each image can be up to {} MB",
            CARD_FORM_BODY_LIMIT_BYTES / (1024 * 1024),
            MAX_PORTRAIT_BYTES / (1024 * 1024)
        ))
    } else {
        ErrorAnswer::invalid("The form could not be read")
    };
    answer_response(answer.with_item(item_of(fields)))
}
