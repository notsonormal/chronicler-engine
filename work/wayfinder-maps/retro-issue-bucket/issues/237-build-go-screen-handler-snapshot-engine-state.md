# Go `GET /screen` can observe mid-transition engine state across parts

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Should Go's `GET /screen` handler capture one atomic snapshot of engine state (`Status`, `Pending`, `Autoplay`, `Drafts`) per request so a single screen response never mixes a stale `data-pending="input"` row in `story-log` with a finished/failed `status-display`?

## Context

Source: Batch B retro (2026-12-21) after S10 (`27330c5`).

- **known** During S10's full gate (`task-2018`), `tests/browser/dashboard_part1.spec.ts` Scenario 11 (`status-display changes are announced to assistive technology`) failed once when `entriesBefore` counted 2 `#story-log .log-entry` nodes (1 committed opening narration + 1 `data-pending="input"` row from failed `step 2`) even though `#status-error-announcer` already reported the failure of `step 2`.
- **inferred** `GET /screen` reads `e.Pending` while rendering `story-log` and calls `e.Status` later while rendering `status-display` without holding a single snapshot of the Job engine's state across parts, allowing a finishing Job to flip between the two reads.
- **known** `dashboard_part1.spec.ts` Scenario 11 was hardened in `f195ee3` to count committed entries (`#story-log .log-entry[data-id]`), matching `dashboard-story-log.js`. Other `dashboard_part1`/`dashboard_part2`/`options` browser tests still count `#story-log .log-entry` without `[data-id]`.

## Done when

1. `GET /screen` reads one consistent engine-state snapshot per request (or proves each part read is consistent with `status-display` and `story-log`).
2. Browser tests that count committed story entries use `#story-log .log-entry[data-id]` consistently so pending rows cannot skew baseline counts.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. The handler now takes one snapshot for each request, and the reader uses it for status, failure and pending. The remaining test selectors look for pending rows or edit buttons on purpose. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
