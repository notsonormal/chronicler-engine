//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use crate::adapters::driving::http::utils::error::{error_disclosure, raw_error_detail};
use crate::adapters::driving::http::utils::response::html_escape;
use crate::adapters::driving::http::view_models::SafeHtml;
use crate::application::games::view_query::RoleHealth;
use crate::domain::model::agent::Role;

/// Options, Trigger and Memory have no Settings row, so their health appears only in the
/// failure banner.
const SETTINGS_ROLE_ROWS: [Role; 3] = [Role::Narrator, Role::Quantifier, Role::ObjectiveCheck];

pub fn role_label(role: Role) -> &'static str {
    match role {
        Role::Narrator => "Narrator",
        Role::Quantifier => "Quantifier",
        Role::ObjectiveCheck => "Objective check",
        Role::Options => "Options",
        Role::Trigger => "Trigger",
        Role::StoryMemory => "Story memory",
    }
}

pub fn role_name_shown(agent_name: &str) -> String {
    Role::from_agent_name(agent_name).map_or_else(
        || agent_name.to_string(),
        |role| role_label(role).to_string(),
    )
}

pub fn role_failure_effect(role: Role) -> &'static str {
    match role {
        Role::Narrator => "no narration was written",
        Role::Quantifier => "keeping the Room and the Characters present",
        Role::ObjectiveCheck => "keeping the Objectives unchanged",
        Role::Options => "showing no options",
        Role::Trigger => "skipping the trigger",
        Role::StoryMemory => "keeping the earlier memory entries",
    }
}

pub fn role_failure_sentence(role: Role) -> String {
    format!(
        "{} failed — {}",
        role_label(role),
        role_failure_effect(role)
    )
}

#[derive(Clone, Copy)]
enum RoleHealthState<'a> {
    /// The newest attempt failed, carrying its health row and raw failure text.
    Failed(&'a RoleHealth, &'a str),
    /// The newest attempt succeeded.
    Succeeded,
    /// No attempt has been recorded, which is not a success — the role has
    /// never run.
    NoCalls,
}

impl<'a> RoleHealthState<'a> {
    fn classify(health: Option<&'a RoleHealth>) -> Self {
        match health {
            Some(health) => match (&health.last_error, &health.backend_model) {
                (Some(error), _) => RoleHealthState::Failed(health, error),
                (None, Some(_)) => RoleHealthState::Succeeded,
                _ => RoleHealthState::NoCalls,
            },
            None => RoleHealthState::NoCalls,
        }
    }

    fn is_failed(self) -> bool {
        matches!(self, RoleHealthState::Failed(_, _))
    }
}

fn role_health_line(state: RoleHealthState<'_>) -> SafeHtml {
    match state {
        RoleHealthState::Failed(_, error) => SafeHtml::new(raw_error_detail(error)),
        RoleHealthState::Succeeded => {
            SafeHtml::new(r#"<span class="error-role-ok">last call succeeded</span>"#.to_string())
        }
        RoleHealthState::NoCalls => {
            SafeHtml::new(r#"<span class="error-role-nocalls">No calls yet</span>"#.to_string())
        }
    }
}

fn banner_detail(roles: &[RoleHealth]) -> String {
    roles
        .iter()
        .map(|r| {
            let health = RoleHealthState::classify(Some(r));
            let class = if health.is_failed() {
                "error-role degraded"
            } else {
                "error-role"
            };
            let backend = html_escape(r.backend_model.as_deref().unwrap_or("no recorded call"));
            format!(
                "<div class=\"{class}\"><div class=\"error-role-header\"><span class=\"error-role-name\">{name}</span><span class=\"error-role-backend\">{backend}</span></div>{body}</div>",
                name = html_escape(role_label(r.role)),
                body = role_health_line(health),
            )
        })
        .collect()
}

fn settings_role_failure_summary(health: &RoleHealth) -> String {
    let time_part = health
        .created_at
        .map(|ts| format!(" at {}", ts.format("%Y-%m-%d %H:%M:%S UTC")))
        .unwrap_or_default();
    let backend_part = health
        .backend_model
        .as_deref()
        .map(|bm| format!(" — {bm}"))
        .unwrap_or_default();
    format!("Last call failed{time_part}{backend_part}")
}

pub fn role_health_cell(role: Role, health: Option<&RoleHealth>) -> SafeHtml {
    match RoleHealthState::classify(health) {
        RoleHealthState::Failed(health, error) => SafeHtml::new(format!(
            "<span class=\"role-health degraded\">Degraded</span>{}",
            error_disclosure(
                &format!("role-health-{}-popover", role.agent_name()),
                &settings_role_failure_summary(health),
                &raw_error_detail(error),
            )
        )),
        RoleHealthState::Succeeded => {
            SafeHtml::new(r##"<span class="role-health healthy">Healthy</span>"##.to_string())
        }
        RoleHealthState::NoCalls => no_calls_cell(),
    }
}

fn no_calls_cell() -> SafeHtml {
    SafeHtml::new(r##"<span class="role-health unknown">No calls yet</span>"##.to_string())
}

pub fn role_health_cell_id(role: Role) -> String {
    format!("role-health-{}", role.agent_name())
}

pub fn connections_degraded(roles: &[RoleHealth]) -> bool {
    roles
        .iter()
        .any(|health| SETTINGS_ROLE_ROWS.contains(&health.role) && health.last_error.is_some())
}

pub fn connections_degraded_marker(degraded: bool) -> String {
    if !degraded {
        return String::new();
    }
    r##"<span class="subtab-degraded-marker" aria-hidden="true" title="A role is degraded (engine-wide role health)"><svg class="icon" aria-hidden="true"><use href="#i-triangle-alert"/></svg></span>"##
        .to_string()
}

fn banner_role_line(role: &RoleHealth) -> String {
    let agent = html_escape(role.role.agent_name());
    let label = html_escape(role_label(role.role));
    let sentence = html_escape(&role_failure_sentence(role.role));
    let failure_id = role.id.map(|id| id.to_string()).unwrap_or_default();
    format!(
        "<span class=\"failure-banner-role\" id=\"failure-banner-role-{agent}\" \
         data-role=\"{agent}\" data-failure-id=\"{failure_id}\" data-keep=\"hidden\">\
         <span class=\"failure-banner-role-text\">{sentence}</span>\
         <button type=\"button\" class=\"failure-banner-dismiss\" \
         data-dismiss-role=\"{agent}\" data-dismiss-id=\"{failure_id}\" \
         aria-label=\"Dismiss {label} failure\" title=\"Dismiss\">\
         <svg class=\"icon\" aria-hidden=\"true\"><use href=\"#i-x\"/></svg>\
         </button></span>"
    )
}

pub fn failure_banner_html(roles: &[RoleHealth]) -> String {
    let degraded: Vec<&RoleHealth> = roles.iter().filter(|r| r.last_error.is_some()).collect();
    if degraded.is_empty() {
        return String::new();
    }
    let lines = degraded
        .iter()
        .map(|r| banner_role_line(r))
        .collect::<Vec<_>>()
        .join("");
    format!(
        "<div class=\"error-disclosure\" data-keep=\"hidden\">\
         <span class=\"error-disclosure-message\">\
         <span class=\"error-disclosure-text failure-banner-lines\">{lines}\
         <span class=\"failure-banner-scope\">(engine-wide role health)</span></span></span>\
         <button type=\"button\" class=\"error-details-toggle\" aria-expanded=\"false\" \
         aria-controls=\"failure-banner-popover\" data-keep=\"aria-expanded\">Details</button>\
         <div class=\"error-detail-popover\" id=\"failure-banner-popover\" hidden \
         data-keep=\"hidden style\">{detail}</div></div>",
        detail = banner_detail(roles),
    )
}
