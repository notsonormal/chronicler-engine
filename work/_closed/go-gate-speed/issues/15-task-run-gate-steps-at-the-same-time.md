# Task: run gate steps at the same time

Type: task
Status: resolved
Blocked by: 01, 14

## Question

Does the gate finish sooner if steps run at the same time, for example the browser step beside `go test -race`, or `golangci-lint` beside the tests, within the 3-CPU quota and the 8 GiB memory cap?

## Context

- Read the map's [Notes](../map.md#notes) first.
- `scripts/gate.sh` runs every step one after another, and the browser step comes last. The browser step used about 1.9 of the 3 CPUs on a quiet machine, so it waits more than it computes [K, [browser speed research](../../../wayfinder-maps/go-port/assets/browser-speed-research.md)]. The browser step builds its own engine binary in `tests/browser/support/global-setup.ts`.
- Try several orders and overlaps, and measure the gate's wall time, the CPU throttling, the peak memory, and the browser flakes (3 full runs in a row with no failure for the kept order).
- [Ticket 14](14-task-profile-and-cut-the-go-steps.md) changed the starting point (`speed/integration` `b083bc5`). Look at three things again when steps overlap:
  - **Memory.** The Go steps now peak at about 2.9 GB, highest seen 3.5 GB, because of `GOGC=400`. The browser step peaks at about 2.2 GB [K, tickets 01 and 14]. Together that is up to about 6 GB of the 8 GiB cap [I], and other agents use the same cap. Compare with a lower `GOGC`.
  - **`go test -p`.** The gate runs 8 test binaries at once, which was measured with nothing else running. Beside the browser tests, try the default too, and watch the browser flakes.
  - **`GOGC` must not reach the browser tests.** `gate.sh` unsets it before that step, which works only while the steps run one after another.
- `speed/integration` (`f9cea20`) also skips a slow step that passed before with the same inputs ([ticket 17](17-task-reuse-a-pass-for-unchanged-inputs.md)). A pass is stored only if no input file changed while the step ran, so a step that writes into the checkout beside it would block that.
- Bash ignores `set -e` inside a function that runs under `if`. A step that is a function must return at each failure itself (`|| return`), or the gate passes with a failed command.
- The split browser suite of [ticket 29](29-task-bring-the-split-suite-onto-the-current-branch.md) will change the browser step: about half the CPU. Build now, and do the final measurement on that suite.
- Overlap changes what fails first. If it costs nothing, let the cheap checks (guardrails, format, public check) report first, because they catch many real failures ([ticket 20](20-research-find-what-each-gate-step-has-caught.md)).
- Keep what the gate tells the user on a failure: the failing step's name and output. The browser slot is taken inside the gate slot, never the other way round.
- Label: same coverage.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with a row per order.

## Answer

**Final verdict (coordinator, 2026-12-23): drop the overlap. The gate keeps its serial order.** The 15.5 s saving below is not proven, so the sub-agent's verdict "keep" does not stand.

- **Raw times say no gain.** Overlap minus serial within each round: +4.5, +0.7, +3.7, −9.4, +3.3 and +40.5 s, so +3.5 s at the median [K, `E/split/main/runs.jsonl`].
- **The correction for load is biased here.** In all 6 rounds the overlap run also shows more CPU used by "other processes" (+6 to +148 CPU-seconds). `gate_bench.py` takes the gate's own CPU as the larger of the reaped and the sampled count. In 5 of the 6 overlap runs the sampled count is the larger one, and in no serial run. So the overlap has processes that nobody reaped, and part of its own CPU counts as "others" [I]. Side by side, the other processes also need more CPU for the same work, as the gate itself does (+11 %) [I]. How much of the 15.5 s is left without the bias: not known.
- **The costs are certain:** 35 more CPU-seconds, about 0.8 GB more memory, and about 130 more lines, most of them in `gate.sh`.
- **Taken from the branch:** `CHRONICLER_FORCE_TRACES=1` beats a stored pass, the exact start time of a pass, and the failing `gofmt` (`d1a3fbd` and `5551914` on `speed/integration`). The stop fix is on Go `main` (`a54a06c`).

The sub-agent's Answer follows as it was written.


**Verdict: keep the overlap (browser tests beside the Go steps). Label: same coverage.** On the split browser suite it saves **15.5 ± 2.8 s** at equal CPU use of other processes, which passes the rule of 5 s beyond the standard error. It costs **35 more CPU-seconds** and more memory, and the saving shrinks as the machine gets busier. Branch `speed/overlap-steps`, tip `007e127`, pushed, on `speed/integration` `158747b`: 5 files, +187 −58 [K]. `public_check.sh`: no finding on the tracked files; `--history` gives 40 findings, the same count as before this work [K].

Ideal fix: cut the CPU that the steps need and keep the gate serial. The overlap is a detour from that, kept because it meets the rule.

**Current gate time, serial order, no trace validation:** median **181 s** (6 runs, 171–194 s, other processes using 0.49 CPUs) [K].

### Comparison on the split suite

Scenario `gate`, no reuse, A and B as clones of `158747b` and of `b23e96a` (the overlap). None of the 12 runs ran trace validation: each clone's own `main` was the measured commit. Raw data `E/split/main/`, `E` = `~/.local/share/chronicler-evidence/go-gate-speed/overlap-steps` [K].

| Order | Runs | Wall median (range) | Against serial: wall | CPU-s | Against serial: CPU-s | Throttled | Peak tree memory, highest (median) | Peak cgroup anon | Failed browser runs |
|---|---|---|---|---|---|---|---|---|---|
| serial | 6 | 181 s (171–194) | — | 373 | — | 65 s | 3.1 (2.7) GB | 5.5 GB | 0 |
| browser beside Go steps | 6 | 186 s (174–215) | **−15.5 ± 2.8 s** | 417 | +34.6 ± 2.7 | 140 s | 3.9 (3.5) GB | 6.9 GB | 0 |

- **The raw medians say the opposite** (overlap 5 s slower), because the overlap runs met more load (0.74 CPUs used by others against 0.49). At the same load, 0.57–0.63 CPUs, the overlap runs took 174 and 175 s and the serial runs 188 and 194 s [K].
- **The saving depends on the load.** A line per order gives −19 s at 0.4 CPUs used by others, −15 s at 0.6, −10 s at 0.8 and −5 s at 1.0 [I]. Above about 1 CPU there is no gain.
- Step medians, serial → overlap: browser 83 → 185 s, `go test -race` 49 → 79 s, `golangci-lint` 24 → 36 s, rapid 21 → 42 s.
- No other order was measured again: none did better than this one in the first round.

**Three gates in a row** on `007e127`: 206, 222 and 228 s, all passed, with trace validation [K]. The browser step waited 118–146 s for its slot in each, so the two sides overlapped only in part.

### Planted faults on the merged code (none committed; `E/split/faults/`, `E/split/faults-both/`)

| Fault | Exit | What the user sees at the end | Stop | Left behind |
|---|---|---|---|---|
| failing Go test | 1 | `go test -race FAILED after 41 s`, `stopped the browser tests, because a Go step failed` | at once | nothing |
| lint finding | 1 | the finding, `golangci-lint FAILED`, the same stop line | at once | nothing |
| failing first rapid run | 1 | the test, `rapid property suites FAILED`, the same stop line | at once | nothing |
| failing browser test (5 tests hit the planted line) | 1 | the Playwright errors, `browser tests FAILED` (the Go steps had passed) | Playwright runs to its end | nothing |
| browser set-up fails, Go steps running | 1 | `stopped the Go steps, because the browser tests failed`, the browser output | whole gate 4 s | nothing |
| SIGTERM, both sides running | 143 | `gate: stopped by SIGTERM` | 0.5 s | nothing |
| SIGTERM, only the browser running | 143 | the same | 0.3 s | nothing |
| SIGINT to the process group (Ctrl-C) | 130 | `gate: stopped by SIGINT` | 0.3 s | nothing |
| SIGKILL to the group | −9 | nothing | 0.1 s | nothing |
| unparsable Go file (format step alone) | fails | the `gofmt` error | — | — |

No process of a run held a slot afterwards. One first SIGINT run ended with exit 1, `browser tests FAILED`: the harness ran in the background, where bash ignores SIGINT. With the default handler it gave 130 [K].

### Stopped gate and left engines: branch `gate-stop`

Tip `a2d2f21`, pushed, from `main` `c997178`, without the overlap: 4 files, +55 −6 [K]. `gate.sh --no-browser` passed (74 s), a full gate passed (303 s, 219 browser tests), `public_check.sh` no finding.

- SIGTERM to the gate process: exit 143 during `go test` (0.4 s) and during the browser step (0.7 s). SIGINT to the group: 130 (0.1 s). Nothing left behind [K].
- **Engines.** On `main`, killing one Playwright worker left its engine running. Killing the Playwright runner, `run.py`, or the whole process group (SIGTERM or SIGKILL) left none. With `setpriv --pdeathsig KILL` in `tests/browser/support/engine.ts` (the spawn call only), two worker kills left none [K, `E/split/engines/`]. What killed a worker in the earlier fault runs, or before the two idle engines: cause not known.
- Merging it: `scripts/gate.sh` conflicts with `speed/integration` and with the overlap. The overlap's `gate.sh` already stops its processes; `engine.ts` merges cleanly, and only this branch has the engine fix.

### Failures and other findings

- **One browser test failed, in the overlap's warm-up run:** `dashboard.spec.ts` "status display updates during generation" (Lightpanda). The busy state did not show within its 500 ms limit. Cause not known; load is likely [I]. Count with both sides running from the start: 1 in 8 runs (warm-up, 6 rounds, one probe); serial comparison runs: 0 in 7. No limit was changed.
- **The overlap stored no browser pass** when a file was written just before the gate (every benchmark run: it adds a file first). The start time came from whole seconds and reached back too far. Fixed in `007e127` [K].
- **A `gofmt` that fails passed the format step** on `speed/integration`. Fixed on the overlap (`|| return`). On `main` the step ends with `go vet`, so the same exit status is lost there too [K, not fixed].
- **A killed `run.py`** leaves Playwright running without the browser slot until it ends [K, not fixed].

### First round (2026-12-22, browser step 144 s): no order paid

Against today's order at that time (`f9cea20`); raw data `E/bench/notraces/` [K].

| Order | Runs | Wall | Against today: wall | CPU-s | Against today: CPU-s | Throttled | Peak tree memory, highest (median) | Failed browser runs |
|---|---|---|---|---|---|---|---|---|
| 1. today | 4 | 236 s | — | 494 | — | 91 s | 3.1 (2.8) GB | 0 |
| 2. browser beside the Go steps | 4 | 226 s | **+10.5 ± 2.9 s** | 550 | +63 ± 5 | 140 s | 4.8 (4.7) GB | 0 |
| 3. linter beside the tests | 3 | 236 s | +9.4 ± 3.6 s | 514 | +25 ± 2 | 99 s | 2.5 (2.4) GB | 0 |
| 4. both, cheap checks first | 3 | 234 s | +6.9 ± 4.4 s | 557 | +65 ± 2 | 141 s | 4.6 (4.4) GB | 0 |
| 2 with `go test -p` at its default | 2 | 256 s | +4.0 ± 4.0 s | 563 | +63 ± 1 | 177 s | 4.8 (4.7) GB | 0 |
| 2 with the Go steps at `nice 10` | 3 | 246 s | +13.3 ± 4.8 s | 578 | +91 ± 7 | 193 s | 4.8 (4.7) GB | 0 |

## Comments

- 2026-12-22 (coordinator): the overlap did not pay on today's suite. It gets one more comparison when [ticket 29](29-task-bring-the-split-suite-onto-the-current-branch.md) is merged, because the split browser step uses about 1.1 CPUs [I, 176 CPU-seconds in 161 s] and may leave room beside it. If that saves less than 5 s, this ticket closes with the serial order.
- 2026-12-22 (coordinator): the random failure of `TestRapidRewriteDraftLifecycle` was a mistake in the test: it took the number of entries as the next position, and the engine goes on from the highest position. Fixed in `7746636` on `speed/integration` and `8b939db` on `gate-failed-commands`. Both saved failures pass, and 20,000 random cases pass [K]. The SIGTERM and TLC findings are issues [114](../../../issues/closed/114-bug-a-stopped-gate-leaves-its-steps-running.md) and [115](../../../issues/closed/115-bug-two-tlc-runs-can-break-each-other-through-tmp.md).
