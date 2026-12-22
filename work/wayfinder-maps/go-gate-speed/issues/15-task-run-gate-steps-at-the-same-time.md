# Task: run gate steps at the same time

Type: task
Status: claimed
Blocked by: 01, 14

## Question

Does the gate finish sooner if steps run at the same time, for example the browser step beside `go test -race`, or `golangci-lint` beside the tests, within the 3-CPU quota and the 8 GiB memory cap?

## Context

- Read the map's [Notes](../map.md#notes) first.
- `scripts/gate.sh` runs every step one after another, and the browser step comes last. The browser step used about 1.9 of the 3 CPUs on a quiet machine, so it waits more than it computes [K, [browser speed research](../../go-port/assets/browser-speed-research.md)]. The browser step builds its own engine binary in `tests/browser/support/global-setup.ts`.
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

**Verdict: drop the overlap on today's suite. Label: same coverage.** No order finishes sooner than today's. Branch `speed/overlap-steps`, tip `3e327d6`, pushed, from `speed/integration` `f9cea20` [K]. The tip changes only one thing: `CHRONICLER_FORCE_TRACES=1` now beats a stored pass (2 files, +8 −2). The overlap is built and tested in the history: `1df2efe` (code, 5 files, +178 −51) and `1bb927e` (docs). `public_check.sh` on the tracked files: no finding. With `--history`: 40 findings, the same count as on `f9cea20`, none in the changed files or new commits [K].

**Open:** the context asks for the final measurement on the split browser suite, which is not in `speed/integration` yet. That is why the status stays `claimed`. To measure again: bring back `1df2efe` and `1bb927e` (`git revert 3e327d6`, but keep the `gate_reuse.py` change), merge the split, and compare.

### Orders

Scenario `gate`, the slow steps run (no reuse). Medians of passed runs; raw data `E/bench/notraces/`, `E` = `~/.local/share/chronicler-evidence/go-gate-speed/overlap-steps` [K]. "Against today" is at equal CPU use of other processes, ± standard error.

| Order | Runs | Wall | Against today: wall | CPU-s | Against today: CPU-s | Throttled | Peak tree memory, highest (median) | Failed browser runs |
|---|---|---|---|---|---|---|---|---|
| 1. today | 4 | 236 s | — | 494 | — | 91 s | 3.1 (2.8) GB | 0 |
| 2. browser beside the Go steps | 4 | 226 s | **+10.5 ± 2.9 s** | 550 | +63 ± 5 | 140 s | 4.8 (4.7) GB | 0 |
| 3. linter beside the tests | 3 | 236 s | +9.4 ± 3.6 s | 514 | +25 ± 2 | 99 s | 2.5 (2.4) GB | 0 |
| 4. both, cheap checks first | 3 | 234 s | +6.9 ± 4.4 s | 557 | +65 ± 2 | 141 s | 4.6 (4.4) GB | 0 |
| 2 with `go test -p` at its default | 2 | 256 s | +4.0 ± 4.0 s | 563 | +63 ± 1 | 177 s | 4.8 (4.7) GB | 0 |
| 2 with the Go steps at `nice 10` | 3 | 246 s | +13.3 ± 4.8 s | 578 | +91 ± 7 | 193 s | 4.8 (4.7) GB | 0 |

- The raw median of order 2 is lower than today's, but today's runs met more load (0.79 CPUs used by others against 0.46). One today run met 1.5 CPUs (370 s). Without it the difference was +6.2 ± 3.7 s: still no gain.
- **Why** [I]: the machine has 2 cores with 4 threads. Today's gate already keeps about 2.1 CPUs busy. Beside each other, the same work costs more CPU-seconds, and each side slows down: the browser step went from 144 s to 227 s, `go test -race` from 47 s to 82 s [K].
- Peak memory of the tree stayed under 5 GB, so no lower `GOGC` was tried. The peak of the whole cgroup, with other agents, reached 5.9 GB (order 2) and 6.2 GB (`nice`) [K].
- `-p` at its default changes nothing beside the browser tests (−0.8 ± 4.3 s against order 2).

### Planted faults (on the overlap, `1df2efe`; none committed)

Scripts and logs: `E/faults/` [K].

| Fault | Exit | What the user sees at the end | Stop | Left behind |
|---|---|---|---|---|
| failing Go test | 1 | `go test -race FAILED after 6 s`, `stopped the browser tests, because a Go step failed` | 0.0 s after the failure | nothing |
| lint finding | 1 | the finding, `golangci-lint FAILED`, the same stop line | 0.7 s | nothing |
| failing first rapid run | 1 | the test, `rapid property suites FAILED after 32 s`, the same stop line | 0.8 s | nothing |
| failing browser test (5 tests fail) | 1 | the Playwright errors, then `browser tests FAILED` | Playwright runs to its end; the Go steps had passed | nothing |
| browser set-up fails early | 1 | `stopped the Go steps, because the browser tests failed`, then the browser output | 0.1 s | nothing |
| SIGTERM to the gate process, Go steps and browser running | 143 | `gate: stopped by SIGTERM` | 1.4 s | nothing (75 processes seen) |
| SIGTERM while only the browser ran | 143 | the same | 1.0 s | nothing |
| SIGINT to the process group (Ctrl-C) | 130 | `gate: stopped by SIGINT` | 0.5 s | nothing (200 seen) |
| SIGKILL to the group | −9 | nothing | 0.1 s | nothing |

After each, the gate slot and browser slot held no process of the run. A watch of the checkout during full gate runs saw writes only under `tmp/` and `tests/browser/test-results`.

### Flakes and other bugs found (not fixed)

- **Browser tests:** no failure in 19 benchmark browser runs. The only browser failures were the planted ones.
- **`TestRapidRewriteDraftLifecycle` fails at random** (`seed_memory: active memory entries = [mem-13 mem-11], want [mem-11 mem-13]`). Seen twice, once in a today run on plain `f9cea20`. Cause not known; it looks like an order that is not fixed [G]. Failure file: `E/rapid-flake/testdata-base/`.
- **TLC runs can break each other through `/tmp`:** `TestGameLifeModelLogs` failed once with `source file 'Naturals.tla' has apparently been deleted`. TLC unpacks its standard modules into `/tmp` [K, `E/rapid-flake/tlc-shared-tmp-gate2.log`]; another TLC run removing them is the likely cause [I]. A `java.io.tmpdir` per run in `scripts/tlc_check.sh` would fix it [G].
- **Today's gate survives a SIGTERM to its own process:** `gate_slot.py` ends, but `gate.sh` and `go test` run on without the slot [K, `E/faults/serial-sigterm.json`]. Ctrl-C reaches the whole group and is not affected [I]. `1df2efe` fixes it (`slot.py` passes the signal on, `gate.sh` stops its process tree).

## Comments

- 2026-12-22 (coordinator): the overlap did not pay on today's suite. It gets one more comparison when [ticket 29](29-task-bring-the-split-suite-onto-the-current-branch.md) is merged, because the split browser step uses about 1.1 CPUs [I, 176 CPU-seconds in 161 s] and may leave room beside it. If that saves less than 5 s, this ticket closes with the serial order.
- 2026-12-22 (coordinator): the random failure of `TestRapidRewriteDraftLifecycle` was a mistake in the test: it took the number of entries as the next position, and the engine goes on from the highest position. Fixed in `7746636` on `speed/integration` and `8b939db` on `gate-failed-commands`. Both saved failures pass, and 20,000 random cases pass [K]. The SIGTERM and TLC findings are issues [114](../../../issues/pending/114-bug-a-stopped-gate-leaves-its-steps-running.md) and [115](../../../issues/pending/115-bug-two-tlc-runs-can-break-each-other-through-tmp.md).
