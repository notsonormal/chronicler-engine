# Decide which browser scenarios to cut or re-tier

Type: grilling (HITL)
Status: open
Blocked by: 02, 08

## Question

Under answers 3, 4 and 7 of [Decide the spec-to-test contract](01-grilling-spec-to-test-contract.md), which browser scenarios and tests stay, merge, move to tier 2, or go?

Settle, one question at a time with the owner:

1. **The `reportAnswer` sweep:** the shape of the one sweep scenario grown from browser_dashboard.md 16.73, and which of the ~50 "reports in the notice / refused / failed" scenarios keep a control-specific effect.
2. **`#edit-dialog` survival:** the 7 separate open-dialog load-survival checks (browser_screen.md 44.20–44.22 and others): one sweep or a smaller set.
3. **Tier-3 journeys:** the 7–9 Tier-3 tests that break the UI placement rule (`prompt_presets.rs:100` 28.2, `worlds.rs:51` 29.3, `dashboard.rs:5` 16.5, `games.rs` 27.17/27.23/27.24/27.25, `options.rs:3` 26.2) and the fragmented `autoplay.rs` / `dashboard.rs` journeys (18 -> 5–6 candidate tests).
4. **The Rewrite tier-3 tests:** at `deea8b63`, 20 of the 38 tier-3 tests lived in `tests/browser/rewrite.rs` (added after the 2026-12-13 review); check each against the UI placement rule.
5. **Other clusters:** the slow-image matrix and any remaining multi-step duplicates.

## Context

- [Integration and browser test review, 2026-12-13](../../../wiki/reports/test-suite-review-2026-12-13.md), `tests/STRATEGY.md` (as revised by [Implement the spec-to-test contract](08-task-implement-spec-to-test-contract.md)), and the harness decisions of [Decide browser harness trade-offs and `layout.rs`](02-grilling-browser-harness-and-layout.md).
- Use `/grilling` and `/domain-modeling`. The owner answers for themselves.

The rule text of answer 3 of ticket 01 (one sweep scenario for client failure reports; a control keeps its own scenario only for an effect beyond the report) was left out of `tests/STRATEGY.md` by [Implement the spec-to-test contract](08-task-implement-spec-to-test-contract.md) because the sweep's shape is settled here; the build ticket that applies this grilling adds it. That ticket also split the old 16.73 into 16.73 (a refusal goes to the notice) and 16.99 (an invalid answer of a typed form goes to its slot), against answer 3, which grows one sweep from 16.73 for both: the sweep decided here merges them again.

Done when each cluster has an owner answer under `## Answer`, and a build ticket that applies them is on the map.
