# Open the edit dialog at its top

Type: build (AFK)
Status: claimed
Blocked by: —

## Question

Open each form in `#edit-dialog` scrolled to its top, so its title shows.

## Context

Found by the visual check of the integration branch at `0bb2f439` (2026-12-17, `/chronicler-ui-investigator`, shots in the git-ignored `tmp/ui-review-cpe/`). Every gate step and every review had passed.

- **Known.** The first dialog after a page load opens at the top. Each later one that is taller than the screen opens 56 px down, so its title and its key line are hidden: the Character, Persona and Edit World dialogs all do it (`scrollTop` read after each open). A call of `showModal()` alone gave `scrollTop` 56 with the focus on the first tab button.
- **Inferred.** The browser's own focus step of `showModal()` scrolls the dialog. `focusInto` (`assets/dashboard-dialog.js`) then moves the focus to the first field, and the scroll stays. The cause of the first open's 0 is not known.
- **Known.** The code is `main`'s (scenario 16.46 of [browser_dashboard.md](../../../../docs/specs/browser_dashboard.md)), but the tall editors of this map are the forms that show it. Every form opens through the one `htmx:afterSwap` handler, so one fix covers them all.

## Wiring

In the `htmx:afterSwap` handler of `assets/dashboard-dialog.js`, after the dialog opens and the focus lands, the dialog scrolls to its top. The focus moves without a scroll.

## Tests

A browser check opens two tall card editors one after the other and finds the second at its top. Add it to an existing test of the editors, not a new one.

## Done when

1. A second tall dialog opens with its title visible.
2. `python build.py` passes.
