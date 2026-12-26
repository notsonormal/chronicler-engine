# Task: build the benchmark and measure the baseline

Type: task
Status: resolved

## Question

Where does the time of the full Go gate go today, step by step and test by test, and what command lets every later experiment compare itself with a baseline on a shared, noisy machine?

## Context

- The map's [Notes](../map.md#notes) hold the repo rules, the branch rules and the measuring rules. Read them first.
- Known numbers [K, go-port ticket 35 Answer]: at Go `346d68d` the full gate took 307 s under load 5.7–6.3; the browser step alone took 155.5–159.0 s; `--no-browser` took 91–115 s warm. The [browser speed research](../../../wayfinder-maps/go-port/assets/browser-speed-research.md) has a per-test breakdown at Go `dfdd654`, before ticket 35's changes.
- `scripts/gate.sh` runs its steps one after another and prints the time of each step. `tests/browser/run.py` accepts Playwright arguments such as `--reporter=json`.
- What an agent waits for is the gate after a small code change, not after no change: `go test` caches results, so a gate with no change measures less than an agent sees.

## Steps

1. Create the branch `speed/integration` from Go `main` `346d68d` in a worktree, and push it.
2. Write the benchmark on that branch, in `scripts/` of the Go repo. It takes the path of a checkout, so it can measure any worktree. It records, per run: each gate step's time, the per-test times of the browser step, the load before and after, the cgroup CPU throttling (`/sys/fs/cgroup/cpu.stat`), the peak memory of the process tree, and the CPU-seconds of the process tree (user plus system). It can alternate two checkouts (A, B, A, B, ...) for N rounds and print the median and spread of each. Raw output goes to the evidence folder named in the map.
3. Define the scenarios it measures, and justify them in the Answer: at least (a) the full gate after a small edit to a widely imported package, so that `go test` must rebuild and re-run most packages, and (b) the browser step alone. Restore the edit after each run.
4. Measure the baseline at the tip of `speed/integration`: at least 3 runs of each scenario.
5. Break the time down: each Go step, and within `go test -race` the compile, link and run time of the slowest packages; within the browser step, the fixed cost per test (engine start, page load, first screen), the test bodies, and the slowest 20 tests. Name the 10 largest costs.

## Done when

1. The benchmark is committed and pushed on `speed/integration`, and it passes `./scripts/public_check.sh`.
2. The Answer gives the command, the scenarios, the baseline table, and the 10 largest costs with their seconds.
3. The raw data is in the evidence folder.

## Answer

Claims: **[K]** known (a measurement file or a commit), **[I]** inferred, **[G]** guessed. Evidence folder `E` = `~/.local/share/chronicler-evidence/go-gate-speed/baseline-346d68d/`.

### The benchmark

- Branch `speed/integration`, pushed to `origin`, from Go `main` `346d68d`; worktree `/workspace/worktrees/chronicler-engine-go/speed-integration`. Tip **`97a5683`** [K]. Commits: `a252c75`, `effe861`, `2207700`, `97a5683`. Files: `scripts/gate_bench.py`, `scripts/gate_bench_reporter.cjs` (a Playwright reporter), and a section "Gate Benchmark" in `ENVIRONMENT.md`. `./scripts/public_check.sh`: **`public_check: no finding`, exit 0** on the tip [K]. (`--history` reports 40 findings; that is the old history, not this branch's files. I did not check how many were there before.) The baseline runs below used tool commit `2207700`; `97a5683` only added report output [K].
- The command, for every later experiment (baseline checkout A, variant checkout B, alternating A, B, A, B, ...):

```sh
export PATH="$HOME/.local/go/bin:$HOME/.local/share/mise/shims:$PATH"
python3 scripts/gate_bench.py run --scenario gate --scenario go --scenario browser \
    --a <baseline worktree> --b <variant worktree> --label-a baseline --label-b <name> \
    --rounds 3 --out ~/.local/share/chronicler-evidence/go-gate-speed/<experiment>
python3 scripts/gate_bench.py report <that folder> [--top 20]     # prints the tables again
python3 scripts/gate_bench.py profile-go --checkout <worktree> --out <folder>   # go test -race per package
python3 scripts/gate_bench.py summarize-go <folder>/go-test-race.actiongraph.json
```

  Options: `--scenario` (repeatable: `gate`, `go`, `browser`), `--a`, `--b` (omit for one checkout), `--label-a/--label-b`, `--rounds N` (per scenario; runs append to `--out` and the round numbers continue), `--warmup` (a run that the tables leave out), `--edit-package` (default `internal/domain/ident`), `--no-edit`, `--out`. A difference counts when `|median(B) - median(A)|` is larger than the spread (max - min) of both; `report` prints this as "counts" or "within noise". Runs that fail are listed with the failing tests and left out of the statistics. Run one command per call of 1200 s at most: one gate round takes about 260 s.
- Per run (`runs.jsonl`, plus `<scenario>-<label>-<round>.log` with a time stamp per output line, `.samples.jsonl` every 0.5 s, `.browser.json` per-test data): commit and dirty flag; wall time (the time waiting for a slot is not in it); time of each gate step and the cgroup CPU used during it; CPU-seconds of the process tree (`cpu_s`, the larger of the kernel's account of reaped children and the sum of sampled per-process CPU; the user/system split of the reaped part is shown beside it); load average before, after and the mean during; the change of `/sys/fs/cgroup/cpu.stat` (throttled time and periods, CPU used by the whole cgroup, and "others' cpu" = cgroup CPU minus the tree's, which also holds the tree's processes that live under 0.5 s); peak resident memory of the tree and peak anonymous memory of the cgroup; slot wait. The tree follows Chromium, which starts sessions of its own: a first version that followed the session missed it (memory 933 MB instead of 2.2 GB, CPU 191 s instead of 311 s) [K, `E/smoke`, `E/smoke2`; the v0 runs are in `E/runs-v0-session-sampler`].
- The browser reporter, with no test edited, records per test: the fixtures before the test, the time from test start to the first navigation (engine start and data copy), the first `page.goto`, the first expect after it (first screen), teardown, and the rest.
- Each run holds the gate slot (`gate`, `go`) or the browser slot (`browser`) itself, before the clock starts, so a gate of another agent cannot overlap it; it sets the `_HELD` variables so the scripts do not lock a second time. A slot taken inside the run (the gate's browser slot) is parsed from `run.py`'s output and taken out of the wall time.

### The scenarios, and why

- **The small edit** (all scenarios): a new file `internal/domain/ident/gate_bench_nonce.go` with an init function that stores a string that is new in every run; removed after each run, also on failure. `ident` is a dependency of 105 of the packages and test variants that `go list -test ./...` lists [K], is not in the traced list of `should_run_traces`, and passes lint and the guardrails with the file present [K]. The first version declared a constant. That fails the purpose: the export data changes, so everything recompiles, but the linked test binaries stay identical, so `go test` reuses its cached results. Measured on that version: `go` took 89 s, the full gate 237 s, `go test -race` 36 s [K, `E/runs-v1-const-edit`, `E/profile-go-const-edit-warm`]. With the init function all 48 test binaries change and re-run: `go` took 111 s, the full gate 258 s, `go test -race` 60 s [K, `E/runs`]. So a gate "after a change that matters" is 22 s longer than "after a change that the tests cannot see", and the benchmark measures the first.
- **`gate`**: `scripts/gate.sh`, all steps. This is what an agent waits for before a merge.
- **`go`**: `scripts/gate.sh --no-browser`. Cheaper for the many experiments that only touch Go steps; it has no browser noise.
- **`browser`**: `tests/browser/run.py` alone, with the per-test reporter. It is the scenario for browser experiments. The edit makes `go build` of the engine in the global setup do real work, as in the gate.
- First use of a machine: the Go build cache did not exist when I started [K, `~/.cache/go-build` missing], so the first `go test -race` took 152 s and `modernc.org/sqlite/lib` compiled for 37.8 s [K, `E/profile-go-cold-cache`]. Run one `--warmup` round on a fresh cache; every number below is warm.

### Baseline at the tip of `speed/integration` (Go `346d68d` plus the benchmark)

Median (min-max, spread), seconds. `gate`: 6 runs, 3 passed (rounds 1, 3, 5), 3 failed in the browser step. `go`: 3 of 3. `browser`: 3 of 3 here (plus 4 of 4 earlier with the const edit). Machine: load 4.1-6.7, cgroup throttling 32-62 s per run, others' CPU in the `go` scenario 23 s (the quietest; the cgroup CPU of the whole machine was not idle). [K, `E/runs/report.md`, `E/runs/runs.jsonl`]

| measure | `gate` (n=3) | `go` (n=3) | `browser` (n=3) |
|---|---|---|---|
| wall | 258.0 (255.4-263.8, spread 8.4) | 111.5 (110.8-112.8, 2.0) | 154.8 (154.1-167.2, 13.2) |
| CPU of the process tree (user+sys) | 507.9 (506.4-510.4, 4.0) | 258.7 (257.9-259.0, 1.1) | 318.8 (317.3-320.4, 3.1) |
| throttled by the cgroup | 62.5 (61.4-68.3, 7.0) | 32.6 (32.2-34.2, 2.0) | 35.3 (34.5-46.2, 11.8) |
| load1 mean | 4.7 (4.4-4.7, 0.3) | 4.1 (4.1-4.4, 0.3) | 6.7 (6.1-6.9, 0.8) |
| peak memory of the tree (RSS sum, MB) | 2213 (2177-2248) | 1384 (1383-1520) | 2246 (2153-2257) |

Steps (wall seconds):

| step | `gate` | `go` |
|---|---|---|
| drift check | 0.3 (0.3-0.4, 0.1) | 0.4 (0.4-0.4, 0.0) |
| public check | 4.2 (4.1-4.5, 0.4) | 4.6 (4.3-4.7, 0.4) |
| gofmt and go vet | 8.6 (8.3-10.2, 1.9) | 8.6 (8.4-8.7, 0.4) |
| golangci-lint | 16.4 (16.2-19.1, 2.9) | 16.1 (16.0-16.5, 0.5) |
| go test -race | 60.2 (59.5-60.6, 1.2) | 61.0 (60.8-62.0, 1.2) |
| rapid property suites | 20.1 (20.0-20.6, 0.6) | 20.4 (20.1-21.4, 1.3) |
| diagram staleness check | 0.1 | 0.1 |
| trace validation | skipped (no traced package changed) | skipped |
| browser tests | 148.2 (146.7-148.4, 1.7) | not run |

The gate's steps add up to its wall time (258.1 s). The gate here took 258 s against 307 s in the earlier note: warm cache and load 4.7 instead of 5.7-6.3 [I].

**Flakes [K, `E/runs/report.md`, `E/runs-v0-session-sampler`, `E/smoke`]:** retries are 0, and the browser step failed in 3 of the 6 recorded gate runs, always `dashboard_part2.spec.ts:65` (a check answer whose swap throws leaves the command form dead and the screen loading, 5.9 s timeout on `#submit-btn` enabled). In the heavier-loaded first series (load 6-7, others' CPU 190-220 s) the failures also hit `dashboard_part1.spec.ts:340`, `screen_more.spec.ts:749` and `games.spec.ts:268`. Browser-alone runs passed 7 of 7 (load 3.5-7). So the failure rate in the gate is higher than alone [K], and I do not know why: the gate runs the browser step right after `go test -race` and the rapid suites [guessed: warm caches of Chromium, memory pressure, or the cgroup budget that the Go steps spent]. The map's goal of "no flakes" starts with this test.

### Breakdown

**`go test -race ./...`** (60.2 s in the gate; `profile-go` with the same edit: 61.2 s wall, 139 s CPU, graph span 60.2 s) [K, `E/profile-go/summary.md`]. Sum of action times: 48 test runs 85.2 s, 55 compiles 42.1 s, 34 links 22.0 s, 55 vets 4.7 s. The chain that the run waited for: `ident` and a few small packages, then compile of `internal/scenarios_test` **11.9 s**, link 1.0 s, test run of `internal/scenarios` **10.8 s**. The slowest packages (compile / link / run / vet, seconds):

| package | compile | link | run | total |
|---|---|---|---|---|
| internal/adapters/storage/sqlite | 2.1 | - | 17.2 | 19.5 |
| internal/scenarios (tests) | 11.9 | 1.0 | 10.8 | 24.4 incl. vet 0.7 |
| internal/guardrails | - | - | 10.1 | 10.1 |
| internal/adapters/http/server | 3.3 | - | 1.5 | 5.1 |
| internal/testkit/storesuite | 3.5 | - | 1.1 | 4.8 |
| internal/adapters/textcheck/harper | - | - | 4.3 | 4.3 |
| internal/bootstrap | 0.7 | - | 3.2 | 4.1 |
| internal/adapters/llm | 0.6 | - | 3.3 | 4.0 |
| internal/application/jobsteps | 2.1 | - | 1.4 | 3.8 |

The CPU of the step is 139 s: on 3 CPUs the floor is 46 s [I], so the step is CPU-bound as well as chain-bound.

**The other Go steps** are known only as step totals (the rapid suites run `go test -race` and `go test` again; lint and vet were not split) [K].

**Browser step** (browser scenario, 219 tests on 2 workers, medians over 3 runs; sums over the 219 tests; `E/runs/report.md`, `E/runs/browser-baseline-*.browser.json`):

| part | sum of test time (s) | share | per test | wall (sum / 2 workers) [I] |
|---|---|---|---|---|
| sum of all test durations | 292.9 (286.6-314.0) | 100% | 1.34 s | 146.5 |
| fixtures before the test (browser, context, page) | 13.3 | 5% | 61 ms | 6.7 |
| test start to first navigation (engine start, data copy) | 17.2 | 6% | 79 ms | 8.6 |
| first `page.goto` | 24.4 | 8% | 111 ms | 12.2 |
| first screen (first `expect` after it) | 20.5 | 7% | 94 ms | 10.3 |
| teardown (pages, engines killed, folders removed) | 7.7 | 3% | 35 ms | 3.9 |
| **fixed cost per test, total** | **83.1** | **28%** | **379 ms** | **41.5** |
| test bodies after the first screen | 209.9 | 72% | 0.96 s | 105 |
| before the first test: `go build` of the engine and the Playwright start | 7.4 (5.9-8.4) | - | - | 7.4 |

Worker imbalance is 0.5 s (down from 21.7 s at `dfdd654`). "Engine start and data copy" is the span before the first navigation and also holds any request the test body makes before it, so it is an upper bound [I]. Tests that never navigate add zero to the last three fixed-cost rows.

Slowest 20 tests (median s over 3 runs; the full table with the ranges is in the report): 1 `rewrite.spec.ts:117` 10.51; 2 `story_log.spec.ts:914` 4.78; 3 `story_log.spec.ts:714` 4.52; 4 `dashboard_part2.spec.ts:1606` 3.78; 5 `rewrite.spec.ts:501` 3.71; 6 `characters.spec.ts:218` 3.52; 7 `dashboard_part1.spec.ts:22` 3.52; 8 `story_log.spec.ts:1019` 3.36; 9 `screen.spec.ts:392` 3.29; 10 `dashboard_part2.spec.ts:1182` 3.27; 11 `screen_more.spec.ts:263` 3.07; 12 `personas.spec.ts:135` 3.04; 13 `dashboard_part2.spec.ts:309` 2.96; 14 `prompt_presets.spec.ts:68` 2.94; 15 `dashboard_part1.spec.ts:490` 2.87; 16 `options.spec.ts:110` 2.82; 17 `autoplay.spec.ts:90` 2.79; 18 `dashboard_part2.spec.ts:542` 2.70; 19 `dashboard_part2.spec.ts:913` 2.70; 20 `llm_messages.spec.ts:43` 2.67. The top 20 add up to 71 s of the 293 s [I], and the first alone is 10.5 s (it holds a mock delay [guessed from the research note]).

### The 10 largest costs of the full gate (258 s)

Wall seconds on the gate's critical path; the browser rows divide a sum over tests by the 2 workers, so they are estimates [I]. The rows do not overlap and add up to 255 s of the 258 s.

| # | cost | seconds |
|---|---|---|
| 1 | Browser test bodies after the first screen (219 tests, 2 workers) | ~105 |
| 2 | `go test -race` (largest parts: `scenarios` compile 11.9 + link 1.0 + run 10.8 on the waited-for chain; SQLite adapter tests 17.2 of CPU-run; `guardrails` run 10.1) | 60.2 |
| 3 | Rapid property suites (two `go test` runs, not split) | 20.1 |
| 4 | `golangci-lint` | 16.4 |
| 5 | Browser: first `page.goto` of each test | ~12.2 |
| 6 | Browser: wait for the first screen of each test | ~10.3 |
| 7 | Browser: engine start and data copy of each test | ~8.6 |
| 8 | `gofmt` and `go vet` | 8.6 |
| 9 | Browser: `go build` of the engine and Playwright start | 7.4 |
| 10 | Browser: browser, context and page fixtures of each test | ~6.7 |

Next: public check 4.2, browser teardown ~3.9. Cuts for the experiment tickets that this points at [I]: the browser step is 57% of the gate and its fixed per-test cost is 28% of test time; `go test -race` is led by one chain (the `scenarios` tests) and one CPU-heavy package (SQLite); and the flake of `dashboard_part2.spec.ts:65` must be understood before any browser change can pass "3 full runs in a row".

### Evidence

- `E/runs/` (the baseline): `runs.jsonl`, `report.md`, 12 `.log`, `.samples.jsonl`, 3 `.browser.json`.
- `E/profile-go/` (`summary.md`, `go-test-race.actiongraph.json`, `go-test-race.log`, `go-test-race.run.json`); `E/profile-go-cold-cache/` (first run on an empty cache); `E/profile-go-const-edit-warm/` (constant edit, tests cached).
- `E/runs-v1-const-edit/` (the constant-edit runs: 4 `gate`, 3 `go`, 4 `browser`, with a complete `runs.jsonl`), `E/runs-v0-session-sampler/` (a first sampler that missed Chromium; its `runs.jsonl` for the gate was overwritten by a mistake of mine, the logs remain), `E/smoke/`, `E/smoke2/` (first trials).
- Sources: Go branch `speed/integration` at `97a5683`.
