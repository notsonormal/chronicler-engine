//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

mod prompt_presets;

pub use self::prompt_presets::{
    render_prompt_presets_panel, set_mode_default_handler, delete_preset_handler,
    duplicate_preset_handler, edit_preset_form_handler, new_preset_form_handler,
    save_preset_handler, update_preset_handler, view_preset_form_handler, ModeDefaultQuery,
    NewPresetQuery, PresetForm,
};

#[cfg(test)]
mod prompt_presets_tests;
