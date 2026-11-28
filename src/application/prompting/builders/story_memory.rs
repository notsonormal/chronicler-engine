//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]
//! The story memory layer: the `<StoryMemory>` block of the opening and the memory entries, and the space it gets

use std::num::NonZeroUsize;

use crate::application::prompting::builders::sections::{render_memory_entry, LAYER_SEPARATOR};
use crate::application::prompting::token_budget::CHARS_PER_TOKEN;
use crate::domain::model::memory_entry::MemoryEntries;
use crate::domain::model::state::message_types::StoryRow;

const STORY_MEMORY_OPEN: &str = "<StoryMemory>\n";
const STORY_MEMORY_CLOSE: &str = "</StoryMemory>\n";
const OPENING_OPEN: &str = "<Opening>\n";
const OPENING_CLOSE: &str = "\n</Opening>\n";
const MEMORY_ENTRIES_OPEN: &str = "<MemoryEntries>\n";
const MEMORY_ENTRIES_CLOSE: &str = "\n</MemoryEntries>\n";
const MEMORY_ENTRIES_HEAD: &str = "Past scenes, oldest first. Each entry records what happened then. \
    A state that an entry describes (a place, a mood, an object, a plan) may have changed since.";

/// The tokens that a history cut keeps for the `<StoryMemory>` block.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum MemorySpace {
    /// No block renders.
    NoBlock,
    /// The block renders, in at most these tokens.
    Block(NonZeroUsize),
}

impl MemorySpace {
    /// Zero tokens is no block.
    pub fn of(tokens: usize) -> Self {
        NonZeroUsize::new(tokens).map_or(Self::NoBlock, Self::Block)
    }

    pub fn tokens(self) -> usize {
        match self {
            Self::NoBlock => 0,
            Self::Block(tokens) => tokens.get(),
        }
    }

    /// The space shrunk to at most `tokens`.
    pub fn at_most(self, tokens: usize) -> Self {
        Self::of(self.tokens().min(tokens))
    }
}

/// The opening is the first Message of the story, word for word. The entries that fit
/// `space` follow, oldest first: the oldest entries leave the prompt first and stay
/// stored. An opening larger than the space stays whole, with no entries.
pub(crate) fn render_story_memory_layer(
    history: &[StoryRow],
    memory_entries: &MemoryEntries,
    space: MemorySpace,
) -> String {
    let MemorySpace::Block(space) = space else {
        return String::new();
    };
    let opening = opening_text(history);
    let rendered: Vec<String> = memory_entries
        .entries()
        .iter()
        .map(render_memory_entry)
        .collect();
    (0..=rendered.len())
        .map(|dropped| story_memory_block(&opening, &rendered[dropped..]))
        .find(|block| layer_tokens(block) <= space.get())
        .unwrap_or_else(|| story_memory_block(&opening, &[]))
}

/// The `<StoryMemory>` block with the opening alone: the smallest block that renders.
pub(crate) fn opening_block(history: &[StoryRow]) -> String {
    story_memory_block(&opening_text(history), &[])
}

fn opening_text(history: &[StoryRow]) -> String {
    history
        .first()
        .map(|first| format!("{OPENING_OPEN}{}{OPENING_CLOSE}", first.text.trim()))
        .unwrap_or_default()
}

fn story_memory_block(opening: &str, rendered_entries: &[String]) -> String {
    if opening.is_empty() && rendered_entries.is_empty() {
        return String::new();
    }
    let mut block = format!("{STORY_MEMORY_OPEN}{opening}");
    if !rendered_entries.is_empty() {
        if !opening.is_empty() {
            block.push('\n');
        }
        block.push_str(&format!(
            "{MEMORY_ENTRIES_OPEN}{MEMORY_ENTRIES_HEAD}{LAYER_SEPARATOR}{}{MEMORY_ENTRIES_CLOSE}",
            rendered_entries.join(LAYER_SEPARATOR)
        ));
    }
    block.push_str(STORY_MEMORY_CLOSE);
    block
}

fn layer_tokens(layer: &str) -> usize {
    (layer.chars().count() + LAYER_SEPARATOR.len()).div_ceil(CHARS_PER_TOKEN)
}
