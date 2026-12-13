# Harden the action-area state and the failure-line writes

Type: task (AFK)
Status: open
Blocked by: 06

## Question

Fix the known defects and test gaps of the action-area state machine, of the dashboard client state and of the failure-line write, once [Decide the turn lifecycle: atomic save, Stop and early Send](02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md) settles the transitions. No product decision is left in them: the owner decided items 6 to 8 in [Decide the product behaviour, and review the dispositions that cost work](../../../_closed/state-machines-next/issues/06-grilling-decide-the-behaviour-and-review-the-dispositions.md) (2026-12-12). Items 1 to 5 keep the "Done when" of their issue:

1. [A refused request ends the pending state of an accepted send](../../../issues/closed/18-bug-a-refused-request-ends-the-pending-state-of-an-accepted-send.md) (G1): the action-area state becomes one explicit pure reducer over `{checking, pending: count, preview}`. `sendPending` becomes the `pending` count, so a refused answer ends only the pending state of its own request. Every writer goes through the reducer, and `applyActionState` derives the attribute from its state.
2. [A preview send names the Game of the screen when the Action input was emptied](../../../issues/closed/11-bug-preview-send-loses-its-draft-game.md): a preview send keeps `data-draft-game`.
3. [A refused accept on a removed Game makes its change counters again](../../../issues/closed/15-bug-a-refused-accept-on-a-deleted-game-raises-its-counters.md): `Tx::set_game_failure` fails on 0 rows, as `set_game_config` does.
4. [No test checks that Autoplay takes clicks while the action area is Checking or Preview](../../../issues/closed/50-chore-no-test-that-autoplay-takes-clicks-while-checking-or-preview.md): a scenario and a stub-tier browser test.
5. [`dashboard.md` omits three forget points, the action-area priority and most of the client state](../../../issues/closed/17-bug-dashboard-doc-omits-forget-points-priority-and-client-state.md): the doc update. It is needed: the owner declined the `verify-screen` TLA+ model, so no diagram replaces those paragraphs.
6. **G4 and G8, the in-flight hold of a detached dialog.** Today `requestsInFlight` (`dashboard-screen.js`) holds a node whose request ended after the player pressed Escape in the edit dialog: `htmx:afterRequest` does not bubble from the detached node, so no release, no `forgetScreenStamp`, no `askNow`, and the dialog's answer handlers never run. Fix it on the XHR (hold on `beforeSend`, release on the XHR `loadend`), not on DOM bubbling. A dialog Save that fails after Escape still shows its failure in the notice bar.
7. **G11, the `"Saved"` flag.** The `"Saved"` indicator of a control clears as soon as the next save on that control starts. No timer.
8. **G15, the live-region announcements.** A Game switch resets the announcement memories, so the switch does not read out the story and the Options of the other Game in one block. The live region announces `"Ready"` when a failure line clears.

## Context

- Read each issue again in the code first: the line numbers date from 2026-11-09 to 2026-12-04, and ticket 02 may move the transitions.
- Item 3 has a failing test and a fix in `03-bugs-to-properties/` of [the ambition audit](../../../issues/assets/ambition-audit-2026-11-28/README.md).
- Item 3 changes a write that `job.rs` reaches; run `/verify-gate` if a covered function changes.
- **Verification strategy (owner, 2026-12-12).** The browser state gets no writer-count threshold, no `verify-screen` TLA+ skill and no Playwright random-sequence harness over the 14 machines. Test the browser and DOM contracts with targeted Playwright scenarios of the stub tier (`tests/browser/stub/`), one for each item: a refused second send, the preview send, Autoplay while Checking or Preview, a dialog Save that ends after Escape (released hold and late notice), `"Saved"` cleared at the next save start, and the announcements after a Game switch and after a failure line clears. If the reducer of item 1 grows complex, test it in Node as a pure function (`jsdom` is in `package.json`).
- Each item that changes what a player sees gets a spec scenario in `docs/specs/` (`browser_dashboard.md` or its sibling) before its test.
- Evidence for G1, G4, G8, G11 and G15: [the ticket 05 dispositions](../../../_closed/state-machines-next/assets/05-dispositions.md) and [its sketches](../../../_closed/state-machines-next/assets/05-sketches.md).
- Checks: `python build.py test-pattern` for each new test, `python build.py browser` for items 1, 2, 4, 6, 7 and 8, `python build.py validate-docs` and `python build.py vale` for item 5 and the spec scenarios.

Done when every item meets the "Done when" of its issue, and the answer lists the tests and the build steps that passed.

## Comments

- 2026-12-13 (coordinator, resolving [ticket 02](02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md)): the blocker moves from ticket 02 to [Build the atomic turn save, the pending row and single-Job Stop](06-task-atomic-turn-save-pending-row-and-single-job-stop.md). Ticket 02 is resolved, and this ticket builds on the action-area changes of ticket 06: the Action restore, the pending row, single-Job Stop and the empty-Send label.
