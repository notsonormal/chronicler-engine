# Fix the findings of the final critique

Type: task
Status: resolved
Blocked by: —

## Question

Fix the findings of the final critique (`.impeccable/critique/2026-12-08T21-11-39Z__assets-index-html.md`) that no other ticket owns and that sit in the screens this map built, before the merge (owner, 2026-12-08).

## Decided by the coordinator (owner approved, 2026-12-08)

1. **Story line width.** The narration and Action entries of the story log and the "About this World" text run about 130 characters per line at 1280 px. One reading measure (a custom property, about 72ch) caps the text of a story log entry and of the World description. The World and Persona descriptions of the Game settings form (about 90 characters) use the same measure.
2. **A Mode change says what it changes.** The Game settings form shows a hint under Narrator Mode, linked to the select with `aria-describedby`: "Changing the Mode also sets the Perspective and the prompt presets to that Mode's defaults." The script's behaviour does not change.
3. **A Save is acknowledged.** The dashboard already shows "Saved" after a save on change (`data-saved-flag`, `.saved-flag`, `assets/dashboard-saves.js`, and `settleSave` already handles forms in `#edit-dialog`). A Save of the Game settings uses the same mechanism: each Games row has a `saved-flag` element that a load keeps (`data-keep="data-saved"`), and the settings form names it with `data-saved-flag`. So after the dialog closes, the row of that Game shows "Saved". If the mechanism cannot reach it cleanly, stop and report.
4. **Placeholder contrast.** The placeholder of the Display name field is the browser default, 4.1:1. One rule gives every `input` and `textarea` placeholder `var(--color-text-placeholder)`, which already passes 4.5:1.
5. **"game" in the Delete confirm** becomes "Game" (`src/adapters/driving/http/games/templates/games.rs`).

Left out: the 7 controls in one flat group (a layout choice for Dashboard design); the Games row findings (Dashboard design's navigation ticket); the "10" label and the Novel and Interactive Fiction explanation (one-off issue 70 on `main`).

## Answer (2026-12-08)

Built and committed on `game-management`. One reading measure, `--measure-reading: 72ch`, caps story-log entries, the World description and the dialog's World and Persona descriptions. A hint under Narrator Mode, linked by `aria-describedby`, says what a Mode change sets. An accepted Save of the Game settings shows "Saved" on the row of that Game through the existing `data-saved-flag` mechanism (browser scenario 27.28; 27.27 stays retired). Every `input` and `textarea` placeholder uses `--color-text-placeholder`. The Delete confirm says "Game". Each check failed on the old code, and one temporary mutation per fix was caught. Gate: 269 guardrail, 943 integration (3 skipped), 49 browser tests.
