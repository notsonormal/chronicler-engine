//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;

use crate::adapters::driving::http::builders::forms::{dialog_cancel_action, dialog_form_actions};
use crate::adapters::driving::http::view_models::SafeHtml;
use crate::application::errors::ApplicationError;
use crate::application::utils::card_copy::{CopyContext, persona_place_label};

const WORLD_TARGET_PREFIX: &str = "world:";
const FREE_TARGET_VALUE: &str = "free";

/// The place a copy dialog sends the copy to, as its form field names it.
///
/// A World key is not validated, so the value prefixes it: a World keyed `free`
/// stays distinct from the Free Personas target.
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum CopyTargetChoice {
    /// The World with this key.
    World(String),
    /// The Free Personas.
    Free,
}

impl CopyTargetChoice {
    fn encode(world_key: Option<&str>) -> String {
        match world_key {
            Some(key) => format!("{WORLD_TARGET_PREFIX}{key}"),
            None => FREE_TARGET_VALUE.to_string(),
        }
    }

    fn parse(value: &str) -> Result<Self, ApplicationError> {
        if value == FREE_TARGET_VALUE {
            return Ok(Self::Free);
        }
        match value.strip_prefix(WORLD_TARGET_PREFIX) {
            Some(key) if !key.is_empty() => Ok(Self::World(key.to_string())),
            _ => Err(ApplicationError::invalid("Choose where to copy to")),
        }
    }
}

/// The body of a copy request: the source is in the path, the target is this field.
#[derive(Debug, Default, serde::Deserialize)]
#[serde(default)]
pub struct CopyForm {
    pub target: String,
}

impl CopyForm {
    pub fn target_choice(&self) -> Result<CopyTargetChoice, ApplicationError> {
        CopyTargetChoice::parse(&self.target)
    }

    /// The World key of a copy that must land in a World.
    pub fn target_world_key(&self) -> Result<String, ApplicationError> {
        match self.target_choice()? {
            CopyTargetChoice::World(key) => Ok(key),
            CopyTargetChoice::Free => Err(ApplicationError::invalid("Choose a World to copy to")),
        }
    }
}

#[derive(Template)]
#[template(
    source = r##"
<div class="editor-form-container world-form-container" data-dialog-form>
    <h2 id="edit-dialog-title">Copy {{ kind_label }} "{{ source_name }}"</h2>
    <p class="editor-dialog-sub muted">{{ source_place }} · Key: <code>{{ source_key }}</code></p>

    <form hx-post="{{ form_action }}" hx-swap="none" enctype="application/x-www-form-urlencoded" data-copy-form>
        {% if targets.is_empty() %}
        <p class="muted">{{ empty_message }}</p>
        {% else %}
        <label for="copy-target">Copy to
            <select id="copy-target" name="target" required>
                {% for target in targets %}
                <option value="{{ target.value }}">{{ target.label }}</option>
                {% endfor %}
            </select>
        </label>
        <div class="inline-error-slot" data-error-slot="copy-form" hidden></div>
        {% endif %}
        {{ form_actions }}
    </form>
</div>
"##,
    ext = "html"
)]
pub struct CopyDialogTemplate {
    pub kind_label: &'static str,
    pub source_name: String,
    pub source_place: String,
    pub source_key: String,
    pub form_action: String,
    pub targets: Vec<CopyTargetOption>,
    pub empty_message: String,
    pub form_actions: SafeHtml,
}

#[derive(Debug, Clone)]
pub struct CopyTargetOption {
    pub value: String,
    pub label: String,
}

impl CopyDialogTemplate {
    fn from_copy_context(
        ctx: CopyContext,
        kind_label: &'static str,
        source_place: String,
        form_action: String,
        empty_message: String,
        action_label: &'static str,
    ) -> Self {
        let targets: Vec<CopyTargetOption> = ctx
            .targets
            .into_iter()
            .map(|target| CopyTargetOption {
                value: CopyTargetChoice::encode(target.world_key.as_deref()),
                label: target.label,
            })
            .collect();
        let form_actions = if targets.is_empty() {
            dialog_cancel_action()
        } else {
            dialog_form_actions("btn-primary", action_label)
        };
        Self {
            kind_label,
            source_name: ctx.source_name,
            source_place,
            source_key: ctx.source_key,
            form_action,
            targets,
            empty_message,
            form_actions,
        }
    }

    pub fn character(ctx: CopyContext) -> Self {
        let world_key = ctx.source_place.world_key().unwrap_or_default();
        let world_name = ctx.source_place.world_name().unwrap_or_default();
        let source_place = format!("Character of {world_name}");
        let form_action = format!("/worlds/{world_key}/characters/{}/copy", ctx.source_key);
        let empty_message = format!(
            "There is no other World to copy {} to. Create another World first.",
            ctx.source_name
        );
        Self::from_copy_context(
            ctx,
            "Character",
            source_place,
            form_action,
            empty_message,
            "Copy Character",
        )
    }

    pub fn persona(ctx: CopyContext) -> Self {
        let source_place = persona_place_label(ctx.source_place.world_name());
        let form_action = match ctx.source_place.world_key() {
            Some(world_key) => format!("/worlds/{world_key}/personas/{}/copy", ctx.source_key),
            None => format!("/personas/{}/copy", ctx.source_key),
        };
        let empty_message = format!(
            "There is no World to copy {} to. Create a World first.",
            ctx.source_name
        );
        Self::from_copy_context(
            ctx,
            "Persona",
            source_place,
            form_action,
            empty_message,
            "Copy Persona",
        )
    }
}
