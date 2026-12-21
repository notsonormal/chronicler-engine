# Map: Make the Go gate fast

Labels: wayfinder:map
Status: open

## Destination

The full Go gate (`scripts/gate.sh` in the Go repo) runs as fast as it can on `minipc`, and it has no flakes. Every reasonable way to cut its time has been tried on a branch and measured. The owner has ruled on each result, including each coverage trade. The chosen set is merged into Go `main`, or waits for the switch where it edits a frozen shared file. The work stops when each remaining idea saves less than about 5 s of gate time or adds a flake (owner, 2026-12-21).

## Notes

- **Why this map.** At Go `main` `346d68d` the full gate took 307 s under load: about 135 s of Go steps and about 170 s of browser tests (219 Playwright tests on 2 workers). That is about the same time as the Rust gate. The owner wants a clear cut, and he gave this map a week of agent time (2026-12-21). He chose a map of its own instead of more tickets on the [Go-port map](../go-port/map.md).
- **Owner decisions, 2026-12-21.**
  - Scope is the whole gate: the browser step first, then the Go steps, then the order and overlap of the steps.
  - Try every idea first and judge it after. An experiment may change what the gate proves (run only the tests a change can reach, reuse an earlier pass, move browser tests to Go HTTP tests, share one engine per worker). Each result carries a label: **same coverage** or **coverage trade**. The owner rules on the trades at the end.
  - Experiment branches may edit the frozen shared files (`docs/specs/`, `assets/`). Those edits never merge into Go `main` before the switch.
  - No hard target. A stretch goal is a full gate of about 2 minutes on a quiet machine [guessed reachable].
  - Playwright retries stay at 0. A browser change counts only after 3 full browser runs in a row pass with no failure.
  - Chromium and Playwright are not fixed. Survey newer engines and drivers, including AI-oriented ones, and try the best on real tests.
- **Inputs.** [Browser speed research](../go-port/assets/browser-speed-research.md) (per-test cost breakdown at Go `dfdd654`); the Answer of [go-port ticket 35](../go-port/issues/35-build-cut-browser-step-time.md) (what already landed at Go `346d68d`); the plans of go-port tickets [36](../go-port/issues/36-build-cut-browser-chromium-and-harness-overhead.md), [37](../go-port/issues/37-build-replace-browser-mock-delays-with-gates.md) and [38](../go-port/issues/38-task-rebalance-browser-test-pyramid-after-switch.md), which this map split into its tickets; the Go repo's `ENVIRONMENT.md` and `scripts/gate.sh`.
- **The Go repo.** `/workspace/chronicler-engine-go`, toolchain via `export PATH="$HOME/.local/go/bin:$HOME/.local/share/mise/shims:$PATH"`. Linked worktrees go in `/workspace/worktrees/chronicler-engine-go/<name>/`. Every branch name, commit, comment, test and doc there must pass `./scripts/public_check.sh` with 0 findings: never write a ticket number, `ticket`, `issue <n>`, `wayfinder`, `go-port`, `work/`, `/workspace` or `/home/` in the Go repo. The Go repo never gets a ticket or a `work/` path.
- **Branches.** [Ticket 01](issues/01-task-build-the-benchmark-and-measure-the-baseline.md) creates the integration branch `speed/integration` from Go `main` `346d68d`. Each experiment works on `speed/<name>` in its own worktree, branched from the tip of `speed/integration`, and pushes it to `origin`. The coordinator merges a kept experiment into `speed/integration`, so later experiments measure on top of it. Nothing merges into Go `main` until the owner rules ([ticket 19](issues/19-grilling-choose-what-goes-into-go-main.md)). A dropped experiment keeps its pushed branch.
- **Measuring.** Use the benchmark of ticket 01 (its Answer names the command). One timing run at a time on the machine: each run holds the gate slot (`scripts/gate_slot.py`) or the browser slot. Other agents share the 3-CPU quota, so alternate the baseline and the variant (A, B, A, B, ...), record the load and the cgroup CPU throttling of each run, and report the median and the spread. A saving counts when it is larger than the spread. Look at the difference within each A, B round too, because both runs of a round see about the same load. Keep a run that failed only on a test in the timing table, marked as failed: a rule that drops failed runs would favour a change that adds flakes. CPU-seconds vary less between runs than wall time (spread 1–4 s against 2–13 s in the baseline), so use them to judge a small CPU saving. Three traps from ticket 01: Chromium runs in a session of its own, so a tool that follows the process session misses it; `go test` reuses its cached results when an edit leaves the test binary unchanged; and an empty Go build cache makes the first `go test -race` take 152 s instead of 60 s, so run one `--warmup` round after `go clean -cache`. The "others' cpu" column is an estimate. The baseline of an experiment is the `speed/integration` commit it branched from.
- **Wall time and CPU time.** Each run also records the CPU-seconds of its process tree. Other agents share the CPUs, so a change that saves wall time by burning more CPU (more workers, steps at the same time) says so in its Answer with both numbers. The owner weighs it in [ticket 19](issues/19-grilling-choose-what-goes-into-go-main.md).
- **Which number decides.** Once steps overlap, the gate takes at least the larger of two limits: its CPU-seconds divided by 3 (169 s in the baseline), and its longest chain (the browser step, 148 s). A 2-minute gate needs both below 120 s. So an idea earns its place by cutting CPU-seconds or by shortening the browser step. Report both, and do not add up the wall savings of ideas that were measured alone.
- **Flakes need many runs.** Three clean runs in a row is the owner's minimum. It is weak proof: a test that fails in half of the runs passes it 12 % of the time, and one that fails in 10 % of the runs passes it 73 % of the time [I, arithmetic]. So every recorded browser run counts toward one failure tally per test, by scenario: `python3 scripts/gate_bench.py flakes <folder>...` prints the tally. In the baseline data, 7 of 16 gate runs and 1 of 9 browser-only runs had a random failure [K, ticket 24]. [Ticket 25](issues/25-task-prove-the-chosen-set-together.md) proves the final set with at least 20 gate runs.
- **Cheap first.** Judge a browser-step idea on browser-step runs first. Only an idea that survives earns the 3 clean full runs and a full-gate run.
- **The CPU limit.** The baseline gate uses 508 CPU-seconds [K, ticket 01]. On 3 CPUs that is at least 169 s of wall time, however the steps overlap [I]. A 2-minute gate needs about 360 CPU-seconds or less, so about 30 % of the CPU work must go. An idea that only removes waiting, or only overlaps steps, cannot reach the stretch goal alone.
- **Order after ticket 01 (three second opinions, 2026-12-21).**
  1. [Ticket 24](issues/24-task-fix-the-browser-tests-that-fail-at-random.md), because no browser experiment can be judged before it, with [ticket 14](issues/14-task-profile-and-cut-the-go-steps.md) beside it.
  2. [Ticket 12](issues/12-task-try-other-browser-tools-on-real-tests.md): the largest possible CPU cut. Its result decides what tickets 04, 07, 10 and 18 are worth, so they wait for it.
  3. The ideas that hold on any browser: [08](issues/08-task-replace-mock-delays-with-hold-gates.md), [09](issues/09-task-start-the-next-engine-early.md), [23](issues/23-task-start-browser-tests-from-prepared-state.md), then [22](issues/22-task-fold-browser-tests-that-share-setup.md). Tickets 05, 09, 10, 11 and 22 cut the same fixed cost per test (about 41 s of wall time in total), so their savings do not add up. Measure each one on top of the kept ones.
  4. [Ticket 15](issues/15-task-run-gate-steps-at-the-same-time.md) once ticket 14 is merged, because both edit `scripts/gate.sh`; then ticket 18 on the final overlap.
  5. Tickets 16, 17 and 21 need little timing, so they run beside the others.
- **The Answer of an experiment ticket** gives: the branch and commit, a table of baseline and variant times, the flake runs, peak memory where it changed, the verdict (keep or drop) with its reason, and the label (same coverage or coverage trade, with what the trade loses).
- **Machine.** `minipc`: 4 vCPUs visible, a 3-CPU cgroup quota, an 8 GiB memory cap, `/dev/shm` 1 GiB. Raw data goes in `~/.local/share/chronicler-evidence/go-gate-speed/`.
- **Evidence rules.** Mark each claim known, inferred or guessed. A known claim cites a commit or a measurement file.
- **Coordinator.** At most two experiments that run timing benchmarks work at the same time, so that their builds do not spoil each other's numbers. Read-only and web research tickets can run beside them.

## Decisions so far

<!-- one line per closed ticket -->

- [Build the benchmark and measure the baseline](issues/01-task-build-the-benchmark-and-measure-the-baseline.md) — the benchmark is `scripts/gate_bench.py` on `speed/integration` (`97a5683`); the full gate takes 258 s and 508 CPU-seconds with a warm cache: browser step 148 s, `go test -race` 60 s, rapid suites 20 s, lint 16 s. Test bodies are 72 % of the browser test time. `dashboard_part2.spec.ts:65` failed in 3 of 6 gate runs. At `229f16a` the benchmark also reports paired rounds, all runs, and a failure tally.
- [Classify the 219 browser tests](issues/03-task-classify-the-browser-tests.md) — only 10 tests (7 unsure) can leave Chromium, at most 30 with a coverage trade; 126 tests are safe to fold by shared setup, and 78 build their state through the UI. Moving tests out of the browser is a small lever; folding and prepared state are larger. Seconds wait for ticket 01.
- [Survey other browser engines and test drivers](issues/02-research-survey-other-browser-engines-and-drivers.md) — try Lightpanda (8 ms per new page against Chromium's 39 ms; approximate layout; AGPL-3.0) under the existing Playwright tests through CDP, then Obscura; other drivers keep Chromium, which is 73 % of the CPU, and AI browser agents do not fit regression tests ([report](assets/browser-tool-survey.md)).
- [Find what each gate step has caught](issues/20-research-find-what-each-gate-step-has-caught.md) — every step caught something in 63 parsed gate runs (2026-12-19 to 12-21) except the diagram check; the race detector itself never reported a race; the browser step caught 2 real failures and flaked 4 times in 11 runs ([table](assets/gate-step-catches.md)).

## Not yet specified

- **The final builds.** Which tickets carry the chosen changes into Go `main`, and which wait for the switch (spec and `assets/` edits). This graduates after [ticket 19](issues/19-grilling-choose-what-goes-into-go-main.md).
- **Coverage trades in the Go steps.** Running `-race` only on the packages that use concurrency, or running lint only on changed packages. Specify them once [ticket 14](issues/14-task-profile-and-cut-the-go-steps.md) shows what each Go step costs. [Ticket 20](issues/20-research-find-what-each-gate-step-has-caught.md) found no race report in three days, which makes `-race` on fewer packages the first candidate.
- **A full move to another browser tool.** If [ticket 12](issues/12-task-try-other-browser-tools-on-real-tests.md) finds a tool that is clearly faster on real tests, porting all 219 tests is a large piece of work of its own.

## Out of scope

- **The Rust gate (`python build.py`).** The Rust version retires at the switch.
- **`scripts/tla_verify.sh`.** It runs on demand, not in the gate.
