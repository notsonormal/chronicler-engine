//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

pub mod characters;

pub use characters::{
    copy_character_form_handler, copy_character_handler, create_character_handler,
    delete_character_confirm_handler, delete_character_handler, edit_character_form_handler,
    new_character_form_handler, update_character_handler, CharacterCopyForm, CharacterForm,
    DeleteCharacterForm,
};
