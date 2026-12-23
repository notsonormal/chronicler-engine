# Task: run only the browser tests a change can reach

Type: task
Status: resolved
Blocked by: 01

## Question

How much gate time does a change-aware browser step save over a typical week of changes, and how often would it skip a test that the change could break?

## Context

- Read the map's [Notes](../map.md#notes) first. This is a **coverage trade** that the owner asked to try (2026-12-21).
- `scripts/gate.sh` already skips trace validation when no traced file changed (`should_run_traces`). Two levels to try:
  1. Skip the whole browser step when no file that it depends on changed. [Ticket 17](17-task-reuse-a-pass-for-unchanged-inputs.md) builds this, because it is the browser step's reuse key. A first replay with today's package list: about 13 of the 48 merges into Go `main` up to `346d68d` changed only docs, Go tests or guardrails [I, coordinator, 2026-12-21]. **Measured by ticket 17 on 2026-12-22:** level 1 skips the browser step on 6 of the 43 landings that had one, about 19 s per gate [I]. The 13 does not hold: with the engine's exact package list it is 8 of 48 [K].
  2. Run only the tests that reach a changed file. One way: build the engine with `go build -cover`, record which Go files each browser test runs (`GOCOVERDIR` per test), and record which `assets/` scripts it loads; then select the tests whose files changed. The map must be refreshed when tests change.
- Replay the Go repo's history: for each commit on `main`, which tests would have run, and how long the step would have taken. Count the commits where a skipped test would have failed, if any can be found.
- A related Rust idea: one-off issue [37](../../../issues/pending/37-feature-run-only-the-tests-a-change-can-reach.md).

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the replay table and what the trade loses.

## Answer

**Verdict: drop level 2. Label: coverage trade.** Choosing tests by what they reach is nearly safe for a change inside a function or a template, but the history of Go `main` almost never holds such a change alone. Over 137 commits that changed an input of the browser step, the record would have saved **1.4 s per commit** (3 commits), and over the 44 first-parent commits **0 s** [I, replay]. The idea was not built into the gate (step 5 of the work). Level 1 ([ticket 17](17-task-reuse-a-pass-for-unchanged-inputs.md)) is not affected.

Branch `speed/reachable-tests`, tip `af017b0`, pushed, from `speed/integration` `d1a3fbd`: 2 commits, 7 files, +524 −5 [K]. `public_check.sh`: no finding [K]. Evidence: `E` = `~/.local/share/chronicler-evidence/go-gate-speed/reachable-tests/`.

### What was built

- `scripts/gate_reach.py record` runs every browser test on a `-cover` build with one `GOCOVERDIR` per test, and stores the Go functions and templates that each test ran. A recording engine is stopped with SIGTERM instead of SIGKILL, so that it writes its coverage, and a test fails when its engine left none. **219 of 219 tests left data** [K, `E/record-tip.json`].
- `scripts/gate_reach.py select` picks tests for a changed function, template or spec file. Every other change runs all tests: a new, removed or unnamed thing, a declaration outside functions, a helper, script, style, data file or dependency, other tools or environment, or a record older than 7 days.
- Scripts, styles and data files are **not recorded per test**. Every page loads every script and stylesheet, and every test copies the whole `data/` [K, `assets/index.html`, `support/engine.ts`]. In the history, a script, style or data change was never the only thing that forced a full run [K, `E/history.txt`].

### Tests selected per changed unit (219 tests, record at the tip)

[K, `E/grain.txt`, `E/analysis/grain.py`]

| Grain | Units | Median tests | Quartiles | Min–max | 0 tests | ≤ 10 % | 22–109 | 110–218 | all 219 |
|---|---|---|---|---|---|---|---|---|---|
| Go file | 158 | 92 | 6–219 | 0–219 | 18 | 38 | 37 | 3 | 62 |
| Go function | 1492 | 6 | 1–92 | 0–219 | 354 | 527 | 336 | 10 | 265 |
| Go function that some test runs | 1138 | 30 | 3–100 | 1–219 | 0 | 527 | 336 | 10 | 265 |
| Template | 42 | 12 | 3–86 | 0–219 | 2 | 22 | 8 | 0 | 10 |
| File changed by a commit | 490 | 219 | 46–219 | 0–219 | 38 | 53 | 126 | 15 | 258 |
| Function or template changed by a commit | 635 | 56 | 4–219 | 0–219 | 82 | 179 | 157 | 6 | 211 |

The grain of a function is much finer than the grain of a file, so reach alone does not kill the idea. What kills it is what a commit holds, below.

### History replay

`E/analysis/history.py` and `replay.py`, Go `main` up to `a54a06c`. Times: 8.1 s of overhead plus the test seconds of the selection on 2 workers; the whole step is 80.7 s (`E/times-tip-1.json`). Reach is that of the record at the tip, so a function that is gone there picks no test: this favours the selection [I].

| Commits | Rules | Run all | Run some | Run none | Median tests | Mean step | Saved per commit |
|---|---|---|---|---|---|---|---|
| 44 first-parent | as built | 42 | 0 | 2 | 219 | 77.0 s | 3.7 s |
| 137 non-merge | as built | 100 | 14 | 23 | 219 | 60.7 s | 20.0 s |
| 44 first-parent | upper bound: new, removed and declaration changes cost nothing | 41 | 0 | 3 | 219 | 75.2 s | 5.5 s |
| 137 non-merge | same | 94 | 17 | 26 | 219 | 57.7 s | 23.0 s |
| 137 non-merge | and also gate scripts, linter config, lock files | 79 | 18 | 40 | 219 | 49.0 s | 31.7 s |

What saves the time under the rules as built (every commit not named here runs all 219):

| Kind | First-parent | Non-merge | Needs the record |
|---|---|---|---|
| Nothing that the engine or a test is made of changed | 2 commits, 3.7 s per commit | 22 commits, 13.0 s | no: a narrower reuse key in `gate_reuse.py` |
| Only spec files changed (tests run: 23, 23, 7, 5, 33, 67, 2, 2, 55, 33, 50, 8) | 0 | 12 commits, 5.7 s | no: run the changed spec files |
| Functions of the engine changed (tests run: 0, 4, 100) | 0 | 3 commits, **1.4 s** | yes |

- What forces the 41 of 44 first-parent commits that force a full run: a changed declaration outside functions (29 commits), a new function or template (26), a script, config or lock file (21), a new Go or template file (20), a removed function or template (14). One commit often has several [K, `E/history.txt`].
- The per-commit table is in `E/replay.md`.
- The replay counts commits. An agent also runs the gate on smaller uncommitted differences, such as one fixed function after a red gate. I did not measure how often, so the real saving may be higher [G]. A record also has to be kept fresh: the Playwright part of a recording run took 81.2 and 80.1 s [K], and the coverage build and reading the coverage come on top (not timed).
- Commits where a skipped test would have failed: none can be found, because each commit of `main` passed its gate [I].
- Of the two real catches of the browser step in [the gate's history](../assets/gate-step-catches.md), a bug in shared JavaScript and tests left behind by a feature, both changes would have run every test [I].

### Planted faults

29 faults, one at a time in a scratch checkout; every test ran on each (a run whose selection was "all" stopped after 8 failures) [K, `E/faults/`, `E/analysis/faults.py`]. "Skipped failures" are failing tests that the selection would not have run.

| id | area | fault | selected | failed | skipped failures |
|---|---|---|---|---|---|
| g01 | Go | delete of a free Persona names the wrong key | 1 | 1 | 0 |
| g02 | Go | wrong plural in the Worlds tree | 12 | 0 | 0 |
| g03 | Go | the changed words of a Draft are dropped | 11 | 1 | 0 |
| g04 | Go | one option too few | 16 | 6 | 0 |
| g05 | Go | Swipe switch goes one too far | 2 | 2 | 0 |
| g06 | Go | a failed write keeps no failure line | 11 | 11 | 0 |
| g07 | Go | the Connections warning is inverted | 22 | 0 | 0 |
| g08 | Go | a Draft counts as a request in the Rewrite chat | 4 | 0 | 0 |
| g09 | Go | move up does nothing | 1 | 1 | 0 |
| g10 | Go | no period after a settings error | 4 | 0 | 0 |
| g11 | Go | wrong class of the error fragment | 21 | 0 | 0 |
| g12 | Go | the missing-data line loses its lead | 4 | 0 | 0 |
| g13 | Go | the reading of a sure Quantifier is ignored | 51 | 0 | 0 |
| g14 | Go | the player never moves | 51 | 0 | 0 |
| g15 | Go | a panic in a background Job step | 51 | 45 | 0 |
| g16 | Go | no memory entry is read | 1 | 0 | 0 |
| g17 | Go | wrong name of a duplicated preset | 2 | 2 | 0 |
| g18 | Go | wrong provider selected in the connection form | 7 | 0 | 0 |
| g19 | Go | a constant: a declaration, not a function | all 219 | 0 | 0 |
| t01 | template | the new Room name is posted under another field | 2 | 2 | 0 |
| t02 | template | wrong text of a passed connection test | 3 | 0 | 0 |
| t03 | template | wrong button text in the Rewrite panel | 16 | 0 | 0 |
| t04 | template | unknown template function: the engine cannot start (template that 4 tests run) | 4 | 219 | 215 |
| t05 | template | unknown template function: the engine cannot start (template that no test runs) | 0 | 219 | 219 |
| j01 | page script | arrow down stays in place in the slash menu | all 219 | 2 | 0 |
| j02 | page script | the Rewrite close control does nothing | all 219 | 3 | 0 |
| h01 | shell page | the action input has another ID | all 219 | 8 (stopped at 8) | 0 |
| c01 | style | the Rewrite close control is hidden | all 219 | 0 | 0 |
| d01 | data | a World is renamed | all 219 | 3 | 0 |

- **Changes inside a function or template that still loads: 0 skipped failures** in 71 failing tests (g01–g18, t01–t03) [K].
- **The only misses: t04 and t05, 434 failing tests.** Cause: the engine parses every template at its start, so one template that does not parse stops every engine, also of the tests that never run it. `af017b0` closes this: after a template change, `select` loads the templates, and runs everything when they do not load. Checked with `select` on both faults, without a browser run [K]. In the whole gate the Go tests of `render` fail on both faults too, so the gate stayed red either way [K].
- 14 of the 29 faults made no browser test fail (g02, g07, g08, g10–g14, g16, g18, g19, t02, t03, c01). They say nothing about the safety of the selection. They do show what the browser suite does not see, for example that the player never moves (g14). I did not check whether the Go tests see them.
- **Reach is not stable.** Two records of the same code differ for 14 of 219 tests (114 functions, mostly error paths). For 5 of the 18 Go faults with a selection (g11–g15) the two records pick sets that differ by 2 to 6 tests. None of these faults made a skipped test fail [K, `E/record-tip-2.json`, `E/analysis/second_record.py`]. So a test that reaches a function only by timing can be missed.

### What the trade loses

- The random failures that a skipped test would have found, for good and bad: 4 of the 6 incidents of the browser step were test timing or harness [K/I, gate history].
- A test that reaches a changed function only sometimes, and is not in the record.
- A new way for a change to stop every test without running in it. One was found (templates) and closed; I cannot prove there is no other [G].
- Code to maintain: the record, the selector, a probe in the templates and a second way of stopping engines. The selector has no automated test of its own.

### Not done

No gate change, so no baseline and variant timing runs, no flake series and no full `gate.sh` run on the branch. `golangci-lint`, the guardrail tests and `tsc --noEmit` pass [K]. Peak memory: not measured.

### What would be worth doing instead

Two parts of the saving need no record: leave the Go files that the engine is not built from out of the reuse key (ticket 17 kept `internal/testkit/` in on purpose), and run only the changed spec files when nothing else changed. The second is a few lines in the browser step [I].
