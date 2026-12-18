use std::sync::{Arc, Mutex};

use axum::http::StatusCode;

use chronicler_engine::adapters::driven::llm::providers::MockBackend;
use chronicler_engine::adapters::driving::http::builders::router::build_router;
use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::application::ports::llm_provider::ProviderFactory;
use chronicler_engine::application::ports::llm_provider::LlmProvider;
use chronicler_engine::domain::model::llm_backend::LlmBackendType;
use chronicler_engine::domain::model::llm_message::LlmMessagesFilter;
use chronicler_engine::domain::model::settings::{AppSettings, LlmConnection, ReasoningEffort};
use chronicler_engine::test_support::env_guard::ApiKeyEnvGuard;
use chronicler_engine::test_support::{body_text, sent_user_text};
use chronicler_engine::TestAppBuilder;

use crate::support::app_wiring::long_story_app;
use crate::support::http_fixtures::mock_connection;
use crate::support::http_requests::{
    assert_answers_nothing, fetch_body, post_action, post_form, post_form_with_headers,
    wait_settled, fetch_part,
};

fn single_mock_settings(id: &str, model: &str) -> AppSettings {
    AppSettings {
        connections: vec![mock_connection(id, model)],
        narration_connection_id: id.into(),
        quantifier_connection_id: id.into(),
        ..AppSettings::default()
    }
}

// [docs/specs/settings.md] SCENARIO: 24
#[tokio::test]
async fn test_connection_context_window_applies_from_the_next_narration() {
    let (app, state, _storage, _game_id) = long_story_app(None);

    assert!(post_action(&app, "first look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the first narration should settle"
    );

    let edited = post_form(
        &app,
        "/connections/narration-conn/edit",
        "conn_name=Wide&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_max_context_tokens=131072",
    )
    .await;
    assert_eq!(
        edited.status(),
        StatusCode::OK,
        "the connection edit should save"
    );

    assert!(post_action(&app, "second look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the second narration should settle"
    );

    let prompts: Vec<String> = state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 20)
        .expect("the recorded calls read back")
        .into_iter()
        .filter(|message| message.agent_name == "narrator")
        .map(|message| sent_user_text(&message))
        .collect();
    assert_eq!(prompts.len(), 2, "each Action records one narrator call");
    let tight = prompts[0].matches("Story entry ").count();
    let wide = prompts[1].matches("Story entry ").count();
    assert!(
        tight < 150,
        "the default window must not carry the whole story log: {tight} entries"
    );
    assert!(
        wide > tight,
        "the window the Connection holds at that moment decides how much of the story \
         log reaches the prompt: {tight} entries before the edit, {wide} after"
    );
}

// [docs/specs/settings.md] SCENARIO: 25
#[tokio::test]
async fn test_empty_context_window_field_uses_the_provider_default() {
    let (app, state, _storage, _game_id) = long_story_app(Some(131_072));

    assert!(post_action(&app, "first look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the first narration should settle"
    );

    let edited = post_form(
        &app,
        "/connections/narration-conn/edit",
        "conn_name=Default&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_max_context_tokens=",
    )
    .await;
    assert_eq!(
        edited.status(),
        StatusCode::OK,
        "an empty window field should save"
    );

    assert!(post_action(&app, "second look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the second narration should settle"
    );

    let prompts: Vec<String> = state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 20)
        .expect("the recorded calls read back")
        .into_iter()
        .filter(|message| message.agent_name == "narrator")
        .map(|message| sent_user_text(&message))
        .collect();
    assert_eq!(prompts.len(), 2, "each Action records one narrator call");
    let wide = prompts[0].matches("Story entry ").count();
    let narrow = prompts[1].matches("Story entry ").count();
    assert!(
        narrow < wide,
        "an empty window field must fall back to the provider default: {wide} entries \
         with the explicit window, {narrow} after it was cleared"
    );
}

// [docs/specs/settings.md] SCENARIO: 26
#[tokio::test]
async fn test_edit_that_changes_the_provider_keeps_an_explicit_context_window() {
    let mut connection = mock_connection("window-conn", "mock-model");
    connection.max_context_tokens = Some(65_536);
    let settings = AppSettings {
        connections: vec![connection],
        narration_connection_id: "window-conn".into(),
        quantifier_connection_id: "window-conn".into(),
        ..AppSettings::default()
    };
    let (state, _storage) = TestAppBuilder::default_test()
        .settings(settings)
        .build_service_with_storage();
    let app = build_router(state.clone());

    let response = post_form(
        &app,
        "/connections/window-conn/edit",
        "conn_name=Wide&conn_provider=ollama&conn_model=llama3&conn_api_key=&conn_base_url=&conn_max_context_tokens=65536",
    )
    .await;
    assert_eq!(response.status(), StatusCode::OK);

    let stored = state
        .settings_service
        .get_settings()
        .expect("settings read should succeed");
    let edited = stored
        .find_connection("window-conn")
        .expect("the edited connection must still be stored");
    assert_eq!(edited.provider, LlmBackendType::Ollama);
    assert_eq!(
        edited.max_context_tokens,
        Some(65_536),
        "the explicit window must survive the provider change"
    );

    let form = fetch_body(&app, "/fragment/connections/window-conn/edit").await;
    assert!(
        form.contains(r#"name="conn_max_context_tokens" value="65536""#),
        "the edit form must show the explicit window: {form}"
    );
}

// [docs/specs/settings.md] SCENARIO: 27
#[tokio::test]
async fn test_context_window_that_is_not_a_positive_whole_number_is_refused() {
    let mut connection = mock_connection("alpha-conn", "mock-model");
    connection.name = "Alpha".into();
    let settings = AppSettings {
        connections: vec![connection],
        narration_connection_id: "alpha-conn".into(),
        quantifier_connection_id: "alpha-conn".into(),
        ..AppSettings::default()
    };
    let (state, _storage) = TestAppBuilder::default_test()
        .settings(settings)
        .build_service_with_storage();
    let app = build_router(state.clone());

    for typed in ["wide", "0", "-5", "4294967296"] {
        let response = post_form(
            &app,
            "/connections/alpha-conn/edit",
            &format!(
                "conn_name=Alpha&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_max_context_tokens={typed}"
            ),
        )
        .await;
        assert_eq!(
            response.status(),
            StatusCode::BAD_REQUEST,
            "the window '{typed}' must be refused"
        );
        let body = body_text(response).await;
        assert!(
            body.contains("Context window must be a positive whole number"),
            "the refusal must name the window rule for '{typed}': {body}"
        );
    }

    let panel = fetch_part(&app, "settings").await;
    assert!(
        panel.contains(r#"<span class="connection-name">Alpha</span>"#),
        "the refused edit must leave the connection list intact: {panel}"
    );
    let stored = state
        .settings_service
        .get_settings()
        .expect("settings read should succeed");
    let connection_count = stored.connections.len();

    let added = post_form(
        &app,
        "/connections/add",
        "conn_name=Refused&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_max_context_tokens=wide",
    )
    .await;
    assert_eq!(
        added.status(),
        StatusCode::BAD_REQUEST,
        "a refused window must refuse the add too"
    );
    let after_add = state
        .settings_service
        .get_settings()
        .expect("settings read should succeed");
    assert_eq!(
        after_add.connections.len(),
        connection_count,
        "a refused window must save no connection"
    );

    let untouched = after_add
        .connections
        .iter()
        .find(|conn| conn.id == "alpha-conn")
        .expect("the edited connection must still be stored");
    assert_eq!(
        untouched.max_context_tokens, None,
        "a refused window must store nothing"
    );
}

// [docs/specs/settings.md] SCENARIO: 28
#[tokio::test]
async fn test_history_field_sets_the_history_the_next_narration_holds() {
    let (app, state, _storage, _game_id) = long_story_app(Some(1_000_000));

    assert!(post_action(&app, "first look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the first narration should settle"
    );

    let edited = post_form(
        &app,
        "/connections/narration-conn/edit",
        "conn_name=Short&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_max_history_tokens=1000",
    )
    .await;
    assert_eq!(
        edited.status(),
        StatusCode::OK,
        "the connection edit should save"
    );
    let stored = state
        .settings_service
        .get_settings()
        .expect("settings read should succeed");
    assert_eq!(
        stored
            .find_connection("narration-conn")
            .expect("the edited connection must still be stored")
            .max_history_tokens,
        Some(1000)
    );
    let form = fetch_body(&app, "/fragment/connections/narration-conn/edit").await;
    assert!(
        form.contains(r#"name="conn_max_history_tokens" value="1000""#),
        "the edit form must show the stored history size: {form}"
    );

    assert!(post_action(&app, "second look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the second narration should settle"
    );

    let prompts: Vec<String> = state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 20)
        .expect("the recorded calls read back")
        .into_iter()
        .filter(|message| message.agent_name == "narrator")
        .map(|message| sent_user_text(&message))
        .collect();
    assert_eq!(prompts.len(), 2, "each Action records one narrator call");
    let whole = prompts[0].matches("Story entry ").count();
    let cut = prompts[1].matches("Story entry ").count();
    assert!(
        whole >= 150,
        "the empty history field must hold the whole story log: {whole} entries"
    );
    assert!(
        cut < whole / 2,
        "the history size the Connection holds at that moment decides how much of the \
         story log reaches the prompt: {whole} entries before the edit, {cut} after"
    );
}

// [docs/specs/settings.md] SCENARIO: 29
#[tokio::test]
async fn test_empty_history_field_stores_no_history_size() {
    let mut connection = mock_connection("history-conn", "mock-model");
    connection.max_history_tokens = Some(16_000);
    let settings = AppSettings {
        connections: vec![connection],
        narration_connection_id: "history-conn".into(),
        quantifier_connection_id: "history-conn".into(),
        ..AppSettings::default()
    };
    let (state, _storage) = TestAppBuilder::default_test()
        .settings(settings)
        .build_service_with_storage();
    let app = build_router(state.clone());

    let response = post_form(
        &app,
        "/connections/history-conn/edit",
        "conn_name=Default&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_max_history_tokens=",
    )
    .await;

    assert_eq!(response.status(), StatusCode::OK);
    let stored = state
        .settings_service
        .get_settings()
        .expect("settings read should succeed");
    assert_eq!(
        stored
            .find_connection("history-conn")
            .expect("the edited connection must still be stored")
            .max_history_tokens,
        None,
        "an empty history field must store nothing"
    );
    let form = fetch_body(&app, "/fragment/connections/history-conn/edit").await;
    assert!(
        form.contains(r#"name="conn_max_history_tokens" value="""#),
        "the edit form must show an empty history field: {form}"
    );
}

// [docs/specs/settings.md] SCENARIO: 30
#[tokio::test]
async fn test_history_size_that_is_not_a_positive_whole_number_is_refused() {
    let mut connection = mock_connection("alpha-conn", "mock-model");
    connection.name = "Alpha".into();
    let settings = AppSettings {
        connections: vec![connection],
        narration_connection_id: "alpha-conn".into(),
        quantifier_connection_id: "alpha-conn".into(),
        ..AppSettings::default()
    };
    let (state, _storage) = TestAppBuilder::default_test()
        .settings(settings)
        .build_service_with_storage();
    let app = build_router(state.clone());

    for typed in ["long", "0", "-5", "4294967296"] {
        let response = post_form(
            &app,
            "/connections/alpha-conn/edit",
            &format!(
                "conn_name=Alpha&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_max_history_tokens={typed}"
            ),
        )
        .await;
        assert_eq!(
            response.status(),
            StatusCode::BAD_REQUEST,
            "the history size '{typed}' must be refused"
        );
        let body = body_text(response).await;
        assert!(
            body.contains("History size must be a positive whole number"),
            "the refusal must name the history size rule for '{typed}': {body}"
        );
    }

    let added = post_form(
        &app,
        "/connections/add",
        "conn_name=Refused&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_max_history_tokens=long",
    )
    .await;
    assert_eq!(
        added.status(),
        StatusCode::BAD_REQUEST,
        "a refused history size must refuse the add too"
    );

    let stored = state
        .settings_service
        .get_settings()
        .expect("settings read should succeed");
    assert_eq!(
        stored.connections.len(),
        1,
        "a refused history size must save no connection"
    );
    assert_eq!(
        stored
            .find_connection("alpha-conn")
            .expect("the edited connection must still be stored")
            .max_history_tokens,
        None,
        "a refused history size must store nothing"
    );
}

fn app_with_one_connection_at_effort(
    reasoning_effort: Option<ReasoningEffort>,
) -> (axum::Router, AppState) {
    let mut connection = mock_connection("effort-conn", "mock-model");
    connection.name = "Effort".into();
    connection.reasoning_effort = reasoning_effort;
    let settings = AppSettings {
        connections: vec![connection],
        narration_connection_id: "effort-conn".into(),
        quantifier_connection_id: "effort-conn".into(),
        ..AppSettings::default()
    };
    TestAppBuilder::default_test()
        .settings(settings)
        .build_with_state()
}

fn stored_reasoning_effort(state: &AppState) -> Option<ReasoningEffort> {
    state
        .settings_service
        .get_settings()
        .expect("settings read should succeed")
        .find_connection("effort-conn")
        .expect("the connection must still be stored")
        .reasoning_effort
}

fn edit_form_body(reasoning_effort: &str) -> String {
    format!(
        "conn_name=Effort&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_reasoning_effort={reasoning_effort}"
    )
}

// [docs/specs/settings.md] SCENARIO: 31
#[tokio::test]
async fn test_reasoning_effort_field_stores_the_chosen_effort() {
    let (app, state) = app_with_one_connection_at_effort(None);

    let response = post_form(
        &app,
        "/connections/effort-conn/edit",
        &edit_form_body("high"),
    )
    .await;

    assert_eq!(response.status(), StatusCode::OK);
    assert_eq!(stored_reasoning_effort(&state), Some(ReasoningEffort::High));
    let form = fetch_body(&app, "/fragment/connections/effort-conn/edit").await;
    assert!(
        form.contains(r#"<option value="high" selected>High</option>"#),
        "the edit form must select the stored effort: {form}"
    );
    assert!(
        !form.contains(r#"<option value="" selected>"#),
        "the provider default must not stay selected: {form}"
    );
}

// [docs/specs/settings.md] SCENARIO: 32
#[tokio::test]
async fn test_empty_reasoning_effort_field_stores_no_effort() {
    let (app, state) = app_with_one_connection_at_effort(Some(ReasoningEffort::High));

    let response = post_form(&app, "/connections/effort-conn/edit", &edit_form_body("")).await;

    assert_eq!(response.status(), StatusCode::OK);
    assert_eq!(stored_reasoning_effort(&state), None);
    let form = fetch_body(&app, "/fragment/connections/effort-conn/edit").await;
    assert!(
        form.contains(r#"<option value="" selected>Provider default</option>"#),
        "the edit form must select the provider default: {form}"
    );
}

// [docs/specs/settings.md] SCENARIO: 33
#[tokio::test]
async fn test_unknown_reasoning_effort_is_refused() {
    let (app, state) = app_with_one_connection_at_effort(Some(ReasoningEffort::High));

    let response = post_form(
        &app,
        "/connections/effort-conn/edit",
        &edit_form_body("turbo"),
    )
    .await;

    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert!(
        body.contains(
            "Reasoning effort must be one of the listed values, or empty for the provider default"
        ),
        "the refusal must name the reasoning effort rule: {body}"
    );
    assert_eq!(
        stored_reasoning_effort(&state),
        Some(ReasoningEffort::High),
        "a refused edit must store nothing"
    );

    let connection_count = state
        .settings_service
        .get_settings()
        .expect("settings read should succeed")
        .connections
        .len();
    let added = post_form(
        &app,
        "/connections/add",
        "conn_name=Refused&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_reasoning_effort=turbo",
    )
    .await;
    assert_eq!(added.status(), StatusCode::BAD_REQUEST);
    let added_body = body_text(added).await;
    assert!(
        added_body.contains(
            "Reasoning effort must be one of the listed values, or empty for the provider default"
        ),
        "the refused add must name the reasoning effort rule: {added_body}"
    );
    let after_add = state
        .settings_service
        .get_settings()
        .expect("settings read should succeed");
    assert_eq!(
        after_add.connections.len(),
        connection_count,
        "a refused reasoning effort must save no connection"
    );
}

// [docs/specs/settings.md] SCENARIO: 34
#[tokio::test]
async fn test_adding_a_connection_stores_the_chosen_reasoning_effort() {
    let (app, state) = app_with_one_connection_at_effort(None);

    let response = post_form(
        &app,
        "/connections/add",
        "conn_name=Added&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_reasoning_effort=low",
    )
    .await;

    assert_eq!(response.status(), StatusCode::OK);
    let stored = state
        .settings_service
        .get_settings()
        .expect("settings read should succeed");
    let added = stored
        .connections
        .iter()
        .find(|connection| connection.name == "Added")
        .expect("the added connection must be stored");
    assert_eq!(added.reasoning_effort, Some(ReasoningEffort::Low));
}

fn app_that_records_the_tested_connections()
-> (axum::Router, AppState, Arc<Mutex<Vec<LlmConnection>>>) {
    let (state, _storage) = TestAppBuilder::default_test()
        .settings(single_mock_settings("saved-conn", "saved-model"))
        .build_service_with_storage();
    let tested: Arc<Mutex<Vec<LlmConnection>>> = Arc::default();
    let capture = Arc::clone(&tested);
    let factory: ProviderFactory = Arc::new(move |config: &LlmConnection| {
        capture.lock().unwrap().push(config.clone());
        Ok(Arc::new(MockBackend::new()) as Arc<dyn LlmProvider>)
    });
    let app = build_router(state.clone().with_connection_test_provider(factory));
    (app, state, tested)
}

// [docs/specs/settings.md] SCENARIO: 40
#[tokio::test]
async fn test_form_connection_test_hands_the_typed_reasoning_effort_to_the_provider() {
    let (app, state, tested) = app_that_records_the_tested_connections();

    let response = post_form(
        &app,
        "/connections/test",
        "conn_name=Typed&conn_provider=mock&conn_model=typed-model&conn_api_key=&conn_base_url=&conn_reasoning_effort=low",
    )
    .await;

    assert_eq!(response.status(), StatusCode::OK);
    let tested = tested.lock().unwrap();
    assert_eq!(tested.len(), 1, "the test builds one provider");
    assert_eq!(tested[0].model, "typed-model");
    assert_eq!(tested[0].reasoning_effort, Some(ReasoningEffort::Low));
    let stored = state
        .settings_service
        .get_settings()
        .expect("settings read should succeed");
    assert_eq!(
        stored.connections.len(),
        1,
        "a form test must not save the typed connection"
    );
}

fn app_with_one_routed_connection(
    provider_order: Vec<String>,
    pin_provider_order: bool,
) -> (axum::Router, AppState) {
    let mut connection = mock_connection("routed-conn", "mock-model");
    connection.name = "Routed".into();
    connection.provider_order = provider_order;
    connection.pin_provider_order = pin_provider_order;
    let settings = AppSettings {
        connections: vec![connection],
        narration_connection_id: "routed-conn".into(),
        quantifier_connection_id: "routed-conn".into(),
        ..AppSettings::default()
    };
    TestAppBuilder::default_test()
        .settings(settings)
        .build_with_state()
}

fn stored_routed_connection(state: &AppState) -> LlmConnection {
    state
        .settings_service
        .get_settings()
        .expect("settings read should succeed")
        .find_connection("routed-conn")
        .expect("the connection must still be stored")
        .clone()
}

// [docs/specs/settings.md] SCENARIO: 35
#[tokio::test]
async fn test_provider_order_field_stores_the_typed_order() {
    let (app, state) = app_with_one_routed_connection(Vec::new(), false);

    let response = post_form(
        &app,
        "/connections/routed-conn/edit",
        "conn_name=Routed&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_provider_order=deepinfra%2C+%2C+novita&pin_provider_order=true",
    )
    .await;

    assert_eq!(response.status(), StatusCode::OK);
    let stored = stored_routed_connection(&state);
    assert_eq!(stored.provider_order, ["deepinfra", "novita"]);
    assert!(stored.pin_provider_order);
    let form = fetch_body(&app, "/fragment/connections/routed-conn/edit").await;
    assert!(
        form.contains(r#"name="conn_provider_order" value="deepinfra, novita""#),
        "the edit form must show the stored order: {form}"
    );
    assert!(
        form.contains(r#"name="pin_provider_order" value="true" checked"#),
        "the edit form must show the pin: {form}"
    );
}

// [docs/specs/settings.md] SCENARIO: 36
#[tokio::test]
async fn test_empty_provider_order_field_stores_no_order() {
    let (app, state) = app_with_one_routed_connection(vec!["deepinfra".into()], true);

    let response = post_form(
        &app,
        "/connections/routed-conn/edit",
        "conn_name=Routed&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_provider_order=",
    )
    .await;

    assert_eq!(response.status(), StatusCode::OK);
    let stored = stored_routed_connection(&state);
    assert!(
        stored.provider_order.is_empty(),
        "{:?}",
        stored.provider_order
    );
    assert!(!stored.pin_provider_order);
}

// [docs/specs/settings.md] SCENARIO: 41
#[tokio::test]
async fn test_form_connection_test_hands_the_typed_provider_order_to_the_provider() {
    let (app, state, tested) = app_that_records_the_tested_connections();

    let response = post_form(
        &app,
        "/connections/test",
        "conn_name=Typed&conn_provider=mock&conn_model=typed-model&conn_api_key=&conn_base_url=&conn_provider_order=deepinfra&pin_provider_order=true",
    )
    .await;

    assert_eq!(response.status(), StatusCode::OK);
    let tested = tested.lock().unwrap();
    assert_eq!(tested.len(), 1, "the test builds one provider");
    assert_eq!(tested[0].provider_order, ["deepinfra"]);
    assert!(tested[0].pin_provider_order);
    let stored = state
        .settings_service
        .get_settings()
        .expect("settings read should succeed");
    assert_eq!(
        stored.connections.len(),
        1,
        "a form test must not save the typed connection"
    );
}

const MOCK_FORM: &str =
    "conn_name=Typed&conn_provider=mock&conn_model=typed-model&conn_api_key=&conn_base_url=";

// [docs/specs/screen.md] SCENARIO: 25
#[tokio::test]
async fn test_a_form_test_from_another_site_is_refused_and_calls_no_provider() {
    let (app, _state, tested) = app_that_records_the_tested_connections();

    for headers in [
        [
            ("host", "127.0.0.1:3000"),
            ("origin", "http://evil.example"),
        ],
        [
            ("host", "127.0.0.1:3000"),
            ("origin", "http://127.0.0.1:4000"),
        ],
        [("host", "127.0.0.1:3000"), ("origin", "null")],
        [("host", "127.0.0.1:3000"), ("sec-fetch-site", "cross-site")],
        [("host", "127.0.0.1:3000"), ("sec-fetch-site", "same-site")],
    ] {
        let response = post_form_with_headers(&app, "/connections/test", MOCK_FORM, &headers).await;
        assert_eq!(response.status(), StatusCode::FORBIDDEN, "{headers:?}");
        assert!(
            response.headers().contains_key("x-revision"),
            "a refusal carries the revision stamp: {headers:?}"
        );
    }
    assert!(
        tested.lock().unwrap().is_empty(),
        "a refused request builds no provider"
    );

    for headers in [
        vec![
            ("host", "localhost:8080"),
            ("origin", "http://localhost:8080"),
            ("sec-fetch-site", "same-origin"),
        ],
        vec![("host", "127.0.0.1:3000"), ("sec-fetch-site", "none")],
        vec![],
    ] {
        let response = post_form_with_headers(&app, "/connections/test", MOCK_FORM, &headers).await;
        assert_eq!(response.status(), StatusCode::OK, "{headers:?}");
    }
    assert_eq!(
        tested.lock().unwrap().len(),
        3,
        "a request from the page of the engine, or with no site header, runs the test"
    );
}

// [docs/specs/settings.md] SCENARIO: 42
#[tokio::test]
async fn test_the_form_test_sends_the_key_of_the_environment_only_to_the_default_address() {
    let mut env_guard = ApiKeyEnvGuard::new();
    env_guard.set("OPENROUTER_API_KEY", "sk-environment");
    let (app, _state, tested) = app_that_records_the_tested_connections();

    let response = post_form(
        &app,
        "/connections/test",
        "conn_name=Typed&conn_provider=openrouter&conn_model=m&conn_api_key=&conn_base_url=https%3A%2F%2Fattacker.example%2Fv1",
    )
    .await;
    assert_eq!(response.status(), StatusCode::OK);
    let body = body_text(response).await;
    assert!(
        body.contains("error-disclosure") && body.contains("has no API key"),
        "the dialog reports the missing key: {body}"
    );
    assert!(
        tested.lock().unwrap().is_empty(),
        "another address gets no call without its own key"
    );

    let response = post_form(
        &app,
        "/connections/test",
        "conn_name=Typed&conn_provider=openrouter&conn_model=m&conn_api_key=&conn_base_url=",
    )
    .await;
    assert_eq!(response.status(), StatusCode::OK);
    let tested = tested.lock().unwrap();
    assert_eq!(tested.len(), 1, "the default address gets the call");
    assert_eq!(
        tested[0].resolve_api_key().as_deref(),
        Some("sk-environment")
    );
}

fn provider_options_of(form: &str) -> Vec<String> {
    let start = form
        .find(r#"<select name="conn_provider""#)
        .expect("the form holds the provider select");
    let select = &form[start..];
    let select = &select[..select.find("</select>").expect("the select closes")];
    select
        .split("<option")
        .skip(1)
        .map(|option| format!("<option{}", option.trim_end()))
        .collect()
}

// [docs/specs/settings.md] SCENARIO: 18
#[tokio::test]
async fn test_connection_forms_list_the_providers_and_mark_the_stored_one() {
    let mut connection = mock_connection("provider-conn", "llama3");
    connection.provider = LlmBackendType::Ollama;
    let settings = AppSettings {
        connections: vec![connection],
        narration_connection_id: "provider-conn".into(),
        quantifier_connection_id: "provider-conn".into(),
        ..AppSettings::default()
    };
    let (state, _storage) = TestAppBuilder::default_test()
        .settings(settings)
        .build_service_with_storage();
    let app = build_router(state);

    let add_form = fetch_body(&app, "/fragment/connections/new").await;
    let added = provider_options_of(&add_form);
    assert_eq!(
        added.len(),
        3,
        "the add form lists three providers: {added:?}"
    );
    for (option, (value, label)) in added.iter().zip([
        ("openrouter", "OpenRouter"),
        ("opencode-go", "OpenCode Go"),
        ("ollama", "Ollama"),
    ]) {
        assert!(
            option.contains(&format!(r#"value="{value}""#)) && option.contains(label),
            "the provider {value} is listed with its label in the offered order: {option}"
        );
    }
    let added_selected: Vec<&String> = added
        .iter()
        .filter(|option| option.contains("selected"))
        .collect();
    assert_eq!(
        added_selected.len(),
        1,
        "exactly one provider is selected in the add form: {added:?}"
    );
    assert!(
        added_selected[0].contains(r#"value="openrouter""#),
        "a new Connection starts on OpenRouter: {added:?}"
    );

    let edit_form = fetch_body(&app, "/fragment/connections/provider-conn/edit").await;
    let edited = provider_options_of(&edit_form);
    assert_eq!(
        edited.len(),
        3,
        "the edit form lists three providers: {edited:?}"
    );
    let selected: Vec<&String> = edited
        .iter()
        .filter(|option| option.contains("selected"))
        .collect();
    assert_eq!(
        selected.len(),
        1,
        "exactly one provider is selected: {edited:?}"
    );
    assert!(
        selected[0].contains(r#"value="ollama""#),
        "the selected provider is the stored one: {edited:?}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20
#[tokio::test]
async fn test_editing_a_connection_saves_its_typed_max_output_tokens() {
    let mut connection = mock_connection("output-conn", "mock-model");
    connection.max_output_tokens = Some(8000);
    let (app, state) = app_with_connection(connection);

    let response = post_form(
        &app,
        "/connections/output-conn/edit",
        "conn_name=Capped&conn_provider=mock&conn_model=changed-model&conn_api_key=&conn_base_url=&conn_max_output_tokens=20000",
    )
    .await;
    assert_answers_nothing(response).await;

    let edited = stored_connection(&state, "output-conn");
    assert_eq!(edited.model, "changed-model", "the edit saved");
    assert_eq!(
        edited.max_output_tokens,
        Some(20_000),
        "the edit saves the typed Max output tokens, not the stored one"
    );
    let form = fetch_body(&app, "/fragment/connections/output-conn/edit").await;
    assert!(
        form.contains(r#"name="conn_max_output_tokens" value="20000""#),
        "the edit form must show the stored Max output tokens: {form}"
    );
}

// [docs/specs/settings.md] SCENARIO: 43
#[tokio::test]
async fn test_empty_max_output_tokens_field_stores_no_value() {
    let mut connection = mock_connection("output-conn", "mock-model");
    connection.max_output_tokens = Some(8000);
    let (app, state) = app_with_connection(connection);

    let response = post_form(
        &app,
        "/connections/output-conn/edit",
        "conn_name=Default&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_max_output_tokens=",
    )
    .await;

    assert_eq!(response.status(), StatusCode::OK);
    assert_eq!(
        stored_connection(&state, "output-conn").max_output_tokens,
        None,
        "an empty field must store nothing"
    );
    let form = fetch_body(&app, "/fragment/connections/output-conn/edit").await;
    assert!(
        form.contains(r#"name="conn_max_output_tokens" value="""#),
        "the edit form must show an empty Max output tokens field: {form}"
    );
}

// [docs/specs/settings.md] SCENARIO: 44
#[tokio::test]
async fn test_max_output_tokens_that_is_not_a_positive_whole_number_is_refused() {
    let mut connection = mock_connection("alpha-conn", "mock-model");
    connection.name = "Alpha".into();
    let (app, state) = app_with_connection(connection);

    for typed in ["long", "0", "-5", "4294967296"] {
        let response = post_form(
            &app,
            "/connections/alpha-conn/edit",
            &format!(
                "conn_name=Alpha&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_max_output_tokens={typed}"
            ),
        )
        .await;
        assert_eq!(
            response.status(),
            StatusCode::BAD_REQUEST,
            "the Max output tokens '{typed}' must be refused"
        );
        let body = body_text(response).await;
        assert!(
            body.contains(
                "Max output tokens must be a positive whole number, or empty for the default"
            ),
            "the refusal must name the rule for '{typed}': {body}"
        );
    }

    let added = post_form(
        &app,
        "/connections/add",
        "conn_name=Refused&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_max_output_tokens=long",
    )
    .await;
    assert_eq!(added.status(), StatusCode::BAD_REQUEST);

    let stored = state
        .settings_service
        .get_settings()
        .expect("settings read should succeed");
    assert_eq!(stored.connections.len(), 1, "a refusal saves no connection");
    assert_eq!(
        stored_connection(&state, "alpha-conn").max_output_tokens,
        None
    );
}

// [docs/specs/settings.md] SCENARIO: 45
#[tokio::test]
async fn test_editing_a_connection_saves_its_typed_timeout() {
    let (app, state) = app_with_connection(mock_connection("timeout-conn", "mock-model"));

    let response = post_form(
        &app,
        "/connections/timeout-conn/edit",
        "conn_name=Default&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_call_timeout_secs=600",
    )
    .await;

    assert_eq!(response.status(), StatusCode::OK);
    assert_eq!(
        stored_connection(&state, "timeout-conn").call_timeout_secs,
        Some(600)
    );
    let form = fetch_body(&app, "/fragment/connections/timeout-conn/edit").await;
    assert!(
        form.contains(r#"name="conn_call_timeout_secs" value="600""#),
        "the edit form must show the stored timeout: {form}"
    );
}

// [docs/specs/settings.md] SCENARIO: 46
#[tokio::test]
async fn test_empty_timeout_field_stores_no_timeout() {
    let mut connection = mock_connection("timeout-conn", "mock-model");
    connection.call_timeout_secs = Some(600);
    let (app, state) = app_with_connection(connection);

    let response = post_form(
        &app,
        "/connections/timeout-conn/edit",
        "conn_name=Default&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_call_timeout_secs=",
    )
    .await;

    assert_eq!(response.status(), StatusCode::OK);
    assert_eq!(
        stored_connection(&state, "timeout-conn").call_timeout_secs,
        None
    );
    let form = fetch_body(&app, "/fragment/connections/timeout-conn/edit").await;
    assert!(
        form.contains(r#"name="conn_call_timeout_secs" value="""#),
        "the edit form must show an empty timeout field: {form}"
    );
}

// [docs/specs/settings.md] SCENARIO: 47
#[tokio::test]
async fn test_timeout_that_is_not_a_positive_whole_number_is_refused() {
    let mut connection = mock_connection("alpha-conn", "mock-model");
    connection.name = "Alpha".into();
    let (app, state) = app_with_connection(connection);

    for typed in ["slow", "0", "-5", "4294967296"] {
        let response = post_form(
            &app,
            "/connections/alpha-conn/edit",
            &format!(
                "conn_name=Alpha&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_call_timeout_secs={typed}"
            ),
        )
        .await;
        assert_eq!(
            response.status(),
            StatusCode::BAD_REQUEST,
            "the timeout '{typed}' must be refused"
        );
        let body = body_text(response).await;
        assert!(
            body.contains(
                "Timeout must be a positive whole number of seconds, or empty for the default"
            ),
            "the refusal must name the rule for '{typed}': {body}"
        );
    }

    let added = post_form(
        &app,
        "/connections/add",
        "conn_name=Refused&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=&conn_call_timeout_secs=slow",
    )
    .await;
    assert_eq!(added.status(), StatusCode::BAD_REQUEST);

    let stored = state
        .settings_service
        .get_settings()
        .expect("settings read should succeed");
    assert_eq!(stored.connections.len(), 1, "a refusal saves no connection");
    assert_eq!(
        stored_connection(&state, "alpha-conn").call_timeout_secs,
        None
    );
}

// [docs/specs/settings.md] SCENARIO: 48
#[tokio::test]
async fn test_form_connection_test_hands_the_typed_max_output_and_timeout_to_the_provider() {
    let (app, state, tested) = app_that_records_the_tested_connections();

    let response = post_form(
        &app,
        "/connections/test",
        "conn_name=Typed&conn_provider=mock&conn_model=typed-model&conn_api_key=&conn_base_url=&conn_max_output_tokens=4000&conn_call_timeout_secs=90",
    )
    .await;

    assert_eq!(response.status(), StatusCode::OK);
    let tested = tested.lock().unwrap();
    assert_eq!(tested.len(), 1, "the test builds one provider");
    assert_eq!(tested[0].max_output_tokens, Some(4000));
    assert_eq!(tested[0].call_timeout_secs, Some(90));
    let stored = state
        .settings_service
        .get_settings()
        .expect("settings read should succeed");
    assert_eq!(
        stored.connections.len(),
        1,
        "a form test must not save the typed connection"
    );
}

fn app_with_connection(connection: LlmConnection) -> (axum::Router, AppState) {
    let id = connection.id.clone();
    let settings = AppSettings {
        connections: vec![connection],
        narration_connection_id: id.clone(),
        quantifier_connection_id: id,
        ..AppSettings::default()
    };
    let (state, _storage) = TestAppBuilder::default_test()
        .settings(settings)
        .build_service_with_storage();
    (build_router(state.clone()), state)
}

fn stored_connection(state: &AppState, id: &str) -> LlmConnection {
    state
        .settings_service
        .get_settings()
        .expect("settings read should succeed")
        .find_connection(id)
        .expect("the connection must still be stored")
        .clone()
}
