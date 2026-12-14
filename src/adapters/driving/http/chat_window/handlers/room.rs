//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::{
    body::Body,
    extract::{Form, Path, State},
    response::{IntoResponse, Response},
};
use serde::Deserialize;

use crate::adapters::driving::http::chat_window::room_template::{
    RoomDialogTemplate, NEW_ROOM_OPTION_VALUE,
};
use crate::adapters::driving::http::utils::current_game::CurrentGame;
use crate::adapters::driving::http::utils::error::answer_for_error;
use crate::adapters::driving::http::utils::fragment::render_response;
use crate::adapters::driving::http::utils::response::ok;
use crate::adapters::driving::http::AppState;
use crate::domain::model::state::movement::RoomChoice;

#[derive(Deserialize)]
pub struct SetRoomForm {
    #[serde(default)]
    pub room_id: String,
    #[serde(default)]
    pub name: String,
    #[serde(default)]
    pub description: String,
}

impl SetRoomForm {
    fn into_choice(self) -> RoomChoice {
        if self.room_id.trim() == NEW_ROOM_OPTION_VALUE {
            RoomChoice::New {
                name: self.name,
                description: self.description,
            }
        } else {
            RoomChoice::Existing {
                room_id: self.room_id,
            }
        }
    }
}

pub async fn room_form_handler(
    State(state): State<AppState>,
    CurrentGame(game_id): CurrentGame,
    Path(message_id): Path<u64>,
) -> Response<Body> {
    match state.game_view_query.room_picker(game_id, message_id) {
        Ok(picker) => render_response(&RoomDialogTemplate::from_picker(picker)),
        Err(error) => answer_for_error(error, None),
    }
}

pub async fn set_room_handler(
    State(state): State<AppState>,
    CurrentGame(game_id): CurrentGame,
    Path(message_id): Path<u64>,
    Form(form): Form<SetRoomForm>,
) -> Response<Body> {
    match state
        .game_writer
        .set_room(game_id, message_id, form.into_choice())
    {
        Ok(()) => ok(""),
        Err(not_accepted) => not_accepted.into_response(),
    }
}
