use std::sync::Arc;

use axum::body::Body;
use axum::http::{Request, StatusCode};
use tower::util::ServiceExt;

use chronicler_engine::adapters::driven::storage::{StorageCall, TestOverride};
use chronicler_engine::adapters::driven::llm::providers::MockBackend;
use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::adapters::driving::http::builders::router::build_router;
use chronicler_engine::application::connection_test_service::ProviderFactory;
use chronicler_engine::application::ports::llm_provider::LlmProvider;
use chronicler_engine::domain::model::llm_message::LlmMessagesFilter;
use chronicler_engine::domain::model::prompt_preset::PresetType;
use chronicler_engine::domain::model::settings::{AppSettings, LlmConnection};
use chronicler_engine::test_support::{assert_answers_nothing, body_text};
use chronicler_engine::test_support::fixtures::llm_message;
use chronicler_engine::test_support::empty_sqlite_storage;
use chronicler_engine::TestAppBuilder;

use crate::support::app_wiring::{app_with_production_graph, production_graph_with_a_game};
use crate::support::http_fixtures::{keyless_connection, mock_connection};
use crate::support::http_requests::{fetch_part, post_action, post_form, wait_settled};
use crate::test_utils::card_html_slice;

async fn get_body(app: &axum::Router, uri: &str) -> String {
    let req = Request::builder().uri(uri).body(Body::empty()).unwrap();
    let response = app.clone().oneshot(req).await.unwrap();
    assert_eq!(response.status(), StatusCode::OK);
    body_text(response).await
}

fn added_connection_id(panel: &str) -> String {
    let prefix = "hx-get=\"/fragment/connections/";
    let marker = format!("{prefix}conn-");
    let start = panel.find(&marker).expect("added connection edit link") + prefix.len();
    let end = start
        + panel[start..]
            .find('/')
            .expect("connection edit link must close");
    panel[start..end].to_string()
}

fn connection_row<'a>(panel: &'a str, id: &str) -> &'a str {
    let anchor = format!(r#"hx-get="/fragment/connections/{id}/edit"#);
    card_html_slice(panel, "connection-row", &anchor)
        .unwrap_or_else(|| panic!("no connection row for '{id}' in panel: {panel}"))
}

// [docs/specs/settings.md] SCENARIO: 20.1
#[tokio::test]
async fn test_settings_panel_renders_the_sub_tabs_and_role_rows() {
    let app = TestAppBuilder::default_app();

    let body = fetch_part(&app, "settings").await;

    assert!(
        !body.contains("settings-panel"),
        "the shell's .settings-panel is the part: the fragment repeats no root: {body}"
    );
    assert!(
        !body.contains("connection-editor") && !body.contains("editor-slot"),
        "the connection forms open in the dialog, so the panel renders no editor slot: {body}"
    );
    assert!(body.contains(r#"role="tablist""#));
    assert!(body.contains(
        r#"id="subtab-connections" aria-controls="settings-connections" aria-selected="true" data-keep="aria-selected""#
    ));
    assert!(
        body.contains(r#"id="settings-text-check" role="tabpanel" aria-labelledby="subtab-text-check" hidden data-keep="hidden""#),
        "the Text Check panel starts hidden, and its state is kept through a load: {body}"
    );
    assert!(body.contains(r#"id="role-row-narrator""#));
    assert!(body.contains(r#"id="role-row-quantifier""#));
    assert!(body.contains(r#"id="subtab-text-check""#));
    assert!(body.contains(r#"id="settings-connections""#));
    assert!(body.contains(r#"id="settings-text-check""#));
    assert!(body.contains(r#"id="role-select-narrator""#));
    assert!(body.contains(r#"id="role-select-quantifier""#));
    assert!(body.contains(r#"<div class="connection-row" id="connection-"#));
    assert!(body.contains(r#"<span class="connection-name">openrouter-gpt-4o-mini</span>"#));
    assert!(body.contains("OpenRouter - openai/gpt-4o-mini"));
    assert!(
        body.contains(">Test</button>"),
        "each connection row must offer a Test control: {body}"
    );
    assert!(
        !body.contains("connection-test-slot"),
        "the result of a row Test opens in the dialog, so a row renders no result slot: {body}"
    );
    assert!(
        !body.contains("settings-subtab active") && !body.contains("settings-subtab-panel active"),
        "the active sub-tab is no class: {body}"
    );
    assert!(body.contains("Add Connection"));
    assert!(!body.contains("Set as Narrator"));
    assert!(!body.contains("Set as Quantifier"));
    assert!(
        !body.contains(r#"id="conn_name""#),
        "the always-open Add form must be gone: {body}"
    );
    assert!(body.contains(r#"id="text-check-card""#));
    assert!(body.contains(r#"id="check_mode""#));
    assert!(
        body.contains(
            r#"class="text-check-status saved-flag" id="text-check-status" data-keep="data-saved""#
        ),
        "the text-check status must be a saved-flag that a load keeps, so the browser can show Saved: {body}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.34
#[tokio::test]
async fn test_role_rows_connection_rows_and_the_text_check_card_hold_no_error_slot() {
    let app = TestAppBuilder::default_app();

    let body = fetch_part(&app, "settings").await;

    assert!(
        body.contains("connection-openrouter-gpt-4o-mini") && body.contains("role-select-narrator"),
        "the panel renders its rows: {body}"
    );
    assert!(
        !body.contains("data-error-slot"),
        "a report of the panel shows in the notice place, so no row or card holds a slot: {body}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.35
#[tokio::test]
async fn test_panel_controls_swap_nothing_into_the_panel() {
    let app = TestAppBuilder::default_app();

    let body = fetch_part(&app, "settings").await;

    assert!(
        body.contains(r#"hx-trigger="change" hx-swap="none""#),
        "a role select saves on change and swaps nothing: {body}"
    );
    assert!(
        body.contains(r##"hx-get="/fragment/connections/new" hx-target="#edit-dialog-body""##),
        "Add Connection opens the dialog: {body}"
    );
    assert!(
        body.contains(r##"hx-get="/fragment/connections/openrouter-gpt-4o-mini/edit" hx-target="#edit-dialog-body""##),
        "Edit opens the dialog: {body}"
    );
    assert!(
        body.contains(
            r##"hx-post="/connections/openrouter-gpt-4o-mini/test" hx-target="#edit-dialog-body""##
        ),
        "Test shows its result in the dialog: {body}"
    );
    assert!(
        !body.contains(r#"hx-target=".settings-panel""#),
        "no control targets the panel: {body}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.36
#[tokio::test]
async fn test_connection_forms_answer_dialog_fragments() {
    let app = TestAppBuilder::default_app();

    let add = get_body(&app, "/fragment/connections/new").await;
    assert!(
        add.contains("data-dialog-form")
            && add.contains(r#"<h2 id="edit-dialog-title">Add Connection</h2>"#),
        "the Add form is a dialog fragment with its own title: {add}"
    );
    assert!(add.contains(r#"hx-post="/connections/add""#), "{add}");

    let edit = get_body(&app, "/fragment/connections/openrouter-gpt-4o-mini/edit").await;
    assert!(
        edit.contains("data-dialog-form")
            && edit.contains(r#"<h2 id="edit-dialog-title">Edit openrouter-gpt-4o-mini</h2>"#),
        "the Edit form is a dialog fragment with its own title: {edit}"
    );
    assert!(
        edit.contains(r#"hx-post="/connections/openrouter-gpt-4o-mini/edit""#),
        "{edit}"
    );
    for form in [&add, &edit] {
        assert!(
            form.contains("data-close-dialog"),
            "a Cancel control: {form}"
        );
        assert!(
            form.contains(r#"hx-post="/connections/test""#)
                && form.contains(r#"hx-include="closest form""#),
            "a Test control for the typed values: {form}"
        );
        assert!(
            form.contains(r#"data-error-slot="connection-form""#),
            "the form holds a slot for an invalid answer: {form}"
        );
        assert!(
            !form.contains("data-close-editor") && !form.contains("data-work"),
            "no editor-slot marker: {form}"
        );
    }
}

// [docs/specs/settings.md] SCENARIO: 20.12
#[tokio::test]
async fn test_text_check_autosave_stores_the_mode() {
    let app = TestAppBuilder::default_app();

    let response = post_form(&app, "/settings/text-check", "check_mode=spell").await;

    assert_answers_nothing(response).await;

    let panel = fetch_part(&app, "settings").await;
    assert!(
        panel.contains(r#"<option value="spell" selected>"#),
        "the stored mode must render selected: {panel}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.22
#[tokio::test]
async fn test_failed_text_check_save_answers_non_2xx_and_swaps_no_card() {
    let storage = Arc::new(empty_sqlite_storage().with_failure(
        StorageCall::UpdateSettings,
        TestOverride::internal("text check save failure"),
    ));
    let app = TestAppBuilder::default_test().storage(storage).build();

    let response = post_form(&app, "/settings/text-check", "check_mode=spell").await;

    assert_eq!(response.status(), StatusCode::INTERNAL_SERVER_ERROR);
    let body = body_text(response).await;
    assert!(
        body.contains("text check save failure"),
        "the failure must name the storage error: {body}"
    );
    assert!(
        !body.contains(r#"id="text-check-card"#),
        "a failed save must not answer a card, which the client would swap in: {body}"
    );
}

fn delete_button_of_connection<'a>(panel: &'a str, id: &str) -> &'a str {
    let row = connection_row(panel, id);
    let end = row.find(">Delete</button>").expect("Delete control");
    let start = row[..end].rfind("<button").expect("Delete button opening");
    &row[start..end + ">Delete</button>".len()]
}

// [docs/specs/settings.md] SCENARIO: 20.80
#[tokio::test]
async fn test_delete_control_is_disabled_with_its_reason_in_the_title() {
    let settings = AppSettings {
        connections: vec![
            mock_connection("mock-a", "mock-model-a"),
            mock_connection("mock-b", "mock-model-b"),
            mock_connection("mock-c", "mock-model-c"),
        ],
        narration_connection_id: "mock-a".into(),
        quantifier_connection_id: "mock-b".into(),
        ..AppSettings::default()
    };
    let (app, _state, _storage) = app_with_production_graph(settings);

    let panel = fetch_part(&app, "settings").await;
    let narrator_delete = delete_button_of_connection(&panel, "mock-a");
    assert!(
        narrator_delete.contains(" disabled"),
        "the Delete of a Connection that the Narrator uses must be disabled: {narrator_delete}"
    );
    assert!(
        narrator_delete.contains(
            r#"title="Narrator uses this connection. Change the Narrator role above before deleting it.""#
        ),
        "the disabled Delete title must name the Narrator role: {narrator_delete}"
    );
    let quantifier_delete = delete_button_of_connection(&panel, "mock-b");
    assert!(
        quantifier_delete.contains(" disabled"),
        "the Delete of a Connection that the Quantifier uses must be disabled: {quantifier_delete}"
    );
    assert!(
        quantifier_delete.contains(
            r#"title="Quantifier uses this connection. Change the Quantifier role above before deleting it.""#
        ),
        "the disabled Delete title must name the Quantifier role: {quantifier_delete}"
    );
    let unused_delete = delete_button_of_connection(&panel, "mock-c");
    assert!(
        !unused_delete.contains(" disabled"),
        "the Delete of an unused Connection must stay enabled: {unused_delete}"
    );
    assert!(
        !unused_delete.contains(" title="),
        "an enabled Delete needs no reason in its title: {unused_delete}"
    );

    let switched = post_form(&app, "/connections/set-quantifier", "connection_id=mock-a").await;
    assert_eq!(switched.status(), StatusCode::OK);
    let panel = fetch_part(&app, "settings").await;
    let shared_delete = delete_button_of_connection(&panel, "mock-a");
    assert!(
        shared_delete.contains(" disabled"),
        "the Delete of a Connection that both Roles use must be disabled: {shared_delete}"
    );
    assert!(
        shared_delete.contains(
            r#"title="Narrator and Quantifier use this connection. Change those roles above before deleting it.""#
        ),
        "the title must name both Roles: {shared_delete}"
    );
    let freed_delete = delete_button_of_connection(&panel, "mock-b");
    assert!(
        !freed_delete.contains(" disabled"),
        "the Delete of a Connection freed by the switch must be enabled: {freed_delete}"
    );
    assert!(
        !freed_delete.contains(" title="),
        "an enabled Delete needs no reason in its title: {freed_delete}"
    );

    let (single_app, _state, _storage) =
        app_with_production_graph(single_mock_settings("only-one", "only-model"));
    let panel = fetch_part(&single_app, "settings").await;
    let last_delete = delete_button_of_connection(&panel, "only-one");
    assert!(
        last_delete.contains(" disabled"),
        "the Delete of the last Connection must be disabled: {last_delete}"
    );
    assert!(
        last_delete.contains(r#"title="Cannot delete the last connection""#),
        "the last Connection's Delete must say why: {last_delete}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.23
#[tokio::test]
async fn test_failed_settings_panel_load_reports_inside_the_panel() {
    let storage = Arc::new(empty_sqlite_storage());
    let app = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build();
    storage.add_failure(
        StorageCall::GetSettings,
        TestOverride::internal("settings read failure"),
    );

    let request = Request::builder()
        .uri("/screen?parts=settings")
        .body(Body::empty())
        .unwrap();
    let response = app.clone().oneshot(request).await.unwrap();
    assert_eq!(
        response.status(),
        StatusCode::INTERNAL_SERVER_ERROR,
        "a failed load answers non-2xx, so the screen load that reads it fails"
    );
    assert!(response.headers().get("HX-Reswap").is_none());
    let body = body_text(response).await;

    assert!(
        body.contains("settings read failure"),
        "a panel that cannot read settings must render the failure: {body}"
    );
    assert!(
        !body.contains(r#"id="subtab-connections""#),
        "the panel must not render a settings panel it could not read: {body}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.24
#[tokio::test]
async fn test_unknown_connection_edit_form_answers_not_found_and_opens_no_dialog() {
    let app = TestAppBuilder::default_app();

    let request = Request::builder()
        .uri("/fragment/connections/does-not-exist/edit")
        .body(Body::empty())
        .unwrap();
    let response = app.clone().oneshot(request).await.unwrap();
    assert_eq!(
        response.status(),
        StatusCode::NOT_FOUND,
        "a gone record answers non-2xx, so no dialog opens"
    );
    let body = body_text(response).await;

    assert!(
        body.contains("Connection not found"),
        "the panel must report the unknown connection: {body}"
    );
    assert!(
        !body.contains(r#"id="conn_name"#),
        "an unknown connection must not render an edit form: {body}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.8
#[tokio::test]
async fn test_narrator_role_select_applies_at_once() {
    let settings = AppSettings {
        connections: vec![
            mock_connection("mock-a", "mock-model-a"),
            mock_connection("mock-b", "mock-model-b"),
        ],
        narration_connection_id: "mock-a".into(),
        quantifier_connection_id: "mock-a".into(),
        ..AppSettings::default()
    };
    let (app, _state, _storage) = app_with_production_graph(settings);

    let backend = get_body(&app, "/debug/backend").await;
    assert!(
        backend.contains("mock-model-a"),
        "the seeded narrator should serve the first resolution: {backend}"
    );

    let response = post_form(&app, "/connections/set-narrator", "connection_id=mock-b").await;
    assert_answers_nothing(response).await;
    let panel = fetch_part(&app, "settings").await;
    let narrator_row = panel
        .split(r#"id="role-row-quantifier""#)
        .next()
        .expect("the Narrator row comes first");
    assert!(
        narrator_row.contains(r#"<option value="mock-b" selected>"#),
        "the role row must render the new selection: {panel}"
    );

    let backend = get_body(&app, "/debug/backend").await;
    assert!(
        backend.contains("mock-model-b"),
        "the switch should take effect on the next resolution: {backend}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.14
#[tokio::test]
async fn test_quantifier_role_select_applies_at_once() {
    let settings = AppSettings {
        connections: vec![
            mock_connection("mock-a", "mock-model-a"),
            mock_connection("mock-b", "mock-model-b"),
        ],
        narration_connection_id: "mock-a".into(),
        quantifier_connection_id: "mock-a".into(),
        ..AppSettings::default()
    };
    let (app, state, _storage) = app_with_production_graph(settings);

    let response = post_form(&app, "/connections/set-quantifier", "connection_id=mock-b").await;
    assert_answers_nothing(response).await;
    let panel = fetch_part(&app, "settings").await;
    let quantifier_row = panel
        .split(r#"id="role-row-quantifier""#)
        .nth(1)
        .expect("the Quantifier row follows the Narrator row");
    assert!(
        quantifier_row.contains(r#"<option value="mock-b" selected>"#),
        "the role row must render the new selection: {panel}"
    );

    let stored = state
        .settings_service
        .get_settings()
        .expect("settings read should succeed");
    assert_eq!(stored.quantifier_connection_id, "mock-b");
}

// [docs/specs/settings.md] SCENARIO: 20.15
#[tokio::test]
async fn test_delete_connection_used_by_a_role_is_refused() {
    let settings = AppSettings {
        connections: vec![
            mock_connection("mock-a", "mock-model-a"),
            mock_connection("mock-b", "mock-model-b"),
            mock_connection("mock-c", "mock-model-c"),
        ],
        narration_connection_id: "mock-a".into(),
        quantifier_connection_id: "mock-b".into(),
        ..AppSettings::default()
    };
    let (app, _state, _storage) = app_with_production_graph(settings);

    let response = post_form(&app, "/connections/mock-a/delete", "").await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert!(
        body.contains("Narrator uses this connection"),
        "the refusal must name the role: {body}"
    );
    assert!(
        body.contains("role above"),
        "the refusal must point at the role rows: {body}"
    );
    let panel = fetch_part(&app, "settings").await;
    assert!(
        panel.contains(r#"hx-get="/fragment/connections/mock-a/edit"#),
        "the refused connection must stay in the list: {panel}"
    );

    let response = post_form(&app, "/connections/mock-b/delete", "").await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert!(
        body.contains("Quantifier uses this connection"),
        "the refusal must name the Quantifier: {body}"
    );

    let response = post_form(&app, "/connections/mock-c/delete", "").await;
    assert_answers_nothing(response).await;
    let panel = fetch_part(&app, "settings").await;
    assert!(
        !panel.contains(r#"hx-get="/fragment/connections/mock-c/edit"#),
        "an unused connection must still be deletable: {panel}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.53
#[tokio::test]
async fn test_delete_connection_of_an_optional_slot_empties_the_slot() {
    let settings = AppSettings {
        connections: vec![
            mock_connection("mock-a", "mock-model-a"),
            mock_connection("mock-b", "mock-model-b"),
        ],
        narration_connection_id: "mock-a".into(),
        quantifier_connection_id: "mock-a".into(),
        options_connection_id: Some("mock-a".into()),
        impersonate_connection_id: Some("mock-b".into()),
        ..AppSettings::default()
    };
    let (app, state, _storage) = app_with_production_graph(settings);
    let stored = || {
        state
            .settings_service
            .get_settings()
            .expect("settings read should succeed")
    };

    let response = post_form(&app, "/connections/mock-a/delete", "").await;
    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    assert_eq!(
        stored().options_connection_id.as_deref(),
        Some("mock-a"),
        "a refused delete writes nothing"
    );

    let response = post_form(&app, "/connections/mock-b/delete", "").await;
    assert_answers_nothing(response).await;
    let after = stored();
    assert_eq!(after.impersonate_connection_id, None);
    assert_eq!(
        after
            .connection_for(PresetType::Impersonate)
            .expect("an empty slot falls back")
            .id,
        "mock-a"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.16
#[tokio::test]
async fn test_role_rows_show_each_roles_health() {
    let (state, storage) = TestAppBuilder::default_test().build_service_with_storage();
    let app = build_router(state);

    let body = fetch_part(&app, "settings").await;
    assert_eq!(
        body.matches("No calls yet").count(),
        2,
        "both role rows must start with no recorded calls: {body}"
    );
    assert!(!body.contains("subtab-degraded-marker"));

    storage
        .save_llm_message(&llm_message(
            "narrator",
            "mock",
            Some("connection refused"),
            -10,
        ))
        .unwrap();
    let body = fetch_part(&app, "settings").await;
    assert!(
        body.contains("Degraded"),
        "the failed role must degrade: {body}"
    );
    assert!(
        body.contains("Last call failed at ") && body.contains(" — Mock mock"),
        "the degraded cell must report the failed call time, backend and model: {body}"
    );
    assert!(
        !body.contains("no narration was written"),
        "Settings role rows must not carry story-effect prose: {body}"
    );
    assert!(
        !body.contains("Clear"),
        "Settings role rows must carry no Clear control: {body}"
    );
    assert!(
        body.contains("subtab-degraded-marker"),
        "the Connections sub-tab must mark the degraded role: {body}"
    );
    assert!(
        body.contains(r##"<use href="#i-triangle-alert""##),
        "the marker must carry an icon, or a colour-blind reader loses the cue: {body}"
    );
    assert!(
        body.contains(r#"title="A role is degraded (engine-wide role health)""#),
        "the marker's tooltip must state that role health covers every game: {body}"
    );
    assert!(
        body.contains(r#"<pre class="error-detail-raw">connection refused</pre>"#),
        "the raw failure text must be reachable in the disclosure: {body}"
    );

    storage
        .save_llm_message(&llm_message("narrator", "mock", None, 0))
        .unwrap();
    let body = fetch_part(&app, "settings").await;
    assert!(
        body.contains("Healthy"),
        "a later success must report Healthy: {body}"
    );
    assert!(!body.contains("subtab-degraded-marker"));
}

// [docs/specs/settings.md] SCENARIO: 20.78
#[tokio::test]
async fn test_the_panel_warns_about_a_slot_connection_with_no_api_key() {
    let settings = AppSettings {
        connections: vec![
            keyless_connection("keyless-go", "Keyless Go"),
            mock_connection("mock-conn", "mock-model"),
        ],
        narration_connection_id: "keyless-go".into(),
        quantifier_connection_id: "mock-conn".into(),
        ..AppSettings::default()
    };
    let (app, _state, _storage) = app_with_production_graph(settings);

    let body = fetch_part(&app, "settings").await;
    let warnings: Vec<&str> = body
        .split(r#"<p class="settings-key-warning">"#)
        .skip(1)
        .map(|rest| rest.split("</p>").next().unwrap_or(rest))
        .collect();
    assert_eq!(
        warnings.len(),
        1,
        "one keyless Connection, one warning: {body}"
    );
    assert!(
        warnings[0].contains("Keyless Go")
            && warnings[0].contains("set one on the connection in Settings"),
        "the warning names the Connection and where to set its key: {}",
        warnings[0]
    );
    assert!(
        card_html_slice(&body, "connection-row", r#"id="connection-keyless-go""#)
            .is_some_and(|row| row.contains("No API key")),
        "the keyless Connection's row carries the badge: {body}"
    );
    assert!(
        card_html_slice(&body, "connection-row", r#"id="connection-mock-conn""#)
            .is_some_and(|row| !row.contains("No API key")),
        "the Mock Connection needs no key: {body}"
    );

    let saved = post_form(
        &app,
        "/connections/keyless-go/edit",
        "conn_name=Keyless+Go&conn_provider=opencode-go&conn_model=keyless-model&conn_api_key=sk-typed&conn_base_url=http%3A%2F%2F127.0.0.1%3A9%2Fv1",
    )
    .await;
    assert_eq!(saved.status(), StatusCode::OK, "the key should save");
    let body = fetch_part(&app, "settings").await;
    assert!(
        !body.contains("settings-key-warning") && !body.contains("No API key"),
        "a Connection with a key needs no warning: {body}"
    );
}

fn rendered_connection_ids(panel: &str) -> Vec<&str> {
    panel
        .split(r#"<div class="connection-row" id="connection-"#)
        .skip(1)
        .filter_map(|rest| rest.split('"').next())
        .collect()
}

// [docs/specs/settings.md] SCENARIO: 20.79
#[tokio::test]
async fn test_connections_list_orders_active_connections_first() {
    let settings = AppSettings {
        connections: vec![
            mock_connection("alpha", "mock-a"),
            mock_connection("beta", "mock-b"),
            mock_connection("gamma", "mock-g"),
            mock_connection("delta", "mock-d"),
        ],
        narration_connection_id: "delta".into(),
        quantifier_connection_id: "beta".into(),
        ..AppSettings::default()
    };
    let app = TestAppBuilder::default_test().settings(settings).build();

    let body = fetch_part(&app, "settings").await;
    assert_eq!(
        rendered_connection_ids(&body),
        vec!["delta", "beta", "alpha", "gamma"],
        "Narration first, then Quantifier, then remaining connections in stored order: {body}"
    );

    let switched = post_form(&app, "/connections/set-quantifier", "connection_id=delta").await;
    assert_eq!(switched.status(), StatusCode::OK);
    let body = fetch_part(&app, "settings").await;
    assert_eq!(
        rendered_connection_ids(&body),
        vec!["delta", "alpha", "beta", "gamma"],
        "shared Narration and Quantifier connection appears once first, remaining in stored order: {body}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.9
#[tokio::test]
async fn test_connection_add_duplicate_name_is_refused() {
    let app = TestAppBuilder::default_app();

    let first = post_form(
        &app,
        "/connections/add",
        "conn_name=Duplicate+Probe&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=",
    )
    .await;
    assert_eq!(first.status(), StatusCode::OK);

    let second = post_form(
        &app,
        "/connections/add",
        "conn_name=Duplicate+Probe&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=",
    )
    .await;
    assert_eq!(
        second.status(),
        StatusCode::BAD_REQUEST,
        "a duplicate connection name must be refused"
    );
    let body = body_text(second).await;
    assert!(body.contains("Duplicate Probe"), "body: {body}");
    assert!(body.contains("already exists"), "body: {body}");

    let panel = fetch_part(&app, "settings").await;
    assert_eq!(
        panel
            .matches(r#"<span class="connection-name">Duplicate Probe</span>"#)
            .count(),
        1,
        "the refused connection must not be stored: {panel}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.10
#[tokio::test]
async fn test_connection_add_case_and_space_variant_is_refused() {
    let app = TestAppBuilder::default_app();

    let first = post_form(
        &app,
        "/connections/add",
        "conn_name=Alpha&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=",
    )
    .await;
    assert_eq!(first.status(), StatusCode::OK);

    let second = post_form(
        &app,
        "/connections/add",
        "conn_name=++alpha++&conn_provider=mock&conn_model=mock-model&conn_api_key=&conn_base_url=",
    )
    .await;
    assert_eq!(
        second.status(),
        StatusCode::BAD_REQUEST,
        "a case-and-space variant must be refused"
    );
    let body = body_text(second).await;
    assert!(
        body.contains("A connection named") && body.contains("already exists"),
        "the refusal says a connection with that name already exists: {body}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.11
#[tokio::test]
async fn test_connection_edit_keeps_its_own_name() {
    let app = TestAppBuilder::default_app();

    let added = post_form(
        &app,
        "/connections/add",
        "conn_name=Alpha&conn_provider=mock&conn_model=alpha-model&conn_api_key=&conn_base_url=",
    )
    .await;
    assert_eq!(added.status(), StatusCode::OK);
    let panel = fetch_part(&app, "settings").await;
    let id = added_connection_id(&panel);

    let response = post_form(
        &app,
        &format!("/connections/{id}/edit"),
        "conn_name=Alpha&conn_provider=mock&conn_model=alpha-model-2&conn_api_key=&conn_base_url=",
    )
    .await;
    assert_answers_nothing(response).await;
    let panel = fetch_part(&app, "settings").await;
    let row = connection_row(&panel, &id);
    assert!(
        row.contains(r#"<span class="connection-name">Alpha</span>"#),
        "the row must keep the connection's own name: {row}"
    );
    assert!(
        row.contains("alpha-model-2"),
        "the row must show the changed model: {row}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.17
#[tokio::test]
async fn test_connection_add_unknown_provider_answers_non_2xx() {
    let app = TestAppBuilder::default_app();

    let response = post_form(
        &app,
        "/connections/add",
        "conn_name=Bogus&conn_provider=bogus_provider&conn_model=m&conn_api_key=&conn_base_url=",
    )
    .await;
    assert_eq!(
        response.status(),
        StatusCode::BAD_REQUEST,
        "an unknown provider must be refused, not answered as a 200 panel replacement"
    );
    let body = body_text(response).await;
    assert!(
        body.contains("bogus_provider"),
        "the failure must name the rejected provider: {body}"
    );

    let panel = fetch_part(&app, "settings").await;
    assert!(
        panel.contains(r#"<span class="connection-name">"#),
        "the connection rows must survive the refused add: {panel}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.18
#[tokio::test]
async fn test_connection_edit_unknown_provider_answers_non_2xx() {
    let app = TestAppBuilder::default_app();

    let added = post_form(
        &app,
        "/connections/add",
        "conn_name=Alpha&conn_provider=mock&conn_model=alpha-model&conn_api_key=&conn_base_url=",
    )
    .await;
    assert_eq!(added.status(), StatusCode::OK);
    let panel = fetch_part(&app, "settings").await;
    let id = added_connection_id(&panel);

    let response = post_form(
        &app,
        &format!("/connections/{id}/edit"),
        "conn_name=Alpha&conn_provider=bogus_provider&conn_model=alpha-model&conn_api_key=&conn_base_url=",
    )
    .await;
    assert_eq!(
        response.status(),
        StatusCode::BAD_REQUEST,
        "an unknown provider on edit must be refused"
    );
    let body = body_text(response).await;
    assert!(body.contains("bogus_provider"), "body: {body}");

    let panel = fetch_part(&app, "settings").await;
    assert!(
        panel.contains(r#"<span class="connection-name">Alpha</span>"#),
        "the connection must survive the refused edit: {panel}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.46
#[tokio::test]
async fn test_connection_edit_failure_names_the_typed_name() {
    let app = TestAppBuilder::default_app();

    let added = post_form(
        &app,
        "/connections/add",
        "conn_name=Alpha&conn_provider=mock&conn_model=alpha-model&conn_api_key=&conn_base_url=",
    )
    .await;
    assert_eq!(added.status(), StatusCode::OK);
    let panel = fetch_part(&app, "settings").await;
    let alpha = added_connection_id(&panel);

    let added = post_form(
        &app,
        "/connections/add",
        "conn_name=Beta&conn_provider=mock&conn_model=beta-model&conn_api_key=&conn_base_url=",
    )
    .await;
    assert_eq!(added.status(), StatusCode::OK);
    let panel = fetch_part(&app, "settings").await;
    let beta = panel
        .match_indices("hx-get=\"/fragment/connections/conn-")
        .map(|(at, _)| added_connection_id(&panel[at..]))
        .find(|candidate| candidate != &alpha)
        .expect("the second connection edit link");
    let renamed = post_form(
        &app,
        &format!("/connections/{beta}/edit"),
        "conn_name=Alpha&conn_provider=mock&conn_model=beta-model&conn_api_key=&conn_base_url=",
    )
    .await;
    assert_eq!(renamed.status(), StatusCode::BAD_REQUEST);
    let body = body_text(renamed).await;
    assert!(
        body.contains("The Connection &quot;Alpha&quot; was not saved"),
        "the sentence names the typed name: {body}"
    );
    assert!(
        !body.contains("Beta"),
        "the sentence does not name the stored name: {body}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.47
#[tokio::test]
async fn test_a_gone_connection_is_invalid_and_a_setup_fault_is_a_failure() {
    let app = TestAppBuilder::default_app();

    let edit = post_form(
        &app,
        "/connections/no-such/edit",
        "conn_name=Alpha&conn_provider=mock&conn_model=m&conn_api_key=&conn_base_url=",
    )
    .await;
    assert_eq!(
        edit.status(),
        StatusCode::BAD_REQUEST,
        "the Edit of a gone Connection is invalid"
    );
    let body = body_text(edit).await;
    assert!(body.contains("Connection not found"), "body: {body}");

    let delete = post_form(&app, "/connections/no-such/delete", "").await;
    assert_eq!(
        delete.status(),
        StatusCode::BAD_REQUEST,
        "the Delete of a gone Connection is invalid"
    );
    let body = body_text(delete).await;
    assert!(body.contains("Connection not found"), "body: {body}");

    let (single_app, _state, _storage) =
        app_with_production_graph(single_mock_settings("only-one", "only-model"));
    let last = post_form(&single_app, "/connections/only-one/delete", "").await;
    assert_eq!(
        last.status(),
        StatusCode::BAD_REQUEST,
        "the last Connection cannot be deleted"
    );
    let body = body_text(last).await;
    assert!(
        body.contains("Cannot delete the last connection"),
        "body: {body}"
    );

    let storage = Arc::new(empty_sqlite_storage().with_failure(
        StorageCall::UpdateSettings,
        TestOverride::config("settings setup fault"),
    ));
    let faulty_app = TestAppBuilder::default_test().storage(storage).build();
    let fault = post_form(
        &faulty_app,
        "/connections/openrouter-gpt-4o-mini/delete",
        "",
    )
    .await;
    assert_eq!(
        fault.status(),
        StatusCode::INTERNAL_SERVER_ERROR,
        "a configuration fault of the engine is a failure, not an invalid value"
    );
    let body = body_text(fault).await;
    assert!(body.contains("settings setup fault"), "body: {body}");
}

// [docs/specs/settings.md] SCENARIO: 20.48
#[tokio::test]
async fn test_connection_edit_with_an_invalid_form_names_the_typed_name() {
    let app = TestAppBuilder::default_app();

    let response = post_form(
        &app,
        "/connections/any-id/edit",
        "conn_name=Typed&conn_provider=bogus_provider&conn_model=m&conn_api_key=&conn_base_url=",
    )
    .await;

    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert!(
        body.contains("The Connection &quot;Typed&quot; was not saved"),
        "the sentence names the typed name: {body}"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.49
#[tokio::test]
async fn test_connection_add_with_an_invalid_form_names_the_typed_name() {
    let app = TestAppBuilder::default_app();

    let response = post_form(
        &app,
        "/connections/add",
        "conn_name=Typed&conn_provider=bogus_provider&conn_model=m&conn_api_key=&conn_base_url=",
    )
    .await;

    assert_eq!(response.status(), StatusCode::BAD_REQUEST);
    let body = body_text(response).await;
    assert!(
        body.contains("The Connection &quot;Typed&quot; was not saved"),
        "the sentence names the typed name: {body}"
    );
}

/// The production graph's eager boot check needs a Connection for both roles.
fn single_mock_settings(id: &str, model: &str) -> AppSettings {
    AppSettings {
        connections: vec![mock_connection(id, model)],
        narration_connection_id: id.into(),
        quantifier_connection_id: id.into(),
        ..AppSettings::default()
    }
}

fn failing_connection_test_factory() -> ProviderFactory {
    Arc::new(|_config: &LlmConnection| {
        Arc::new(MockBackend::new().with_fail()) as Arc<dyn LlmProvider>
    })
}

// [docs/specs/settings.md] SCENARIO: 20.19
#[tokio::test]
async fn test_saved_connection_test_reports_success_and_records_nothing() {
    let (app, state, _storage) =
        app_with_production_graph(single_mock_settings("mock-a", "mock-model-a"));

    let response = post_form(&app, "/connections/mock-a/test", "").await;

    assert_eq!(response.status(), StatusCode::OK);
    let body = body_text(response).await;
    assert!(
        body.contains("connection-test-result success"),
        "a passing test must report success: {body}"
    );
    assert!(
        body.contains("mock-model-a"),
        "the reply must name the connection's model: {body}"
    );
    assert!(
        body.contains(" ms"),
        "the reply must carry the reply time: {body}"
    );
    assert!(
        body.contains("data-dialog-form")
            && body.contains(r#"<h2 id="edit-dialog-title">Test "#)
            && body.contains("data-close-dialog"),
        "the answer is a dialog fragment with a title and a Close control: {body}"
    );
    assert!(
        state
            .game_view_query
            .list_latest_llm_messages(LlmMessagesFilter::All, 50)
            .unwrap()
            .is_empty(),
        "a connection test must not record a forensic row"
    );
    assert!(
        state
            .game_view_query
            .role_health()
            .unwrap()
            .iter()
            .all(|health| health.backend_model.is_none() && health.last_error.is_none()),
        "a connection test must not move role health"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.20
#[tokio::test]
async fn test_failed_saved_connection_test_renders_the_error_disclosure() {
    let (state, _storage) = TestAppBuilder::default_test()
        .settings(single_mock_settings("mock-a", "mock-model-a"))
        .build_service_with_storage();
    let app = build_router(
        state
            .clone()
            .with_connection_test_provider(failing_connection_test_factory()),
    );

    let response = post_form(&app, "/connections/mock-a/test", "").await;

    assert_eq!(response.status(), StatusCode::OK);
    let body = body_text(response).await;
    assert!(
        body.contains(r#"<div class="error-disclosure">"#),
        "a failed test must render the shared disclosure: {body}"
    );
    assert!(
        body.contains(r#"id="connection-test-mock-a-popover""#),
        "the disclosure must be anchored: {body}"
    );
    assert!(
        body.contains(r#"<pre class="error-detail-raw">"#),
        "the raw failure text must be reachable: {body}"
    );
    assert!(
        body.contains("configured_failure"),
        "the raw failure text must name the provider error: {body}"
    );
    assert!(
        body.contains("data-dialog-form") && body.contains("data-close-dialog"),
        "the failure shows in the dialog too: {body}"
    );
    assert!(
        state
            .game_view_query
            .list_latest_llm_messages(LlmMessagesFilter::All, 50)
            .unwrap()
            .is_empty(),
        "a failed connection test must not record a forensic row"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.21
#[tokio::test]
async fn test_form_connection_test_uses_the_typed_values_before_save() {
    let (state, _storage) = TestAppBuilder::default_test()
        .settings(single_mock_settings("saved-conn", "saved-model"))
        .build_service_with_storage();
    let app = build_router(state.clone());

    let response = post_form(
        &app,
        "/connections/test",
        "conn_name=Typed&conn_provider=mock&conn_model=typed-model&conn_api_key=&conn_base_url=",
    )
    .await;

    assert_eq!(response.status(), StatusCode::OK);
    let body = body_text(response).await;
    assert!(
        body.contains("connection-test-result success"),
        "a passing form test must report success: {body}"
    );
    assert!(
        body.contains("typed-model"),
        "the form test must use the model typed into the form: {body}"
    );

    let stored = state
        .settings_service
        .get_settings()
        .expect("settings read should succeed");
    assert_eq!(
        stored.connections.len(),
        1,
        "a form test must not save the typed connection"
    );
    assert_eq!(stored.connections[0].id, "saved-conn");
}

fn slot_settings(options: Option<&str>, impersonate: Option<&str>) -> AppSettings {
    AppSettings {
        connections: vec![
            mock_connection("mock-a", "mock-model-a"),
            mock_connection("slot-conn", "slot-model"),
        ],
        narration_connection_id: "mock-a".into(),
        quantifier_connection_id: "mock-a".into(),
        options_connection_id: options.map(str::to_string),
        impersonate_connection_id: impersonate.map(str::to_string),
        ..AppSettings::default()
    }
}

fn recorded_model_of(state: &AppState, agent_name: &str) -> String {
    state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 20)
        .expect("the LLM messages read back")
        .into_iter()
        .find(|message| message.agent_name == agent_name)
        .unwrap_or_else(|| panic!("the {agent_name} call is recorded"))
        .model_name
}

// [docs/specs/settings.md] SCENARIO: 20.54
#[tokio::test]
async fn test_options_connection_slot_decides_the_options_call_model() {
    let (app, state) = production_graph_with_a_game(slot_settings(Some("slot-conn"), None)).await;

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "the Action should settle");
    assert!(post_action(&app, "/options").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "/options should settle");

    assert_eq!(
        recorded_model_of(&state, "options"),
        "slot-model",
        "the Options call uses the Connection that the Options slot names"
    );
}

// [docs/specs/settings.md] SCENARIO: 20.55
#[tokio::test]
async fn test_impersonate_connection_slot_decides_the_impersonate_call_model() {
    let (app, state) = production_graph_with_a_game(slot_settings(None, Some("slot-conn"))).await;

    assert!(
        post_action(&app, "/impersonate hello")
            .await
            .status()
            .is_success()
    );
    assert!(
        wait_settled(&state, 2000).await,
        "the Impersonate Job should settle"
    );

    assert_eq!(
        recorded_model_of(&state, "narrator"),
        "slot-model",
        "the Impersonate call uses the Connection that the Impersonate slot names"
    );
}
