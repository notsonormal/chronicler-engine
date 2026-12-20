//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use crate::domain::model::character::CharacterCard;
use crate::domain::model::rewrite::{ChatLine, DraftOf};

#[derive(Debug, Clone, Copy)]
pub struct CharacterContext<'a> {
    pub all_characters: &'a [CharacterCard],
    pub characters_present: &'a [CharacterCard],
}

#[derive(Debug, Clone, Copy)]
pub struct RewriteBlock<'a> {
    pub of: DraftOf,
    pub current_text: &'a str,
    pub chat: &'a [ChatLine<'a>],
}

#[derive(Debug, Clone, Copy)]
pub struct OptionsBlock<'a> {
    pub direction: Option<&'a str>,
    pub option_count: u32,
}

#[derive(Debug, Clone, Copy)]
pub struct ObjectiveCheckBlock<'a> {
    pub question: &'a str,
}
