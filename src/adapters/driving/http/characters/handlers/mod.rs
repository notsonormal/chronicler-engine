//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

pub mod characters;

pub use characters::{
    create_character_handler, delete_character_confirm_handler, delete_character_handler,
    edit_character_form_handler, new_character_form_handler, update_character_handler,
    CharacterForm, DeleteCharacterForm,
};
