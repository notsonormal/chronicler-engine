//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use crate::domain::model::character::CharacterCard;

#[derive(Debug, Clone, Copy)]
pub struct CharacterContext<'a> {
    pub all_characters: &'a [CharacterCard],
    pub characters_present: &'a [CharacterCard],
}
