# Task: rebalance the browser test pyramid after the switch

Type: task
Status: resolved
Blocked by: 19, 36, 37

## Question

Once the Go repo owns `docs/specs/browser_*.md` and `assets/` after the switch, which of the `219` Chromium browser scenarios can move to fast Go `httptest` HTML assertions or pure Node JS unit tests (`node --test`) so Playwright covers only real browser/layout/HTMX-morph invariants?

## Context

- **Why this waits until after Ticket 19 [K]:** Today `docs/specs/browser_*.md` and `assets/` are Rust-owned shared files (`shared.lock`), and `internal/guardrails/speccov.go` requires every declared `browser_*.md` scenario to be covered. Moving or trimming declared browser scenarios requires owning `docs/specs/` and `assets/`.
- **Current distribution [K, Go `346d68d`]:** `134` of the `219` Playwright tests (`61%`) live in `dashboard_part1.spec.ts` (`33`), `dashboard_part2.spec.ts` (`34`), `story_log.spec.ts` (`23`), `screen.spec.ts` (`22`), and `screen_more.spec.ts` (`22`). Many of those verify error-routing text formatting, slash-command filtering, per-game unsaved draft maps, announcement memory, or HTTP fragment/header rules rather than CSS layout, scroll pinning, focus/selection survival, or Idiomorph DOM morphing.
- **Guardrail from research and second-opinion review:** Do **not** test HTMX 2 or Idiomorph inside `jsdom` or `happy-dom` — missing browser APIs (`XPathEvaluator`, layout geometry, `scrollHeight`, `getSelection`) create brittle shim maintenance and miss real browser bugs (such as `#103` scroll anchoring). Only move:
  1. Server-driven HTML/header/form/state cases -> **Go `httptest` (`internal/scenarios/`, runs 624+ scenarios in ~11 s)**.
  2. Truly pure, layout-free client JS helper logic (extracted cleanly from `assets/dashboard-*.js`) -> **Node `node --test` (`< 1 s`)**.
  3. Keep real Chromium Playwright for **DOM morphing, focus/selection preservation, scroll anchoring/pinning, modals/dialogs, keyboard shortcuts, and core end-to-end tab flows**.

## Plan

1. After Ticket 19 (and after measuring the post-36/37 Playwright baseline), audit all `docs/specs/browser_*.md` scenarios and tag each one: `keep-chromium`, `move-to-go-httptest`, or `extract-to-node-unit`.
2. Present the audit and proposed split to the owner (using `/lplan` if any scenario removals/downgrades are non-obvious) and get sign-off.
3. File the follow-up build ticket(s) in the Go repo to execute the approved pyramid rebalance and optionally split a fast `< 15 s` browser smoke tier if the full browser suite still takes more than ~`45–60 s`.

## Not in scope

- Do not touch `docs/specs/` or `assets/` before Ticket 19 completes.
- Do not introduce `jsdom` or `happy-dom` for HTMX/Idiomorph testing.

## Done when

1. Every `docs/specs/browser_*.md` scenario is classified (`keep-chromium`, `move-to-go-httptest`, or `extract-to-node-unit`) with expected time savings.
2. Owner approves the split, and follow-up build ticket(s) are filed (or closed as unnecessary if Tickets 36 + 37 already make the full browser suite fast enough).

## Answer

Moved out of this map on 2026-12-21. The owner asked for a map of its own for gate speed, [Make the Go gate fast](../../../_closed/go-gate-speed/map.md): its audit became ticket [03](../../../_closed/go-gate-speed/issues/03-task-classify-the-browser-tests.md) and its move became ticket [13](../../../_closed/go-gate-speed/issues/13-task-move-server-only-browser-tests-out-of-the-browser.md); the owner allowed the move on an unmerged branch before the switch. This plan stays as the context those tickets cite.
