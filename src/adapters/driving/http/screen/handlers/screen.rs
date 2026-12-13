//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::body::Body;
use axum::extract::{Query, State};
use axum::http::{HeaderValue, StatusCode};
use axum::response::{IntoResponse, Response};
use serde::Deserialize;

use super::parts::{PartRenderer, ScreenView, REWRITE_PANEL_PART, SCREEN_PARTS};
use crate::adapters::driving::http::utils::request_layers::REVISION_HEADER;
use crate::adapters::driving::http::utils::error::error_fragment;
use crate::adapters::driving::http::utils::response::{bad_request, internal_error};
use crate::adapters::driving::http::AppState;

const ANSWER_GAME_HEADER: &str = "x-game";

#[derive(Debug, Deserialize)]
pub struct ScreenQuery {
    parts: Option<String>,
    games_page: Option<String>,
    rewrite_message: Option<String>,
}

fn games_page_named(value: Option<&str>) -> Result<u64, String> {
    let Some(value) = value else { return Ok(1) };
    match value.parse::<u64>() {
        Ok(page) if page >= 1 => Ok(page),
        _ => Err(format!(
            "games_page \"{value}\" is not a page number: pages count from 1"
        )),
    }
}

fn rewrite_message_named(value: Option<&str>, panel_named: bool) -> Result<Option<u64>, String> {
    match value {
        Some(value) => value
            .parse::<u64>()
            .map(Some)
            .map_err(|_| format!("rewrite_message \"{value}\" is not the id of a Message")),
        None if panel_named => Err(format!(
            "The part {REWRITE_PANEL_PART} needs rewrite_message, the id of its Message"
        )),
        None => Ok(None),
    }
}

fn renderers_named(parts: Option<&str>) -> Result<Vec<(&'static str, PartRenderer)>, String> {
    let names: Vec<&str> = parts
        .map(|list| list.split(',').map(str::trim).collect())
        .unwrap_or_default();
    if names.iter().all(|name| name.is_empty()) {
        return Err("The parts query names no part".to_string());
    }
    let mut chosen: Vec<(&'static str, PartRenderer)> = Vec::new();
    for name in names {
        let Some(&(part, renderer)) = SCREEN_PARTS.iter().find(|(part, _)| *part == name) else {
            return Err(format!("Unknown screen part \"{name}\""));
        };
        if chosen.iter().any(|(chosen_part, _)| *chosen_part == part) {
            return Err(format!("Screen part \"{name}\" is named twice"));
        }
        chosen.push((part, renderer));
    }
    Ok(chosen)
}

/// The stamp is read before the render, so the parts show at least that revision.
/// One part that fails to render fails the whole answer.
pub async fn screen_handler(
    State(state): State<AppState>,
    Query(query): Query<ScreenQuery>,
) -> Response<Body> {
    let renderers = match renderers_named(query.parts.as_deref()) {
        Ok(renderers) => renderers,
        Err(message) => return bad_request(error_fragment(message)),
    };
    let games_page = match games_page_named(query.games_page.as_deref()) {
        Ok(page) => page,
        Err(message) => return bad_request(error_fragment(message)),
    };
    let panel_named = renderers
        .iter()
        .any(|(name, _)| *name == REWRITE_PANEL_PART);
    let rewrite_message = match rewrite_message_named(query.rewrite_message.as_deref(), panel_named)
    {
        Ok(message) => message,
        Err(message) => return bad_request(error_fragment(message)),
    };
    let stamp = state.game_view_query.change_versions(None).stamp();
    // Read after the revision stamp, not taken from the request's early read: the screen must
    // never show the old Game under a revision that already counts a switch (S.1 of screen.md).
    let game = state.game_catalogue.active_game_id();
    let view = ScreenView {
        game,
        games_page,
        rewrite_message,
    };

    let mut body = String::new();
    for (name, render) in renderers {
        match render(&state, &view) {
            Ok(html) => body.push_str(&format!("<template data-part=\"{name}\">{html}</template>")),
            Err(error) => {
                tracing::error!("screen part {name} failed: {error}");
                return internal_error(error_fragment(format!("Failed to render {name}: {error}")));
            }
        }
    }

    let mut response = (StatusCode::OK, axum::response::Html(body)).into_response();
    let headers = response.headers_mut();
    if let Ok(value) = HeaderValue::from_str(&stamp) {
        headers.insert(REVISION_HEADER, value);
    }
    let game_id = game.map_or_else(String::new, |game_id| game_id.to_string());
    if let Ok(value) = HeaderValue::from_str(&game_id) {
        headers.insert(ANSWER_GAME_HEADER, value);
    }
    response
}
