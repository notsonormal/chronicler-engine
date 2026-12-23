# Task: prove the chosen set together

Type: task
Status: resolved
Blocked by: 04, 05, 06, 07, 08, 09, 10, 11, 12, 14, 15, 16, 17, 18, 21, 22, 23, 24, 29

## Question

With every kept change together on `speed/integration`, how long does the full gate take against the baseline, and how often does a browser test fail at random?

## Context

- Read the map's [Notes](../map.md#notes) first. Each experiment measured its idea alone or on top of a few others. Many ideas cut the same cost, so their savings do not add up. Only this run gives the owner a total he can trust for [ticket 19](19-grilling-choose-what-goes-into-go-main.md).
- **Owner decision, 2026-12-23.** No more runs of the baseline (`346d68d`): its times are known. The "before" column uses the measured figures of [ticket 01](01-task-build-the-benchmark-and-measure-the-baseline.md), with their source. No baseline run had been made for this proof when he ruled.
- Run at least 20 full gates of the branch as it is, at the exact commit that would merge into Go `main`, with the benchmark. The coordinator names that commit after `speed/engine-key` and ticket 30 are merged or dropped and the benchmark has left the branch. The benchmark then runs from a copy outside the branch. At about 180 s per run, that is about one hour. Report the failures over runs for each test. If a test fails, find its cause as in [ticket 24](24-task-fix-the-browser-tests-that-fail-at-random.md), and start the count again after the fix. Zero failures in 20 runs still allows a true rate of up to about 14 % (95 % limit) [I], so state the limit and not "no flakes".
- Report the time of each gate step: median, min to max, and the load.
- The run with slow answers is done: [ticket 06](06-task-cut-the-waits-in-the-browser-tests.md) had 218 passes and one failure with a known cause. The option for it leaves the branch with the review fixes, so do not repeat it here.
- Measure the branch a second way, so the owner sees what the largest coverage trade buys: at least 3 rounds with `CHRONICLER_BROWSER=chromium`, which runs all browser tests on Chromium, next to runs of the branch as it is. Print the raw difference within each round beside the figure at equal load (map Notes). The reuse of a pass is off in both; [ticket 17](17-task-reuse-a-pass-for-unchanged-inputs.md) has its own numbers.
- Run one gate with trace validation (`CHRONICLER_FORCE_TRACES=1`), and check the reuse: one gate with the reuse on, run again with nothing changed.

## Done when

The Answer gives one table: baseline (the older figures, with their source), same-coverage set, and same-coverage set plus trades, each with wall time, CPU-seconds, peak memory, and the number of failures over the number of runs. It also gives the time of each gate step of the branch, and the results of the trace run and the reuse check.

## The candidate (2026-12-23)

`speed/integration` at `9b2a098` holds the whole set: tickets 26 (wider reuse, `gate.sh --release`) and 30 (trace logs) are merged, the notice test is fixed (`cb15671`), and the benchmark tool is out. A copy of the tool that times a checkout without it is in `~/.local/share/chronicler-evidence/go-gate-speed/bench-tool/`. A review of all that came after `d1a3fbd` found nothing of blocker, serious or medium weight. Its five small findings (two gaps in the checks, stale docs) are fixed in `1565752`. **The proof runs on `1565752`**, which is 68 files and +2195 −546 against Go `main`.

## Lightpanda's saving, measured again (2026-12-23)

Claims: **[K]** known (a measurement file or a commit), **[I]** inferred. Evidence folder `E` = `~/.local/share/chronicler-evidence/go-gate-speed/lightpanda-saving/`.

The owner accepted Lightpanda on a saving of about 48 s, measured before the 50 ms page refresh and the small pictures. Both made Chromium cheaper. This is the browser step alone, on one clone of `a1c17af`: the branch as it is (split) against `CHRONICLER_BROWSER=chromium`, 8 rounds, order swapped each round, reuse off (`E/rounds.sh`, `E/runs.jsonl`, `E/report.md`) [K].

| Round | First | Wall s, split / Chromium | Difference | CPU-s, split / Chromium | Difference | CPUs used by others | Peak tree GB | Failures |
|---|---|---|---|---|---|---|---|---|
| 1 | split | 99 / 142 | +43.8 | 173 / 253 | +79 | 1.11 / 1.16 | 2.09 / 2.09 | 0 |
| 2 | Chromium | 165 / 131 | −34.4 | 196 / 254 | +58 | 1.80 / 0.96 | 2.07 / 2.12 | 0 |
| 3 | split | 96 / 240 | +143.9 | 169 / 291 | +123 | 1.06 / 1.77 | 2.07 / 2.06 | 0 |
| 4 | Chromium | 87 / 165 | +78.9 | 163 / 254 | +91 | 0.80 / 1.41 | 2.03 / 2.08 | 0 |
| 5 | split | 92 / 132 | +39.5 | 169 / 256 | +87 | 1.01 / 1.00 | 2.04 / 2.09 | 0 |
| 6 | Chromium | 97 / 132 | +35.6 | 172 / 254 | +82 | 1.06 / 1.03 | 2.04 / 2.09 | 0 |
| 7 | split | 110 / 150 | +40.6 | 179 / 262 | +84 | 1.28 / 1.21 | 2.07 / 2.14 | 0 |
| 8 | Chromium | 109 / 146 | +37.0 | 179 / 262 | +83 | 1.27 / 1.14 | 2.01 / 2.09 | Chromium: 1 |

- **Saving, raw difference within a round: median 40 s of wall time (range −34 to +144) and 83 CPU-seconds (58 to 123)** [K]. The spread comes from load that differs between the two runs of a round: in the 5 rounds where the two differ by at most 0.25 CPUs (1, 5–8), the saving is 36 to 44 s, median 39.5 s [K].
- At equal load: 44 s (standard error 5.4) and 85 CPU-seconds (2.7) [K]. The map Notes say why this figure can be biased; here it agrees with the rounds at like load.
- Peak tree memory is about the same (median difference 48 MB) [K].
- Medians: split 98 s (87–165) and 172 CPU-seconds; Chromium 144 s (131–240) and 255 CPU-seconds [K].
- All runs were made while others used about 1 CPU. The saving on a quiet machine is not measured.
- One further run was cut by the tool's time limit and does not count (`E/cut-chromium-2.log`).

**Failures over full-suite runs at `a1c17af`, this measurement and the two runs before it:** split 0 of 10, all Chromium 1 of 9 [K]. `dashboard_part2.spec.ts:771` did not fail.

**The one failure: a mistake in the test, fixed.** `screen.spec.ts:830`, "a load keeps the notice of a request" (`E/browser-chromium-8.log`, `E/failed/chromium-8/`). The page asks for the screen when the failed request ends. The test began to record loads without waiting for that ask, so a load that was sent before the record and answered after the test's change left nothing to count. With that order forced, the old test fails with `Expected: 1, Received: 0` on both browsers, and with the added wait it passes 5 of 5 on both (`E/notice-test/`) [K]. The fix is three lines on `speed/final-fixes` (`4f176a0`, on top of `21fa4d2`), pushed, not merged; 3 full browser runs in a row passed with it (`E/fix-runs/`) [K]. I read the other places that record screen loads and found no second one with this order [I].

**What would leave the branch without Lightpanda** (counted by reading `a1c17af`, nothing changed): about 510 lines [I].

| Where | Lines |
|---|---|
| Whole files: `internal/guardrails/layout.go` 122, `layout_test.go` 75, `tests/browser/support/lightpanda.ts` 71, `support/chromium.ts` 37 | 305 |
| `tests/browser/run.py` 42, `support/fixtures.ts` 36, `support/dialogs.ts` 17 of 32, `playwright.config.ts` 15 | 110 |
| `ENVIRONMENT.md` 18, `scripts/gate_reuse.py` 15, `internal/guardrails/repo_test.go` 10, `scripts/gate.sh` 6, `mise.toml` 2, `README.md` 1 | 52 |
| 18 spec files: 18 import lines and 24 comment lines | 42 |

52 test declarations would also lose their `needs…` argument (edited lines, not counted).

## Answer

Claims: **[K]** known (a measurement file or a commit), **[I]** inferred. Evidence folder `P` = `~/.local/share/chronicler-evidence/go-gate-speed/final-proof/`. All runs are on `1565752`, in a fresh clone, one gate at a time.

**The gate takes 171 s at the median, against 258 s before, and 20 of 20 runs passed.** [K]

| | Before (`346d68d`, [ticket 01](01-task-build-the-benchmark-and-measure-the-baseline.md)) | The branch, no stored pass | The branch, repeated with nothing changed |
|---|---|---|---|
| Wall time | 258 s (255–264, 3 runs) | 171 s (166–196, 20 runs) | 17 s (1 run) |
| CPU-seconds | 508 | 370 (367–379) | not measured |
| Peak memory of the gate | 2.2 GB | 2.6 GB (2.2–3.4) | not measured |
| Failed runs | 3 of 6, in the browser step | 0 of 20 | 0 of 1 |

The two sets ran on different days (mean load 4.7 before, 4.1 now), so part of the wall-time difference can come from the load [I]. The CPU-seconds depend less on it. Zero failures in 20 runs still allows a true failure rate of up to about 14 % (95 % limit) [I]. The warm-up run and the first run of the reuse check also passed.

| Step | Before, median s | Now, median s (min–max) | Release gate, s |
|---|---|---|---|
| Drift check | 0.3 | 0.3 (0.3–0.4) | 0.3 |
| Public check | 4.2 | 2.9 (2.8–4.1) | 2.8 |
| gofmt (before: and go vet) | 8.6 | 0.3 (0.3–0.6) | 0.3 |
| golangci-lint | 16.4 | 20.6 (19.4–24.0) | 17.1 |
| go test -race | 60.2 | 49.6 (48.4–58.6) | 53.7 |
| Rapid property suites | 20.1 | 21.0 (19.8–23.6) | 23.2 |
| Diagram check | 0.1 | 0.1 | 0.1 |
| Trace validation | not run | not run | 30.4 |
| Browser tests | 148.2 | 75.1 (72.9–87.4) | 107.1 |

- **Release gate** (`scripts/gate.sh --release`): passed in 235 s, 489 CPU-seconds, with trace validation and all 219 tests on Chromium (`P/release/`) [K]. One run.
- **Reuse of a pass** (`P/reuse/`): from an empty store the gate ran every step and passed in 208 s, with 36 s of waiting for the browser slot. The next gate skipped the rapid suites and the browser tests and passed in 17 s [K].
- **Gates that must fail** (`P/must-fail/`), with the stored passes in place. Each one failed with exit code 1 at the step that owns the fault [K]:
  - a refused log in `models/d1/logs/`: trace validation names the file and the step. Without a diagram for the log, the diagram check already stops the gate.
  - a fault that only the full rapid run sees: the rapid suites fail.
  - a wrong assertion in one browser test: 1 failed, 218 passed. The rapid suites reused their pass, and the browser tests did not.
- **All browser tests on Chromium** was measured on the browser step alone, over 8 rounds (above), and not again as full gates.
- The sub-agent that ran the proof stopped after the release gate, because its login expired. The coordinator ran the reuse check and the gates that must fail.
