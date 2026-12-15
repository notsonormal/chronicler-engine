# A prompt that still overflows asks for a 1-token answer

Source: the sweep of implicit state machines, 2026-11-08 ([catalogue](../../_closed/state-machines-next/assets/catalogue.md), row C4)

## The defect

`LayerRenderer::render_cut_prompt` (`src/application/prompting/assembler.rs:188`) cuts the history to the token space. Then its overflow guard checks the characters against the input limit. On an overflow, it calls `HistoryCut::drop_to_free` one time, which can drop every Message of the history.

If the parts outside the history still overflow, the prompt stays over the limit. An example is a very long Input. Then `TokenBudget::response_tokens` (`src/application/prompting/token_budget.rs:67`) computes `max_context - (system + tokens_after_system + margin)` with `saturating_sub`. That gives 0, and `.max(1)` makes it 1. The call goes out with an overflowing prompt and `max_tokens = 1`.

`response_tokens` returns `EngineError::ContextOverflow` only when the system prompt alone does not fit (`token_budget.rs:76`).

## Impact (inferred)

The provider most likely refuses the call with its own context-length error, or it answers with one token. In both cases the player gets a narrator failure that does not name the cause, not the `ContextOverflow` line.

## Done when

- A prompt that does not fit after the guard fails with `ContextOverflow` (or a new failure kind that names the cause) before the model call.
- A test with a fixed part larger than the input limit gets that failure, and the LLM fake gets no call.
- The tests of [`probe_06_overflow_guard.rs`](../assets/agent-text-audit-2026-12-04/probe_06_overflow_guard.rs) pass as a module of `tests/http/`.
- The test of [`token_budget_one_token_over.rs`](../assets/agent-text-audit-2026-12-04/token_budget_one_token_over.rs) passes in `token_budget_tests.rs`. It covers a prompt one token over the input limit that still leaves room for a shorter answer. A fix that fails only when no answer room is left misses this case.

## Comments

- 2026-11-29 (ambition audit, D1, D1b and D2): tests that fail today, in `04-invariants/checks.patch` and `checks2.patch` of [the ambition audit](../assets/ambition-audit-2026-11-28/README.md). The patches were written at `d0c84fc1`, so `plan_cut` in them is now `reserve_cut`.
  - D1, the prompt passes its input limit: one Message of 3,380 characters, a window of 2,048 and a `max_tokens` of 707 give 1,086 tokens against a limit of 1,085 (`test_audit_d1_one_long_opening_passes_the_input_limit_by_one`).
  - D1b, the prompt and the answer pass the window: a Player Input of 6,960 characters at a window of 2,048 gives 1,964 + 1 against 1,792 (`test_audit_d1b_a_long_player_input_passes_the_window`). At the default window, the Input must be about 120,000 characters long.
  - D2, the clamp `.max(1)` (`token_budget.rs:85`) passes the window by one token when the prompt fills the free room exactly. Kani found it, and random search did not. It is in [invariant-audit ticket 04](../../wayfinder-maps/invariant-audit/issues/04-task-size-limits-of-agent-calls.md) as llm-10.
  - The owner decided on 2026-11-29 that the engine refuses a typed Player Input above about 16,000 characters (ticket 04, Comments). That limit closes the long-Input path at the default window. It does not close this issue, because a small window still overflows.
- 2026-12-15 (owner decision): closed. Merged into [invariant-audit ticket 04](../../wayfinder-maps/invariant-audit/issues/04-task-size-limits-of-agent-calls.md), which holds the defect, the refreshed names (`reserve_cut`, `cut_with_reserve`, `token_budget.rs:60-90`) and the Done-when. The audit of 2026-12-15 found the defect still real, but the code lines of this issue out of date.
