# Grilling: should the overflow guard measure again after it drops a Message?

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

The overflow guard of `LayerRenderer::cut_with_reserve` in `src/application/prompting/assembler.rs` measures the prompt once, before it drops anything. Should it measure again after each dropped Message, so that it drops no more history than the input limit needs?

## Context

[Ticket 14](./14-task-missing-tests-prompt-fitting.md) found this while it wrote the property tests of the guard (2026-11-29). The guard counts each part of the prompt in whole tokens, so each part can round up by one token. It then drops whole Messages until the dropped characters cover the excess. The rounding of the Messages it drops stays in that one measure. So the guard can drop one Message more than a fresh measure after the drop would need.

That Message leaves the history part of the prompt one turn early. It is not lost: the story memory writer covers it, like every Message that leaves. The guard runs only when the Player Input and the Guide together pass the space the history leaves for them, about 1,024 tokens.

The property test `prop_the_overflow_guard_drops_the_fewest_messages_that_fit` in `assembler_tests.rs` pins the measure as it is. A change here changes that test too.

## Options

- Keep it as it is: the cost is at most one Message of history in a prompt that is already at the input limit.
- Measure again after each dropped Message: exact, at the cost of one more prompt render for each dropped Message.
- Subtract the rounding of each dropped Message from the excess: exact, with no extra render, but the counting rule then lives in two places.

## Round 1 (2026-12-02)

- Q1 offered A (keep), B (drop one Message at a time and count the rendered prompt in tokens) and C (take the rounding of each dropped Message off the excess), with B recommended for exactness.
- The owner asked how B makes the code and its test shorter. The answer: B deletes the guard's character model of the prompt (the allowed and opening characters, `excess_chars`, `part_chars`, `chars_after_system`). It also deletes the property test's copy of it (`STORY_MEMORY_JOIN_CHARS`, `opening_block_chars`, `guard_chars_after_system`). Estimate, not measured: about 25-30 lines in `assembler.rs` and about 30 in the test.
- A first-principles pass at the owner's request withdrew exactness as a reason. The engine counts tokens as characters / 4, an estimate whose error the 256-token `SAFETY_MARGIN_TOKENS` covers. The guard's rounding error is at most 1 token for each dropped Message. For the player, A and B are the same. C keeps the second model and adds a correction, so it is dominated. The real difference is one counting rule instead of two.

## Answer (2026-12-02)

Option B, at low priority. The owner chose it for the deleted duplicate, not for exactness.

- The overflow guard of `LayerRenderer::cut_with_reserve` drops the oldest kept Messages one at a time, as one block, until the rendered prompt fits the input limit. It counts with `tokens_after_system`, the same count that sizes the story memory block a few lines later.
- The guard's character model goes, and the property test stops copying it.
- Graduated as [ticket 24](./24-task-overflow-guard-counts-tokens.md).
- Left alone: whether the history should reserve a fixed space for the Player Input and the Guide at all. The guard exists only because of that reserve. That is a larger question than this ticket, and nobody asked it.
