# Hide each `hidden` element with one CSS rule

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Make the `hidden` attribute hide every element, whatever `display` a class gives it, so a script that hides an element always hides it on screen.

## Context

Found by the visual check of the integration branch at `0bb2f439` (2026-12-17, `/chronicler-ui-investigator`, shots in the git-ignored `tmp/ui-review-cpe/`). Every gate step and every review had passed.

- **Known.** "Pick existing…" on the Portrait tab of the Character and Persona editors does nothing: both image grids always show. `.slot-picker-grid { display: grid; }` (`assets/worlds.css:983`) beats the browser's own `[hidden] { display: none; }`, so `grid.hidden = true` (`assets/dashboard-card-editor.js:58, 84, 135`) changes nothing on screen.
- **Known: the class recurs.** The stylesheets have no global rule. Instead 16 rules each hide one class (`.failure-banner[hidden]`, `.editor-tabpanel[hidden]`, `.notice[hidden]` and 13 more in `assets/styles.css`, `games.css` and `worlds.css`), added in 15 commits. Each time a class got a `display`, its hiding broke and one patch followed. Ticket 18 forgot the patch.
- **Known: why the test missed it.** The test of [browser_characters.md](../../../../docs/specs/browser_characters.md) Scenario 52.4 (`tests/browser/stub/characters.rs:319`) reads the grid's `hidden` property, which says only what the script asked. 26 browser assertions read `hidden` the same way.

## Wiring

- One rule in `assets/styles.css`: `[hidden] { display: none !important; }`. Delete the 16 per-class rules that only set `display: none` on `[hidden]`. Keep the `:not([hidden])` selectors: they style the shown state.
- The test of Scenario 52.4 checks that the grid is visible or not, not its `hidden` property, so it fails on the old stylesheet.

## Answer

- `assets/styles.css` has one rule, `[hidden] { display: none !important; }`. The 12 rules that hid one class each (16 selectors in `styles.css`, `games.css` and `worlds.css`) are gone. The `:not([hidden])` selectors stay.
- No script shows a hidden element through an inline `display` style, so `!important` blocks nothing. A probe of all six tabs found no element with `hidden` that shows, under the old stylesheets and the new ones.
- The test of Scenario 52.4 checks that the Headshot grid is not visible, then visible after "Pick existing…". It failed on the old stylesheets ("the picker grid is hidden until Pick existing…") and passes now. The spec says the same.

## Done when

1. "Pick existing…" shows and hides the grid in a browser.
2. The test of 52.4 fails without the global rule and passes with it.
3. `python build.py` passes.

## Not in scope

- **A guardrail against `.hidden` reads in browser tests.** With the global rule, the `hidden` property matches the screen, so the 26 assertions are sound. A guardrail would add a rule and catch nothing more.
