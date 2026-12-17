//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;

use crate::adapters::driving::http::builders::forms::{dialog_cancel_action, dialog_form_actions};
use crate::adapters::driving::http::view_models::SafeHtml;
use crate::application::utils::card_copy::{CopyContext, FREE_TARGET_VALUE, persona_place_label};

#[derive(Template)]
#[template(
    source = r##"
<div class="editor-form-container world-form-container" data-dialog-form>
    <h2 id="edit-dialog-title">Copy {{ kind_label }} "{{ source_name }}"</h2>
    <p class="editor-dialog-sub muted">{{ source_place }} · Key: <code>{{ source_key }}</code></p>

    <form hx-post="{{ form_action }}" hx-swap="none" enctype="application/x-www-form-urlencoded" data-copy-form>
        <input type="hidden" name="source_key" value="{{ source_key }}" />
        {% if let Some(world_key) = source_world_key %}
        <input type="hidden" name="source_world_key" value="{{ world_key }}" />
        {% endif %}
        {% if targets.is_empty() %}
        <p class="muted">{{ empty_message }}</p>
        {% else %}
        <label for="copy-target">Copy to
            <select id="copy-target" name="target_world_key" required>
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
    pub source_world_key: Option<String>,
    pub form_action: &'static str,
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
        form_action: &'static str,
        empty_message: String,
        action_label: &'static str,
    ) -> Self {
        let source_world_key = ctx.source_place.world_key().map(str::to_string);
        let targets: Vec<CopyTargetOption> = ctx
            .targets
            .into_iter()
            .map(|target| CopyTargetOption {
                value: target
                    .world_key
                    .unwrap_or_else(|| FREE_TARGET_VALUE.to_string()),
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
            source_world_key,
            form_action,
            targets,
            empty_message,
            form_actions,
        }
    }

    pub fn character(ctx: CopyContext) -> Self {
        let source_place = match ctx.source_place.world_name() {
            Some(name) => format!("Character of {name}"),
            None => "Character (no World)".to_string(),
        };
        let empty_message = format!(
            "There is no other World to copy {} to. Create another World first.",
            ctx.source_name
        );
        Self::from_copy_context(
            ctx,
            "Character",
            source_place,
            "/characters/copy",
            empty_message,
            "Copy Character",
        )
    }

    pub fn persona(ctx: CopyContext) -> Self {
        let source_place = persona_place_label(ctx.source_place.world_name());
        let empty_message = format!(
            "There is no World to copy {} to. Create a World first.",
            ctx.source_name
        );
        Self::from_copy_context(
            ctx,
            "Persona",
            source_place,
            "/personas/copy",
            empty_message,
            "Copy Persona",
        )
    }
}
