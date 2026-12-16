# Redesign the action bar status slot to remove the 300 px gap

Source: owner review of the [issue 95](../closed/95-feature-compact-action-bar.md) compact action bar prototype (2026-12-16).

## Problem

On desktop widths, `#status-display` (and `#action-status`) reserves a fixed `300 px` column on the right side of `#action-area` with `text-align: right` (`assets/styles.css`, `#status-display, #action-status`). Because `"Ready"` is ~38 px wide and `"Generating narration…"` is ~145 px wide, there is a ~260 px blank gap between the Send icon button and `"Ready"` during normal play (and ~155 px even during generation).

The column was originally `240 px` to prevent horizontal layout shift when status text changes (`5cf512ae`, `e1be6ef7`), and was widened to `300 px` in `5d6b5baf` to fit long two-line failure and keyless-setup disclosures with a `Details` button (`#status-display .error-disclosure` with `-webkit-line-clamp: 2`). Reserving `300 px` permanently on the happy path for rare error messages leaves the action bar lopsided.

## Candidate directions to settle

1. **Move status and failure disclosures out of the input row** onto a slim footer strip under `#action-area` (similar to the phone layout) or a dedicated banner for error disclosures, giving `#command-input` the full `300 px` back with zero horizontal shift.
2. **Keep status in the bar, shrink the slot, and/or left-align it** so `"Ready"` sits beside Send and rare long error disclosures expand or appear in `#notice` / a toast / inline banner instead of widening the normal status column.

## Blast radius

- `assets/styles.css` (`#status-display`, `#action-status`, `.status`, `#status-display .error-disclosure`, responsive `@media` rules).
- `tests/browser/stub/layout.rs` (zero-layout-shift checks on `#status-display` around lines 672, 1186, 1277).
- `tests/browser/stub/failure_display.rs` (error disclosure and `Details` toggle inside `#status-display`).
- `docs/specs/browser_dashboard.md` and `docs/diataxis/reference/frontend/dashboard.md`.
