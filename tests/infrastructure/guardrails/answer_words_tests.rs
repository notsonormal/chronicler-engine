use crate::answer_words::{
    check_http_answers_no_ad_hoc_not_found, check_post_handlers_can_answer_an_error,
    check_post_routes_have_words, check_request_paths_have_words,
    check_words_rows_are_router_routes,
};

const ROWS: [&str; 4] = [
    "/games",
    "/games/:id/rename",
    "/fragment/prompt-presets/new",
    "/prompt-presets/:id/mode-default",
];

const ROUTER: &str = r#"
    .route("/games", post(games::create))
    .route(
        "/games/:id/rename",
        post(games::rename),
    )
    .route("/fragment/games", get(games::list))
"#;

#[test]
fn test_check_post_routes_have_words_accepts_routes_with_rows() {
    assert!(check_post_routes_have_words("router.rs", ROUTER, &ROWS).is_empty());
}

#[test]
fn test_check_post_routes_have_words_rejects_a_post_route_with_no_row() {
    let without_rename = ["/games"];
    let violations = check_post_routes_have_words("router.rs", ROUTER, &without_rename);
    assert_eq!(violations.len(), 1, "{violations:?}");
    assert!(violations[0].message.contains("/games/:id/rename"));
    assert_eq!(
        violations[0].line, 3,
        "the violation names the line of the route"
    );
}

#[test]
fn test_check_post_routes_have_words_ignores_a_get_route() {
    let violations =
        check_post_routes_have_words("router.rs", ROUTER, &["/games", "/games/:id/rename"]);
    assert!(violations.is_empty(), "{violations:?}");
}

#[test]
fn test_check_request_paths_have_words_accepts_a_parameter_a_query_and_a_suffix_placeholder() {
    let template = r#"
        <button hx-post="/games/{{ id }}/rename">Rename</button>
        <button hx-get="/fragment/prompt-presets/new?type=system">Add</button>
        <button hx-post=\"/prompt-presets/{{ preset.id }}/mode-default{{ button.mode_query }}\">Use</button>
    "#;
    assert!(check_request_paths_have_words("template.rs", template, &ROWS).is_empty());
}

#[test]
fn test_check_request_paths_have_words_rejects_a_path_with_no_row() {
    let template = r#"<button hx-post="/games/{{ id }}/archive">Archive</button>"#;
    let violations = check_request_paths_have_words("template.rs", template, &ROWS);
    assert_eq!(violations.len(), 1, "{violations:?}");
    assert!(violations[0].message.contains("/games/{{ id }}/archive"));
}

#[test]
fn test_check_request_paths_have_words_rejects_a_suffix_that_names_another_route() {
    let template =
        r#"<button hx-post="/prompt-presets/{{ id }}/delete{{ query }}">Delete</button>"#;
    let violations = check_request_paths_have_words("template.rs", template, &ROWS);
    assert_eq!(violations.len(), 1, "{violations:?}");
}

#[test]
fn test_check_request_paths_have_words_skips_a_value_that_is_wholly_a_placeholder() {
    let template = r#"<form hx-post="{{ form_action }}"></form>"#;
    assert!(check_request_paths_have_words("template.rs", template, &ROWS).is_empty());
}

#[test]
fn test_check_request_paths_have_words_rejects_a_literal_segment_that_differs() {
    let template = r#"<button hx-get="/fragment/prompt-presets/old">Add</button>"#;
    let violations = check_request_paths_have_words("template.rs", template, &ROWS);
    assert_eq!(violations.len(), 1, "{violations:?}");
}

const WORDS_SOURCE: &str = r#"
    RouteWords::new("/games", "Game", "was not started"),
    RouteWords::new("/games/:key/rename", "Game", "was not renamed"),
"#;

#[test]
fn test_check_words_rows_are_router_routes_accepts_rows_that_the_router_names() {
    let words = r#"RouteWords::new("/games", "Game", "x"), RouteWords::new("/fragment/games", "form", "y")"#;
    assert!(check_words_rows_are_router_routes(ROUTER, "words.rs", words).is_empty());
}

#[test]
fn test_check_words_rows_are_router_routes_rejects_a_row_with_another_parameter_name() {
    let violations = check_words_rows_are_router_routes(ROUTER, "words.rs", WORDS_SOURCE);
    assert_eq!(violations.len(), 1, "{violations:?}");
    assert!(violations[0].message.contains("/games/:key/rename"));
    assert_eq!(violations[0].file, "words.rs");
    assert_eq!(
        violations[0].line, 3,
        "the violation names the line of the row"
    );
}

#[test]
fn test_check_post_routes_have_words_finds_a_post_handler_in_a_chain() {
    let router = r#"
    .route("/games", get(games::list).post(games::create))
    .route("/fragment/games", get(games::list))
"#;
    let violations = check_post_routes_have_words("router.rs", router, &[]);
    assert_eq!(violations.len(), 1, "{violations:?}");
    assert!(violations[0].message.contains("/games"));
    assert_eq!(violations[0].line, 2);
}

const STOP_ROUTER: &str = r#"
    .route(
        "/status/reset-busy",
        post(layout::handlers::reset_busy_handler),
    )
    .route("/status/busy", get(layout::handlers::busy_status_handler))
"#;

fn handler_file(source: &str) -> Vec<(String, String)> {
    vec![("endpoints.rs".to_string(), source.to_string())]
}

#[test]
fn test_check_post_handlers_can_answer_an_error_rejects_a_plain_html_handler() {
    let handlers = handler_file(
        r#"
pub async fn reset_busy_handler(
    State(state): State<AppState>,
    current: Option<CurrentGame>,
) -> Html<String> {
    Html("failed".to_string())
}
"#,
    );
    let violations =
        check_post_handlers_can_answer_an_error("router.rs", STOP_ROUTER, &handlers, &[]);
    assert_eq!(violations.len(), 1, "{violations:?}");
    assert!(violations[0].message.contains("reset_busy_handler"));
    assert_eq!(
        violations[0].line, 2,
        "the violation names the line of the route"
    );
}

#[test]
fn test_check_post_handlers_can_answer_an_error_accepts_a_response_and_ignores_a_get_route() {
    let handlers = handler_file(
        r#"
pub async fn reset_busy_handler(State(state): State<AppState>) -> Response<Body> {
    ok("reset")
}
pub async fn busy_status_handler() -> Html<String> {
    Html(String::new())
}
"#,
    );
    let violations =
        check_post_handlers_can_answer_an_error("router.rs", STOP_ROUTER, &handlers, &[]);
    assert!(violations.is_empty(), "{violations:?}");
}

#[test]
fn test_check_post_handlers_can_answer_an_error_accepts_a_listed_handler() {
    let handlers =
        handler_file("pub async fn reset_busy_handler() -> Html<String> { Html(String::new()) }");
    let allowed = [("reset_busy_handler", "a reason")];
    let violations =
        check_post_handlers_can_answer_an_error("router.rs", STOP_ROUTER, &handlers, &allowed);
    assert!(violations.is_empty(), "{violations:?}");
}

#[test]
fn test_check_post_handlers_can_answer_an_error_rejects_a_handler_with_no_definition() {
    let violations = check_post_handlers_can_answer_an_error("router.rs", STOP_ROUTER, &[], &[]);
    assert_eq!(violations.len(), 1, "{violations:?}");
    assert!(violations[0].message.contains("no definition"));
}

#[test]
fn test_check_http_answers_no_ad_hoc_not_found_rejects_literal_not_found_and_allows_comments() {
    let source = "// \"Game not found\" in a comment stays allowed\nreturn not_found_answer(MissingRecord::Game);\nreturn invalid_answer(\"World not found\");\n";
    let violations = check_http_answers_no_ad_hoc_not_found("worlds.rs", source);
    assert_eq!(violations.len(), 1, "{violations:?}");
    assert_eq!(violations[0].line, 3);
}
