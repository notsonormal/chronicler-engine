//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::body::Body;
use axum::extract::{Path, State};
use axum::http::{StatusCode, header};
use axum::response::{IntoResponse, Response};

use crate::adapters::driving::http::AppState;

/// The hash names the bytes for good, so a browser can keep the answer.
const IMMUTABLE_CACHE: &str = "public, max-age=31536000, immutable";

pub async fn image_handler(
    State(state): State<AppState>,
    Path(hash): Path<String>,
) -> Response<Body> {
    match state.image_catalogue.get_image(&hash) {
        Ok(Some(image)) => (
            [
                (header::CONTENT_TYPE, image.content_type),
                (header::CACHE_CONTROL, IMMUTABLE_CACHE.to_string()),
                (header::X_CONTENT_TYPE_OPTIONS, "nosniff".to_string()),
            ],
            image.bytes,
        )
            .into_response(),
        Ok(None) => StatusCode::NOT_FOUND.into_response(),
        Err(error) => {
            tracing::error!("The image {hash} could not be read: {error}");
            StatusCode::INTERNAL_SERVER_ERROR.into_response()
        }
    }
}
