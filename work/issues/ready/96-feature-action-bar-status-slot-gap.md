# Redesign the action bar status slot to remove the 300 px gap

Source: owner review of the [issue 95](../closed/95-feature-compact-action-bar.md) compact action bar prototype (2026-12-16). Decision settled on 2026-12-16 after reviewing the three-option interactive prototype.

## Problem

On desktop widths, `#status-display` (and `#action-status`) reserves a fixed `300 px` column on the right side of `#action-area` with `text-align: right` (`assets/styles.css`, `#status-display, #action-status`). Because `"Ready"` is ~38 px wide and `"Generating narration…"` is ~145 px wide, there is a ~260 px blank gap between the Send icon button and `"Ready"` during normal play (and ~155 px even during generation).

The column was originally `240 px` to prevent horizontal layout shift when status text changes (`5cf512ae`, `e1be6ef7`), and was widened to `300 px` in `5d6b5baf` to fit long two-line failure and keyless-setup disclosures with a `Details` button (`#status-display .error-disclosure` with `-webkit-line-clamp: 2`). Reserving `300 px` permanently on the happy path for rare error messages leaves the action bar lopsided, and duplicates layout rules between desktop/tablet and phone.

## Settled decisions (owner, 2026-12-16)

1. **Option 1 — Slim full-width footer status row inside `#action-area` at all widths:**
   - Row 1 holds `[⋯] [Action input] [Send/Stop]` (giving `#command-input` the full `+300 px` back on desktop and keeping tail-step `[Send] [Stop]` cleanly on Row 1).
   - Row 2 is one unified, slim, left-aligned footer strip (`flex: 1 1 100%; width: auto; min-width: 0; min-height: 1lh; text-align: left;`) inside `#action-area` for `#status-display` and `#action-status` across desktop, tablet, and phone widths.
   - `#status-display .error-disclosure` aligns left (`justify-content: flex-start`) so full-width failure sentences read on one line on desktop/tablet with `Details` beside the text, while keeping the 2-line clamp fallback for unusually long strings.
2. **Autoplay stays on one row:** `.action-area[data-state="autoplay"] #status-display, .action-area[data-state="autoplay"] #action-status` stays `flex: 1 1 0; width: auto; min-width: 0; text-align: left;` beside `#autoplay-controls` (`Stop`).
3. **Zero layout shift preserved:** Transitioning between Idle (`Ready`), thinking steps (`Generating narration…`, `Writing the story memory…`, `Writing an Impersonate Input…`), and persistent generation failures keeps `#command-input` width and `#action-area` height unchanged on desktop/tablet (`1280` and `1024 px`).
4. **Simplify redundant `@media` status overrides:** Remove now-redundant desktop/tablet/phone `#status-display` / `#action-status` divergence in `assets/styles.css` so one layout governs all widths.

## Blast radius

- `assets/styles.css` (`.action-area`, `.status`, `#status-display`, `#action-status`, `#status-display .error-disclosure`, responsive `@media` blocks).
- `tests/browser/stub/layout.rs` (zero-layout-shift checks, long-status clamp check around line 658, compact action bar layout check across 1280/768/375 px).
- `tests/browser/stub/failure_display.rs` (Scenario 16.21 error disclosure and `Details` popover).
- `docs/specs/browser_dashboard.md` (check Scenario 16.21 wording if needed) and `docs/diataxis/reference/frontend/dashboard.md`.

## Done when

- `#status-display` and `#action-status` render as one left-aligned full-width footer strip beneath `[⋯] [Action input] [Send/Stop]` at 1280, 768, and 375 px, with no 300 px gap beside Send, and Autoplay keeps `Stop` + progress side-by-side on one row.
- Layout checks in `tests/browser/stub/layout.rs` verify the footer row sits below `#command-form` and spans the action bar width at 1280, 768, and 375 px, and all existing zero-shift and failure-disclosure checks pass (with the forced long-string clamp test updated cleanly if needed).
- Full build gate (`python build.py`) passes cleanly.
