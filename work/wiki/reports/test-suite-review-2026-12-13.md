# Integration and browser test review, 2026-12-13

On 2026-12-13 the owner asked for a review of the integration and browser tests, noting that every added test slows the build (especially browser tests) and that bidirectional spec-to-test validation makes every existing test feel required. Three background subagents audited `tests/browser/`, `tests/http/` (plus `tests/storage/` and `tests/bootstrap/`), and `build.py` / `scripts/validate_feature_spec.py` at `chronicler-engine@1ba2812b`.

## Measurements at `chronicler-engine@1ba2812b` (2026-12-13)

- **Known — Scale.** Total Rust test code stood at 71,577 LOC (2.80× the 25,599 LOC of production `src/`): `tests/http/` held 583 tests in 29,101 LOC (517 tagged + 66 quarantined in `requires_migration/`), `tests/browser/` held 49 `#[tokio::test]` entrypoints / 254 checks in 17,509 LOC (18 Tier-3 full-stack tests in 1,369 LOC + 31 Tier-2 `stub/` runners running 236 `check_*` functions in 16,140 LOC), `tests/storage/` held 18 tests (922 LOC), and `tests/bootstrap/` held 5 tests (143 LOC).
- **Known — Specs.** `docs/specs/` held 33 files and 720 unique declared scenarios (497 HTTP, 223 browser) with 745 `SCENARIO:` tags. 701 of 720 scenarios (97.4 %) had exactly 1 tagged test. `docs/specs/games.md` declared `Scenario 20.74` twice (`:352` and `:537`), which `scripts/validate_feature_spec.py` silently collapsed into one set key.
- **Known — Wall time.** Full gate runs grew from 268–283 s on 2026-12-06 (923 integration tests, 44 browser runners) to 373–376 s on 2026-12-13 (955–1,023 integration tests, 49 browser runners).
  - **`browser` step:** 200.1 s execute (206.4 s step, 599.0 CPU-test-s across 3 nextest threads) on `1ba2812b`, and 228.4 s in an earlier 2026-12-13 full gate — up from 150 s on 2026-12-08 (issue 68). Breakdown: Tier-2 `stub/` burned 496.6 CPU-test-s (414.0 s in 236 checks, 1.75 s avg + 82.5 s in 31 Chromium launches/teardowns, 2.66 s avg/runner); Tier-3 burned 102.5 CPU-test-s across 18 cold `chronicler_engine` + Chromium launches (5.69 s avg).
  - **`integration` step:** 21.1–29.8 s execute uncontended on 2026-12-13 (78.3 s when a sibling worktree ran `browser` concurrently on the 3-CPU host). Compile time dominated uncached runs (191 s cold on `1ba2812b`, 47.8 s incremental). Inside `http` (141.4 CPU-test-s contended), `story_memory/` alone took 44.3 s (32 tests; `test_one_cut_writes_at_most_one_history_space` seeds 2,000 Messages and took 3.3 s uncontended / 13.2 s contended), and `requires_migration/` took 11.8 s (66 tests).
  - **`py-tests`:** took 31.5–69.0 s per gate run on 2026-12-13 (94–102 s under host load). A per-test profile on 2026-12-13 measured **1,107 tests across 40 files** (30.6 s warm / 102.4 s under load): two files accounted for ~64 % of total time — `test_machine_slot.py` (11.1 s warm / 19.2 s load; real-clock `0.3–1.2 s` timeout/hold sleeps + ~40 Python subprocesses) and `test_remove_worktrees.py` (8.1 s warm / 45.6 s load; 9 `git` subprocesses in `setUp()` plus `scripts/remove_worktrees.py:345,387,400` calling `LiveUse.read()` inside loops to scan `/proc` up to 16 times per test). `test_mutation.py` (2.1 s / 10.1 s) and `test_prepare_review_bundle.py` (1.7 s / 7.0 s) added hundreds more `git` spawns, and `unittest` ran all 40 files serially.

## Why the spec-to-test ratchet creates bloat (as of `chronicler-engine@1ba2812b`)

- **Known.** `scripts/validate_feature_spec.py` required every declared `#### Scenario X.Y` to have ≥1 tag and every test in `tests/http/` or `tests/browser/` (and every stub `check_*`) to carry a single-line tag naming one scenario. `tests/STRATEGY.md` ("Complete specs") required a scenario for every distinct response (success, refusal, error status) per route.
- **Known.** In the 2026-12-05 spec-first cut (`d259b339`), 919 unit and storage tests were deleted because `validate_feature_spec.py` did not pin them; in that same mutation matrix (`2c629fe0`), ~300 of 421 HTTP spec tests caught zero unique mutants, yet zero spec scenarios were merged or dropped.
- **Known.** `find_surface_violations` in `scripts/validate_feature_spec.py:224-253` barred `browser_*.md` scenarios from being covered in `tests/http/`, trapping pure HTML/template sweeps (like `slot_sweep.rs`, 13.0 s total / 7.95 s for one check) inside Playwright.
- **Known.** `build.py` left `build_args` empty on `integration` and `browser`, compiling all 9 test binaries for single-tier runs. `build.py clippy` also released the machine-wide `build` slot between `clippy` and `guardrails` (causing a 223 s slot wait on `1ba2812b`).

## Main bloat findings at `chronicler-engine@1ba2812b`

### Browser suite (`tests/browser/`, 49 runners / 254 checks)
- **Tier-3 misplacement and fragmentation (18 -> 5–6 tests possible):** 7–9 Tier-3 tests violated `tests/STRATEGY.md`'s UI placement rule (`prompt_presets.rs:100` `28.2`, `worlds.rs:51` `29.3`, `dashboard.rs:5` `16.5`, `games.rs:420,528,556,614` `27.17/27.23/27.24/27.25`, `options.rs:3` `26.2`). Three separate Tier-3 `autoplay.rs` tests and two `dashboard.rs` tests booted separate servers and browsers for slices of the same journey.
- **Under-batched Tier-2 runners (31 -> 6–9 runners possible):** 10 of 31 `run_*` runners executed 1–4 checks each, paying ~2.66 s of Chromium launch/teardown per runner.
- **Stub harness tax:** 236 `StubServer` starts, 245 `assert_screen_converged()` sweeps (6–8+ HTTP fetches each), synchronous 100 ms `stop_page_timer` sleeps in `start_current`, and `failure_display.rs:988` (`16.43`, 5.65 s) looping 34 `load_screen_now` round-trips (coupled to `data/settings.json` connection count).
- **Redundant Tier-2 scenarios (~35–50 checks cuttable):** 7 separate open-`#edit-dialog` load-survival checks, ~28 single-path `reportAnswer` error checks, 4 multi-tagged scenarios (9 checks for 4 IDs), 6 layout-only checks kept in `browser_*.md` instead of `layout.rs` (against `integration_test_standards.md:117-120`), 3–4 pure static HTML/template checks (`16.17`, `44.45`, `44.46`), and 23 exempt checks in `layout.rs` (35.6 s).

### HTTP integration suite (`tests/http/`, 583 tests)
- **Quarantine (`requires_migration/`, 66 tests, 1,966 LOC, 11.8 CPU-test-s):** ~53 duplicated existing tagged spec tests; only 1 XSS assertion (`fragment.rs:337`), 3 unique mutant-catchers (`worlds_fragment_handlers.rs:51,395,427`), and `single_user_message` HTTP coverage (`connections.rs:276,302,328`) needed migration or placement. `text_check.rs:28` held the only `sleep` loop in `tests/http/`.
- **Cross-spec & extractor duplication (~32–40 tests cuttable):** `screen.md` (`45.3, 45.4, 45.17, 45.20, 45.23`) already swept Game-bound routes for stale-Game/busy/bad-message refusals, while individual feature specs repeated standalone tests; typed-name/duplicate-name/error-fragment rules repeated 12+ times.
- **Unit-exempt logic at HTTP tier (~16–22 tests):** `game_rules::apply` (`1.15–1.17`), `parse_options` (`24.10`), `failure_body_head` (`38.3, 38.5, 38.7`), `HarperTextChecker` (`1.19–1.20`), and pure cut/budget/ceiling/image-stripping checks in `story_memory/` (`46.11, 46.13, 46.14, 46.26, 46.27`) violated `tests/STRATEGY.md`'s unit-test exception list.
- **Multi-boot loops & `SettingsTestGuard`:** `races.rs:1171` (12 boots), `answer_words.rs:671` (12 boots), `changes.rs:175` (12 boots), `changes.rs:266` (6 boots); 115 uses of `SettingsTestGuard` (see pending issue 49). `tests/storage/` (18 tests) and `tests/bootstrap/` (5 tests) were lean.

## Links

- [Map: Lean and fast integration and browser tests](../../wayfinder-maps/test-suite-lean/map.md) (charted 2026-12-13, build-included; absorbs issues 20 and 49)
- [Effort: test quality](../work-streams/test-quality.md)
- [Effort: build and test speed](../work-streams/build-and-test-speed.md)
- [Issue 20 (drain requires_migration quarantine)](../../issues/closed/20-drain-requires-migration-quarantine.md)
- [Issue 37 (run only reachable tests)](../../issues/pending/37-feature-run-only-the-tests-a-change-can-reach.md)
- [Issue 49 (`SettingsTestGuard` guards nothing)](../../issues/closed/49-chore-settings-test-guard-guards-nothing.md)
