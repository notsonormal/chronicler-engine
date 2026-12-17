//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

pub mod personas;

pub use personas::{
    PersonaForm, copy_free_persona_form_handler, copy_free_persona_handler,
    copy_world_persona_form_handler, copy_world_persona_handler, create_free_persona_handler,
    create_world_persona_handler, delete_free_persona_handler, delete_world_persona_handler,
    edit_free_persona_form_handler, edit_world_persona_form_handler, new_free_persona_form_handler,
    new_world_persona_form_handler, update_free_persona_handler, update_world_persona_handler,
};
