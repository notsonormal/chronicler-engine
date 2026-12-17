//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::{Json, extract::State, http::StatusCode};
use serde::Serialize;

use crate::adapters::driving::http::AppState;
use crate::adapters::driving::http::utils::current_game::CurrentGame;
use crate::domain::model::prompt_preset::PresetType;

#[derive(Serialize)]
pub struct DebugBackendResponse {
    pub backend_name: String,
    pub model_name: String,
}

pub async fn debug_state_handler(
    State(state): State<AppState>,
    CurrentGame(game_id): CurrentGame,
) -> Result<Json<crate::application::DebugStateView>, StatusCode> {
    let mut view = state
        .game_view_query
        .get_debug_state(game_id)
        .map_err(|_| StatusCode::INTERNAL_SERVER_ERROR)?;
    // The Game record holds no call, so backend info comes from the Narration Connection.
    let (backend_name, model_name) = narrator_backend(&state);
    view.backend_name = Some(backend_name);
    view.model_name = Some(model_name);
    Ok(Json(view))
}

pub async fn debug_is_busy_handler(
    State(state): State<AppState>,
    CurrentGame(game_id): CurrentGame,
) -> String {
    state.game_view_query.busy(game_id).is_some().to_string()
}

pub async fn debug_backend_handler(State(state): State<AppState>) -> Json<DebugBackendResponse> {
    let (name, model) = narrator_backend(&state);
    Json(DebugBackendResponse {
        backend_name: name,
        model_name: model,
    })
}

fn narrator_backend(state: &AppState) -> (String, String) {
    match state
        .settings_service
        .get_settings()
        .and_then(|settings| settings.connection_for(PresetType::System))
    {
        Ok(connection) => state.job_deps.narrator.backend_info(&connection),
        Err(e) => (format!("<unresolved: {e}>"), "<unresolved>".to_string()),
    }
}
