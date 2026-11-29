# Issue 36 measurements: one integration test binary

Issue: `work/issues/closed/36-chore-merge-the-integration-test-roots-into-one-binary.md`. Measured 2026-11-29 in a detached worktree (`tmp/wt-36`, from HEAD 22ffc107). The main checkout was not changed and nothing was committed.

## Result (known, measured)

All times are wall seconds after the same one-line edit to `src/domain/model/tail.rs` (a new `pub const MEASURE_RUN: u32 = <n>;` at the end of the file, so the lib really recompiles). The times exclude the wait for the build slot.

| Layout | Full test build (`cargo test --no-run`) | Narrow loop of one http test (`python build.py test-pattern <name> --test-target http` or `integration`) |
|---|---|---|
| BEFORE: 9 test targets (lib, bin, architecture, guardrails, storage, bootstrap, http, browser, llm) | **13.25 s** median of 4 (14.56, 13.41, 13.09, 12.14) | **6.67 s** median of 4 (6.92, 6.53, 6.62, 6.72) |
| B1: storage, bootstrap, http, llm in one `integration`; browser, architecture, guardrails stay | **11.09 s** median of 3 (11.18, 11.09, 10.76) | **7.45 s** median of 4 (7.51, 7.65, 7.28, 7.39) |
| B2: B1 plus browser in `integration` | **10.12 s** median of 3 (9.93, 10.93, 10.12) | **8.66 s** median of 4 (8.90, 8.32, 8.91, 8.42) |

Reading:

- B1 saves 2.2 s (17 %) on the full test build, not the 8 s that the issue guessed. The narrow loop costs 0.8 s (12 %) more.
- B2 saves 3.1 s (23 %) on the full build. The narrow loop costs 2.0 s (30 %) more.
- The saving is small because the machine has 4 CPUs and cargo already links the test targets in parallel. The critical path is the lib (about 3.2 s to its rlib) followed by the longest link (see the unit durations below).
- The "full test build" in the issue (16.6 s) and in my BEFORE run (13.25 s) differ by machine load. Both runs had a load average of 4 to 7 on 4 CPUs, because `cargo-mutants` (ticket-11) ran in another worktree all the time. Slot waits were 0 to 182 s. The wall time starts after the slot was acquired.
- Each timed run was a warm, one-edit rebuild. The very first build of each new layout (26.39 s B1, 31.99 s B2) compiled the new test root cold. Those two runs are listed below and are excluded from the medians.
- The test count did not change: `nextest` reports 1 passed + 2112 skipped = 2113 tests in the BEFORE layout and again in B2 (all binaries, same pattern).
- The time of the whole test run (all 2113 tests) was not measured. nextest runs each test in its own process, so I expect the merge to change it little (guessed).

## Every run

`wall` = seconds after the slot was acquired. `slot wait` = seconds waiting for the slot. `load` = 1-minute load average (4 CPUs) before and after the run. Raw data: `runs.jsonl`. The driver is `measure.py` (it takes the slot with `scripts/build_slot.py`, as `build.py` does, and sets the same lld linker variable). The narrow loop numbers are the step time that `build.py` prints, so they include 0.1 to 0.25 s of test run.

| Layout | Kind | Run | Wall s | Slot wait s | Load before / after | Note |
|---|---|---|---|---|---|---|
| before | build_all | 1 | 14.56 | 166.1 | 6.6 / 5.7 | |
| before | build_all | 2 | 13.41 | 10.0 | 5.4 / 5.4 | |
| before | build_all | 3 | 13.09 | 0 | 5.4 / 5.2 | |
| before | build_all | 4 | 12.14 | 0 | 5.2 / 5.4 | |
| before | build_all `--timings` | 5 | 12.65 | 0 | 5.1 / 5.1 | timings HTML, not in the median |
| before | narrow (http) | 1 | 6.92 | 2 | 5.4 / 4.8 | |
| before | narrow (http) | 2 | 6.53 | 74 | 4.8 / 5.6 | |
| before | narrow (http) | 3 | 6.62 | 63 | 5.6 / 5.4 | |
| before | narrow (http) | 4 | 6.72 | 0 | 5.4 / 5.1 | |
| b1 | build_all | cold | 26.39 | 48.1 | 4.3 / 5.6 | first compile of the new layout, excluded |
| b1 | build_all | 1 | 11.18 | 24.1 | 5.3 / 5.8 | |
| b1 | build_all | 2 | 11.09 | 0 | 5.8 / 5.5 | |
| b1 | build_all | 3 | 10.76 | 0 | 5.5 / 5.6 | |
| b1 | build_all `--timings` | 4 | 10.17 | 0 | 4.8 / 4.7 | timings HTML, not in the median |
| b1 | narrow (integration) | 1 | 7.51 | 15 | 5.3 / 5.5 | |
| b1 | narrow (integration) | 2 | 7.65 | 66 | 5.5 / 5.9 | |
| b1 | narrow (integration) | 3 | 7.28 | 10 | 5.9 / 4.9 | |
| b1 | narrow (integration) | 4 | 7.39 | 6 | 4.9 / 4.8 | |
| b2 | build_all | cold | 31.99 | 0.5 | 7.0 / 5.0 | first compile of the new layout, excluded |
| b2 | build_all | 1 | 9.93 | 84.1 | 5.1 / 4.3 | |
| b2 | build_all | 2 | 10.93 | 0 | 4.3 / 4.9 | |
| b2 | build_all | 3 | 10.12 | 0 | 4.9 / 4.9 | |
| b2 | build_all `--timings` | 4 | 10.31 | 182.3 | 4.4 / 4.0 | timings HTML, not in the median |
| b2 | narrow (integration) | 4 failed runs | none | | | nextest refused: `.config/nextest.toml` overrides name `binary(browser)`, which no longer exists. Fixed in the worktree (see "B2 needs"), then re-run |
| b2 | narrow (integration) | 1 | 8.90 | 156 | 4.8 / 7.3 | |
| b2 | narrow (integration) | 2 | 8.32 | 120 | 7.3 / 4.6 | |
| b2 | narrow (integration) | 3 | 8.91 | 139 | 4.6 / 4.4 | |
| b2 | narrow (integration) | 4 | 8.42 | 12 | 4.4 / 4.4 | |

(`runs.jsonl` also holds the 4 failed B2 narrow runs, with their error text, and one B2 `--timings` row that is the same run as the table row.)

## Cargo timings and executable sizes

Timings HTML (copied out of the worktree, which is removed): `timing-before.html`, `timing-b1.html`, `timing-b2.html` in this folder. `timing_units.py` prints the unit table below.

`cargo build --timings` gives one duration per unit (compile and link together). It does not split out the link time (known). So "link" below is part of the unit duration, mostly link for the test targets (the issue says the same, known from an earlier timing).

Unit duration in seconds (start offset in brackets):

| Unit | BEFORE | B1 | B2 |
|---|---|---|---|
| lib (rlib, to the end of its codegen) | 3.15 | 2.94 | 3.89 |
| lib (test) | 6.22 | 6.05 | 6.64 |
| bin (test) | 0.51 | 0.53 | 0.50 |
| bin | 1.28 | 1.60 | 1.36 |
| architecture | 0.41 | 0.51 | 0.49 |
| guardrails | 2.37 | 2.79 | 2.30 |
| bootstrap | 2.46 | merged | merged |
| storage | 2.35 | merged | merged |
| llm | 2.64 | merged | merged |
| http | 5.03 | merged | merged |
| browser | 5.56 | 4.59 | merged |
| integration | n/a | 5.97 | 5.90 |
| Sum of the integration roots | 20.04 (bootstrap + storage + llm + http + browser) | 10.56 (integration + browser) | 5.90 |

Executable size in MB (from the cargo JSON, `measure.py`):

| Executable | BEFORE | B1 | B2 |
|---|---|---|---|
| lib tests | 86.5 | 86.5 | 86.5 |
| bin (the server) | 87.1 | 87.1 | 87.1 |
| architecture | 23.0 | 23.0 | 23.0 |
| guardrails | 66.2 | 66.2 | 66.2 |
| bootstrap | 94.5 | merged | merged |
| browser | 95.0 | 95.0 | merged |
| llm | 76.9 | merged | merged |
| http | 102.8 | merged | merged |
| storage | 60.8 | merged | merged |
| integration | n/a | 110.6 | 125.3 |
| Total of the rows above (the 6.0 MB bin-test executable is left out of every column) | 692.8 | 468.4 | 388.1 |

Why the gain is small: before the merge, the five roots cost 20 s of unit time, but they ran in parallel on 4 CPUs with the lib tests, so they stretched the wall time by about 2 to 3 s only. After the merge the wall time is bounded by the lib (3 to 4 s) and then one link of 5.9 s.

## The B1 layout (what I changed in the worktree)

Patch: `b1-layout.patch` (everything except the measurement edit of `tail.rs`). `b2-layout.patch` has B2. In short:

- A new root `tests/integration/main.rs` with `#[path]` includes. It holds the shared helpers once (`test_utils`, `fixtures`, `storage_ext`) and re-exports `SettingsTestGuard` and `TEST_PERSONA` at the crate root, so existing `crate::SettingsTestGuard` paths still work. It then includes `storage/mod.rs`, `bootstrap/mod.rs`, `http/mod.rs`, `llm/mod.rs` as modules.
- The four `mod.rs` files lose their own copies of the helper declarations.
- In `tests/http/` the paths `crate::support`, `crate::screen` and `crate::answer_words` become `crate::http::...` (about 40 files; mechanical `sed`). `crate::test_utils`, `crate::fixtures` and `crate::SettingsTestGuard` keep working unchanged.
- `Cargo.toml`: the `storage`, `bootstrap`, `http` and `llm` `[[test]]` entries become one `integration` entry.
- It compiled on the first try. The test names keep their module path (`http::actions::x`), but they now live in the binary `integration`, so any filter that names the binary `http`, `storage`, `bootstrap` or `llm` stops matching.

B2 also moves `browser` under `integration` (`pub use crate::test_utils::*;` in `tests/browser/mod.rs`) and drops its `[[test]]` entry. Cheap in code (4 lines). Not cheap for the tiers (below).

## What B1 would also need to touch (list only, not implemented)

- `.config/nextest.toml`: the three overrides name `binary(architecture)` and `binary(browser)`. B1 keeps both binaries, so they stay valid. The `llm` profile has no binary filter. (B2: the browser overrides must become `binary(integration) and test(/^browser::/)`. nextest rejects the whole config when a `binary()` name does not exist. I proved this: 4 runs failed until I changed it.)
- `build.py`:
  - `--test-target` accepts any binary name, so the name list in the help text and in `AGENTS.md` (line 379 and the warm-cost table, line 390) must say `integration` instead of `http`, `storage`, `bootstrap`, `llm`. A name filter by module (`-E 'test(/^http::/)'`) would be the way to keep a narrow run small.
  - `--llm-only` runs `... --test llm` (line 1441): it becomes `--test integration` with `-E 'test(/^llm::/)'`, or the ignored `llm` tests run beside the others.
  - `_INTEGRATION_CMD` (line 204) is `not binary(browser) and not binary(architecture) and not binary(guardrails)`: unchanged in B1. In B2 the browser tier needs `test(/^browser::/)` filters (lines 200 and 201, and the coverage filters at 1132 to 1141).
  - `scripts/build_history.py` TIERS: unchanged in B1.
- Python tests that pin the commands: `scripts/tests/test_build_cli.py` (lines 120, 508 to 538, 605), `scripts/tests/test_build_cli_summary.py` (143), `scripts/tests/test_build_cli_gate.py` (69 to 73, 108, 153).
- `scripts/check_test_structure.py`: it only reads `src/**/*_tests.rs` and `tests/` for inline test modules; I expect no change (guessed, I did not run it).
- `scripts/generate_tests_structure_index.py`: it groups `tests/AGENTS.md` by the top-level folder of `tests/`, which stays the same, but the new `tests/integration/` folder gets its own group; the "one binary per folder" wording in the header must change. Also `tests/AGENTS.md` and `tests/STRATEGY.md` mention the per-root binaries.
- Docs that name the binaries or the paths: `docs/diataxis/reference/coding_standards/integration_test_standards.md`, `guardrails.md` (generated from the standards sources), `tests/infrastructure/guardrails/layers.rs`, `test_hygiene.rs`, `test_hygiene_tests.rs` (they name `tests/<root>/` paths; check whether any reads `Cargo.toml` `[[test]]` names), `scripts/validate_seam_cases.py` (`tests/storage`), `scripts/validate_feature_spec.py` (`tests/http`, `tests/browser`): these read folders, which do not move, so I expect them to keep working (guessed).
- `scripts/build_report.py`, `scripts/tests/test_healthcheck.py`: they name test paths or binaries (not read in detail).
- Test-source rewrites: the `crate::support|screen|answer_words` to `crate::http::...` change in about 40 http test files, and the helper declarations of the four root `mod.rs` files.
- The comment in `Cargo.toml` above the `[[test]]` entries ("temporary home ... ticket 02") is stale and would be rewritten with the entry.

## Notes on method

- Edit: the tail of `src/domain/model/tail.rs` gets a new const each run, so the lib content changes and the lib and every test target rebuild.
- Full test build command: `cargo test --no-run --message-format json` with the lld linker variable of `build.py` and the slot held. This builds the same set of targets as `cargo nextest run` (lib tests, bin tests, bin, 7 or fewer integration roots).
- The narrow loop ran through `build.py test-pattern` itself, with the pattern `test_switch_swipe_leaves_the_game_idle_http`.
- The machine was loaded the whole time (load average 4 to 7 on 4 CPUs, from cargo-mutants in another worktree, which holds the slot in bursts). The medians use runs inside the slot, but the CPU load outside the slot is not controlled. The BEFORE and AFTER runs saw similar loads (table above), so I trust the direction and rough size, not tenths of seconds.
