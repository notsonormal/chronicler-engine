//! [DOC: docs/diataxis/reference/architecture_system.md]

use axum::response::{IntoResponse, Response};

use super::utils::error::answer_for_error;

use crate::application::errors::ApplicationError;
use crate::application::generation::gate::NotAccepted;

impl IntoResponse for ApplicationError {
    fn into_response(self) -> Response {
        answer_for_error(self, None)
    }
}

impl IntoResponse for NotAccepted {
    fn into_response(self) -> Response {
        ApplicationError::NotAccepted(self).into_response()
    }
}
