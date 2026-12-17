use super::sections::LAYER_SEPARATOR;
use super::story_memory::{render_story_memory_and_post_cut, render_story_memory_layer, MemorySpace};
use crate::application::prompting::token_budget::{estimate_tokens, CHARS_PER_TOKEN};
use crate::domain::model::memory_entry::{MemoryEntries, MemoryEntry};
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::test_support::fixtures::default_story_row;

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

fn one_entry(what_happened: &str) -> MemoryEntries {
    MemoryEntries::new(vec![MemoryEntry {
        from: 1,
        to: 2,
        time: "Day 1, evening".to_string(),
        place: "The Rusty Anchor".to_string(),
        took_part: vec!["Mara".to_string()],
        others: Vec::new(),
        what_happened: what_happened.to_string(),
    }])
}

#[test]
fn test_an_entry_shows_while_its_block_costs_at_most_the_space() {
    let history = opening_history("The story opens at the inn.");
    let block_with = |what_happened: &str| {
        render_story_memory_layer(
            &history,
            &one_entry(what_happened),
            MemorySpace::of(OPENING_SPACE_TOKENS),
        )
    };
    let base_chars = block_with("x").chars().count();
    // The block costs its chars and the separator after it, in whole tokens.
    let block_chars_at_space = OPENING_SPACE_TOKENS * CHARS_PER_TOKEN - LAYER_SEPARATOR.len();

    let at_space = block_with(&"x".repeat(1 + block_chars_at_space - base_chars));
    let over_space = block_with(&"x".repeat(2 + block_chars_at_space - base_chars));

    assert_eq!(at_space.chars().count(), block_chars_at_space);
    assert!(
        at_space.contains("<MemoryEntries>"),
        "a block of exactly the space keeps its entry: {at_space}"
    );
    assert!(
        !over_space.contains("<MemoryEntries>"),
        "one char over the space drops the entry: {over_space}"
    );
}

#[test]
fn test_story_memory_and_post_cut_budget_jointly_inside_memory_space() {
    let history = opening_history("The story opens at the inn.");
    let entries = MemoryEntries::new(vec![
        MemoryEntry {
            from: 1,
            to: 2,
            time: "Day 1".to_string(),
            place: "Gate".to_string(),
            took_part: vec!["Mara".to_string()],
            others: Vec::new(),
            what_happened: "Met Katryn at the gate.".to_string(),
        },
        MemoryEntry {
            from: 3,
            to: 4,
            time: "Day 2".to_string(),
            place: "Inn".to_string(),
            took_part: vec!["Mara".to_string()],
            others: Vec::new(),
            what_happened: "Spoke at the inn.".to_string(),
        },
    ]);
    let unlocked_card = "<LoadedLore>\nStill active from earlier in the story:\n--- Katryn ---\nDescription: Keyed card unlocked only when the older memory entry stays.\n</LoadedLore>\n";
    let post_cut_for = |dropped: usize| {
        if dropped == 0 {
            unlocked_card.to_string()
        } else {
            String::new()
        }
    };

    let (both_mem, both_lore) =
        render_story_memory_and_post_cut(&history, &entries, MemorySpace::of(500), post_cut_for);
    assert!(both_mem.contains("Met Katryn"));
    assert_eq!(both_lore, unlocked_card);

    let (fit_mem_only, _) =
        render_story_memory_and_post_cut(&history, &entries, MemorySpace::of(500), |_| {
            String::new()
        });
    // Give enough space for both memory entries without Katryn's card, but too small with it.
    let tight_space = estimate_tokens(&fit_mem_only) + 2;
    let (trimmed_mem, trimmed_lore) = render_story_memory_and_post_cut(
        &history,
        &entries,
        MemorySpace::of(tight_space),
        post_cut_for,
    );
    assert!(!trimmed_mem.contains("Met Katryn"));
    assert!(trimmed_mem.contains("Spoke at the inn."));
    assert!(trimmed_lore.is_empty());
}
