//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use crate::adapters::driving::http::utils::response::html_escape;
use crate::adapters::driving::http::view_models::SafeHtml;

pub(crate) fn textarea_field(
    id: &str,
    label: &str,
    name: &str,
    value: Option<&str>,
    rows: usize,
) -> String {
    let value = value.unwrap_or("");
    format!(
        r#"<div class="form-group">
    <label for="{id}">{label}</label>
    <textarea id="{id}" name="{name}" rows="{rows}">{value}</textarea>
</div>"#,
        id = html_escape(id),
        label = html_escape(label),
        name = html_escape(name),
        rows = rows,
        value = html_escape(value),
    )
}

pub(crate) fn textarea_field_readonly(label: &str, value: Option<&str>, rows: usize) -> String {
    let value = value.unwrap_or("");
    format!(
        r#"<div class="form-group">
    <label>{label}</label>
    <textarea rows="{rows}" disabled>{value}</textarea>
</div>"#,
        label = html_escape(label),
        rows = rows,
        value = html_escape(value),
    )
}

pub(crate) fn input_field_readonly(label: &str, value: &str) -> String {
    format!(
        r#"<div class="form-group">
    <label>{label}</label>
    <input type="text" value="{value}" readonly />
</div>"#,
        label = html_escape(label),
        value = html_escape(value),
    )
}

pub(crate) fn dialog_form_actions(submit_class: &str, submit_label: &str) -> SafeHtml {
    SafeHtml::new(format!(
        r#"<div class="form-actions">
    <button type="submit" class="{submit_class}">{submit_label}</button>
    <button type="button" class="btn-cyan" data-close-dialog>Cancel</button>
</div>"#,
        submit_class = html_escape(submit_class),
        submit_label = html_escape(submit_label),
    ))
}

#[derive(Debug, Clone)]
pub struct CardPortraitSlotView {
    pub field_name: &'static str,
    pub label: &'static str,
    pub stored_path: String,
    pub preview_url: String,
}

impl CardPortraitSlotView {
    pub(crate) fn new(field_name: &'static str, label: &'static str, stored: Option<&str>) -> Self {
        let stored_path = stored.filter(|s| !s.is_empty()).unwrap_or("").to_string();
        let preview_url = if stored_path.is_empty() {
            String::new()
        } else {
            Self::preview_url_for(&stored_path)
        };
        Self {
            field_name,
            label,
            stored_path,
            preview_url,
        }
    }

    pub(crate) fn preview_url_for(path: &str) -> String {
        if path.starts_with('/') || path.starts_with("http://") || path.starts_with("https://") {
            path.to_string()
        } else {
            format!("/{path}")
        }
    }
}
