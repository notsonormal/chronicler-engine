//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;
use axum::body::Body;
use axum::response::Response;
use serde::Deserialize;

use crate::adapters::driving::http::AppState;
use crate::adapters::driving::http::builders::card_submission::{
    HEADSHOT_UPLOAD_FIELD, PROFILE_UPLOAD_FIELD,
};
use crate::adapters::driving::http::utils::data_files::{PickableImage, list_seed_images};
use crate::adapters::driving::http::utils::error::dialog_open_error;
use crate::adapters::driving::http::utils::fragment::rendered_response;
use crate::adapters::driving::http::utils::response::html_escape;
use crate::adapters::driving::http::view_models::SafeHtml;
use crate::application::errors::ApplicationError;
use crate::domain::model::character::CharacterSheet;
use crate::domain::model::utils::card_validation::clean_inventory;

#[derive(Debug, Default, Deserialize)]
#[serde(default)]
pub struct CardSheetForm {
    pub name: String,
    pub inventory: String,
    pub headshot_image: String,
    pub profile_image: String,
    pub description: String,
    pub personality: String,
    pub scenario: String,
    pub example_dialogue: String,
    pub secrets: String,
}

impl CardSheetForm {
    pub(crate) fn into_sheet_and_inventory(self) -> (CharacterSheet, Vec<String>) {
        let inventory = clean_inventory(&self.inventory);
        let sheet = CharacterSheet {
            name: self.name,
            description: self.description,
            personality: self.personality,
            scenario: self.scenario,
            example_dialogue: self.example_dialogue,
            secrets: self.secrets,
            profile_image: (!self.profile_image.is_empty()).then_some(self.profile_image),
            headshot_image: (!self.headshot_image.is_empty()).then_some(self.headshot_image),
        };
        (sheet, inventory)
    }
}

/// The images a portrait slot can pick: the seed images, then the uploads.
fn pickable_images(state: &AppState) -> Result<Vec<PickableImage>, ApplicationError> {
    let mut images = list_seed_images(&state.seed_dirs);
    images.extend(
        state
            .image_catalogue
            .list_upload_paths()?
            .into_iter()
            .map(|path| PickableImage {
                url: path.clone(),
                label: "Upload".to_string(),
                path,
            }),
    );
    Ok(images)
}

pub(crate) fn render_card_dialog_form<C, T: Template>(
    result: Result<C, ApplicationError>,
    state: &AppState,
    build: impl FnOnce(C, Vec<PickableImage>) -> Result<T, askama::Error>,
) -> Response<Body> {
    let built = result.and_then(|context| Ok((context, pickable_images(state)?)));
    match built {
        Ok((context, images)) => {
            rendered_response(build(context, images).and_then(|template| template.render()))
        }
        Err(err) => dialog_open_error(err),
    }
}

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

pub(crate) fn dialog_cancel_action() -> SafeHtml {
    SafeHtml::new(
        r#"<div class="form-actions">
    <button type="button" class="btn-cyan" data-close-dialog>Cancel</button>
</div>"#
            .to_string(),
    )
}

#[derive(Debug, Clone)]
pub struct CardPortraitSlotView {
    pub field_name: &'static str,
    pub upload_field_name: &'static str,
    pub label: &'static str,
    pub stored_path: String,
    pub preview_url: String,
}

impl CardPortraitSlotView {
    pub(crate) fn new(
        field_name: &'static str,
        upload_field_name: &'static str,
        label: &'static str,
        stored: Option<&str>,
    ) -> Self {
        let stored_path = stored.filter(|s| !s.is_empty()).unwrap_or("").to_string();
        let preview_url = if stored_path.is_empty() {
            String::new()
        } else {
            Self::preview_url_for(&stored_path)
        };
        Self {
            field_name,
            upload_field_name,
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

    pub(crate) fn pair(sheet: &CharacterSheet) -> [Self; 2] {
        [
            Self::new(
                "headshot_image",
                HEADSHOT_UPLOAD_FIELD,
                "Headshot",
                sheet.headshot_image.as_deref(),
            ),
            Self::new(
                "profile_image",
                PROFILE_UPLOAD_FIELD,
                "Profile picture",
                sheet.profile_image.as_deref(),
            ),
        ]
    }
}

#[derive(Template)]
#[template(
    source = r##"
<div class="field-row">
    <label for="{{ id_prefix }}-name">Name
        <input id="{{ id_prefix }}-name" type="text" name="name" value="{{ sheet.name }}" {% if !is_edit %}data-autokey-src="{{ id_prefix }}-key"{% endif %} required />
    </label>
    <label for="{{ id_prefix }}-key">Key{% if is_edit %} (read-only){% endif %}
        <input id="{{ id_prefix }}-key" type="text" name="{{ key_field_name }}" value="{{ key }}" {% if is_edit %}readonly{% else %}data-autokey{% endif %} maxlength="64" required aria-describedby="{{ id_prefix }}-key-hint" />
    </label>
</div>
<p class="form-field-hint" id="{{ id_prefix }}-key-hint">Lowercase letters, digits, underscores, starting with a letter. Cannot change after create.</p>
<label for="{{ id_prefix }}-description">Description
    <textarea id="{{ id_prefix }}-description" name="description" rows="4">{{ sheet.description }}</textarea>
</label>
<label for="{{ id_prefix }}-personality">Personality
    <textarea id="{{ id_prefix }}-personality" name="personality" rows="3">{{ sheet.personality }}</textarea>
</label>
<label for="{{ id_prefix }}-scenario">Scenario
    <textarea id="{{ id_prefix }}-scenario" name="scenario" rows="3">{{ sheet.scenario }}</textarea>
</label>
<label for="{{ id_prefix }}-example-dialogue">Example dialogue
    <textarea id="{{ id_prefix }}-example-dialogue" name="example_dialogue" rows="3">{{ sheet.example_dialogue }}</textarea>
</label>
<label for="{{ id_prefix }}-secrets">Secrets
    <textarea id="{{ id_prefix }}-secrets" name="secrets" rows="3">{{ sheet.secrets }}</textarea>
</label>
"##,
    ext = "html"
)]
pub struct CardSheetFieldsTemplate<'a> {
    pub id_prefix: &'static str,
    pub key_field_name: &'static str,
    pub is_edit: bool,
    pub key: &'a str,
    pub sheet: &'a CharacterSheet,
}

#[derive(Template)]
#[template(
    source = r##"
<p class="form-field-hint">The play portrait strip shows the headshot if set, otherwise the profile picture.</p>
{% for slot in portrait_slots %}
<section class="slot" data-slot="{{ slot.field_name }}">
    <input type="hidden" name="{{ slot.field_name }}" value="{{ slot.stored_path }}" data-slot-input />
    <input type="file" name="{{ slot.upload_field_name }}" accept="image/png,image/jpeg,image/webp" hidden data-slot-file />
    <div class="slot-head">
        <strong>{{ slot.label }}</strong>
        <div class="slot-actions">
            <button type="button" class="btn-cyan" data-slot-upload>Upload…</button>
            <button type="button" class="btn-cyan" data-slot-pick aria-expanded="false">Pick existing…</button>
            <button type="button" class="btn-danger" data-slot-clear aria-disabled="{% if slot.stored_path.is_empty() %}true{% else %}false{% endif %}">Remove</button>
        </div>
    </div>
    <div class="slot-preview" data-slot-preview>
        <img src="{{ slot.preview_url }}" alt="" data-slot-img{% if slot.stored_path.is_empty() %} hidden{% endif %} />
        <span class="slot-empty muted" data-slot-empty{% if !slot.stored_path.is_empty() %} hidden{% endif %}>No image chosen</span>
        <code class="slot-path" data-slot-path>{{ slot.stored_path }}</code>
    </div>
    <div class="slot-picker-grid" data-slot-grid hidden>
        {% if pickable_images.is_empty() %}
        <p class="muted">No images found.</p>
        {% else %}
        {% for img in pickable_images %}
        <button type="button" class="pick{% if slot.stored_path == img.path %} is-picked{% endif %}" data-slot-choose data-path="{{ img.path }}" data-src="{{ img.url }}">
            <img src="{{ img.url }}" alt="" loading="lazy" />
            <span>{{ img.label }}</span>
        </button>
        {% endfor %}
        {% endif %}
    </div>
</section>
{% endfor %}
"##,
    ext = "html"
)]
pub struct CardPortraitTabTemplate<'a> {
    pub portrait_slots: &'a [CardPortraitSlotView; 2],
    pub pickable_images: &'a [PickableImage],
}

pub(crate) fn card_sheet_fields_html(
    id_prefix: &'static str,
    key_field_name: &'static str,
    is_edit: bool,
    key: &str,
    sheet: &CharacterSheet,
) -> Result<SafeHtml, askama::Error> {
    CardSheetFieldsTemplate {
        id_prefix,
        key_field_name,
        is_edit,
        key,
        sheet,
    }
    .render()
    .map(SafeHtml::new)
}

pub(crate) fn card_portrait_tab_html(
    sheet: &CharacterSheet,
    pickable_images: &[PickableImage],
) -> Result<SafeHtml, askama::Error> {
    let portrait_slots = CardPortraitSlotView::pair(sheet);
    CardPortraitTabTemplate {
        portrait_slots: &portrait_slots,
        pickable_images,
    }
    .render()
    .map(SafeHtml::new)
}
