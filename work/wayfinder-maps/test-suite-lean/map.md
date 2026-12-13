# Map: Lean and fast integration and browser tests

Labels: wayfinder:map
Status: open

## Destination

Build-included. Faster, leaner integration and browser test suites (`tests/http/` and `tests/browser/`), faster `build.py` test steps, and a revised spec-to-test contract (`docs/specs/`, `tests/STRATEGY.md`, `scripts/validate_feature_spec.py`) that stops future bloat from accumulating — verified by before/after `build.py` wall-time benchmarks against `chronicler-engine@1ba2812b` (`browser` 200–228 s, `integration` 21–30 s uncontended, full gate 373–376 s) and a targeted `python build.py mutants` check on pruned/merged areas confirming fault-detection coverage did not drop.

## Notes

- **Charted 2026-12-13** from the [integration and browser test review](../../wiki/test-suite-review-2026-12-13.md) at `chronicler-engine@1ba2812b` (720 declared scenarios, 97.4 % 1:1 with tests; 71,577 LOC of test Rust = 2.80× production `src/`; 49 cold Chromium launches in `browser`).
- **Build included** (overrides default wayfinder "plan, don't do"): resolved decision tickets graduate into build tickets on this map, and the map closes only after the code, specs, and final benchmark + targeted mutation check pass.
- **Absorbed one-off issues (closed into this map on 2026-12-13):** [Drain the `requires_migration/` quarantine](../../issues/closed/20-drain-requires-migration-quarantine.md) (into [ticket 06](issues/06-task-drain-requires-migration-quarantine.md)) and [`SettingsTestGuard` guards nothing](../../issues/closed/49-chore-settings-test-guard-guards-nothing.md) (into [ticket 05](issues/05-task-remove-unused-settings-test-guard.md)).
- **Pruning review rule (owner, 2026-12-13):** Clear rule violations and exact duplicates go straight to build tickets once the spec-to-test contract is settled. Grey-area judgement calls (such as which Tier-3 journeys to keep, or how many `reportAnswer` and `story_memory` scenarios stay) get a focused grilling ticket per suite before pruning.
- **Outside check (owner, 2026-12-13):** Before closing the map, compare `python build.py integration`, `browser`, and full-gate wall times against the `1ba2812b` baseline, and run `python build.py mutants` on modules touched by deleted or merged tests so any new surviving mutant is caught or explicitly accepted.
- **Boundaries with sibling maps and issues:**
  - [What Chronicler could take from AgNesse and Tear](../agnesse-and-tear/map.md): stays separate. Its future decisions on spec style, tag selection, or browser waits should read the spec-to-test contract settled here.
  - [The turn flow](../turn-flow/map.md): actively modifying action-area, status, and failure-display code and tests. Coordinate edits to `tests/browser/stub/failure_display.rs`, `tests/browser/stub/action_controls.rs`, and `tests/http/failure_display.rs` if work runs concurrently.
  - [Run only the tests a change can reach](../../issues/pending/37-feature-run-only-the-tests-a-change-can-reach.md): stays a separate pending issue (out of scope here).
- **Skills & docs:** `/grilling`, `/domain-modeling`, `/simple-after-plan`; `tests/STRATEGY.md`, `docs/diataxis/reference/coding_standards/integration_test_standards.md`, `scripts/validate_feature_spec.py`, `CONTEXT.md`, [integration and browser test review](../../wiki/test-suite-review-2026-12-13.md), [Effort: test quality](../../wiki/efforts/test-quality.md), [Effort: build and test speed](../../wiki/efforts/build-and-test-speed.md).

## Decisions so far

<!-- one line per closed ticket: [title](link) — gist -->

## Not yet specified

- **Implement the revised spec-to-test contract:** update `scripts/validate_feature_spec.py`, `tests/STRATEGY.md`, `docs/diataxis/reference/coding_standards/integration_test_standards.md`, and fix the duplicate `Scenario 20.74` in `docs/specs/games.md` (`:352` and `:537`). Graduates from [Decide the spec-to-test contract](issues/01-grilling-spec-to-test-contract.md).
- **Implement the browser harness and `layout.rs` changes:** apply the settled `assert_screen_converged()`, Tier-3 server-sharing, `layout.rs`, `start_current` sleep, and `16.43` reload-loop changes. Graduates from [Decide browser harness trade-offs and `layout.rs`](issues/02-grilling-browser-harness-and-layout.md).
- **Browser suite pruning (judgement-call grilling + build):** re-tier/cut misplaced Tier-3 tests (7–9 violations, 18 -> 5–6 candidate journeys), prune redundant Tier-2 `browser_*.md` clusters (`#edit-dialog` survival, `reportAnswer` duplicates, slow-image matrix, multi-tagged scenarios), and relocate static HTML / template sweeps (`slot_sweep.rs`, `16.17`) and misplaced layout checks. Graduates once [Decide the spec-to-test contract](issues/01-grilling-spec-to-test-contract.md) and [Decide browser harness trade-offs and `layout.rs`](issues/02-grilling-browser-harness-and-layout.md) resolve.
- **HTTP integration suite pruning (judgement-call grilling + build):** deduplicate cross-spec extractor/error refusals (`screen.md` vs feature specs) and repetitive typed-name/duplicate-name error tests, move unit-exempt logic (`story_memory/`, `game_rules::apply`, `parse_options`, `failure_body_head`, `HarperTextChecker`) to `src/` unit tests, collapse multi-boot loops (`races.rs`, `answer_words.rs`, `changes.rs`), and shrink oversized padded fixtures (`2,000`-Message `LONG`). Graduates once [Decide the spec-to-test contract](issues/01-grilling-spec-to-test-contract.md) resolves.
- **`py-tests` runtime decision/fix:** if [Fix `build.py` single-tier compile, `clippy` slot, compile `nice`, and profile `py-tests`](issues/03-task-build-py-compile-slot-and-py-tests.md) finds a structural cause behind the 31–69 s `py-tests` step that needs a trade-off decision.
- **Final outside check (benchmark + targeted mutation run):** measure `python build.py integration`, `browser`, and full-gate wall time against `1ba2812b`, and run `python build.py mutants` on modules touched by deleted or merged tests to confirm surviving mutants did not increase. Graduates once the build tickets are on the map.

## Out of scope

- **Selective/reachable test runs** ([Run only the tests a change can reach](../../issues/pending/37-feature-run-only-the-tests-a-change-can-reach.md)): dependency-graph test selection for inner-loop runs remains its own pending issue.
- **`tests/storage/` and `tests/bootstrap/` refactoring:** both tiers were already lean at `1ba2812b` (18 tests / 5.1 s and 5 tests / 2.4 s); they only receive migrated tests if `requires_migration/` or HTTP pruning moves one there.
- **AgNesse and Tear tool adoption:** remains in [What Chronicler could take from AgNesse and Tear](../agnesse-and-tear/map.md).
