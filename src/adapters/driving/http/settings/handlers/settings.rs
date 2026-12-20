//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;
use axum::body::Body;
use axum::{Form, extract::State, response::Html, response::IntoResponse, response::Response};

use crate::adapters::driving::http::AppState;
use crate::adapters::driving::http::settings::templates::settings::{
    ConnectionFormTemplate, ConnectionTestDialogTemplate, ConnectionTestResultTemplate,
    SettingsTemplate,
};
use crate::adapters::driving::http::utils::answer_words::item_named;
use crate::adapters::driving::http::utils::error::{
    answer_for_error, error_disclosure, not_found_answer, raw_error_detail,
};
use crate::adapters::driving::http::utils::response::ok;
use crate::adapters::driving::http::utils::fragment::{render_failure_response, render_response};
use crate::adapters::driving::http::utils::handler_helpers::{generate_storage_id, opt_string};
use crate::application::connection_test_service::ConnectionTestResult;
use crate::application::errors::{ApplicationError, MissingRecord, Refusal};
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::settings::{
    AppSettings, LlmConnection, ReasoningEffort, RemoveConnectionError, TextCheckMode,
};
use crate::error::EngineError;

pub fn render_settings_panel(app_state: &AppState) -> Result<String, ApplicationError> {
    let settings = app_state.settings()?;
    let roles = app_state.game_view_query.role_health()?;
    SettingsTemplate::from_settings(&settings, &roles)
        .and_then(|template| template.render())
        .map_err(|e| EngineError::Template(e.to_string()).into())
}

fn remove_refusal(refusal: &RemoveConnectionError) -> Refusal {
    match SettingsTemplate::connection_delete_refusal_text(refusal) {
        Some(message) => Refusal::InUse(message),
        None => Refusal::NotFound(MissingRecord::Connection),
    }
}

fn optional_positive_count(typed: &str, refusal: &str) -> Result<Option<u32>, String> {
    let typed = typed.trim();
    if typed.is_empty() {
        return Ok(None);
    }
    match typed.parse::<u32>() {
        Ok(tokens) if tokens > 0 => Ok(Some(tokens)),
        _ => Err(refusal.to_string()),
    }
}

#[derive(Debug, serde::Deserialize)]
pub struct ConnectionForm {
    pub conn_name: String,
    pub conn_provider: String,
    pub conn_model: String,
    pub conn_api_key: String,
    pub conn_base_url: String,
    #[serde(default)]
    pub conn_max_context_tokens: String,
    #[serde(default)]
    pub conn_max_history_tokens: String,
    #[serde(default)]
    pub conn_max_output_tokens: String,
    #[serde(default)]
    pub conn_call_timeout_secs: String,
    #[serde(default)]
    pub conn_reasoning_effort: String,
    #[serde(default)]
    pub single_user_message: bool,
    #[serde(default)]
    pub conn_provider_order: String,
    #[serde(default)]
    pub pin_provider_order: bool,
}

impl ConnectionForm {
    fn resolved_max_context_tokens(&self) -> Result<Option<u32>, String> {
        optional_positive_count(
            &self.conn_max_context_tokens,
            "Context window must be a positive whole number, or empty for the provider default",
        )
    }

    fn resolved_max_history_tokens(&self) -> Result<Option<u32>, String> {
        optional_positive_count(
            &self.conn_max_history_tokens,
            "History size must be a positive whole number, or empty for the default",
        )
    }

    fn resolved_max_output_tokens(&self) -> Result<Option<u32>, String> {
        optional_positive_count(
            &self.conn_max_output_tokens,
            "Max output tokens must be a positive whole number, or empty for the default",
        )
    }

    fn resolved_call_timeout_secs(&self) -> Result<Option<u32>, String> {
        optional_positive_count(
            &self.conn_call_timeout_secs,
            "Timeout must be a positive whole number of seconds, or empty for the default",
        )
    }

    fn resolved_reasoning_effort(&self) -> Result<Option<ReasoningEffort>, String> {
        let typed = self.conn_reasoning_effort.trim();
        if typed.is_empty() {
            return Ok(None);
        }
        typed.parse::<ReasoningEffort>().map(Some).map_err(|_| {
            "Reasoning effort must be one of the listed values, or empty for the provider \
             default"
                .to_string()
        })
    }

    fn resolved_provider_order(&self) -> Vec<String> {
        self.conn_provider_order
            .split(',')
            .map(str::trim)
            .filter(|host| !host.is_empty())
            .map(str::to_string)
            .collect()
    }

    fn resolved_provider(&self) -> Result<LlmBackendType, String> {
        self.conn_provider
            .as_str()
            .parse::<LlmBackendType>()
            .map_err(|e| e.to_string())
    }

    fn into_config(self, id: String) -> Result<LlmConnection, String> {
        let provider = self.resolved_provider()?;
        let max_context_tokens = self.resolved_max_context_tokens()?;
        let max_history_tokens = self.resolved_max_history_tokens()?;
        let max_output_tokens = self.resolved_max_output_tokens()?;
        let call_timeout_secs = self.resolved_call_timeout_secs()?;
        let reasoning_effort = self.resolved_reasoning_effort()?;
        let provider_order = self.resolved_provider_order();
        Ok(LlmConnection {
            id,
            name: self.conn_name,
            provider,
            model: self.conn_model,
            api_key: opt_string(&self.conn_api_key),
            base_url: opt_string(&self.conn_base_url),
            single_user_message: self.single_user_message,
            max_output_tokens,
            max_context_tokens,
            max_history_tokens,
            reasoning_effort,
            call_timeout_secs,
            provider_order,
            pin_provider_order: self.pin_provider_order,
        })
    }
}

#[derive(Debug, serde::Deserialize)]
pub struct TextCheckForm {
    pub check_mode: String,
}

#[derive(Debug, serde::Deserialize)]
pub struct RoleForm {
    pub connection_id: String,
}

pub async fn save_text_check_handler(
    State(app_state): State<AppState>,
    Form(form): Form<TextCheckForm>,
) -> Response<Body> {
    let mode = form.check_mode.parse::<TextCheckMode>().unwrap_or_default();

    let outcome = app_state.settings_service.update_settings(|settings| {
        settings.text_check.mode = mode;
        Ok(settings.clone())
    });

    match outcome {
        Ok(_) => ok(""),
        Err(e) => answer_for_error(e.into(), None),
    }
}

pub async fn new_connection_form(State(_app_state): State<AppState>) -> Response<Body> {
    render_response(&ConnectionFormTemplate::new(None))
}

pub async fn edit_connection_form(
    State(app_state): State<AppState>,
    axum::extract::Path(id): axum::extract::Path<String>,
) -> Response<Body> {
    let settings = match app_state.settings() {
        Ok(s) => s,
        Err(e) => return answer_for_error(e.into(), None),
    };

    match settings.find_connection(&id) {
        Some(conn) => render_response(&ConnectionFormTemplate::new(Some(conn))),
        None => not_found_answer(MissingRecord::Connection),
    }
}

pub async fn add_connection_handler(
    State(app_state): State<AppState>,
    Form(form): Form<ConnectionForm>,
) -> Response<Body> {
    let name = item_named(&form.conn_name);
    let connection = match form.into_config(generate_storage_id("conn")) {
        Ok(connection) => connection,
        Err(message) => {
            return answer_for_error(ApplicationError::invalid(message), name);
        }
    };

    match app_state.settings_service.add_connection(connection) {
        Ok(_) => ok(""),
        Err(e) => answer_for_error(e, name),
    }
}

pub async fn edit_connection_handler(
    State(app_state): State<AppState>,
    axum::extract::Path(id): axum::extract::Path<String>,
    Form(form): Form<ConnectionForm>,
) -> Response<Body> {
    let name = item_named(&form.conn_name);
    let replacement = match form.into_config(id.clone()) {
        Ok(connection) => connection,
        Err(message) => {
            return answer_for_error(ApplicationError::invalid(message), name);
        }
    };
    let outcome = app_state
        .settings_service
        .update_connection(&id, move |connection| *connection = replacement);

    match outcome {
        Ok(_) => ok(""),
        Err(e) => answer_for_error(e, name),
    }
}

#[derive(Clone, Copy)]
enum ConnectionTestSurface<'a> {
    /// A saved connection row, identified by its connection id.
    SavedConnection(&'a str),
    /// The shared Add/Edit form, testing values typed before Save.
    Form,
}

impl ConnectionTestSurface<'_> {
    fn popover_id(&self) -> String {
        match self {
            Self::SavedConnection(id) => format!("connection-test-{id}-popover"),
            Self::Form => "connection-test-form-popover".to_string(),
        }
    }
}

/// Answers 200 (`Html`) rather than an error status so htmx swaps the disclosure into the test slot instead of triggering the error notice.
fn connection_test_error(message: &str, surface: ConnectionTestSurface<'_>) -> Html<String> {
    Html(connection_test_failure_html(&surface.popover_id(), message))
}

pub fn connection_test_failure_html(popover_id: &str, message: &str) -> String {
    error_disclosure(
        popover_id,
        "The connection test failed.",
        &raw_error_detail(message),
    )
}

fn connection_test_success(result: &ConnectionTestResult) -> Result<Html<String>, askama::Error> {
    ConnectionTestResultTemplate {
        backend_name: result.backend_name.clone(),
        model_name: result.model_name.clone(),
        elapsed_ms: result.elapsed_ms,
    }
    .render()
    .map(Html)
}

/// `LlmProvider::complete` uses blocking I/O, so run it on `spawn_blocking` to avoid stalling the async runtime.
async fn run_connection_test<T>(
    test: impl FnOnce() -> Result<T, crate::application::errors::ApplicationError> + Send + 'static,
) -> Result<T, String>
where
    T: Send + 'static,
{
    match tokio::task::spawn_blocking(test).await {
        Ok(Ok(value)) => Ok(value),
        Ok(Err(e)) => Err(e.to_string()),
        Err(join_error) => Err(format!("The test could not run: {join_error}")),
    }
}

/// The dialog title falls back to the id when the settings cannot be read: the test then
/// reads the settings itself, and its failure shows in the dialog.
fn connection_title(app_state: &AppState, id: &str) -> String {
    match app_state.settings() {
        Ok(settings) => settings
            .find_connection(id)
            .map_or_else(|| id.to_string(), |found| found.name.clone()),
        Err(_) => id.to_string(),
    }
}

pub async fn test_saved_connection_handler(
    State(app_state): State<AppState>,
    axum::extract::Path(id): axum::extract::Path<String>,
) -> Response<Body> {
    let service = app_state.connection_test_service.clone();
    let surface_id = id.clone();
    let surface = ConnectionTestSurface::SavedConnection(&surface_id);
    let connection_name = connection_title(&app_state, &id);
    let result = match run_connection_test(move || service.test_saved_connection(&id)).await {
        Ok(result) => match connection_test_success(&result) {
            Ok(html) => html,
            Err(e) => return render_failure_response(&e),
        },
        Err(message) => connection_test_error(&message, surface),
    };
    render_response(&ConnectionTestDialogTemplate::new(
        connection_name,
        result.0,
    ))
}

pub async fn test_form_connection_handler(
    State(app_state): State<AppState>,
    Form(form): Form<ConnectionForm>,
) -> Response<Body> {
    let connection = match form.into_config(String::new()) {
        Ok(connection) => connection,
        Err(message) => {
            return connection_test_error(&message, ConnectionTestSurface::Form).into_response();
        }
    };
    let service = app_state.connection_test_service.clone();
    let outcome = run_connection_test(move || service.test_connection(&connection)).await;
    match outcome {
        Ok(result) => match connection_test_success(&result) {
            Ok(html) => html.into_response(),
            Err(e) => render_failure_response(&e),
        },
        Err(message) => {
            connection_test_error(&message, ConnectionTestSurface::Form).into_response()
        }
    }
}

pub async fn delete_connection_handler(
    State(app_state): State<AppState>,
    axum::extract::Path(id): axum::extract::Path<String>,
) -> Response<Body> {
    let outcome = app_state
        .settings_service
        .update_settings_checked(|settings| {
            settings
                .remove_connection(&id)
                .map_err(|refusal| remove_refusal(&refusal))
        });

    match outcome {
        Ok(()) => ok(""),
        Err(e) => {
            let name = app_state.settings().ok().and_then(|settings| {
                settings
                    .find_connection(&id)
                    .and_then(|c| item_named(&c.name))
            });
            answer_for_error(e, name)
        }
    }
}

async fn set_role(
    app_state: &AppState,
    connection_id: &str,
    assign: impl FnOnce(&mut AppSettings, &str),
) -> Response<Body> {
    let outcome = app_state
        .settings_service
        .update_settings_checked(|settings| {
            if settings.find_connection(connection_id).is_none() {
                return Err(Refusal::NotFound(MissingRecord::Connection));
            }
            assign(settings, connection_id);
            Ok(())
        });

    match outcome {
        Ok(()) => ok(""),
        Err(e) => answer_for_error(e, None),
    }
}

// jscpd:ignore-start each route handler names only the settings field of its role; `set_role` holds the shared write
pub async fn set_narrator_handler(
    State(app_state): State<AppState>,
    Form(form): Form<RoleForm>,
) -> Response<Body> {
    set_role(&app_state, &form.connection_id, |settings, id| {
        settings.narration_connection_id = id.to_string();
    })
    .await
}

pub async fn set_quantifier_handler(
    State(app_state): State<AppState>,
    Form(form): Form<RoleForm>,
) -> Response<Body> {
    set_role(&app_state, &form.connection_id, |settings, id| {
        settings.quantifier_connection_id = id.to_string();
    })
    .await
}

pub async fn set_objective_check_handler(
    State(app_state): State<AppState>,
    Form(form): Form<RoleForm>,
) -> Response<Body> {
    let connection_id = form.connection_id.trim();
    if connection_id.is_empty() {
        let outcome = app_state
            .settings_service
            .update_settings_checked(|settings| {
                settings.objective_check_connection_id = None;
                Ok(())
            });
        return match outcome {
            Ok(()) => ok(""),
            Err(e) => answer_for_error(e, None),
        };
    }
    set_role(&app_state, connection_id, |settings, id| {
        settings.objective_check_connection_id = Some(id.to_string());
    })
    .await
}
// jscpd:ignore-end
