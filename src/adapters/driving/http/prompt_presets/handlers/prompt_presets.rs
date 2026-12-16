//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use std::str::FromStr;

use askama::Template;
use axum::body::Body;
use axum::{Form, extract::State, response::Html, response::IntoResponse, response::Response};

use crate::domain::model::game::{Game, PresetSelection};
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::settings::{AppSettings, NarratorMode, ResponseLength};
use crate::domain::model::utils::settings_defaults;
use crate::error::EngineError;
use crate::application::prompt_preset_service::{PresetEdit, PromptPresetService};
use crate::adapters::driving::http::AppState;
use crate::adapters::driving::http::builders::presets::{preset_edit_form_html, preset_view_form_html};
use crate::adapters::driving::http::utils::answer_words::item_named;
use crate::application::errors::{ApplicationError, MissingRecord};
use crate::adapters::driving::http::utils::error::{answer_for_error, invalid_answer, not_found_answer};
use crate::adapters::driving::http::utils::fragment::render_response;
use crate::adapters::driving::http::utils::handler_helpers::generate_storage_id;
use crate::adapters::driving::http::utils::response::ok;

use crate::adapters::driving::http::prompt_presets::templates::prompt_presets::{
    PresetAddFormTemplate, PromptPresetsTemplate,
};

fn presets_template(
    app_state: &AppState,
    settings: &AppSettings,
    active_game_presets: Option<PresetSelection>,
) -> PromptPresetsTemplate {
    let system_presets = app_state
        .prompt_preset_service
        .list_presets(PresetType::System)
        .unwrap_or_default();
    let quantifier_presets = app_state
        .prompt_preset_service
        .list_presets(PresetType::Quantifier)
        .unwrap_or_default();
    let impersonate_presets = app_state
        .prompt_preset_service
        .list_presets(PresetType::Impersonate)
        .unwrap_or_default();
    let options_presets = app_state
        .prompt_preset_service
        .list_presets(PresetType::Options)
        .unwrap_or_default();

    PromptPresetsTemplate {
        system_presets,
        quantifier_presets,
        impersonate_presets,
        options_presets,
        settings: settings.clone(),
        active_game_presets,
    }
}

macro_rules! require_preset {
    ($storage:expr, $id:expr) => {
        match $storage.get_preset($id) {
            Ok(Some(p)) => p,
            Ok(None) => return not_found_answer(MissingRecord::Preset(None)),
            Err(e) => return answer_for_error(e.into(), None),
        }
    };
}

macro_rules! require_preset_or_invalid {
    ($storage:expr, $id:expr) => {
        match $storage.get_preset($id) {
            Ok(Some(p)) => p,
            Ok(None) => {
                return answer_for_error(
                    ApplicationError::not_found(MissingRecord::Preset(None)),
                    None,
                );
            }
            Err(e) => return answer_for_error(e.into(), None),
        }
    };
}

pub async fn view_preset_form_handler(
    State(app_state): State<AppState>,
    axum::extract::Path(id): axum::extract::Path<String>,
) -> Response<Body> {
    let preset = require_preset!(app_state.prompt_preset_service, &id);

    Html(preset_view_form_html(&preset)).into_response()
}

#[derive(Debug, serde::Deserialize)]
pub struct NewPresetQuery {
    #[serde(rename = "type")]
    pub preset_type: String,
}

pub async fn new_preset_form_handler(
    axum::extract::Query(query): axum::extract::Query<NewPresetQuery>,
) -> Response<Body> {
    match PresetType::try_from(query.preset_type.as_str()) {
        Ok(preset_type) => render_response(&PresetAddFormTemplate::for_type(preset_type)),
        Err(_) => invalid_answer("Invalid preset type"),
    }
}

pub fn render_prompt_presets_panel(
    app_state: &AppState,
    active_game: Option<&Result<Option<Game>, ApplicationError>>,
) -> Result<String, String> {
    let settings = app_state.settings().map_err(|e| e.to_string())?;
    let active_game_presets = match active_game {
        None => None,
        Some(Ok(game)) => game.as_ref().map(|g| g.settings.presets.clone()),
        Some(Err(error)) => return Err(error.to_string()),
    };
    presets_template(app_state, &settings, active_game_presets)
        .render()
        .map_err(|e| EngineError::Template(e.to_string()).to_string())
}

/// Independent booleans instead of `Vec`: `serde_urlencoded` fails to deserialize a single checked checkbox into a `Vec`.
#[derive(Debug, Default, serde::Deserialize)]
pub struct PresetForm {
    pub name: String,
    pub role: Option<String>,
    pub instructions: Option<String>,
    pub writing_style: Option<String>,
    pub output_format: Option<String>,
    pub preset_type: String,
    #[serde(default)]
    pub allowed_mode_novel: bool,
    #[serde(default)]
    pub allowed_mode_if: bool,
    #[serde(default)]
    pub response_length: Option<String>,
}

fn form_allowed_modes(novel: bool, if_mode: bool) -> Vec<NarratorMode> {
    let mut modes = Vec::new();
    if novel {
        modes.push(NarratorMode::Novel);
    }
    if if_mode {
        modes.push(NarratorMode::InteractiveFiction);
    }
    modes
}

impl PresetForm {
    fn parse_response_length(&self) -> Result<Option<ResponseLength>, String> {
        match self.response_length.as_deref() {
            None | Some("") => Ok(None),
            Some(raw) => ResponseLength::from_str(raw).map(Some),
        }
    }

    fn into_preset(
        self,
        id: String,
        preset_type: PresetType,
        allowed_modes: Vec<NarratorMode>,
        response_length: Option<ResponseLength>,
    ) -> PromptPreset {
        PromptPreset {
            id,
            name: self.name,
            role: self.role,
            instructions: self.instructions,
            writing_style: self.writing_style,
            output_format: self.output_format,
            allowed_modes,
            is_default: false,
            preset_type,
            parameters: Default::default(),
            option_count: None,
            response_length,
        }
    }
}

pub async fn save_preset_handler(
    State(app_state): State<AppState>,
    Form(form): Form<PresetForm>,
) -> Response<Body> {
    let preset_type = match PresetType::try_from(form.preset_type.as_str()).ok() {
        Some(pt) => pt,
        None => return invalid_answer("Invalid preset type"),
    };
    let response_length = match form.parse_response_length() {
        Ok(length) => length,
        Err(_) => return invalid_answer("Invalid response length"),
    };

    // Create forms omit mode checkboxes, so both-false means "not offered" rather than empty.
    let allowed_modes = if form.allowed_mode_novel || form.allowed_mode_if {
        form_allowed_modes(form.allowed_mode_novel, form.allowed_mode_if)
    } else {
        settings_defaults::default_allowed_modes()
    };

    let preset = form.into_preset(
        generate_storage_id("preset"),
        preset_type,
        allowed_modes,
        response_length,
    );

    if let Err(e) = app_state.prompt_preset_service.save_preset(&preset) {
        return answer_for_error(e, item_named(&preset.name));
    }

    ok("")
}

pub async fn edit_preset_form_handler(
    State(app_state): State<AppState>,
    axum::extract::Path(id): axum::extract::Path<String>,
) -> Response<Body> {
    let preset = require_preset!(app_state.prompt_preset_service, &id);
    if let Err(e) = PromptPresetService::ensure_editable(&preset) {
        return answer_for_error(e, None);
    }
    Html(preset_edit_form_html(&preset, preset.preset_type.as_str())).into_response()
}

pub async fn update_preset_handler(
    State(app_state): State<AppState>,
    axum::extract::Path(id): axum::extract::Path<String>,
    Form(form): Form<PresetForm>,
) -> Response<Body> {
    let name = item_named(&form.name);
    let response_length = match form.parse_response_length() {
        Ok(length) => length,
        Err(_) => {
            return answer_for_error(ApplicationError::invalid("Invalid response length"), name);
        }
    };
    // Both-false preserves stored modes because urlencoded forms cannot distinguish "all unchecked" from "omitted".
    let allowed_modes = (form.allowed_mode_novel || form.allowed_mode_if)
        .then(|| form_allowed_modes(form.allowed_mode_novel, form.allowed_mode_if));
    let edit = PresetEdit {
        name: form.name,
        role: form.role,
        instructions: form.instructions,
        writing_style: form.writing_style,
        output_format: form.output_format,
        allowed_modes,
        response_length,
    };

    match app_state.prompt_preset_service.edit_preset(&id, edit) {
        Ok(_) => ok(""),
        Err(e) => answer_for_error(e, name),
    }
}

pub async fn delete_preset_handler(
    State(app_state): State<AppState>,
    axum::extract::Path(id): axum::extract::Path<String>,
) -> Response<Body> {
    if let Err(e) = app_state.prompt_preset_service.delete_preset(&id) {
        let name = app_state
            .prompt_preset_service
            .get_preset(&id)
            .ok()
            .flatten()
            .and_then(|preset| item_named(&preset.name));
        return answer_for_error(e, name);
    }

    ok("")
}

pub async fn duplicate_preset_handler(
    State(app_state): State<AppState>,
    axum::extract::Path(id): axum::extract::Path<String>,
) -> Response<Body> {
    let preset = require_preset_or_invalid!(app_state.prompt_preset_service, &id);

    let name = item_named(&preset.name);
    let mut copy = preset.clone();
    copy.id = generate_storage_id("preset");
    copy.name = match app_state.prompt_preset_service.next_copy_name(&preset) {
        Ok(copy_name) => copy_name,
        Err(e) => return answer_for_error(e, name),
    };
    copy.is_default = false;

    if let Err(e) = app_state.prompt_preset_service.save_preset(&copy) {
        return answer_for_error(e, name);
    }

    ok("")
}

#[derive(Debug, Default, serde::Deserialize)]
pub struct ModeDefaultQuery {
    pub mode: Option<String>,
}

pub async fn set_mode_default_handler(
    State(app_state): State<AppState>,
    axum::extract::Path(id): axum::extract::Path<String>,
    axum::extract::Query(query): axum::extract::Query<ModeDefaultQuery>,
) -> Response<Body> {
    let preset = require_preset_or_invalid!(app_state.prompt_preset_service, &id);
    let name = item_named(&preset.name);

    let preset_type = preset.preset_type;
    let mode = NarratorMode::parse_or_default(query.mode.as_deref().unwrap_or("novel"));
    if !preset.allows(mode) {
        return answer_for_error(
            ApplicationError::invalid(format!("Preset not allowed for {} mode", mode.as_str())),
            name,
        );
    }

    let outcome = app_state.settings_service.update_settings(|settings| {
        settings.set_mode_default(preset_type, mode, id.clone());
        Ok(settings.clone())
    });

    match outcome {
        Ok(_) => ok(""),
        Err(e) => answer_for_error(e.into(), name),
    }
}
