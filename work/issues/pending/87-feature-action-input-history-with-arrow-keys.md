# Action input history with the arrow keys

Source: decision 11 of [Decide the turn lifecycle: atomic save, Stop and early Send](../../wayfinder-maps/turn-flow/issues/02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md) (owner, 2026-12-13). The owner kept it out of the turn-flow map as a standalone feature.

## Problem

A player who wants to send an earlier Action again, or a small change of it, must type it again. `#command-input` has no history: Up and Down do nothing there, except inside the slash menu (`assets/dashboard-slash-menu.js`, which moves its selection with the arrow keys).

## Goal

Up and Down in `#command-input` walk the Actions that the player sent in the current Game, like a shell history.

- **Per Game.** Each Game has its own history. A Game switch shows the history of the new Game.
- **Only when `#slash-menu` is closed.** While the slash menu is open, the arrow keys keep moving its selection.
- **The unsent draft is kept.** Up from a box with unsent text keeps that text; Down past the newest entry brings it back.
- **Independent of the turn-flow restore.** After a failure or a Stop, [Build the atomic turn save, the pending row and single-Job Stop](../../wayfinder-maps/turn-flow/issues/06-task-atomic-turn-save-pending-row-and-single-job-stop.md) puts the unsent Action back into `#command-input` (`lastSubmittedAction`). The history neither replaces nor drives that restore.

## To decide before it is ready

- Where the history lives: the browser (for example `localStorage`, keyed by Game) or the server (the Inputs of the story log). Inferred: the Inputs of the story log already hold every typed Action of a Game, but a failed or stopped Action is not stored there after the turn-flow map's atomic save.
- Whether `/impersonate` and other slash commands enter the history, and whether an Impersonate Input written by the model does.
- How many entries it keeps, and whether a multi-line Action moves the caret line by line before Up or Down walks the history.

## Done when

The behaviour has a scenario in `docs/specs/` (`browser_dashboard.md` or `browser_slash_menu.md`), a stub-tier browser test in `tests/browser/stub/`, and `docs/diataxis/reference/frontend/dashboard.md` describes it.
