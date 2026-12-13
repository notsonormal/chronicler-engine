use axum::body::Body;
use axum::extract::Request;
use axum::http::{HeaderValue, Method};
use axum::middleware::Next;
use axum::response::Response;

use chronicler_engine::adapters::driving::http::utils::answer_words::RefusalKind;
use chronicler_engine::adapters::driving::http::utils::response::refused;

/// The `POST` routes of `game_bound_routes` in `router.rs`, as that function writes them. A
/// test compares this list with those routes. The stub server serves no `/debug/is_busy`, so
/// the check here stays on `POST`.
pub const GAME_BOUND_ROUTES: [&str; 14] = [
    "/action",
    "/action/check",
    "/autoplay",
    "/swipe/new",
    "/retrigger",
    "/reset",
    "/message/:id/swipe/:index",
    "/history/:id",
    "/history/delete",
    "/rewrite",
    "/rewrite/new-draft",
    "/rewrite/show",
    "/rewrite/use",
    "/status/reset-busy",
];

/// `/history/delete` is listed although `/history/:id` would match it, because the router
/// checks a literal route before a parameter route.
fn is_game_bound(path: &str) -> bool {
    let segments: Vec<&str> = path.split('/').collect();
    GAME_BOUND_ROUTES.iter().any(|route| {
        let pattern: Vec<&str> = route.split('/').collect();
        pattern.len() == segments.len()
            && pattern
                .iter()
                .zip(&segments)
                .all(|(wanted, actual)| wanted.starts_with(':') || wanted == actual)
    })
}

#[derive(Default)]
pub struct StubRequestLayers {
    headers: std::sync::Mutex<Vec<(String, Option<String>)>>,
    /// The Game that the Game-bound routes treat as active. `None` means the Game of
    /// `GET /changes`.
    game_of_requests: std::sync::Mutex<Option<u64>>,
}

impl StubRequestLayers {
    pub fn game_headers(&self, path: &str) -> Vec<Option<String>> {
        self.headers
            .lock()
            .expect("stub game headers lock poisoned")
            .iter()
            .filter(|(sent_to, _)| sent_to == path)
            .map(|(_, header)| header.clone())
            .collect()
    }

    pub fn set_game_of_requests(&self, game: u64) {
        *self
            .game_of_requests
            .lock()
            .expect("stub request game lock poisoned") = Some(game);
    }

    /// `read_changes` is the stub's `GET /changes` state, as a stamp and an active Game. The
    /// layer reads it once before the Game check and once after the handler, as the engine's
    /// layers do.
    pub async fn answer(
        &self,
        request: Request,
        next: Next,
        read_changes: impl Fn() -> (String, Option<u64>),
    ) -> Response<Body> {
        if request.method() != Method::POST {
            return next.run(request).await;
        }
        let path = request.uri().path().to_string();
        let named = request
            .headers()
            .get("x-chronicler-game")
            .and_then(|value| value.to_str().ok())
            .map(str::to_string);
        self.headers
            .lock()
            .expect("stub game headers lock poisoned")
            .push((path.clone(), named.clone()));
        let active = self
            .game_of_requests
            .lock()
            .expect("stub request game lock poisoned")
            .or(read_changes().1);
        let stale = named.is_some_and(|named| Some(named) != active.map(|game| game.to_string()));
        let mut response = if stale && is_game_bound(&path) {
            refused(RefusalKind::GameChanged)
        } else {
            next.run(request).await
        };
        if let Ok(value) = HeaderValue::from_str(&read_changes().0) {
            response.headers_mut().insert("x-revision", value);
        }
        response
    }
}
