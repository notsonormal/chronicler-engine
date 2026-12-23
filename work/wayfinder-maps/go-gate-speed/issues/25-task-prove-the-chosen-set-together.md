# Task: prove the chosen set together

Type: task
Status: open
Blocked by: 04, 05, 06, 07, 08, 09, 10, 11, 12, 14, 15, 16, 17, 18, 21, 22, 23, 24, 26, 29

## Question

With every kept change together on `speed/integration`, how long does the full gate take against the baseline, and how often does a browser test fail at random?

## Context

- Read the map's [Notes](../map.md#notes) first. Each experiment measured its idea alone or on top of a few others. Many ideas cut the same cost, so their savings do not add up. Only this run gives the owner a total he can trust for [ticket 19](19-grilling-choose-what-goes-into-go-main.md).
- Run the full gate at least 20 times with the benchmark. At about 150–170 s per run, that is about one hour. If a test fails, find its cause as in [ticket 24](24-task-fix-the-browser-tests-that-fail-at-random.md), and start the count again after the fix. Zero failures in 20 runs still allows a true rate of up to about 14 % (95 % limit) [I], so state the limit and not "no flakes".
- The run with slow answers is done: [ticket 06](06-task-cut-the-waits-in-the-browser-tests.md) had 218 passes and one failure with a known cause. The option for it leaves the branch with the review fixes, so do not repeat it here.
- Measure the baseline (`346d68d` plus the benchmark) again in the same session, alternating, for at least 5 rounds.
- Measure the branch twice, so the owner sees what the largest coverage trade buys: once as it is, and at least 5 rounds with `CHRONICLER_BROWSER=chromium`, which runs all browser tests on Chromium. The reuse of a pass is off in both; [ticket 17](17-task-reuse-a-pass-for-unchanged-inputs.md) has its own numbers.
- Print the raw difference within each round beside the figure at equal load (map Notes).

## Done when

The Answer gives one table: baseline, same-coverage set, and same-coverage set plus trades, each with wall time, CPU-seconds, peak memory, and the number of failures over the number of runs.
