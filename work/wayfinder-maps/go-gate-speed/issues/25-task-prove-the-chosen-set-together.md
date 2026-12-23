# Task: prove the chosen set together

Type: task
Status: claimed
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
