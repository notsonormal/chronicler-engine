# Task: start the next engine before the test needs it

Type: task
Status: resolved
Blocked by: 01

## Question

Can each worker start the next test's engine while the current test runs, so that `launch()` gets an engine that is already serving? And where do the 135 ms from spawn to "serving" go, when `bootstrap.Build` takes only about 19 ms?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Engine start, from spawn to the `msg=serving` log line, took 135 ms median per test, 29.6 s of test time in total, at Go `dfdd654` [K, [browser speed research](../../../wayfinder-maps/go-port/assets/browser-speed-research.md)]. After go-port ticket 35, `bootstrap.Build` takes about 19 ms [K]. The rest of the 135 ms is not explained yet.
- Step 1: profile the start (process start, Go runtime start, SQLite open, listen, log line, and the parse in `tests/browser/support/engine.ts`) and cut what you can without changing the engine's behaviour.
- Step 2: a worker-scoped pool in `tests/browser/support/` keeps one engine ready for the default launch options. A test with other options starts its own. Each test still gets a fresh engine, data folder and SQLite file.
- Label: same coverage.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the start-time profile.

## Answer

**Verdict: drop the pool.** It saves no wall time and costs CPU, because the browser step is bound by the CPU [K, `engine-start/pool`]. The engine start does no needless work that is worth a Go change [I, from the profile below]. Label: same coverage.

Branch `speed/engine-start` of the Go repo, tip `d74a475`, pushed; `speed/integration` `d1a3fbd` is merged into it. The pool was measured from `158747b`. Raw data: `~/.local/share/chronicler-evidence/go-gate-speed/engine-start/`.

### Where the engine start goes, at `158747b`

The 135 ms of the context is gone. Spawn to `msg=serving` is 41 to 62 ms on a lightly loaded machine [K, instrumented binary, 60 starts per run]. The instrumentation was temporary, so only these figures stay.

| part | ms, median |
|---|---|
| copy of `data/` | 8.5 to 13 |
| spawn call | 2 to 3 |
| process start to `main` (package init is 4.8 of it, `goldmark` 2.4) | 8 to 11 |
| load of the shipped data | 5 to 6 |
| SQLite open and WAL | 1 to 4 |
| migrations of a new database | 11 to 12 |
| wiring and first Game | 7 to 10 |
| routes | 4 to 6 |
| kill | 3 to 4 |
| removal of the folder | 1.5 to 4 |

One transaction for all migrations gave no gain in a microbenchmark [K, not committed]. A lazy `goldmark` could give at most about 0.3 s of wall per run, and a database migrated once and then copied at most about 1.2 s [I]. Neither was built.

### The pool

`b652158` gave each worker one ready engine for the default launch options, with the script posted to the control listener. `56f91d6` reverts it.

| round | wall base / pool, s | CPU base / pool, s |
|---|---|---|
| 1 | 83.5 / 86.8 | 168.7 / 185.4 |
| 2 | 88.2 / 94.4 | 174.0 / 186.5 |
| 3 | 91.9 / 99.3 | 178.7 / 190.1 |

Raw difference within each round: wall **+5.6 ± 1.2 s**, CPU **+13.5 ± 1.6 s** [K]. At equal CPU use of others `report` says wall -0.0 ± 1.1 s, CPU +9.8 ± 2.1 s; that figure favours a pool, so the raw one counts. The wait before the first navigation fell (17.4 to 8.2 s of test time in round 1), but page load and the first screen grew.

### A killed worker

The branch had its own commit for this (`da035df`, `setpriv --pdeathsig`). `speed/integration` got the same change, and the merge takes its form, so the branch now adds nothing here. After a `kill -9` of the run's processes, `158747b` leaves 1 engine and the branch leaves 0 [K]. The form on `speed/integration` calls `setpriv` on every system, so the browser tests no longer start off Linux [I].

The final numbers and the checks are in [ticket 05](05-task-cut-the-per-test-file-setup.md).
