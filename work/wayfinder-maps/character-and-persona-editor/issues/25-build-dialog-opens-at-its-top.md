# Open the edit dialog at its top

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Open each form in `#edit-dialog` scrolled to its top, so its title shows.

## Context

Found by the visual check of the integration branch at `0bb2f439` (2026-12-17, `/chronicler-ui-investigator`, shots in the git-ignored `tmp/ui-review-cpe/`). Every gate step and every review had passed.

- **Known.** In the review, a dialog opened after another one closed while scrolled kept that scroll, about 56 px, so its title and its key line were hidden. The Character, Persona and Edit World dialogs all did it.
- **Known: the cause (found while building).** A closed `<dialog>` keeps its scroll position, and nothing reset it on the next open. Then the focus moves to the first field. When that field is out of view, the browser scrolls back to it and hides the fault. When the field is still in view, under the sticky tab bar, nothing scrolls. So the fault shows only after a small scroll: in a probe at 1280 × 800, a close at 106 px reopened at 79 px, and at 1280 × 720 a close at 178 px reopened at 0. The review's first guess, the focus step of `showModal()`, was wrong.
- **Known.** The code is `main`'s (scenario 16.46 of [browser_dashboard.md](../../../../docs/specs/browser_dashboard.md)), but the tall editors of this map are the forms that show it. Every form opens through the one `htmx:afterSwap` handler, so one fix covers them all.

## Wiring

In the `htmx:afterSwap` handler of `assets/dashboard-dialog.js`, the dialog scrolls to its top each time it opens. A form that re-renders inside an open dialog keeps its place.

## Tests

The test of [browser_characters.md](../../../../docs/specs/browser_characters.md) Scenario 52.1 already opens a second editor after Cancel. It scrolls the first editor by 60 px, which keeps Name in view, and finds the next editor at its top.

## Answer

- The `htmx:afterSwap` handler of `assets/dashboard-dialog.js` sets `scrollTop = 0` right after `showModal()`, only when the dialog was closed.
- Scenario 52.1 goes back to the Card tab, scrolls the Gabriella editor by 60 px, cancels, and finds New Character at its top. It failed on the old script (`60`) and passes now. A scroll to the bottom did not fail on the old script, because the focus step scrolls back to an off-screen Name field. The Context above records the cause.

## Done when

1. A second tall dialog opens with its title visible.
2. `python build.py` passes.
