//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use crate::domain::model::character::CharacterCard;
use crate::domain::model::rewrite::{ChatLine, DraftOf};

#[derive(Debug, Clone, Copy)]
pub struct CharacterContext<'a> {
    pub all_characters: &'a [CharacterCard],
    pub characters_present: &'a [CharacterCard],
}

/// The closing block of a Draft prompt. It takes the place of the Player Input and the
/// Guide of the Message.
#[derive(Debug, Clone, Copy)]
pub struct RewriteBlock<'a> {
    pub of: DraftOf,
    /// The text of the active Swipe of the Message.
    pub current_text: &'a str,
    pub chat: &'a [ChatLine<'a>],
}

/// The closing request of an Options prompt. It takes the place of the Player Input and
/// the Guide of a Narration prompt.
#[derive(Debug, Clone, Copy)]
pub struct OptionsBlock<'a> {
    pub direction: Option<&'a str>,
    pub option_count: u32,
}
