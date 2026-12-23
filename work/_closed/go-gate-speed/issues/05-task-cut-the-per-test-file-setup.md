# Task: cut the per-test file setup

Type: task
Status: resolved
Blocked by: 01, 09

## Question

Does it cut the browser step to share one prepared, read-only data folder among the tests that do not change data, and to put each test's temporary folder and SQLite file in memory (`/dev/shm`)?

## Context

- Read the map's [Notes](../map.md#notes) first.
- The plan of the shared folder is step 2 of go-port [ticket 36](../../../wayfinder-maps/go-port/issues/36-build-cut-browser-chromium-and-harness-overhead.md): about 290 of about 306 `launch()` calls copy the same 55 JSON files; only the calls with `prepareData` change data. The engine only reads `-data` and writes to `-db`.
- New in this ticket: per-test temporary folders and SQLite files under `/dev/shm` (1 GiB on `minipc`; Chromium may also use it). Check whether the disk was a cost at all before you keep it.
- The research measured file setup at 4.6 s and teardown at 4.4 s of test time in total, at Go `dfdd654` [K], so expect a small gain. Measure it; do not assume it.
- Prove that a full run leaves the shared folder unchanged (checksums or read-only mode).
- The data copy is part of the engine start that [ticket 09](09-task-start-the-next-engine-early.md) profiles. If ticket 09 leaves less than about 5 s of copy and teardown in total, record that and stop.
- Label: same coverage.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules.

## Answer

**Final verdict (coordinator, 2026-12-23): drop both ideas.** The shared data folder saves a real 2.2 ± 0.2 s, but that is under the owner's limit of about 5 s. It would add 76 lines, one data folder that all tests share, and a read-only `tmp/browser-data` that blocks the removal of a worktree after a killed run. Branch `speed/engine-start` (`d74a475`) stays as the record and is not merged. One browser test failed once on that branch ("a failed panel load reports in the screen error"), cause not known.

The sub-agent's Answer follows as it was written.


**Verdict: keep the shared data folder, drop `/dev/shm`.** Against `speed/integration` `d1a3fbd` the browser step saves **2.2 ± 0.2 s of wall (81.8 to 79.5 s) and 3.6 ± 1.0 CPU-seconds (173.4 to 169.8)** [K, raw difference within 5 rounds]. Label: same coverage. No assertion, timeout or retry changed, and no Go code changed.

Branch `speed/engine-start` of the Go repo, tip `d74a475` (measured at `abe2966`, which differs by one line of `ENVIRONMENT.md`), pushed, 5 files, +76 −27, on top of `d1a3fbd`. Raw data: `~/.local/share/chronicler-evidence/go-gate-speed/engine-start/` (`shared`, `shm`, `shm-merged`, `final-merged`).

### Each idea, on top of the kept ones

"Raw" is B − A within each round, mean ± standard error. "Equal load" is the figure of `report`.

| idea | commit | rounds | wall raw / equal load, s | CPU raw / equal load, s | verdict |
|---|---|---|---|---|---|
| one read-only data folder, a copy only with `prepareData` | `f662524` | 4 | -2.8 ± 0.5 / -1.6 ± 2.7 | -5.6 ± 1.8 / -4.1 ± 3.1 | keep |
| database folder in `/dev/shm` | `8d08ca9`, reverted by `abe2966` | 3 | -0.7 ± 1.1 / -1.4 ± 1.3 | -0.7 ± 0.8 / -0.3 ± 0.9 | drop: within the noise |

The start part of each test did fall with `/dev/shm` (2.2 s of test time over 219 tests, in all 3 rounds), but neither wall nor CPU shows it. 4 more rounds (`shm-merged`) ran while other work took 40 to 130 CPU-seconds per run, and their raw differences range from -29 to +27 s, so they decide nothing. Peak use of `/dev/shm` in a full run was 6.9 MB.

`474295c` removes the shared folder after the run, because a read-only folder stops `git worktree remove`. A killed run still leaves it; `ENVIRONMENT.md` says to `chmod -R u+w` it.

### Final set against `d1a3fbd`, 5 rounds

| round | wall base / final, s | CPU base / final, s |
|---|---|---|
| 1 | 81.4 / 78.8 | 175.2 / 168.2 |
| 2 | 82.4 / 79.8 | 172.1 / 170.0 |
| 3 | 81.0 / 79.1 | 172.7 / 168.0 |
| 4 | 83.0 / 80.3 | 173.5 / 171.8 |
| 5 | 81.1 / 79.6 | 173.6 / 171.1 |

Raw: wall -2.24 ± 0.24 s (median -2.5), CPU -3.6 ± 1.0 s (median -2.5). Equal load: wall -2.2 ± 0.5 s, CPU -3.4 ± 0.8 s [K]. Other work used 35 to 40 CPU-seconds in every run, so this set is clean. An earlier set against `158747b` (`final`, with `/dev/shm`) gave wall -2.0 ± 0.4 s in its 4 quiet rounds.

### Fixed cost per test, final set

| part | median per test, ms, base → final | sum over 219 tests, s |
|---|---|---|
| browser, context and page fixtures | 14.6 → 14.8 | 6.2 → 6.1 |
| engine start and data copy (to the first navigation) | 67.6 → 51.4 | 16.7 → 12.7 |
| first navigation | 38.0 → 38.0 | 12.1 → 12.2 |
| first screen | 58.0 → 58.0 | 14.7 → 14.9 |
| teardown | 22.6 → 19.0 | 5.7 → 4.9 |
| all | | 55.3 → 50.6 |

**Stop here for the start, the copy and the teardown.** Together they are still 17.6 s of test time, about 9 s of wall, but it is mostly the real start of the engine, and the known ideas for it give less than 2 s ([ticket 09](09-task-start-the-next-engine-early.md)). Page load and first screen are 27 s of test time; this work did not try to cut them.

### Checks, at `abe2966`

- The shared folder was unchanged by a full run (hash and mode of each entry, at `f662524`) [K].
- No engine stays after a normal run, a failed test or a killed run [K].
- 3 split runs in a row: 219 passed each. All on Chromium: 219 passed. All benchmark runs passed.
- One failure: "a failed panel load reports in the screen error" (Lightpanda), once, in a plain run at load 8.7 while the shared folder was in development. **Cause not known**: the next run removed its error context. 40 repeats and all later full runs passed.
- `./scripts/public_check.sh`: no finding. With `--history` it has 40 findings, none in the commits of this branch.
- `gate.sh` was not run: the branch changes no Go code.
