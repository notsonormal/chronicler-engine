# Decide which browser scenarios to cut or re-tier

Type: grilling (HITL)
Status: resolved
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


## Answer

Owner decisions on 2026-12-16 (an `/lplan` session at `chronicler-engine@36ce67fc`). Measured baseline on that tree: **267** declared browser scenarios (**227** Tier-2 stub in `tests/browser/stub/` plus 31 untagged `layout.rs` checks and 3 `htmx_events.rs` probes; **40** Tier-3 full-stack in `tests/browser/`, 17 of them in `rewrite.rs`).

1. **`reportAnswer` and shared failure rules (3 focused Tier-2 scenarios, -22 checks):**
   - Grow `browser_dashboard.md` `16.73` (re-merging `16.99`) into one `reportAnswer` routing and formatting sweep covering all five branches of `assets/dashboard-errors.js`: status `0` to the Unreachable banner (`#failure-banner`), `[data-report-slot]` ancestors (`#rewrite-panel`) to their panel error slot (`.rewrite-refusal`), `400`/`422` inside forms or `.edit-actions` with `[data-error-slot]` to that form slot (`#notice` empty), other `409`/`4xx`/`5xx` to `#notice` (`data-source="request"`), and line-1 summary vs line-2+ Details (no Details on one-line answers). Move `16.19`'s `#notice` toggle-size check untagged into `tests/browser/stub/layout.rs`. Delete the 14 pure routing/formatting repeats (`16.99`, `16.19`, `16.83`, `16.79`, `16.20`, `16.25`, `16.71`, `16.58`, `16.59`, `42.12`, `42.13`, `30.18`, `30.26`, `30.19`).
   - Keep one shared dialog-stays-open-on-error scenario (`browser_screen.md` `44.17`: dialog stays open, `#edit-dialog-status` repeats the summary, draft stays) and delete the 4 repeats (`16.29`, `16.35`, `16.30`, `16.31`).
   - Keep one shared htmx `4xx`/`5xx` no-swap scenario (`browser_dashboard.md` `16.34`: clicked row/card and button focus stay in place) and delete the 4 repeats (`16.32`, `29.5`, `28.5`, `35.6`).
   - Add the answer-3 client failure-reporting rule to `tests/STRATEGY.md` (per-control failure scenarios stay only for an effect beyond the report and shared dialog/no-swap mechanisms).
2. **`tests/browser/rewrite.rs` re-tiered and pruned (17 -> 8 Tier-3 checks, +6 Tier-2, +1 Tier-1):**
   - Move `48.1` (`.rewrite-btn` on last Message only) to Tier 1 (`tests/http/story_log.rs` alongside `8.11` and `docs/specs/story_log.md`).
   - Create `tests/browser/stub/rewrite.rs` (6 checks) for pure client Rewrite UI: `48.2` (open panel replaces `.visual-sidebar`, focuses `#rewrite-request`), `48.4` (close panel restores `.visual-sidebar`), `48.11` (blank request blocked client-side, 0 XHRs), `48.15` (stale refusal keeps `#rewrite-request` text and chat; `.rewrite-refusal` routing also covered by `16.73`), `48.16` (Show changes toggle switches plain text vs `<del>`/`<ins>`), and one consolidated client scroll and `aria-disabled` check extracted from `48.10`/`48.12`/`48.14`.
   - Delete Tier-3 `48.33` (already in Tier-1 `47.56`), `48.21` (already in Tier-1 `47.18` + Tier-3 `48.31`), and Tier-3 `48.10` (pending -> Draft hop already exercised by `48.12`/`48.14`).
   - Slim `48.32` (`.rewrite-gone`) from 3 sub-runs (Delete, Reset, Switch) to 1 live trigger (Delete), since Tier-1 `47.51`/`47.54`/`47.55` cover all three server morphs.
   - Keep **8** Tier-3 Rewrite checks: `48.12`, `48.13`, `48.14`, `48.20`, `48.30`, `48.31`, `48.32` (slimmed), `48.34`.
3. **Non-Rewrite Tier-3 tests pruned and merged (23 -> 11 Tier-3 checks, +1 Tier-2):**
   - Delete 6 Tier-1/Tier-2 duplicates: `28.2` (Tier-2 `28.4`/`16.46`), `16.5` (Tier-2 `16.9`), `29.3` (Tier-2 `16.47`), `27.17` (Tier-1 `17.7` + Tier-3 `27.13`), `26.2` (Tier-1 `24.1`; zero client persistence JS), `40.9` (Tier-1 `20.80` + Tier-2 `40.8`).
   - Fold `28.8`'s `response_length` edit into `28.1` and delete `28.8` (server persistence already in Tier-1 `21.52`).
   - Move `27.23` (Switch), `27.24` (Reset), and `27.25` (New Game) from Games tab -> Game tab into **1** Tier-2 `[data-shows-game-tab]` check in `tests/browser/stub/games.rs` (mirroring `27.26`).
   - Merge `tests/browser/autoplay.rs` `42.1`, `42.3`, and `42.4` into **1** Tier-3 Autoplay lifecycle check.
   - Keep the remaining **10** Tier-3 journeys: `16.6`, `16.12`, `27.12`, `27.13`, `26.4`, `26.8`, `28.1`, `28.7`, `29.7`, `50.2`.
4. **`#edit-dialog` load-survival checks collapsed (7 -> 1 Tier-2 check):**
   - Keep `browser_screen.md` `44.20` (open form in `#edit-dialog`, type text, run screen loads, assert same form node, typed text, focus, and zero-request Cancel) and delete the other 6 (`44.21`, `44.22`, `27.4`, `27.6`, `40.5`, `35.5`). Active dialog JS guards (`16.49`, `42.8`, `42.9`) stay untouched.
5. **Slow-image scroll-pinning matrix merged (6 -> 2 Tier-2 checks):**
   - Merge `browser_story_log.md` `30.29`–`30.34` into 2 scenarios: one "pinned at bottom follows arriving image" (`30.29` + `30.32`) and one "unpinned stays put when image arrives" (`30.30` + `30.31` + `30.33` + `30.34`), exercising all 6 branches in 2 checks.
6. **Duplicate control-specific failure-recovery checks cut (-9 Tier-2 checks):**
   - Merge Preview confirm non-done (`16.40` status 0, `16.98` 500, `16.44` 409) into `16.40` (-2).
   - Extend `16.70` (`endPendingAfterRequest` sweep) to cover both `409` and `500` on Retry/Retrigger/New Options, and delete `42.7`, `30.5`, `30.10` (-3).
   - Fold `30.16` (500 unlocks other rows) into `30.4` (-1).
   - Delete `16.55` (covered by `16.82`, -1), `16.54` (strict subset of `16.81`, -1), and `16.37` (strict subset of `16.38`, -1).
7. **Non-failure duplicate-rule checks cut (-12 Tier-2 checks):**
   - Delete `44.11`, `35.3`, and `16.27` (all covered by `44.13`'s 8-part engaged-state sweep, -3).
   - Delete `29.4`, `28.3`, and `27.3` (repeat `44.12`'s generic `applyFocusPlan` focus survival, -3).
   - Fold `28.4`'s no-intermediate-focus assertion into `16.46` and delete `28.4`, `28.6`, `40.3`, `35.1`, `35.2` (repeat `16.46`/`16.47`'s shared `dashboard-dialog.js` open/close focus, -5).
   - Delete `40.6` (repeats `40.4` + `40.8` `"Saved"` flag, -1).
8. **Leftover style-only check moved, batches rebalanced, graduated to build ticket:**
   - Move `browser_story_log.md` `30.24` (pure CSS `opacity`, `cursor`, `::after` on busy edit Save) untagged into `tests/browser/stub/layout.rs`.
   - Rebalance `tests/browser/stub/runners.rs` and `tests/browser/runners.rs` after all cuts and moves.
   - Graduated into [Prune and re-tier the browser test suite](14-build-prune-and-re-tier-browser-tests.md) and [Run final wall-time benchmark and targeted mutation check](15-task-final-benchmark-and-mutation-check.md).
