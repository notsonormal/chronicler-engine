//! [DOC: docs/diataxis/reference/game_flow.md]

use std::future::Future;
use std::pin::Pin;

use axum::extract::{FromRequestParts, Request, State};
use axum::http::request::Parts;
use axum::middleware::Next;
use axum::response::Response;

use crate::adapters::driving::http::AppState;
use crate::application::errors::ApplicationError;
use crate::domain::model::game::GameId;
use crate::error::InternalError;

/// One read of the active Game per request, so a switch or a create on another request
/// cannot move this request to another Game between the Game header check and `CurrentGame`.
#[derive(Clone, Copy)]
pub struct ActiveGameOfRequest(Option<GameId>);

impl ActiveGameOfRequest {
    pub fn game(self) -> Option<GameId> {
        self.0
    }
}

/// The read goes through `GameCatalogue`, so `ActiveGame::get` keeps exactly one caller.
pub async fn read_active_game_once(
    State(state): State<AppState>,
    mut request: Request,
    next: Next,
) -> Response {
    let read = ActiveGameOfRequest(state.game_catalogue.active_game_id());
    request.extensions_mut().insert(read);
    next.run(request).await
}

// The manual future signatures below are `async_trait`'s desugaring for
// `FromRequestParts::from_request_parts`, which axum declares through that
// macro; an `async fn` impl does not match it.
impl<S: Send + Sync> FromRequestParts<S> for ActiveGameOfRequest {
    type Rejection = ApplicationError;

    fn from_request_parts<'life0, 'life1, 'async_trait>(
        parts: &'life0 mut Parts,
        _state: &'life1 S,
    ) -> Pin<Box<dyn Future<Output = Result<Self, Self::Rejection>> + Send + 'async_trait>>
    where
        'life0: 'async_trait,
        'life1: 'async_trait,
        Self: 'async_trait,
    {
        let read = parts.extensions.get::<ActiveGameOfRequest>().copied();
        Box::pin(async move {
            read.ok_or_else(|| {
                ApplicationError::Engine(
                    InternalError::new(
                        "the router runs read_active_game_once before every handler",
                    )
                    .into(),
                )
            })
        })
    }
}

pub struct CurrentGame(pub GameId);

impl FromRequestParts<AppState> for CurrentGame {
    type Rejection = ApplicationError;

    fn from_request_parts<'life0, 'life1, 'async_trait>(
        parts: &'life0 mut Parts,
        state: &'life1 AppState,
    ) -> Pin<Box<dyn Future<Output = Result<Self, Self::Rejection>> + Send + 'async_trait>>
    where
        'life0: 'async_trait,
        'life1: 'async_trait,
        Self: 'async_trait,
    {
        let active_game_of_request = ActiveGameOfRequest::from_request_parts(parts, state);
        Box::pin(async move {
            active_game_of_request
                .await?
                .game()
                .map(CurrentGame)
                .ok_or_else(|| ApplicationError::validation("No active game"))
        })
    }
}
