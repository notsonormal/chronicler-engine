# Map: Lean and fast integration and browser tests

Labels: wayfinder:map
Status: open

## Destination

Build-included. Faster, leaner integration and browser test suites (`tests/http/` and `tests/browser/`), faster `build.py` test steps, and a revised spec-to-test contract (`docs/specs/`, `tests/STRATEGY.md`, `scripts/validate_feature_spec.py`) that stops future bloat from accumulating — verified by before/after `build.py` wall-time benchmarks against `chronicler-engine@1ba2812b` (`browser` 200–228 s, `integration` 21–30 s uncontended, full gate 373–376 s) and a targeted `python build.py mutants` check on pruned/merged areas confirming fault-detection coverage did not drop.

## Notes

- **Charted 2026-12-13** from the [integration and browser test review](../../wiki/reports/test-suite-review-2026-12-13.md) at `chronicler-engine@1ba2812b` (720 declared scenarios, 97.4 % 1:1 with tests; 71,577 LOC of test Rust = 2.80× production `src/`; 49 cold Chromium launches in `browser`).
- **Build included** (overrides default wayfinder "plan, don't do"): resolved decision tickets graduate into build tickets on this map, and the map closes only after the code, specs, and final benchmark + targeted mutation check pass.
- **Absorbed one-off issues (closed into this map on 2026-12-13):** [Drain the `requires_migration/` quarantine](../../issues/closed/20-drain-requires-migration-quarantine.md) (into [ticket 06](issues/06-task-drain-requires-migration-quarantine.md)) and [`SettingsTestGuard` guards nothing](../../issues/closed/49-chore-settings-test-guard-guards-nothing.md) (into [ticket 05](issues/05-task-remove-unused-settings-test-guard.md)).
- **Pruning review rule (owner, 2026-12-13):** Clear rule violations and exact duplicates go straight to build tickets once the spec-to-test contract is settled. Grey-area judgement calls (such as which Tier-3 journeys to keep, or how many `reportAnswer` scenarios stay) get a focused grilling ticket per suite before pruning.
- **Keep spec tests as the main layer — optimize where time actually goes (owner, 2026-12-13):** Do NOT swing back toward Rust unit tests or reopen the 2026-12-04 unit-vs-spec boundary. `tests/http/` runs 993 integration tests in 21–30 s uncontended, so migrating HTTP scenarios back to unit tests gives negligible speed gain while reintroducing "unit vs spec" ambiguity. Keep 1 behaviour = 1 scenario = 1 test (no many-to-one tags), use cross-route rules so shared status/refusal handling is tested once instead of per route, and focus effort on the real bottlenecks: **browser tests** (200+ s), **`build.py` / `py-tests`** (31–99 s), and **draining `requires_migration/`**.
- **Outside check (owner, 2026-12-13):** Before closing the map, compare `python build.py integration`, `browser`, and full-gate wall times against the `1ba2812b` baseline, and run `python build.py mutants` on modules touched by deleted or merged tests so any new surviving mutant is caught or explicitly accepted.
- **Boundaries with sibling maps and issues:**
  - [What Chronicler could take from AgNesse and Tear](../agnesse-and-tear/map.md): stays separate. Its future decisions on spec style, tag selection, or browser waits should read the spec-to-test contract settled here.
  - [The turn flow](../turn-flow/map.md): actively modifying action-area, status, and failure-display code and tests. Coordinate edits to `tests/browser/stub/failure_display.rs`, `tests/browser/stub/action_controls.rs`, and `tests/http/failure_display.rs` if work runs concurrently.
  - [Run only the tests a change can reach](../../issues/pending/37-feature-run-only-the-tests-a-change-can-reach.md): stays a separate pending issue (out of scope here).
- **Skills & docs:** `/grilling`, `/domain-modeling`, `/simple-after-plan`; `tests/STRATEGY.md`, `docs/diataxis/reference/coding_standards/integration_test_standards.md`, `scripts/validate_feature_spec.py`, `CONTEXT.md`, [integration and browser test review](../../wiki/reports/test-suite-review-2026-12-13.md), [Effort: test quality](../../wiki/work-streams/test-quality.md), [Effort: build and test speed](../../wiki/work-streams/build-and-test-speed.md).

## Decisions so far

<!-- one line per closed ticket: [title](link) — gist -->

- [Fix `build.py` single-tier compile, `clippy` slot, compile `nice`, and profile `py-tests`](issues/03-task-build-py-compile-slot-and-py-tests.md) — merged to `main` (`deb826fd`, 2026-12-13): explicit cargo targets for `integration`/`browser` (plus `--test llm` on `--include-llm`) with a `Cargo.toml` coverage test, continuous checkout + `build` slot across narrow `clippy` and `guardrails` compile (`test-structure` moved before `clippy`), POSIX `nice -n 10` on pure compiles (`CHRONICLER_COMPILE_NICE`), and `py-tests` profiled (top 4 modules = 84.3 %; unblocks [ticket 07](issues/07-task-skip-unchanged-py-and-pi-tests-in-gate.md)).
- [Consolidate Tier-2 browser runners into balanced buckets](issues/04-task-batch-tier-2-browser-runners.md) — merged to `main` (`8a279538`, 2026-12-13): merged 31 stub runners into 8 balanced `run_stub_batch_1`–`8` buckets in `tests/browser/stub/runners.rs` (49 -> 26 browser tests, 23 Chromium launches removed; `browser` step 213.3 s vs 291.9 s unbatched under comparable load).
- [Remove unused `SettingsTestGuard` locks](issues/05-task-remove-unused-settings-test-guard.md) — merged to `main` (`260cb67b`, 2026-12-13): deleted `tests/test_utils/settings_guard.rs` and all 115 acquisitions across 9 HTTP test files, leaving `ApiKeyEnvGuard` intact.
- [Skip `py-tests` and `pi-tests` in the gate when their files did not change, and hoist `LiveUse.read()`](issues/07-task-skip-unchanged-py-and-pi-tests-in-gate.md) — merged to `main` (`de4045dd`, 2026-12-13): gate skips `py-tests` unless `build.py` or `scripts/` changed and skips `pi-tests` unless `.pi/` changed (fail-safe on `git` error; direct invocations always run), and `scripts/remove_worktrees.py` calls `LiveUse.read()` once per `main()` run (`remove-worktrees` `2.93–3.25 s`).

- [Decide the spec-to-test contract](issues/01-grilling-spec-to-test-contract.md) — owner, 2026-12-13: one scenario = exactly one test (enforced); shared responses become a Property of `screen.md` checked by one sweep against the router, and per-route repeats go; the same for client failure reporting; a new scenario needs a new rule, not a new input; static markup checks move to tier 1 (`scraper`), style-only checks to `layout.rs`; a written removal rule; scenario numbers unique per file, and every reference names its spec file (enforced); `N.M` format kept. Graduated into [Implement the spec-to-test contract](issues/08-task-implement-spec-to-test-contract.md), [Delete HTTP repeats of the shared rules](issues/09-task-http-shared-rule-cleanup.md), [Move markup checks to tier 1 and style-only checks to `layout.rs`](issues/10-task-move-markup-and-style-checks.md) and [Decide which browser scenarios to cut or re-tier](issues/11-grilling-browser-suite-pruning.md).
- [Decide browser harness trade-offs and `layout.rs`](issues/02-grilling-browser-harness-and-layout.md) — owner, 2026-12-13, on a phase measurement of `deea8b63` (tier 2: page open 62.5 %, convergence 8 %; tier 3: server start 26 %, Chromium launch 19 %, poll sleeps 32 %): keep convergence everywhere; reuse one page per stub batch; tier-3 batches share Chromium but not the engine; seed mock connections before start; keep all `layout.rs` checks; 25 ms polls, each timing change kept only if measured; 16.43 checks the longest sentence per kind; `StubRunner` drop guard. Graduated into [Speed up the browser harness](issues/12-task-speed-up-the-browser-harness.md).

## Not yet specified

- **Browser pruning build:** apply the answers of [Decide which browser scenarios to cut or re-tier](issues/11-grilling-browser-suite-pruning.md). Graduates when that grilling resolves.
- **Final outside check (benchmark + targeted mutation run):** measure `python build.py integration`, `browser`, and full-gate wall time against `1ba2812b`, and run `python build.py mutants` on modules touched by deleted or merged tests to confirm surviving mutants did not increase. Graduates once the build tickets are on the map.

## Out of scope

- **Reopening the unit-vs-spec boundary for Rust tests (owner, 2026-12-13):** The 2026-12-04 "spec tests are the main layer" rule stands; HTTP integration tests run in 21–30 s uncontended, so migrating HTTP scenarios back to Rust unit tests is not worth the churn or placement ambiguity.
- **Selective/reachable test runs** ([Run only the tests a change can reach](../../issues/pending/37-feature-run-only-the-tests-a-change-can-reach.md)): dependency-graph test selection for inner-loop runs remains its own pending issue.
- **`tests/storage/` and `tests/bootstrap/` refactoring:** both tiers were already lean at `1ba2812b` (18 tests / 5.1 s and 5 tests / 2.4 s); they only receive migrated tests if `requires_migration/` or HTTP pruning moves one there.
- **AgNesse and Tear tool adoption:** remains in [What Chronicler could take from AgNesse and Tear](../agnesse-and-tear/map.md).
