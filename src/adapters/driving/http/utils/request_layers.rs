//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::extract::{Request, State};
use axum::http::{HeaderMap, HeaderValue, Method, header};
use axum::middleware::Next;
use axum::response::Response;

use super::answer_words::RefusalKind;
use super::current_game::ActiveGameOfRequest;
use super::response::{forbidden, refused};
use crate::adapters::driving::http::AppState;

pub const REVISION_HEADER: &str = "x-revision";
const REQUEST_GAME_HEADER: &str = "x-chronicler-game";

/// The stamp is read after the handler has ended, so it holds at least the revision of the
/// handler's own commit.
pub async fn stamp_request_answers(
    State(state): State<AppState>,
    request: Request,
    next: Next,
) -> Response {
    let is_post = request.method() == Method::POST;
    let mut response = next.run(request).await;
    if is_post {
        let stamp = state.game_view_query.revision_snapshot().stamp();
        if let Ok(value) = HeaderValue::from_str(&stamp) {
            response.headers_mut().insert(REVISION_HEADER, value);
        }
    }
    response
}

/// The server has no login, so a page of another site that the player opens could send a
/// form to any route. A request with no site header passes: the browser sends one, and a
/// command-line client is the player's own.
pub async fn refuse_cross_site_request(request: Request, next: Next) -> Response {
    if !request.method().is_safe() && comes_from_another_site(request.headers()) {
        return forbidden("A request from another site was refused.");
    }
    next.run(request).await
}

/// `same-site` counts as another site: a page on another port of the same host is
/// same-site, but it is not the dashboard.
fn comes_from_another_site(headers: &HeaderMap) -> bool {
    let fetch_site_is_other = headers
        .get("sec-fetch-site")
        .is_some_and(|site| !matches!(site.as_bytes(), b"same-origin" | b"none"));
    let host = headers
        .get(header::HOST)
        .and_then(|host| host.to_str().ok());
    let origin_is_other = headers
        .get(header::ORIGIN)
        .is_some_and(|origin| !origin_names_host(origin, host));
    fetch_site_is_other || origin_is_other
}

fn origin_names_host(origin: &HeaderValue, host: Option<&str>) -> bool {
    origin
        .to_str()
        .ok()
        .and_then(|origin| {
            origin
                .strip_prefix("http://")
                .or_else(|| origin.strip_prefix("https://"))
        })
        .zip(host)
        .is_some_and(|(origin_host, host)| origin_host.eq_ignore_ascii_case(host))
}

/// Axum turns a rejected `Option<CurrentGame>` into `None`, so the check has to sit in
/// middleware: inside `CurrentGame` it would let a handler act on no Game and still answer `2xx`.
pub async fn refuse_stale_game(
    active: ActiveGameOfRequest,
    request: Request,
    next: Next,
) -> Response {
    if let Some(named) = request.headers().get(REQUEST_GAME_HEADER) {
        let names_active = active
            .game()
            .is_some_and(|game| named.to_str().is_ok_and(|named| named == game.to_string()));
        if !names_active {
            return refused(RefusalKind::GameChanged);
        }
    }
    next.run(request).await
}
