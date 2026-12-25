# The typed Action moves to another Game

Source: the check of the whole dashboard on Go `main` at `1d6c58c` (2026-12-25). Rust and Go share the script.

## The defect

- **Known:** type an Action in one Game and do not send it. Switch to another Game, or start a new one. The text stands in the Action input of the other Game, so Enter sends it there.
- **Known:** the same happens to an Action that the dashboard gave back after a failed Narration. "I order a coffee.", refused in a Game of The PK Girl, stood in the input of a new Game of Redmist Estate.
- **Known:** the give-back itself is kept per Game (`unsavedActions` in `assets/dashboard-action-area.js`). The text in the input is not. No spec scenario covers it.

Evidence: `~/.local/share/chronicler-evidence/issues/121/`.

## Proposed fix

The page keeps the unsent text per Game. When the screen shows another Game, the input shows the text of that Game, or is empty.

## Done when

- A scenario in `docs/specs/browser_dashboard.md` says that an unsent Action stays with its Game through a switch, a new Game and the switch back, and a browser test covers it.
