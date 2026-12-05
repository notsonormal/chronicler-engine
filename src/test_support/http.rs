#[allow(clippy::expect_used)]
pub async fn body_text(response: axum::response::Response<axum::body::Body>) -> String {
    let bytes = axum::body::to_bytes(response.into_body(), usize::MAX)
        .await
        .expect("handler response body");
    String::from_utf8_lossy(&bytes).to_string()
}

/// The data of a request that went through reaches the screen through the change numbers,
/// not through the answer.
#[allow(clippy::expect_used)]
pub async fn assert_answers_nothing(response: axum::response::Response<axum::body::Body>) {
    assert_eq!(response.status(), axum::http::StatusCode::OK);
    for name in ["HX-Retarget", "HX-Reswap", "HX-Refresh"] {
        assert!(
            response.headers().get(name).is_none(),
            "a successful request must carry no {name} header"
        );
    }
    let body = body_text(response).await;
    assert!(
        body.is_empty(),
        "a successful request answers nothing: {body}"
    );
}

pub fn active_and_second_game() -> (
    crate::adapters::driving::http::AppState,
    crate::domain::model::game::GameId,
    crate::domain::model::game::GameId,
) {
    use crate::test_support::{
        TestAppBuilder, TestDataBuilder, active_game_of, seed_game_row, test_new_game,
    };

    let data = TestDataBuilder::default_test().build();
    let (state, storage) = TestAppBuilder::with_data(data.clone()).build_service_with_storage();
    let second = seed_game_row(
        &storage,
        &test_new_game(
            &data.world.name,
            &data.world.key,
            &data.persona.key,
            &data.persona.sheet.name,
            "Second Game",
        ),
    );
    let first = active_game_of(&state);
    assert_ne!(first, second, "the second Game is not the active one");
    (state, first, second)
}

#[allow(clippy::expect_used)]
async fn switch_to_the_second_game(
    axum::extract::State((state, second)): axum::extract::State<(
        crate::adapters::driving::http::AppState,
        crate::domain::model::game::GameId,
    )>,
    request: axum::extract::Request,
    next: axum::middleware::Next,
) -> axum::response::Response {
    state
        .game_catalogue
        .switch_game(second.0)
        .expect("the switch to the second Game lands");
    next.run(request).await
}

/// No production code has a hook between the Game header check and the handler. The switch
/// layer is added before the check, so it runs after it.
pub fn router_that_switches_after_the_game_check<H, T>(
    state: &crate::adapters::driving::http::AppState,
    second: crate::domain::model::game::GameId,
    path: &str,
    handler: H,
) -> axum::Router
where
    H: axum::handler::Handler<T, crate::adapters::driving::http::AppState>,
    T: 'static,
{
    use crate::adapters::driving::http::builders::router::{
        with_game_header_check, with_request_layers,
    };

    let route = axum::Router::new()
        .route(path, axum::routing::post(handler))
        .route_layer(axum::middleware::from_fn_with_state(
            (state.clone(), second),
            switch_to_the_second_game,
        ));
    with_request_layers(with_game_header_check(route), state).with_state(state.clone())
}
