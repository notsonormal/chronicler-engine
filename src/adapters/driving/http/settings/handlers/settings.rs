//! [DOC: docs/diataxis/reference/frontend/dashboard.md]
//! Settings handlers

use askama::Template;
use axum::body::Body;
use axum::{Form, extract::State, response::Html, response::IntoResponse, response::Response};

use crate::adapters::driving::http::AppState;
use crate::adapters::driving::http::builders::headers::role_label;
use crate::adapters::driving::http::settings::templates::settings::{
    ConnectionFormTemplate, ConnectionTestDialogTemplate, ConnectionTestResultTemplate,
    SettingsTemplate,
};
use crate::adapters::driving::http::utils::answer_words::item_named;
use crate::adapters::driving::http::utils::error::{
    AnswerPolicy, failed_answer, not_found_answer, answer_for_error, error_disclosure,
    raw_error_detail,
};
use crate::adapters::driving::http::utils::response::ok;
use crate::adapters::driving::http::utils::fragment::render_or_error_fragment;
use crate::adapters::driving::http::utils::handler_helpers::{generate_storage_id, opt_string};
use crate::application::connection_test_service::ConnectionTestResult;
use crate::application::errors::ApplicationError;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::settings::{
    AppSettings, LlmConnection, ReasoningEffort, RemoveConnectionError, TextCheckMode,
};
use crate::error::EngineError;

pub fn render_settings_panel(app_state: &AppState) -> Result<String, EngineError> {
    let settings = app_state.settings()?;
    let roles = app_state
        .game_view_query
        .role_health()
        .map_err(ApplicationError::into_engine_error)?;
    SettingsTemplate::from_settings(&settings, &roles)
        .render()
        .map_err(|e| EngineError::Template(e.to_string()))
}

fn remove_refusal_message(refusal: &RemoveConnectionError) -> String {
    let roles: Vec<&str> = match refusal {
        RemoveConnectionError::NotFound => return "Connection not found".to_string(),
        RemoveConnectionError::LastConnection => {
            return "Cannot delete the last connection".to_string();
        }
        RemoveConnectionError::InUse(roles) => roles.iter().map(|&role| role_label(role)).collect(),
    };
    match roles.as_slice() {
        [one] => {
            format!("{one} uses this connection. Change the {one} role above before deleting it.")
        }
        [first, second] => format!(
            "{first} and {second} use this connection. Change those roles above before deleting it."
        ),
        _ => "A role uses this connection. Change that role above before deleting it.".to_string(),
    }
}

/// A blank field is no value. Anything but a positive whole number is refused with `refusal`.
fn optional_token_count(typed: &str, refusal: &str) -> Result<Option<u32>, String> {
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
    pub conn_reasoning_effort: String,
    #[serde(default)]
    pub single_user_message: bool,
    /// Comma-separated host names.
    #[serde(default)]
    pub conn_provider_order: String,
    /// An unchecked box sends nothing, so an absent value keeps the fallbacks.
    #[serde(default)]
    pub pin_provider_order: bool,
}

impl ConnectionForm {
    /// A blank field follows the provider default: `resolve_max_context_tokens`
    /// decides it.
    fn resolved_max_context_tokens(&self) -> Result<Option<u32>, String> {
        optional_token_count(
            &self.conn_max_context_tokens,
            "Context window must be a positive whole number, or empty for the provider default",
        )
    }

    /// A blank field follows the default: `resolve_max_history_tokens` decides it.
    fn resolved_max_history_tokens(&self) -> Result<Option<u32>, String> {
        optional_token_count(
            &self.conn_max_history_tokens,
            "History size must be a positive whole number, or empty for the default",
        )
    }

    /// A blank field sends no reasoning field, so the model default applies.
    /// Anything but a listed effort is invalid.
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

    /// The one mapping from the form to a connection, shared by add, edit and the
    /// form test. `id` is the stored connection id, or empty for testing unsaved
    /// form values. The form does not own `max_tokens_ceiling`, so it comes back `None`.
    fn into_config(self, id: String) -> Result<LlmConnection, String> {
        let provider = self.resolved_provider()?;
        let max_context_tokens = self.resolved_max_context_tokens()?;
        let max_history_tokens = self.resolved_max_history_tokens()?;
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
            max_tokens_ceiling: None,
            max_context_tokens,
            max_history_tokens,
            reasoning_effort,
            provider_order,
            pin_provider_order: self.pin_provider_order,
        })
    }
}

#[derive(Debug, serde::Deserialize)]
pub struct TextCheckForm {
    pub check_mode: String,
    #[serde(default)]
    pub enable_auto_check: bool,
}

#[derive(Debug, serde::Deserialize)]
pub struct RoleForm {
    pub connection_id: String,
}

pub async fn save_text_check_handler(
    State(app_state): State<AppState>,
    Form(form): Form<TextCheckForm>,
) -> Response<Body> {
    let mode = match form.check_mode.as_str() {
        "spell" => TextCheckMode::Spell,
        "grammar" => TextCheckMode::Grammar,
        "spell_grammar" => TextCheckMode::SpellGrammar,
        _ => TextCheckMode::Disabled,
    };

    let outcome = app_state.settings_service.update_settings(|settings| {
        settings
            .text_check
            .set_mode_and_auto_check(mode, form.enable_auto_check);
        Ok(settings.clone())
    });

    match outcome {
        Ok(_) => ok(""),
        Err(e) => answer_for_error(e.into(), None, AnswerPolicy::EngineText),
    }
}

pub async fn new_connection_form(State(_app_state): State<AppState>) -> Html<String> {
    Html(render_or_error_fragment(&ConnectionFormTemplate::new(None)))
}

/// A non-2xx opens no dialog: the connection list stays on screen, and the
/// notice reports the failure.
pub async fn edit_connection_form(
    State(app_state): State<AppState>,
    axum::extract::Path(id): axum::extract::Path<String>,
) -> Response<Body> {
    let settings = match app_state.settings() {
        Ok(s) => s,
        Err(e) => return failed_answer(e.to_string()),
    };

    match settings.find_connection(&id) {
        Some(conn) => Html(render_or_error_fragment(&ConnectionFormTemplate::new(
            Some(conn),
        )))
        .into_response(),
        None => not_found_answer("Connection not found"),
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
            return answer_for_error(
                ApplicationError::validation(message),
                name,
                AnswerPolicy::EngineText,
            );
        }
    };

    match app_state.settings_service.add_connection(connection) {
        Ok(_) => ok(""),
        Err(e) => answer_for_error(e, name, AnswerPolicy::EngineText),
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
            return answer_for_error(
                ApplicationError::validation(message),
                name,
                AnswerPolicy::EngineText,
            );
        }
    };
    let outcome = app_state
        .settings_service
        .update_connection(&id, move |connection| {
            let max_tokens_ceiling = connection.max_tokens_ceiling;
            *connection = LlmConnection {
                max_tokens_ceiling,
                ..replacement
            };
        });

    match outcome {
        Ok(_) => ok(""),
        Err(e) => answer_for_error(e, name, AnswerPolicy::EngineText),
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

/// A failed test answers 200, so htmx swaps the disclosure into its target: the result slot of the form for the form Test, and the dialog body for a saved connection, where the caller wraps it.
fn connection_test_error(message: &str, surface: ConnectionTestSurface<'_>) -> Html<String> {
    Html(connection_test_failure_html(&surface.popover_id(), message))
}

/// The disclosure of a failed connection test: the sentence, and the engine's text
/// behind Details.
pub fn connection_test_failure_html(popover_id: &str, message: &str) -> String {
    error_disclosure(
        popover_id,
        "The connection test failed.",
        &raw_error_detail(message),
    )
}

fn connection_test_success(result: &ConnectionTestResult) -> Html<String> {
    Html(render_or_error_fragment(&ConnectionTestResultTemplate {
        backend_name: result.backend_name.clone(),
        model_name: result.model_name.clone(),
        elapsed_ms: result.elapsed_ms,
    }))
}

/// The provider's `complete` is sync (`reqwest::blocking`), so the test runs on
/// the blocking pool to keep the async runtime free.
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

pub async fn test_saved_connection_handler(
    State(app_state): State<AppState>,
    axum::extract::Path(id): axum::extract::Path<String>,
) -> Html<String> {
    let service = app_state.connection_test_service.clone();
    let surface_id = id.clone();
    let surface = ConnectionTestSurface::SavedConnection(&surface_id);
    let connection_name = app_state
        .settings()
        .ok()
        .and_then(|settings| {
            settings
                .find_connection(&id)
                .map(|found| found.name.clone())
        })
        .unwrap_or_else(|| id.clone());
    let result = match run_connection_test(move || service.test_saved_connection(&id)).await {
        Ok(result) => connection_test_success(&result),
        Err(message) => connection_test_error(&message, surface),
    };
    Html(render_or_error_fragment(
        &ConnectionTestDialogTemplate::new(connection_name, result.0),
    ))
}

pub async fn test_form_connection_handler(
    State(app_state): State<AppState>,
    Form(form): Form<ConnectionForm>,
) -> Html<String> {
    let connection = match form.into_config(String::new()) {
        Ok(connection) => connection,
        Err(message) => return connection_test_error(&message, ConnectionTestSurface::Form),
    };
    let service = app_state.connection_test_service.clone();
    let outcome = run_connection_test(move || service.test_connection(&connection)).await;
    match outcome {
        Ok(result) => connection_test_success(&result),
        Err(message) => connection_test_error(&message, ConnectionTestSurface::Form),
    }
}

pub async fn delete_connection_handler(
    State(app_state): State<AppState>,
    axum::extract::Path(id): axum::extract::Path<String>,
) -> Response<Body> {
    let outcome = app_state.settings_service.update_settings(|settings| {
        settings
            .remove_connection(&id)
            .map_err(|refusal| EngineError::Validation(remove_refusal_message(&refusal)))
    });

    match outcome {
        Ok(()) => ok(""),
        Err(e) => {
            let name = app_state.settings().ok().and_then(|settings| {
                settings
                    .find_connection(&id)
                    .and_then(|c| item_named(&c.name))
            });
            answer_for_error(e.into(), name, AnswerPolicy::SettingsSave)
        }
    }
}

async fn set_role(
    app_state: &AppState,
    connection_id: &str,
    assign: impl FnOnce(&mut AppSettings, &str),
) -> Response<Body> {
    let outcome = app_state.settings_service.update_settings(|settings| {
        if settings.find_connection(connection_id).is_none() {
            return Err(EngineError::Validation("Connection not found".to_string()));
        }
        assign(settings, connection_id);
        Ok(())
    });

    match outcome {
        Ok(()) => ok(""),
        Err(e) => answer_for_error(e.into(), None, AnswerPolicy::SettingsSave),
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
// jscpd:ignore-end
