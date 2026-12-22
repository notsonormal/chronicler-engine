# Task: prove the chosen set together

Type: task
Status: open
Blocked by: 04, 05, 06, 07, 08, 09, 10, 11, 12, 13, 14, 15, 16, 17, 18, 21, 22, 23, 24, 26, 27, 29

## Question

With every kept change together on `speed/integration`, how long does the full gate take against the baseline, and how often does a browser test fail at random?

## Context

- Read the map's [Notes](../map.md#notes) first. Each experiment measured its idea alone or on top of a few others. Many ideas cut the same cost, so their savings do not add up. Only this run gives the owner a total he can trust for [ticket 19](19-grilling-choose-what-goes-into-go-main.md).
- Run the full gate at least 20 times with the benchmark. At about 150–170 s per run, that is about one hour. If a test fails, find its cause as in [ticket 24](24-task-fix-the-browser-tests-that-fail-at-random.md), and start the count again after the fix. Zero failures in 20 runs still allows a true rate of up to about 14 % (95 % limit) [I], so state the limit and not "no flakes".
- If [ticket 08](08-task-replace-mock-delays-with-hold-gates.md) can delay the engine's answers, also run the browser tests once with slow answers, and explain each failure.
- Measure the baseline (`346d68d` plus the benchmark) again in the same session, alternating, for at least 5 rounds.
- Measure twice: once with the same-coverage changes only, and once with the coverage trades added, so the owner sees what the trades buy.

## Done when

The Answer gives one table: baseline, same-coverage set, and same-coverage set plus trades, each with wall time, CPU-seconds, peak memory, and the number of failures over the number of runs.
