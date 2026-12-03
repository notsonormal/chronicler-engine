use proptest::prelude::*;

use super::history_cut::{HistoryBlock, HistoryCut, LeavingMessages};
use super::memory_entry::{MemoryEntries, MemoryEntry};
use super::state::message_types::{MessageType, StoryRow};
use crate::test_support::fixtures::default_story_row;

fn kept_tokens(tokens: &[usize], cut: &HistoryCut) -> usize {
    tokens[cut.kept_from()..].iter().sum()
}

fn assert_blocks_cover_the_dropped_front(cut: &HistoryCut) {
    let mut next = 0;
    for block in cut.blocks() {
        assert_eq!(block.dropped.start, next, "the blocks leave no gap");
        assert!(
            block.dropped.end > block.dropped.start,
            "a block is not empty"
        );
        next = block.dropped.end;
    }
    assert_eq!(
        next,
        cut.kept_from(),
        "the blocks end where the history starts"
    );
}

#[test]
fn test_leaving_messages_refuse_an_empty_slice() {
    assert!(LeavingMessages::new(&[]).is_none());
}

#[test]
fn test_a_history_that_fits_drops_nothing() {
    let cut = HistoryCut::of(&[10, 10, 10], 100);

    assert_eq!(cut.kept_from(), 0);
    assert!(cut.blocks().is_empty());
}

#[test]
fn test_a_history_equal_to_the_space_drops_nothing() {
    let cut = HistoryCut::of(&[40, 30, 30], 100);

    assert_eq!(cut.kept_from(), 0);
    assert!(cut.blocks().is_empty());
}

#[test]
fn test_the_first_pass_of_the_space_drops_to_three_quarters() {
    let tokens = [20; 6];

    let cut = HistoryCut::of(&tokens, 100);

    assert_eq!(
        cut.kept_from(),
        3,
        "six messages of 20 pass 100, and 60 fit in 75"
    );
    assert_eq!(kept_tokens(&tokens, &cut), 60);
    assert_eq!(cut.blocks(), &[HistoryBlock { dropped: 0..3 }]);
}

#[test]
fn test_one_more_message_after_a_cut_keeps_the_same_start() {
    let mut tokens = vec![20; 6];
    let before = HistoryCut::of(&tokens, 100);

    tokens.push(20);
    let after = HistoryCut::of(&tokens, 100);

    assert_eq!(after.kept_from(), before.kept_from());
    assert_eq!(after.blocks(), before.blocks());
}

#[test]
fn test_the_start_moves_again_when_the_space_is_passed_again() {
    let tokens = [20; 9];

    let cut = HistoryCut::of(&tokens, 100);

    assert_eq!(
        cut.blocks().len(),
        2,
        "120 passes the space, then 60 grows to 120 again"
    );
    assert_eq!(kept_tokens(&tokens, &cut), 60);
    assert_blocks_cover_the_dropped_front(&cut);
}

#[test]
fn test_the_same_input_gives_the_same_cut() {
    let tokens = [7, 31, 12, 55, 3, 40, 22, 18, 9, 60];

    assert_eq!(HistoryCut::of(&tokens, 120), HistoryCut::of(&tokens, 120));
}

#[test]
fn test_one_message_larger_than_the_space_drops_all() {
    let cut = HistoryCut::of(&[500], 100);

    assert_eq!(cut.kept_from(), 1);
    assert_blocks_cover_the_dropped_front(&cut);
}

#[test]
fn test_a_large_message_drops_the_ones_before_it_too() {
    let cut = HistoryCut::of(&[10, 10, 500, 10], 100);

    assert_eq!(
        cut.kept_from(),
        3,
        "the large Message goes, the one after it stays"
    );
    assert_blocks_cover_the_dropped_front(&cut);
}

#[test]
fn test_a_space_of_zero_drops_all() {
    let cut = HistoryCut::of(&[5, 5, 5], 0);

    assert_eq!(cut.kept_from(), 3);
    assert_blocks_cover_the_dropped_front(&cut);
}

#[test]
fn test_an_empty_history_drops_nothing() {
    let cut = HistoryCut::of(&[], 0);

    assert_eq!(cut.kept_from(), 0);
    assert!(cut.blocks().is_empty());
}

proptest! {
    #[test]
    fn prop_each_cut_keeps_the_most_messages_within_three_quarters_of_the_space(
        tokens in prop::collection::vec(1usize..=5, 0..40),
        history_space in 4usize..=40,
    ) {
        let three_quarters = history_space * 3 / 4;
        for length in 1..=tokens.len() {
            let before = HistoryCut::of(&tokens[..length - 1], history_space);
            let cut = HistoryCut::of(&tokens[..length], history_space);
            let kept = kept_tokens(&tokens[..length], &cut);
            prop_assert!(kept <= history_space, "the kept Messages fit the space");
            if cut.blocks().len() == before.blocks().len() {
                continue;
            }
            prop_assert!(kept <= three_quarters, "a cut keeps at most three quarters: {} of {}", kept, history_space);
            let newest_dropped = tokens[cut.kept_from() - 1];
            prop_assert!(
                three_quarters < kept + newest_dropped,
                "keeping the newest dropped Message would pass three quarters: {} + {} of {}",
                kept,
                newest_dropped,
                history_space
            );
        }
    }
}

#[test]
fn test_drop_until_fits_finds_the_smallest_fitting_drop() {
    for fitting_from in 0..=8 {
        let mut cut = HistoryCut::of(&[10; 8], 1000);

        cut.drop_until_fits(|kept_from| kept_from >= fitting_from);

        assert_eq!(cut.kept_from(), fitting_from);
    }
}

#[test]
fn test_drop_until_fits_searches_from_the_earlier_cut() {
    let mut cut = HistoryCut::of(&[20; 6], 100);
    assert_eq!(cut.kept_from(), 3);
    let mut offered = Vec::new();

    cut.drop_until_fits(|kept_from| {
        offered.push(kept_from);
        kept_from >= 4
    });

    assert_eq!(cut.kept_from(), 4);
    assert_eq!(offered.first(), Some(&3), "the cut as it is comes first");
    assert_eq!(
        offered.iter().filter(|&&kept_from| kept_from == 3).count(),
        1
    );
    assert!(offered.iter().all(|&kept_from| (3..6).contains(&kept_from)));
}

#[test]
fn test_drop_until_fits_records_one_block_after_an_earlier_cut() {
    let mut cut = HistoryCut::of(&[20; 6], 100);

    cut.drop_until_fits(|kept_from| kept_from >= 5);

    assert_eq!(cut.blocks().last(), Some(&HistoryBlock { dropped: 3..5 }));
    assert_blocks_cover_the_dropped_front(&cut);
}

#[test]
fn test_drop_until_fits_of_a_cut_that_fits_checks_once_and_records_no_block() {
    let mut cut = HistoryCut::of(&[10; 6], 1000);
    let mut checks = 0;

    cut.drop_until_fits(|_| {
        checks += 1;
        true
    });

    assert_eq!(cut.kept_from(), 0);
    assert!(cut.blocks().is_empty());
    assert_eq!(checks, 1);
}

#[test]
fn test_drop_until_fits_of_a_cut_that_never_fits_drops_all_without_offering_the_empty_cut() {
    let mut cut = HistoryCut::of(&[10; 3], 1000);
    let mut offered = Vec::new();

    cut.drop_until_fits(|kept_from| {
        offered.push(kept_from);
        false
    });

    assert_eq!(cut.kept_from(), 3);
    assert!(
        !offered.contains(&3),
        "the cut with no Message kept is not offered"
    );
    assert_eq!(cut.blocks(), &[HistoryBlock { dropped: 0..3 }]);
}

#[test]
fn test_drop_until_fits_of_a_cut_that_dropped_every_message_checks_nothing() {
    let mut cut = HistoryCut::of(&[20; 1], 10);
    assert_eq!(cut.kept_from(), 1);
    let blocks_before = cut.blocks().to_vec();

    cut.drop_until_fits(|_| panic!("the cut with no Message kept is not offered"));

    assert_eq!(cut.blocks(), blocks_before);
}

#[test]
fn test_drop_until_fits_halves_the_candidates() {
    let mut cut = HistoryCut::of(&[1; 1000], 100_000);
    let mut calls = 0;

    cut.drop_until_fits(|kept_from| {
        calls += 1;
        kept_from >= 700
    });

    assert_eq!(cut.kept_from(), 700);
    assert!(
        calls <= 11,
        "about log2(1000) calls, not one for each Message: {calls}"
    );
}

fn story(count: u64) -> Vec<StoryRow> {
    (1..=count)
        .map(|id| StoryRow {
            id,
            ..default_story_row(MessageType::Narration)
        })
        .collect()
}

fn covering_up_to(to: u64) -> MemoryEntries {
    MemoryEntries::new(vec![MemoryEntry {
        from: 1,
        to,
        time: "Evening".to_string(),
        place: "The gate".to_string(),
        took_part: vec!["Mara".to_string()],
        others: Vec::new(),
        what_happened: "Something happened.".to_string(),
    }])
}

fn calls_of(
    tokens: &[usize],
    space: usize,
    memory_entries: &MemoryEntries,
    call_limit: usize,
) -> Vec<Vec<u64>> {
    let history = story(tokens.len() as u64);
    let cut = HistoryCut::of(tokens, space);
    LeavingMessages::writer_calls(&history, tokens, &cut, memory_entries, call_limit)
        .iter()
        .map(|call| call.rows().iter().map(|row| row.id).collect())
        .collect()
}

#[test]
fn test_the_writer_takes_the_oldest_dropped_messages_that_fit_one_space() {
    assert_eq!(
        HistoryCut::of(&[40; 10], 100).kept_from(),
        8,
        "eight Messages leave"
    );

    assert_eq!(
        calls_of(&[40; 10], 100, &MemoryEntries::default(), 1000),
        vec![vec![1, 2]]
    );
}

#[test]
fn test_the_writer_takes_messages_that_fill_one_space_exactly() {
    assert_eq!(HistoryCut::of(&[50, 50, 50], 100).kept_from(), 2);

    assert_eq!(
        calls_of(&[50, 50, 50], 100, &MemoryEntries::default(), 1000),
        vec![vec![1, 2]]
    );
}

#[test]
fn test_the_writer_calls_end_at_the_kept_history() {
    assert_eq!(
        calls_of(&[40; 10], 100, &covering_up_to(7), 1000),
        vec![vec![8]]
    );
}

#[test]
fn test_dropped_messages_that_the_entries_cover_make_no_call() {
    assert!(calls_of(&[40; 10], 100, &covering_up_to(8), 1000).is_empty());
}

#[test]
fn test_the_writer_takes_one_message_larger_than_the_space() {
    assert_eq!(HistoryCut::of(&[150, 10], 100).kept_from(), 1);

    assert_eq!(
        calls_of(&[150, 10], 100, &MemoryEntries::default(), 1000),
        vec![vec![1]]
    );
}

#[test]
fn test_messages_that_fit_one_call_are_one_call() {
    assert_eq!(
        calls_of(&[10; 8], 30, &MemoryEntries::default(), 100),
        vec![vec![1, 2, 3]],
        "the space of 30 holds three of the six dropped Messages"
    );
}

#[test]
fn test_messages_over_the_bound_split_into_calls_that_each_fit_it() {
    assert_eq!(HistoryCut::of(&[10; 12], 60).kept_from(), 6);

    let calls = calls_of(&[10; 12], 60, &MemoryEntries::default(), 25);

    assert_eq!(calls, vec![vec![1, 2], vec![3, 4], vec![5, 6]]);
}

#[test]
fn test_the_calls_cover_their_messages_with_no_gap_and_no_overlap() {
    let tokens = [7, 30, 5, 5, 40, 1, 1, 1, 9, 200];
    assert_eq!(HistoryCut::of(&tokens, 100).kept_from(), 10);

    let calls = calls_of(&tokens, 100, &covering_up_to(1), 35);

    assert!(
        calls.iter().all(|call| !call.is_empty()),
        "a call is not empty"
    );
    assert_eq!(
        calls.concat(),
        (2..=9).collect::<Vec<u64>>(),
        "the calls take the uncovered Messages within one space, in order"
    );
}

#[test]
fn test_one_message_over_the_bound_is_a_call_alone() {
    let tokens = [5, 50, 5, 200];
    assert_eq!(HistoryCut::of(&tokens, 100).kept_from(), 4);

    let calls = calls_of(&tokens, 100, &MemoryEntries::default(), 20);

    assert_eq!(calls, vec![vec![1], vec![2], vec![3]]);
}

#[test]
fn test_calls_after_the_cover_mark_split_only_the_uncovered_messages() {
    assert_eq!(
        calls_of(&[10; 12], 60, &covering_up_to(3), 20),
        vec![vec![4, 5], vec![6]]
    );
}

#[test]
fn test_a_cut_that_drops_nothing_makes_no_call() {
    assert!(calls_of(&[10; 4], 100, &MemoryEntries::default(), 100).is_empty());
}
