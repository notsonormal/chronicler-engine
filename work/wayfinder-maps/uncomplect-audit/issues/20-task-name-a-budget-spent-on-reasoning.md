# Name a token budget spent on reasoning, in words that explain

Type: task (AFK)
Status: resolved
Blocked by: 06

## Question

When a model is cut off at the token limit and only its reasoning (`<think>…`) is removed from its answer, show the spent-budget line, not "The language model gave an empty answer.". And change the spent-budget line so that it explains what happened and gives no order.

## Context

- Found in the review of [ticket 06](06-task-judge-an-empty-answer-once.md): such an answer is empty only after the markers are removed, so after ticket 06 it shows the empty-answer line. The transport gives `TokenBudgetSpent` only when the wire content is empty and the provider reports the reasoning tokens.
- **Owner decisions, 2026-12-17 (chat):**
  - This case shows the spent-budget line, a narrow exception to ticket 01's "one line for every empty answer".
  - The line explains and does not order, because the player may Retry (every shipped Connection uses `reasoning_effort: "low"`, so it is rare) or change a setting. The line changes:
    - Before: "Reasoning used the budget. Lower the reasoning effort."
    - After: "The model spent its whole token budget on reasoning and wrote no answer."
  - Scenario 38.7 of `docs/specs/failure_display.md` changes: "And that line names the model's reasoning and only a remedy the dashboard offers" becomes "And that line says the model's reasoning spent the budget and gives no instruction". Approved.
- The line lives in `GenerationFailureKind::TokenBudgetSpent` (`src/domain/model/state/generation_status.rs`); its test is `test_spent_token_budget_clamps_with_its_own_line` in `tests/http/failure_display.rs`.
- The token counts stay in the Details fold.
- Related: [issue 100](../../../issues/closed/100-feature-give-each-call-the-output-room-it-has.md) gives each call the output room it has, under a Max output tokens field on the Connection form.

- **Narrowed, owner 2026-12-18 (chat):** only the line and the Scenario 38.7 change are built. The detection of an answer cut at the limit with only inline thinking is dropped: no saved answer shows such thinking, and [ticket 21](21-task-remove-the-gemma-thinking-workarounds.md) removes the inline-thinking handling. The wider build stays on branch `uncomplect-audit/20-budget-spent-line-wide`, not merged.

## Stop and ask before

- any other line or spec change the player sees.

## Answer

Resolved on 2026-12-18, merged into main as `b75f7a83` (owner approved in chat); the full gate passed.

- The `TokenBudgetSpent` line now reads "The model spent its whole token budget on reasoning and wrote no answer." Scenario 7 of `docs/specs/failure_display.md` (38.7 in the ticket) says the line gives no instruction.
- **Breaking test:** `test_spent_token_budget_clamps_with_its_own_line` asserts the line and that it holds none of "Lower the", "Max Tokens", "Raise", "Increase", "Try "; it keeps issue 100's check that the line does not name "Max output tokens". It failed with the old line patched back.
- The inline-thinking detection was dropped (narrowed above); [ticket 21](21-task-remove-the-gemma-thinking-workarounds.md) removes the handling it would have extended.
