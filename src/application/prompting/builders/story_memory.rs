//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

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
    /// No `<StoryMemory>` block renders, not even the opening.
    NoBlock,
    /// The block renders, in at most these tokens.
    Block(NonZeroUsize),
}

impl MemorySpace {
    pub fn of(tokens: usize) -> Self {
        NonZeroUsize::new(tokens).map_or(Self::NoBlock, Self::Block)
    }

    pub fn tokens(self) -> usize {
        match self {
            Self::NoBlock => 0,
            Self::Block(tokens) => tokens.get(),
        }
    }

    pub fn at_most(self, tokens: usize) -> Self {
        Self::of(self.tokens().min(tokens))
    }
}

/// The opening is the first Message of the story, word for word. The entries that fit
/// `space` alongside the post-cut `<LoadedLore>` block follow, oldest first: the oldest
/// entries leave the prompt first and stay stored. An opening larger than the space stays
/// whole, with no entries.
#[cfg(test)]
pub(crate) fn render_story_memory_and_post_cut(
    history: &[StoryRow],
    memory_entries: &MemoryEntries,
    space: MemorySpace,
    post_cut_for: impl Fn(usize) -> String,
) -> (String, String) {
    let (story_memory, post_cut, _) =
        render_story_memory_fit(history, memory_entries, space, |dropped| {
            (post_cut_for(dropped), 0)
        });
    (story_memory, post_cut)
}

pub(crate) fn render_story_memory_fit(
    history: &[StoryRow],
    memory_entries: &MemoryEntries,
    space: MemorySpace,
    post_cut_for: impl Fn(usize) -> (String, usize),
) -> (String, String, usize) {
    let MemorySpace::Block(space) = space else {
        return (String::new(), String::new(), memory_entries.entries().len());
    };
    let opening = opening_text(history);
    let rendered: Vec<String> = memory_entries
        .entries()
        .iter()
        .map(render_memory_entry)
        .collect();
    (0..=rendered.len())
        .map(|dropped| {
            let (post_cut, extra_tokens) = post_cut_for(dropped);
            (
                story_memory_block(&opening, &rendered[dropped..]),
                post_cut,
                extra_tokens,
                dropped,
            )
        })
        .find(|(story_memory, post_cut, extra_tokens, _)| {
            combined_layer_tokens(story_memory, post_cut) + extra_tokens <= space.get()
        })
        .map(|(story_memory, post_cut, _, dropped)| (story_memory, post_cut, dropped))
        .unwrap_or_else(|| {
            (
                story_memory_block(&opening, &[]),
                post_cut_for(rendered.len()).0,
                rendered.len(),
            )
        })
}

#[cfg(test)]
pub(crate) fn render_story_memory_layer(
    history: &[StoryRow],
    memory_entries: &MemoryEntries,
    space: MemorySpace,
) -> String {
    render_story_memory_and_post_cut(history, memory_entries, space, |_| String::new()).0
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

fn combined_layer_tokens(first: &str, second: &str) -> usize {
    let mut chars = 0usize;
    for layer in [first, second] {
        if !layer.is_empty() {
            chars += LAYER_SEPARATOR.len() + layer.chars().count();
        }
    }
    chars.div_ceil(CHARS_PER_TOKEN)
}
