# Task: let the overflow guard count the prompt in tokens, one dropped Message at a time

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

The overflow guard of `LayerRenderer::cut_with_reserve` in `src/application/prompting/assembler.rs` keeps its own character model of the prompt. Replace it with a loop. The loop drops the oldest kept Message and counts the rendered prompt in tokens again, until the prompt fits the input limit.

## Context

Decided in [ticket 23](./23-grilling-overflow-guard-drops-one-too-many.md) (2026-12-02). As of `bc981689`:

- The guard's character model: in `cut_with_reserve`, `allowed_chars`, the `opening_chars` match, `guard_chars` and `entry_chars`, and the functions `excess_chars`, `part_chars` and `chars_after_system`.
- `HistoryCut::drop_to_free` in `src/domain/model/history_cut.rs` drops Messages until their sizes cover an excess, as one `HistoryBlock`. The guard is its only caller.
- After the guard, `cut_with_reserve` already renders the prompt and counts it with `tokens_after_system` to size the story memory block (`room_tokens`).
- With a `MemorySpace::Block` reserve, the guard keeps room for the opening block (the `<StoryMemory>` block with the opening alone, `opening_block` in `builders/story_memory.rs`). The token loop must count that block too.
- The property test `prop_the_overflow_guard_drops_the_fewest_messages_that_fit` in `assembler_tests.rs` copies the character model through `STORY_MEMORY_JOIN_CHARS`, `opening_block_chars` and `guard_chars_after_system`.

## Done when

- The guard drops whole Messages, oldest first, as one block, until `tokens_after_system` of the rendered prompt (with the opening block when the reserve is a block) fits `input_limit - system_tokens`. No character measure of the prompt is left in `assembler.rs`.
- `drop_to_free` is replaced by a `HistoryCut` method that takes the fit check as a closure (for example `drop_while`). `history_cut_tests.rs` tests it: it stops at the first cut that fits, it records one block, and it records no block when the cut already fits.
- `assembler_tests.rs` no longer copies the guard's counting. Its property checks that the prompt fits the input limit, counted with `prompt_tokens`.
- The kill test from ticket 23: time `assemble` on the property test's largest case (900 Messages, an Input of 27,000 characters). If it takes more than about 10 ms, stop and report, because then the cost argument for this change fails.
- `python build.py mutants start` (changed functions) leaves no survivor in the changed functions, or an accepted entry with its reason.
- `python build.py --no-browser` passes.

## Round 1 (2026-12-02)

- The first build (implementer session `d9b21592-…`) stopped at the kill test. Dropping one Message at a time rendered the prompt about 840 times on the largest case: `reserve_cut` took 1.55–1.74 s in a debug build, against 5.9–9.5 ms for the old guard at `bc981689`. `assemble` alone stayed under 3 ms. The property test timed out under nextest.
- The same build reported that on that case the old guard kept 9 Messages where 58 fit: its excess carried one token of rounding for every part of the prompt. The case is artificial (899 Messages of 12 characters); with Narrations of hundreds of tokens the error is under one Message (inferred, not measured).
- The owner judged that an over- or undershoot of a few Messages does not matter, and chose to finish the change with a binary search over the drop count (about 10 renders), for the one counting rule. `opening_block` in `builders/story_memory.rs` loses its last caller and goes too.

## Answer (2026-12-02)

Built in the worktree `overflow-guard-tokens` (implementer session `d9b21592-…`), against `bc981689`; 5 files, +181 −152.

- `HistoryCut::drop_until_fits(fits: impl FnMut(usize) -> bool)` replaces `drop_to_free`. It tries the cut as it is first (one render in the common case), then halves over the candidate `kept_from` values for the fewest oldest Messages that fit, as one block. It never tries the cut with no Message kept: its truncation marker can outweigh one short Message, so the count is monotone only while a Message stays. `HistoryCut` keeps the Message count itself.
- The guard counts the rendered prompt with `tokens_after_system`, with the opening-only `<StoryMemory>` block when the reserve is a block. The character model (`CHARS_PER_TOKEN` use, `excess_chars`, `part_chars`, `chars_after_system`) and `opening_block` are gone. `render_prompt` takes a `kept_from` instead of a `&HistoryCut`.
- Tests: `history_cut_tests.rs` covers the smallest fitting cut, one block, no block and one `fits` call when the cut already fits, no call when every Message is already dropped, and at most 10 calls for 1,000 Messages. `assembler_tests.rs` has two properties (32 cases each): equal-length Messages, where the prompt fits and one Message fewer dropped would not; and mixed lengths, where the prompt fits.
- Kill test (debug build, largest case): `reserve_cut` 30–49 ms, median about 31 ms (old guard 6–9 ms, linear loop 1.6 s); 0.7–1.0 ms when the guard drops nothing. No release figure: `build.py test-pattern` refuses `--release`.
- Mutants: run `20261202-225945-changed` (48 mutants, 1 survivor: a repeat `fits` call on the start cut, now caught by a test); recheck `20261202-233417-changed` on `history_cut.rs`, 0 survivors.
- Reviews: standards (`3784ac11-…`) and spec (`b04e3d2b-…`); every finding applied except the length of the log2 sentence. Full gate green: `logs/build_20261202_235944_3936000.log` in the worktree (browser tier included).
