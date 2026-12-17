//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;

use crate::adapters::driving::http::{
    builders::forms::{card_portrait_tab_html, card_sheet_fields_html, dialog_form_actions},
    utils::data_files::PickableImage,
    view_models::SafeHtml,
};
use crate::application::persona_catalogue::PersonaFormContext;
use crate::domain::model::character::PersonaCard;

#[derive(Template)]
#[template(
    source = r##"
<div class="editor-form-container world-form-container" data-dialog-form>
    <h2 id="edit-dialog-title">{% if is_edit %}Edit {{ title_name }}{% else if let Some(world) = world_name %}New World Persona in {{ world }}{% else %}New Free Persona{% endif %}</h2>
    <p class="editor-dialog-sub muted">{% if is_edit %}Key: <code>{{ key }}</code> · {% endif %}{% if let Some(world) = world_name %}World: {{ world }}{% else %}Free Persona (no World){% endif %}</p>

    <form hx-post="{{ form_action }}" hx-swap="none" enctype="multipart/form-data" novalidate data-card-editor-form>
        <div class="editor-tabs" role="tablist" aria-label="Persona sections">
            <button type="button" class="editor-subtab" id="persona-tab-btn-card" role="tab" aria-selected="true" aria-controls="persona-tab-card" data-dialog-tab="card">Card</button>
            <button type="button" class="editor-subtab" id="persona-tab-btn-inventory" role="tab" aria-selected="false" aria-controls="persona-tab-inventory" data-dialog-tab="inventory">Inventory</button>
            <button type="button" class="editor-subtab" id="persona-tab-btn-portrait" role="tab" aria-selected="false" aria-controls="persona-tab-portrait" data-dialog-tab="portrait">Portrait</button>
        </div>

        <div class="editor-tabpanel" id="persona-tab-card" role="tabpanel" aria-labelledby="persona-tab-btn-card" data-dialog-tabpanel="card">
            {{ sheet_fields }}
        </div>

        <div class="editor-tabpanel" id="persona-tab-inventory" role="tabpanel" aria-labelledby="persona-tab-btn-inventory" data-dialog-tabpanel="inventory" hidden>
            <label for="persona-inventory">Inventory (one item per line)
                <textarea id="persona-inventory" name="inventory" rows="5">{{ inventory_text }}</textarea>
            </label>
            <p class="form-field-hint">Blank lines are dropped when saved.</p>
        </div>

        <div class="editor-tabpanel" id="persona-tab-portrait" role="tabpanel" aria-labelledby="persona-tab-btn-portrait" data-dialog-tabpanel="portrait" hidden>
            {{ portrait_tab }}
        </div>

        <div class="inline-error-slot" data-error-slot="persona-form" hidden></div>
        {{ form_actions }}
    </form>
</div>
"##,
    ext = "html"
)]
pub struct PersonaFormTemplate {
    pub is_edit: bool,
    pub title_name: String,
    pub world_name: Option<String>,
    pub form_action: String,
    pub key: String,
    pub sheet_fields: SafeHtml,
    pub inventory_text: String,
    pub portrait_tab: SafeHtml,
    pub form_actions: SafeHtml,
}

impl PersonaFormTemplate {
    pub fn from_context(
        ctx: PersonaFormContext,
        pickable_images: Vec<PickableImage>,
    ) -> Result<Self, askama::Error> {
        let is_edit = ctx.persona.is_some();
        let default_card = PersonaCard::default();
        let card = ctx.persona.as_ref().unwrap_or(&default_card);
        let (world_key, world_name) = match ctx.world {
            Some(world) => (Some(world.key), Some(world.name)),
            None => (None, None),
        };
        let submit_label = match (is_edit, world_key.is_some()) {
            (true, _) => "Save",
            (false, true) => "Create World Persona",
            (false, false) => "Create Free Persona",
        };
        let form_actions = dialog_form_actions("btn-primary", submit_label);
        let form_action = match (&world_key, &ctx.persona) {
            (Some(wk), Some(p)) => format!("/worlds/{wk}/personas/{}", p.key),
            (Some(wk), None) => format!("/worlds/{wk}/personas"),
            (None, Some(p)) => format!("/personas/{}", p.key),
            (None, None) => "/personas".to_string(),
        };
        let sheet_fields =
            card_sheet_fields_html("persona", "key", is_edit, &card.key, &card.sheet)?;
        let portrait_tab = card_portrait_tab_html(&card.sheet, &pickable_images)?;

        Ok(Self {
            is_edit,
            title_name: card.sheet.name.clone(),
            world_name,
            form_action,
            key: card.key.clone(),
            sheet_fields,
            inventory_text: card.inventory.join("\n"),
            portrait_tab,
            form_actions,
        })
    }
}
