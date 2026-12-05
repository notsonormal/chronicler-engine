use axum::Router;
use axum::body::Body;
use axum::extract::Request;
use axum::http::StatusCode;
use axum::response::Response;
use axum::routing::post;
use tower::ServiceExt;

use super::current_game::CurrentGame;
use crate::test_support::http::{active_and_second_game, router_that_switches_after_the_game_check};
use crate::test_support::{active_game_of, body_text};

const GAME_HEADER: &str = "x-chronicler-game";

async fn answer_the_current_game(CurrentGame(game): CurrentGame) -> String {
    game.to_string()
}

async fn post_probe(app: Router, header: Option<&str>) -> Response {
    let mut request = Request::builder().method("POST").uri("/probe");
    if let Some(game) = header {
        request = request.header(GAME_HEADER, game);
    }
    app.oneshot(request.body(Body::empty()).unwrap())
        .await
        .unwrap()
}

#[tokio::test]
async fn test_a_switch_after_the_game_check_leaves_the_request_on_the_game_it_checked() {
    let (state, first, second) = active_and_second_game();
    let app = router_that_switches_after_the_game_check(
        &state,
        second,
        "/probe",
        answer_the_current_game,
    );

    let response = post_probe(app, Some(&first.to_string())).await;

    assert_eq!(
        response.status(),
        StatusCode::OK,
        "the header named the active Game"
    );
    assert_eq!(
        body_text(response).await,
        first.to_string(),
        "CurrentGame is the Game that the header check verified, not the Game of the switch"
    );
    assert_eq!(
        active_game_of(&state),
        second,
        "the seam did switch the active Game"
    );
}

#[tokio::test]
async fn test_a_switch_after_the_read_leaves_a_request_without_the_header_on_the_game_it_read() {
    let (state, first, second) = active_and_second_game();
    let app = router_that_switches_after_the_game_check(
        &state,
        second,
        "/probe",
        answer_the_current_game,
    );

    let response = post_probe(app, None).await;

    assert_eq!(response.status(), StatusCode::OK);
    assert_eq!(
        body_text(response).await,
        first.to_string(),
        "a request with no header acts on the Game that was active when it was read"
    );
}

#[tokio::test]
async fn test_current_game_without_the_read_layer_fails_instead_of_reading_the_active_game() {
    let (state, _first, _second) = active_and_second_game();
    let app = Router::new()
        .route("/probe", post(answer_the_current_game))
        .with_state(state);

    let response = post_probe(app, None).await;

    assert_eq!(
        response.status(),
        StatusCode::INTERNAL_SERVER_ERROR,
        "CurrentGame has no read of its own to fall back on"
    );
}
