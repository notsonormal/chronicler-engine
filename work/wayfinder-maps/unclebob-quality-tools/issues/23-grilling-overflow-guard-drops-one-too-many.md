# Grilling: should the overflow guard measure again after it drops a Message?

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

The overflow guard of `LayerRenderer::cut_with_reserve` in `src/application/prompting/assembler.rs` measures the prompt once, before it drops anything. Should it measure again after each dropped Message, so that it drops no more history than the input limit needs?

## Context

[Ticket 14](./14-task-missing-tests-prompt-fitting.md) found this while it wrote the property tests of the guard (2026-11-29). The guard counts each part of the prompt in whole tokens, so each part can round up by one token. It then drops whole Messages until the dropped characters cover the excess. The rounding of the Messages it drops stays in that one measure. So the guard can drop one Message more than a fresh measure after the drop would need. The player then loses one more Message from the history than the window forces.

The property test `prop_the_overflow_guard_drops_the_fewest_messages_that_fit` in `assembler_tests.rs` pins the measure as it is. A change here changes that test too.

## Options

- Keep it as it is: the cost is at most one Message of history in a prompt that is already at the input limit.
- Measure again after each dropped Message: exact, at the cost of one more prompt render for each dropped Message.
- Subtract the rounding of each dropped Message from the excess: exact, with no extra render, but the counting rule then lives in two places.
