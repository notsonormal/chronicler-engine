# No test checks that Autoplay takes clicks while the action area is Checking or Preview

Source: the agent-text audit, 2026-12-04 ([results](../assets/agent-text-audit-2026-12-04/RESULTS.md)).

## The gap

Two specs state one rule:

- `docs/specs/browser_dashboard.md`, rules list: "Autoplay takes clicks while the state of the action area is Checking or Preview, because the Game is idle then. A run can start while the preview stays open."
- `docs/specs/browser_autoplay.md`, rules list: "The start button takes clicks while the action area is Checking or shows a preview, because the Game is idle then."

No scenario holds the rule, and no test checks it. Scenarios 16.62 and 16.66 put the action area into Checking and Preview (`tests/browser/stub/action_controls.rs`), but they read only Send, the Action input and the state of the area. They do not read `#autoplay-btn`.

So a change that locks Autoplay together with Send while a text check runs passes the gate.

## Done when

- A scenario in `docs/specs/browser_autoplay.md` (or in `browser_dashboard.md`) states the rule in Given, When and Then form.
- A stub-tier browser test with that scenario's tag holds the check request, as 16.62 does, and finds that `#autoplay-btn` takes clicks while the area is Checking.
- The same test, or a second one, opens the preview, as 16.66 does, starts a run, and finds that the run starts while the preview stays open.

## Comments

- 2026-12-12, closed: consolidated into [the turn-flow map](../../wayfinder-maps/turn-flow/map.md), ticket [Harden the action-area state and the failure-line writes](../../wayfinder-maps/turn-flow/issues/04-task-harden-action-area-state-and-failure-writes.md). The question and the "Done when" above carry over there.
