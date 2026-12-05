use axum::body::Body;
use axum::extract::Request;
use axum::http::StatusCode;
use tower::ServiceExt;

use super::chat_window::reset_handler;
use crate::test_support::http::{active_and_second_game, router_that_switches_after_the_game_check};
use crate::test_support::{active_game_of, body_text};

#[tokio::test]
async fn test_a_reset_whose_game_a_switch_left_is_refused_and_writes_nothing() {
    let (state, first, second) = active_and_second_game();
    let games_before = state.game_catalogue.list_games().unwrap();
    let app = router_that_switches_after_the_game_check(&state, second, "/reset", reset_handler);

    let request = Request::builder()
        .method("POST")
        .uri("/reset")
        .header("x-chronicler-game", first.to_string())
        .body(Body::empty())
        .unwrap();
    let response = app.oneshot(request).await.unwrap();

    assert_eq!(
        response.status(),
        StatusCode::CONFLICT,
        "the Game that the reset carried is no longer active"
    );
    let body = body_text(response).await;
    assert!(
        body.contains("The active Game changed, so the Game was not reset."),
        "the first line of the refusal of a changed active Game: {body}"
    );
    assert!(
        body.contains("The request named a Game that is no longer active."),
        "the second line of the refusal of a changed active Game: {body}"
    );
    assert_eq!(
        active_game_of(&state),
        second,
        "the reset leaves the pointer on the Game of the switch"
    );
    let games_after = state.game_catalogue.list_games().unwrap();
    assert_eq!(
        games_after.iter().map(|game| game.id).collect::<Vec<_>>(),
        games_before.iter().map(|game| game.id).collect::<Vec<_>>(),
        "the reset creates no Game and deletes no Game, also not the Game it carried"
    );
}
