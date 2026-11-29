//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]
//! The history cut: the oldest Messages that leave the history, dropped whole and in blocks

use std::ops::Range;

use crate::domain::model::memory_entry::MemoryEntries;
use crate::domain::model::state::message_types::StoryRow;

/// The share of the history space that the kept history fills after a cut, in percent.
const KEPT_AFTER_CUT_PERCENT: usize = 75;

/// The Messages of one cut that left together.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct HistoryBlock {
    pub dropped: Range<usize>,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct HistoryCut {
    history_space: usize,
    kept_from: usize,
    blocks: Vec<HistoryBlock>,
}

impl HistoryCut {
    pub fn of(entry_tokens: &[usize], history_space: usize) -> Self {
        let keep_after_cut = history_space * KEPT_AFTER_CUT_PERCENT / 100;
        let mut cut = Self {
            history_space,
            kept_from: 0,
            blocks: Vec::new(),
        };
        let mut kept_tokens = 0;

        for (index, tokens) in entry_tokens.iter().enumerate() {
            kept_tokens += tokens;
            if kept_tokens <= history_space {
                continue;
            }
            let block_start = cut.kept_from;
            while kept_tokens > keep_after_cut && cut.kept_from <= index {
                kept_tokens -= entry_tokens[cut.kept_from];
                cut.kept_from += 1;
            }
            cut.blocks.push(HistoryBlock {
                dropped: block_start..cut.kept_from,
            });
        }
        cut
    }

    /// Drops the fewest oldest kept Messages whose sizes reach `excess`, as one block.
    /// `entry_sizes` and `excess` share one unit.
    pub fn drop_to_free(&mut self, entry_sizes: &[usize], excess: usize) {
        let block_start = self.kept_from;
        let mut freed = 0;
        while freed < excess && self.kept_from < entry_sizes.len() {
            freed += entry_sizes[self.kept_from];
            self.kept_from += 1;
        }
        if self.kept_from > block_start {
            self.blocks.push(HistoryBlock {
                dropped: block_start..self.kept_from,
            });
        }
    }

    pub fn kept_from(&self) -> usize {
        self.kept_from
    }

    /// The space the cut was made for, in tokens.
    pub fn history_space(&self) -> usize {
        self.history_space
    }

    /// The blocks that left, oldest first: they cover `0..kept_from` with no gap.
    pub fn blocks(&self) -> &[HistoryBlock] {
        &self.blocks
    }
}

/// The Messages of one story memory writer call, in story order. Never empty.
#[derive(Debug, Clone, Copy)]
pub struct LeavingMessages<'a>(&'a [StoryRow]);

impl<'a> LeavingMessages<'a> {
    pub fn new(rows: &'a [StoryRow]) -> Option<Self> {
        (!rows.is_empty()).then_some(Self(rows))
    }

    pub fn rows(&self) -> &'a [StoryRow] {
        self.0
    }

    pub fn oldest(&self) -> u64 {
        self.0[0].id
    }

    pub fn newest(&self) -> u64 {
        self.0[self.0.len() - 1].id
    }

    /// The writer calls of one cut, oldest first: the dropped Messages no entry covers,
    /// up to one history space, so no call passes the window. A call holds at most
    /// `call_limit` tokens and at least one Message, so the story memory moves on.
    /// `entry_tokens` are the sizes of `history` that the cut was made from.
    pub fn writer_calls(
        history: &'a [StoryRow],
        entry_tokens: &[usize],
        cut: &HistoryCut,
        memory_entries: &MemoryEntries,
        call_limit: usize,
    ) -> Vec<Self> {
        debug_assert_eq!(
            history.len(),
            entry_tokens.len(),
            "entry_tokens are the sizes of the history the cut was made from"
        );
        let dropped_count = cut.kept_from().min(history.len()).min(entry_tokens.len());
        let dropped = &history[..dropped_count];
        let first_uncovered = memory_entries.first_uncovered(dropped);
        let uncovered_tokens = &entry_tokens[first_uncovered..dropped_count];
        let within_space = Self::leading_within(uncovered_tokens, cut.history_space());
        let mut rows = &dropped[first_uncovered..first_uncovered + within_space];
        let mut tokens = &uncovered_tokens[..within_space];
        let mut calls = Vec::new();
        while let Some(call) = Self::new(&rows[..Self::leading_within(tokens, call_limit)]) {
            let taken = call.rows().len();
            rows = &rows[taken..];
            tokens = &tokens[taken..];
            calls.push(call);
        }
        calls
    }

    /// The number of leading entries whose tokens sum to at most `limit`, and at least
    /// one when `tokens` is not empty.
    fn leading_within(tokens: &[usize], limit: usize) -> usize {
        let mut sum = 0;
        tokens
            .iter()
            .position(|entry| {
                sum += entry;
                sum > limit
            })
            .map_or(tokens.len(), |past| past.max(1))
    }
}
