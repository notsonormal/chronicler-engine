# Work stream: turn flow and failure feedback

Goal: give the player one coherent turn lifecycle (Send, in-flight pending row, single-Job Stop, atomic Action and Narration save, early Send release across post-narration work, failure/Stop recovery, and Rewrite seam) and separate per-turn failure notices from engine-wide Settings Role health.

## Where the work lives

- Open map: [The turn flow](../../wayfinder-maps/turn-flow/map.md) (build-included; charted 2026-12-12).
- Consolidated ten one-off issues closed into it on 2026-12-12:
  - Turn lifecycle and gate: [58](../../issues/closed/58-feature-a-failed-turn-gives-the-action-back.md), [39](../../issues/closed/39-question-release-send-when-the-narration-is-saved.md), [15](../../issues/closed/15-bug-a-refused-accept-on-a-deleted-game-raises-its-counters.md).
  - Action area and client state: [18](../../issues/closed/18-bug-a-refused-request-ends-the-pending-state-of-an-accepted-send.md), [17](../../issues/closed/17-bug-dashboard-doc-omits-forget-points-priority-and-client-state.md), [11](../../issues/closed/11-bug-preview-send-loses-its-draft-game.md), [50](../../issues/closed/50-chore-no-test-that-autoplay-takes-clicks-while-checking-or-preview.md).
  - Role health and failure feedback: [57](../../issues/closed/57-bug-role-health-failures-stick-and-settings-uses-story-words.md), [02](../../issues/closed/02-narrator-role-health-after-a-stop.md), [66](../../issues/closed/66-feature-llm-messages-know-their-game.md).
- Follow-on issue: [87](../../issues/pending/87-feature-action-input-history-with-arrow-keys.md) (Up/Down arrow input history).
- Sibling boundaries (do not absorb their unrelated scope): [The next state machines](../../_closed/state-machines-next/map.md) (see [State charts and state machines](state-charts.md)), [Dashboard design](../../wayfinder-maps/dashboard-design/map.md), [Rewrite a Message](../../wayfinder-maps/rewrite/map.md), [Invariant audit](../../wayfinder-maps/invariant-audit/map.md), [Fable audit](../../wayfinder-maps/fable-audit/map.md), [Uncomplect audit](../../wayfinder-maps/uncomplect-audit/map.md), and [Simplify](../../_closed/simplify/map.md).

## Key context

- **Streaming seam (owner, 2026-12-12):** narration streaming ([30](../../issues/pending/30-feature-stream-the-narration-to-the-screen.md)) stays out of scope, with the standing constraint to keep the in-flight pending row in memory and replace it whole when the committed Message lands so streaming can plug in later.
- **2026-12-14 (all remaining build tickets merged on `turn-flow/integration`):** tickets 04 (`59c30777`), 05+07 (`f5169149`), 08 (`4879d8ae`), 09 (`0d038a66`), and 10 (`ff761dc6`, bumped to migration 44 when reconciled with `main@53d43a33` at `d73b9b63`) were built, slice-reviewed, gated, and merged onto `turn-flow/integration`, followed by final review fixes (`b27d30e4`) and comment cleanup (`135322ef`). All 10 tickets of [The turn flow](../../wayfinder-maps/turn-flow/map.md) are resolved on `turn-flow/integration`.
