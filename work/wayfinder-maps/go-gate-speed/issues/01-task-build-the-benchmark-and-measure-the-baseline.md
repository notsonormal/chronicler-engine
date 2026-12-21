# Task: build the benchmark and measure the baseline

Type: task
Status: claimed

## Question

Where does the time of the full Go gate go today, step by step and test by test, and what command lets every later experiment compare itself with a baseline on a shared, noisy machine?

## Context

- The map's [Notes](../map.md#notes) hold the repo rules, the branch rules and the measuring rules. Read them first.
- Known numbers [K, go-port ticket 35 Answer]: at Go `346d68d` the full gate took 307 s under load 5.7–6.3; the browser step alone took 155.5–159.0 s; `--no-browser` took 91–115 s warm. The [browser speed research](../../go-port/assets/browser-speed-research.md) has a per-test breakdown at Go `dfdd654`, before ticket 35's changes.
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
