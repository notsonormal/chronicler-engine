//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use std::ops::Range;

use crate::domain::model::memory_entry::MemoryEntries;
use crate::domain::model::state::message_types::StoryRow;

const KEPT_AFTER_CUT_PERCENT: usize = 75;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct HistoryBlock {
    pub dropped: Range<usize>,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct HistoryCut {
    history_space: usize,
    message_count: usize,
    kept_from: usize,
    blocks: Vec<HistoryBlock>,
}

impl HistoryCut {
    pub fn of(entry_tokens: &[usize], history_space: usize) -> Self {
        let keep_after_cut = history_space * KEPT_AFTER_CUT_PERCENT / 100;
        let mut cut = Self {
            history_space,
            message_count: entry_tokens.len(),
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

    /// Only calls `fits` on non-empty cuts (`kept_from < message_count`), and requires `fits`
    /// to be monotonic once it returns `true`.
    pub fn drop_until_fits(&mut self, mut fits: impl FnMut(usize) -> bool) {
        let block_start = self.kept_from;
        if block_start >= self.message_count || fits(block_start) {
            return;
        }
        let mut not_fitting_below = block_start + 1;
        let mut fitting_from = self.message_count;
        while not_fitting_below < fitting_from {
            let candidate = not_fitting_below + (fitting_from - not_fitting_below) / 2;
            if fits(candidate) {
                fitting_from = candidate;
            } else {
                not_fitting_below = candidate + 1;
            }
        }
        self.kept_from = fitting_from;
        self.blocks.push(HistoryBlock {
            dropped: block_start..fitting_from,
        });
    }

    pub fn clamp_kept_from(&mut self, max_kept_from: usize) {
        if self.kept_from <= max_kept_from {
            return;
        }
        self.kept_from = max_kept_from;
        self.blocks.retain_mut(|block| {
            if block.dropped.start >= max_kept_from {
                false
            } else {
                block.dropped.end = block.dropped.end.min(max_kept_from);
                true
            }
        });
    }

    pub fn kept_from(&self) -> usize {
        self.kept_from
    }

    pub fn history_space(&self) -> usize {
        self.history_space
    }

    /// The blocks that left, oldest first: they cover `0..kept_from` with no gap.
    pub fn blocks(&self) -> &[HistoryBlock] {
        &self.blocks
    }

    pub(crate) fn items_before<T: Clone>(
        items: &[T],
        first_kept: Option<u64>,
        is_before: impl Fn(&T, u64) -> bool,
    ) -> Vec<T> {
        match first_kept {
            Some(cut) => items
                .iter()
                .filter(|item| is_before(item, cut))
                .cloned()
                .collect(),
            None => items.to_vec(),
        }
    }
}

/// Non-empty, in story order.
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

    /// Caps total dropped Messages at `cut.history_space()`, and takes at least one Message
    /// per call past `call_limit` so story memory always advances.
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
