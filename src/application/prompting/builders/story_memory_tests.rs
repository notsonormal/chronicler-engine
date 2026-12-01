use super::story_memory::{render_story_memory_layer, MemorySpace};
use crate::application::prompting::token_budget::estimate_tokens;
use crate::domain::model::memory_entry::{MemoryEntries, MemoryEntry};
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::test_support::fixtures::default_story_row;

const LIST_SPACE_TOKENS: usize = 2_000;
const OPENING_SPACE_TOKENS: usize = 300;

fn opening_history(text: &str) -> Vec<StoryRow> {
    vec![StoryRow {
        text: text.to_string(),
        ..default_story_row(MessageType::Narration)
    }]
}

fn numbered_scenes(count: u64) -> MemoryEntries {
    MemoryEntries::new(
        (0..count)
            .map(|number| MemoryEntry {
                from: number * 10,
                to: number * 10 + 9,
                time: "Day 1, evening".to_string(),
                place: "The Rusty Anchor".to_string(),
                took_part: vec!["Mara".to_string(), "Orin".to_string()],
                others: Vec::new(),
                what_happened: format!(
                    "Scene {number}: the party argued about the road and settled on the north pass at last."
                ),
            })
            .collect(),
    )
}

fn scenes_shown(block: &str, count: u64) -> Vec<u64> {
    (0..count)
        .filter(|number| block.contains(&format!("Scene {number}:")))
        .collect()
}

#[test]
fn test_a_list_over_its_space_drops_the_oldest_entries() {
    let history = opening_history("Entry 0 of the story, told at length so it spends tokens.");

    let block = render_story_memory_layer(
        &history,
        &numbered_scenes(300),
        MemorySpace::of(LIST_SPACE_TOKENS),
    );

    let shown = scenes_shown(&block, 300);
    let first_shown = *shown.first().expect("the newest entries fit");
    assert!(
        0 < first_shown,
        "the oldest entry left the prompt: {first_shown}"
    );
    assert_eq!(
        shown,
        (first_shown..300).collect::<Vec<_>>(),
        "the entries that stay are the newest ones, in order"
    );
    assert!(
        estimate_tokens(&block) <= LIST_SPACE_TOKENS,
        "the block fits its space"
    );
}

#[test]
fn test_an_opening_larger_than_the_space_of_the_block_stays_whole() {
    let opening = "The opening tale runs on and on. ".repeat(100);
    let history = opening_history(&opening);

    let block = render_story_memory_layer(
        &history,
        &numbered_scenes(300),
        MemorySpace::of(OPENING_SPACE_TOKENS),
    );

    assert!(
        block.contains(opening.trim()),
        "the opening shows whole: {block}"
    );
    assert!(
        !block.contains("<MemoryEntries>"),
        "no entry fits beside it: {block}"
    );
    assert!(
        OPENING_SPACE_TOKENS < estimate_tokens(&block),
        "the block passes the space it was given: {} of {OPENING_SPACE_TOKENS}",
        estimate_tokens(&block)
    );
}
