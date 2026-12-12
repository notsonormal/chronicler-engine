# Harden the action-area state and the failure-line writes

Type: task (AFK)
Status: open
Blocked by: 02

## Question

Fix the known defects and test gaps of the action-area state machine and of the failure-line write, once [Decide the turn lifecycle: atomic save, Stop and early Send](02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md) settles the transitions. No product decision is left in them. Each item keeps the "Done when" of its issue:

1. [A refused request ends the pending state of an accepted send](../../../issues/closed/18-bug-a-refused-request-ends-the-pending-state-of-an-accepted-send.md): `sendPending` becomes a count, so a refused answer ends only the pending state of its own request.
2. [A preview send names the Game of the screen when the Action input was emptied](../../../issues/closed/11-bug-preview-send-loses-its-draft-game.md): a preview send keeps `data-draft-game`.
3. [A refused accept on a removed Game makes its change counters again](../../../issues/closed/15-bug-a-refused-accept-on-a-deleted-game-raises-its-counters.md): `Tx::set_game_failure` fails on 0 rows, as `set_game_config` does.
4. [No test checks that Autoplay takes clicks while the action area is Checking or Preview](../../../issues/closed/50-chore-no-test-that-autoplay-takes-clicks-while-checking-or-preview.md): a scenario and a stub-tier browser test.
5. [`dashboard.md` omits three forget points, the action-area priority and most of the client state](../../../issues/closed/17-bug-dashboard-doc-omits-forget-points-priority-and-client-state.md): the doc update. Skip it if [Decide the product behaviour, and review the dispositions that cost work](../../state-machines-next/issues/06-grilling-decide-the-behaviour-and-review-the-dispositions.md) accepts a `verify-screen` TLA+ model whose diagrams replace those paragraphs.

## Context

- Read each issue again in the code first: the line numbers date from 2026-11-09 to 2026-12-04, and ticket 02 may move the transitions.
- Item 3 has a failing test and a fix in `03-bugs-to-properties/` of [the ambition audit](../../../issues/assets/ambition-audit-2026-11-28/README.md).
- Item 3 changes a write that `job.rs` reaches; run `/verify-gate` if a covered function changes.
- Checks: `python build.py test-pattern` for each new test, `python build.py browser` for items 1, 2 and 4, `python build.py validate-docs` and `python build.py vale` for item 5.

Done when every item meets the "Done when" of its issue, and the answer lists the tests and the build steps that passed.
