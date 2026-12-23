# Task: cut the per-test file setup

Type: task
Status: claimed
Blocked by: 01, 09

## Question

Does it cut the browser step to share one prepared, read-only data folder among the tests that do not change data, and to put each test's temporary folder and SQLite file in memory (`/dev/shm`)?

## Context

- Read the map's [Notes](../map.md#notes) first.
- The plan of the shared folder is step 2 of go-port [ticket 36](../../go-port/issues/36-build-cut-browser-chromium-and-harness-overhead.md): about 290 of about 306 `launch()` calls copy the same 55 JSON files; only the calls with `prepareData` change data. The engine only reads `-data` and writes to `-db`.
- New in this ticket: per-test temporary folders and SQLite files under `/dev/shm` (1 GiB on `minipc`; Chromium may also use it). Check whether the disk was a cost at all before you keep it.
- The research measured file setup at 4.6 s and teardown at 4.4 s of test time in total, at Go `dfdd654` [K], so expect a small gain. Measure it; do not assume it.
- Prove that a full run leaves the shared folder unchanged (checksums or read-only mode).
- The data copy is part of the engine start that [ticket 09](09-task-start-the-next-engine-early.md) profiles. If ticket 09 leaves less than about 5 s of copy and teardown in total, record that and stop.
- Label: same coverage.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules.
