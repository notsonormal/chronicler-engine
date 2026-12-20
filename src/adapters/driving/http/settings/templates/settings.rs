//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;

use crate::application::games::view_query::RoleHealth;
use crate::domain::model::agent::Role;
use crate::domain::model::settings::{AppSettings, LlmConnection, RemoveConnectionError};
use crate::adapters::driving::http::builders::headers::{
    connections_degraded, connections_degraded_marker, role_health_cell, role_health_cell_id,
    role_label,
};
use crate::adapters::driving::http::utils::template_helpers::select_options_html;
use crate::adapters::driving::http::view_models::{SafeHtml, SelectOptionView};

pub struct MissingApiKeyWarning {
    pub connection_id: String,
    pub message: String,
}

pub struct RoleRowView {
    pub role: String,
    pub label: String,
    pub health_cell_id: String,
    pub saved_flag_id: String,
    pub set_route: String,
    pub options: Vec<SelectOptionView>,
    pub health_html: SafeHtml,
}

pub struct ConnectionRowView {
    pub id: String,
    pub name: String,
    pub provider_label: String,
    pub model: String,
    pub used_by_narrator: bool,
    pub used_by_quantifier: bool,
    pub lacks_api_key: bool,
    pub delete_title: Option<String>,
}

#[derive(Template)]
#[template(
    source = r##"
<div class="settings-subtabs" role="tablist" aria-label="Settings sections">
    <button class="settings-subtab" role="tab" id="subtab-connections" aria-controls="settings-connections" aria-selected="true" data-keep="aria-selected">Connections<span class="subtab-marker-slot" id="subtab-connections-marker">{{ degraded_marker }}</span></button>
    <button class="settings-subtab" role="tab" id="subtab-text-check" aria-controls="settings-text-check" aria-selected="false" data-keep="aria-selected">Text Check</button>
</div>
<div class="settings-subtab-panel" id="settings-connections" role="tabpanel" aria-labelledby="subtab-connections" data-keep="hidden">
    {% for warning in missing_api_key_warnings %}<p class="settings-key-warning">{{ warning.message }}</p>{% endfor %}
    <h3 class="section-heading">Roles</h3>
    <div class="role-rows">
        {% for role in roles %}
        <div class="role-row" id="role-row-{{ role.role }}" data-role="{{ role.role }}">
            <label class="role-name" for="role-select-{{ role.role }}">{{ role.label }}</label>
            <select id="role-select-{{ role.role }}" name="connection_id" class="role-connection-select" hx-post="{{ role.set_route }}" hx-trigger="change" hx-swap="none" data-saved-flag="{{ role.saved_flag_id }}">
                {% for option in role.options %}<option value="{{ option.value }}"{% if option.selected %} selected{% endif %}>{{ option.label }}</option>{% endfor %}
            </select>
            <span class="role-saved saved-flag" id="{{ role.saved_flag_id }}" data-keep="data-saved"></span>
            <span class="role-health-slot" id="{{ role.health_cell_id }}">{{ role.health_html }}</span>
        </div>
        {% endfor %}
    </div>
    <h3 class="section-heading">Connections</h3>
    <div class="connection-list">
        {% for conn in connections %}
        <div class="connection-row" id="connection-{{ conn.id }}">
            <div class="connection-meta">
                <span class="connection-name">{{ conn.name }}</span>
                <span class="connection-provider">{{ conn.provider_label }} - {{ conn.model }}</span>
            </div>
            <div class="connection-roles">
                {% if conn.used_by_narrator %}<span class="badge">Narrator</span>{% endif %}
                {% if conn.used_by_quantifier %}<span class="badge quantifier">Quantifier</span>{% endif %}
                {% if conn.lacks_api_key %}<span class="badge key-missing">No API key</span>{% endif %}
            </div>
            <div class="connection-actions">
                <button type="button" id="connection-edit-open-{{ conn.id }}" hx-get="/fragment/connections/{{ conn.id }}/edit" hx-target="#edit-dialog-body" hx-swap="innerHTML" class="btn-cyan">Edit</button>
                <button type="button" id="connection-test-open-{{ conn.id }}" hx-post="/connections/{{ conn.id }}/test" hx-target="#edit-dialog-body" hx-swap="innerHTML" class="btn-cyan">Test</button>
                <button type="button" hx-post="/connections/{{ conn.id }}/delete" hx-confirm="Delete this connection?" hx-swap="none" class="btn-danger"{% if let Some(title) = conn.delete_title %} disabled title="{{ title }}"{% endif %}>Delete</button>
            </div>
        </div>
        {% endfor %}
    </div>
    <div class="connection-add">
        <button type="button" id="connection-add-open" hx-get="/fragment/connections/new" hx-target="#edit-dialog-body" hx-swap="innerHTML" class="btn-primary">Add Connection</button>
    </div>
</div>
<div class="settings-subtab-panel" id="settings-text-check" role="tabpanel" aria-labelledby="subtab-text-check" hidden data-keep="hidden">
    {{ text_check_card }}
</div>
"##,
    ext = "html"
)]
pub struct SettingsTemplate {
    pub roles: Vec<RoleRowView>,
    pub degraded_marker: SafeHtml,
    pub connections: Vec<ConnectionRowView>,
    pub text_check_card: SafeHtml,
    pub missing_api_key_warnings: Vec<MissingApiKeyWarning>,
}

impl SettingsTemplate {
    pub fn connection_delete_refusal_text(refusal: &RemoveConnectionError) -> Option<String> {
        match refusal {
            RemoveConnectionError::NotFound => None,
            RemoveConnectionError::LastConnection => {
                Some("Cannot delete the last connection".to_string())
            }
            RemoveConnectionError::InUse(roles) => Some(Self::in_use_delete_message(roles)),
        }
    }

    fn in_use_delete_message(roles: &[Role]) -> String {
        let labels: Vec<&str> = roles.iter().map(|&role| role_label(role)).collect();
        match labels.as_slice() {
            [one] => {
                format!(
                    "{one} uses this connection. Change the {one} role above before deleting it."
                )
            }
            [first, second] => format!(
                "{first} and {second} use this connection. Change those roles above before deleting it."
            ),
            _ => "A role uses this connection. Change that role above before deleting it."
                .to_string(),
        }
    }

    pub fn from_settings(
        settings: &AppSettings,
        roles: &[RoleHealth],
    ) -> Result<Self, askama::Error> {
        let missing_api_key_warnings: Vec<MissingApiKeyWarning> = settings
            .slot_connections_missing_api_key()
            .into_iter()
            .map(|(connection, failure)| MissingApiKeyWarning {
                connection_id: connection.id,
                message: failure.to_string(),
            })
            .collect();
        let connections = Self::connection_rows(settings, &missing_api_key_warnings);
        Ok(Self {
            missing_api_key_warnings,
            roles: Self::role_rows(settings, roles),
            degraded_marker: SafeHtml::new(connections_degraded_marker(connections_degraded(
                roles,
            ))),
            connections,
            text_check_card: SafeHtml::new(
                TextCheckCardTemplate::from_settings(settings).render()?,
            ),
        })
    }

    fn ordered_connections(settings: &AppSettings) -> Vec<LlmConnection> {
        let mut active_ids = vec![settings.narration_connection_id.as_str()];
        if settings.quantifier_connection_id != settings.narration_connection_id {
            active_ids.push(settings.quantifier_connection_id.as_str());
        }
        let mut ordered = Vec::with_capacity(settings.connections.len());
        for active_id in &active_ids {
            if let Some(conn) = settings.find_connection(active_id) {
                ordered.push(conn.clone());
            }
        }
        for conn in &settings.connections {
            if !active_ids.contains(&conn.id.as_str()) {
                ordered.push(conn.clone());
            }
        }
        ordered
    }

    fn connection_rows(
        settings: &AppSettings,
        missing_api_key_warnings: &[MissingApiKeyWarning],
    ) -> Vec<ConnectionRowView> {
        Self::ordered_connections(settings)
            .into_iter()
            .map(|conn| {
                let delete_title = settings
                    .connection_delete_refusal(&conn.id)
                    .as_ref()
                    .and_then(Self::connection_delete_refusal_text);
                ConnectionRowView {
                    used_by_narrator: conn.id == settings.narration_connection_id,
                    used_by_quantifier: conn.id == settings.quantifier_connection_id,
                    lacks_api_key: missing_api_key_warnings
                        .iter()
                        .any(|warning| warning.connection_id == conn.id),
                    delete_title,
                    id: conn.id,
                    name: conn.name,
                    provider_label: conn.provider.display_label().to_string(),
                    model: conn.model,
                }
            })
            .collect()
    }

    fn role_rows(settings: &AppSettings, roles: &[RoleHealth]) -> Vec<RoleRowView> {
        let mut rows: Vec<RoleRowView> = [
            (
                Role::Narrator,
                "set-narrator",
                settings.narration_connection_id.as_str(),
            ),
            (
                Role::Quantifier,
                "set-quantifier",
                settings.quantifier_connection_id.as_str(),
            ),
        ]
        .into_iter()
        .map(|(role, route, selected_id)| {
            let health = roles.iter().find(|health| health.role == role);
            RoleRowView {
                role: role.agent_name().to_string(),
                label: role_label(role).to_string(),
                health_cell_id: role_health_cell_id(role),
                saved_flag_id: format!("role-saved-{}", role.agent_name()),
                set_route: format!("/connections/{route}"),
                options: settings
                    .connections
                    .iter()
                    .map(|connection| SelectOptionView {
                        value: connection.id.clone(),
                        label: connection.name.clone(),
                        selected: connection.id == selected_id,
                        description: None,
                    })
                    .collect(),
                health_html: role_health_cell(role, health),
            }
        })
        .collect();

        let obj_role = Role::ObjectiveCheck;
        let obj_health = roles.iter().find(|health| health.role == obj_role);
        let obj_selected = settings.objective_check_connection_id.as_deref();
        let mut obj_options = vec![SelectOptionView {
            value: String::new(),
            label: "Same as Quantifier".to_string(),
            selected: obj_selected.is_none(),
            description: None,
        }];
        obj_options.extend(
            settings
                .connections
                .iter()
                .map(|connection| SelectOptionView {
                    value: connection.id.clone(),
                    label: connection.name.clone(),
                    selected: obj_selected == Some(connection.id.as_str()),
                    description: None,
                }),
        );
        rows.push(RoleRowView {
            role: obj_role.agent_name().to_string(),
            label: role_label(obj_role).to_string(),
            health_cell_id: role_health_cell_id(obj_role),
            saved_flag_id: format!("role-saved-{}", obj_role.agent_name()),
            set_route: "/connections/set-objective-check".to_string(),
            options: obj_options,
            health_html: role_health_cell(obj_role, obj_health),
        });
        rows
    }
}

#[derive(Template)]
#[template(
    source = r##"
<div class="connection-form" data-dialog-form>
    <h2 id="edit-dialog-title">{% if editing %}Edit {{ name }}{% else %}Add Connection{% endif %}</h2>
    <form hx-post="{{ form_action }}" hx-swap="none">
        <div class="form-group">
            <label for="conn_name">Name</label>
            <input type="text" id="conn_name" name="conn_name" value="{{ name }}" placeholder="My OpenRouter" />
        </div>
        <div class="form-group">
            <label for="conn_provider">Provider</label>
            <select name="conn_provider" id="conn_provider">
                {{ provider_options }}
            </select>
        </div>
        <div class="form-group">
            <label for="conn_model">Model</label>
            <input type="text" id="conn_model" name="conn_model" value="{{ model }}" placeholder="openai/gpt-4o-mini" />
        </div>
        <div class="form-group">
            <label for="conn_max_context_tokens">Context window (tokens)</label>
            <input type="number" id="conn_max_context_tokens" name="conn_max_context_tokens" value="{{ max_context_tokens }}" min="1" placeholder="Empty uses the provider default" />
        </div>
        <div class="form-group">
            <label for="conn_max_history_tokens">History (tokens)</label>
            <input type="number" id="conn_max_history_tokens" name="conn_max_history_tokens" value="{{ max_history_tokens }}" min="1" placeholder="Empty uses the default (24,576)" />
        </div>
        <div class="form-group">
            <label for="conn_max_output_tokens">Max output tokens</label>
            <input type="number" id="conn_max_output_tokens" name="conn_max_output_tokens" value="{{ max_output_tokens }}" min="1" placeholder="Empty uses the default (32,768)" />
        </div>
        <div class="form-group">
            <label for="conn_call_timeout_secs">Timeout (seconds)</label>
            <input type="number" id="conn_call_timeout_secs" name="conn_call_timeout_secs" value="{{ call_timeout_secs }}" min="1" placeholder="Empty uses the default (180)" />
        </div>
        <div class="form-group">
            <label for="conn_reasoning_effort">Reasoning effort</label>
            <select name="conn_reasoning_effort" id="conn_reasoning_effort">
                {{ reasoning_effort_options }}
            </select>
        </div>
        <div class="form-group">
            <label for="conn_api_key">API Key</label>
            <input type="password" id="conn_api_key" name="conn_api_key" value="{{ api_key }}" placeholder="(optional)" />
        </div>
        <div class="form-group">
            <label for="conn_base_url">Base URL</label>
            <input type="text" id="conn_base_url" name="conn_base_url" value="{{ base_url }}" placeholder="(optional)" />
        </div>
        <div class="form-group">
            <label class="checkbox-label">
                <input type="checkbox" name="single_user_message" value="true" {% if single_user_message %}checked{% endif %} />
                Single User Message (merge system + user for models that ignore system prompts)
            </label>
        </div>
        <div class="form-group">
            <label for="conn_provider_order">Provider order (OpenRouter only)</label>
            <input type="text" id="conn_provider_order" name="conn_provider_order" value="{{ provider_order }}" placeholder="deepinfra, novita — empty lets OpenRouter choose" />
        </div>
        <div class="form-group">
            <label class="checkbox-label">
                <input type="checkbox" name="pin_provider_order" value="true" {% if pin_provider_order %}checked{% endif %} />
                Use only these providers (no fallback: a busy host fails the call)
            </label>
        </div>
        <div class="inline-error-slot" data-error-slot="connection-form" hidden></div>
        <div class="form-actions">
            <button type="submit" class="btn-primary">Save</button>
            <button type="button" class="btn-cyan" hx-post="/connections/test" hx-include="closest form" hx-target="next .connection-test-slot" hx-swap="innerHTML">Test</button>
            <button type="button" class="btn-cyan" data-close-dialog>Cancel</button>
        </div>
        <div class="inline-error-slot connection-test-slot"></div>
    </form>
</div>
"##,
    ext = "html"
)]
pub struct ConnectionFormTemplate {
    pub editing: bool,
    pub name: String,
    pub provider_options: SafeHtml,
    pub model: String,
    pub max_context_tokens: String,
    pub max_history_tokens: String,
    pub max_output_tokens: String,
    pub call_timeout_secs: String,
    pub reasoning_effort_options: SafeHtml,
    pub api_key: String,
    pub base_url: String,
    pub single_user_message: bool,
    pub provider_order: String,
    pub pin_provider_order: bool,
    pub form_action: String,
}

impl ConnectionFormTemplate {
    pub fn new(connection: Option<&LlmConnection>) -> Self {
        let provider = connection.map(|conn| conn.provider.wire_id());
        Self {
            editing: connection.is_some(),
            name: connection.map(|conn| conn.name.clone()).unwrap_or_default(),
            provider_options: select_options_html(SelectOptionView::providers(
                provider.unwrap_or("openrouter"),
            )),
            model: connection
                .map(|conn| conn.model.clone())
                .unwrap_or_default(),
            max_context_tokens: connection
                .and_then(|conn| conn.max_context_tokens)
                .map(|tokens| tokens.to_string())
                .unwrap_or_default(),
            max_history_tokens: connection
                .and_then(|conn| conn.max_history_tokens)
                .map(|tokens| tokens.to_string())
                .unwrap_or_default(),
            max_output_tokens: connection
                .and_then(|conn| conn.max_output_tokens)
                .map(|tokens| tokens.to_string())
                .unwrap_or_default(),
            call_timeout_secs: connection
                .and_then(|conn| conn.call_timeout_secs)
                .map(|secs| secs.to_string())
                .unwrap_or_default(),
            reasoning_effort_options: select_options_html(SelectOptionView::reasoning_efforts(
                connection.and_then(|conn| conn.reasoning_effort),
            )),
            api_key: connection
                .and_then(|conn| conn.api_key.clone())
                .unwrap_or_default(),
            base_url: connection
                .and_then(|conn| conn.base_url.clone())
                .unwrap_or_default(),
            single_user_message: connection.is_some_and(|conn| conn.single_user_message),
            provider_order: connection
                .map(|conn| conn.provider_order.join(", "))
                .unwrap_or_default(),
            pin_provider_order: connection.is_some_and(|conn| conn.pin_provider_order),
            form_action: connection
                .map(|conn| format!("/connections/{}/edit", conn.id))
                .unwrap_or_else(|| "/connections/add".to_string()),
        }
    }
}

#[derive(Template)]
#[template(
    source = r##"
<div class="connection-test-dialog" data-dialog-form>
    <h2 id="edit-dialog-title">Test {{ connection_name }}</h2>
    {{ result }}
    <div class="form-actions">
        <button type="button" class="btn-cyan" data-close-dialog>Close</button>
    </div>
</div>
"##,
    ext = "html"
)]
pub struct ConnectionTestDialogTemplate {
    connection_name: String,
    result: SafeHtml,
}

impl ConnectionTestDialogTemplate {
    pub fn new(connection_name: String, result_html: String) -> Self {
        Self {
            connection_name,
            result: SafeHtml::new(result_html),
        }
    }
}

#[derive(Template)]
#[template(
    source = r##"<div class="connection-test-result success">OK &middot; {{ backend_name }} {{ model_name }} &middot; {{ elapsed_ms }} ms</div>"##,
    ext = "html"
)]
pub struct ConnectionTestResultTemplate {
    pub backend_name: String,
    pub model_name: String,
    pub elapsed_ms: u128,
}

#[derive(Template)]
#[template(
    source = r##"
<div class="connection-card" id="text-check-card">
    <div class="card-header">
        <span class="card-title">Spell &amp; Grammar Check</span>
        <span class="text-check-status saved-flag" id="text-check-status" data-keep="data-saved"></span>
    </div>
    <div class="card-details">
        Check player input for spelling and grammar issues before sending to the LLM.
    </div>
    <form class="text-check-form" hx-post="/settings/text-check" hx-trigger="change" hx-swap="none" data-autosave data-saved-flag="text-check-status">
        <div class="form-group">
            <label for="check_mode">Check Mode</label>
            <select name="check_mode" id="check_mode">
                {{ check_mode_options }}
            </select>
        </div>
    </form>
</div>
"##,
    ext = "html"
)]
pub struct TextCheckCardTemplate {
    pub check_mode_options: SafeHtml,
}

impl TextCheckCardTemplate {
    pub(crate) fn from_settings(settings: &AppSettings) -> Self {
        Self {
            check_mode_options: select_options_html(SelectOptionView::text_check_modes(
                &settings.text_check.mode,
            )),
        }
    }
}
