# Effort: turn flow and failure feedback

Goal: give the player one coherent turn lifecycle (Send → in-flight pending row and single-Job Stop → atomic Action and Narration save → early Send release across post-narration work → clean failure/Stop recovery and Rewrite seam) and separate per-turn failure notices from engine-wide Settings Role health.

## Where the work lives

- [The turn flow](../../wayfinder-maps/turn-flow/map.md), charted 2026-12-12 (`Status: open`, build-included).
- Consolidated ten one-off issues closed into it on 2026-12-12:
  - Turn lifecycle and gate: [58](../../issues/closed/58-feature-a-failed-turn-gives-the-action-back.md), [39](../../issues/closed/39-question-release-send-when-the-narration-is-saved.md), [15](../../issues/closed/15-bug-a-refused-accept-on-a-deleted-game-raises-its-counters.md).
  - Action area and client state: [18](../../issues/closed/18-bug-a-refused-request-ends-the-pending-state-of-an-accepted-send.md), [17](../../issues/closed/17-bug-dashboard-doc-omits-forget-points-priority-and-client-state.md), [11](../../issues/closed/11-bug-preview-send-loses-its-draft-game.md), [50](../../issues/closed/50-chore-no-test-that-autoplay-takes-clicks-while-checking-or-preview.md).
  - Role health and failure feedback: [57](../../issues/closed/57-bug-role-health-failures-stick-and-settings-uses-story-words.md), [02](../../issues/closed/02-narrator-role-health-after-a-stop.md), [66](../../issues/closed/66-feature-llm-messages-know-their-game.md).
- Coordinates with sibling maps without absorbing their unrelated scope: [The next state machines](../../wayfinder-maps/state-machines-next/map.md) (see [State charts and state machines](state-charts.md)), [Dashboard design](../../wayfinder-maps/dashboard-design/map.md), [Rewrite a Message](../../wayfinder-maps/rewrite/map.md), [Invariant audit](../../wayfinder-maps/invariant-audit/map.md), [Fable audit](../../wayfinder-maps/fable-audit/map.md), [Uncomplect audit](../../wayfinder-maps/uncomplect-audit/map.md) and [Simplify](../../wayfinder-maps/simplify/map.md).

## Turning points

- **2026-12-12 (investigation at `9eac382e`).** Both issue 57 and issue 58 reproduced in full at `9eac382e`, and a sweep across `work/` showed they were symptoms of one split: the checked TLA+ gate model (`verify-gate`) pinned early `save_input` and `StopLeavesIdle`, while the client action area (`sendPending`) and Role health (`newest_llm_message_of_role`) lived outside it with four different failure lifetimes.
- **2026-12-12 (owner scope decisions).** Rather than overloading [The next state machines](../../wayfinder-maps/state-machines-next/map.md) (decision-only, one ticket from closing, and excluding rows `A1`–`A7`), the owner chose a separate build-included map (`turn-flow`) covering the turn lifecycle, early Send release, action-area state and Role health. Narration streaming ([30](../../issues/pending/30-feature-stream-the-narration-to-the-screen.md)) stayed out of scope with a standing rule not to block it later: keep the in-flight pending row in memory and replaced whole when the committed Message lands.
