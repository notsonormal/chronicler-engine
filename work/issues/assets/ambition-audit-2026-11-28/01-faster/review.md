# Review of track 01-faster (phase 2 report)

**Verdict: ACCEPT WITH CORRECTIONS.** The measurements hold up. A1 reproduces and is correct. Two
headline numbers are stale or overstated, and one "what 100x would take" claim is too strong.

Reviewer: re-verification session, 2026-11-29 ~00:55–01:05 UTC. No model call, no server, no build
other than the two `build.py py-tests` runs of the A1 reproduction (private lock, no real slot).

## A1 reproduction (rerun)

| run | Python step | tests | log (worktree) |
|---|---|---|---|
| patch applied, private holder `flock /tmp/rev-fake.lock sleep 60` | **14.19 s** | Ran 638, OK | `logs/build_20261129_005703_1930974.log` |
| patch reversed, same holder | **71.31 s** | Ran 638, OK | `logs/build_20261129_005807_1932710.log` |

The worktree was restored: `git diff` before and after my runs has the same md5
(`4b87b176…`), so the A1 change and the B2/B3 + A2 probe changes are all back, unchanged.

## Claim table

| # | claim | source checked | result | note |
|---|---|---|---|---|
| 1 | A1: Python step 81.34 s → 22.44 s with a 60 s holder | `a1-before.out`/`a1-after.out` → logs `…230920…`, `…230821…`; my rerun | CONFIRMED | Logs say 81.34/22.44, 638 tests OK both. My rerun: 71.31 → 14.19 s. The "3.6×" ratio is an artefact of the 60 s holder; the real effect is "the holder's time is removed". |
| 2 | A1 patch is correct, minimal, weakens no test | `A1-pyslot.patch`, `build_cli_support.py`, `build_slot.py` | CONFIRMED | Adds one `mock.patch.dict` of `LOCK_ENV` per `make_ctx`; cleanups run LIFO before the temp dir is removed. No assertion changed. |
| 3 | After A1 no test touches the real slot | rerun with `CHRONICLER_BUILD_SLOT_LOCK=$L` held 60 s | CONFIRMED | Any test still taking a slot would have hit `$L` and waited ≥ 46 s; the step took 14 s. `test_build_slot.py` already uses a private lock. |
| 4 | Side finding: the tests still seed/stamp the real `target/` | `build.py:892-911`, `_target_paths` (`build.py:641-646`) defaults to `Path("target")`; `target_seed.stamp` writes into it | CONFIRMED | The patch does not fix this; the report says so. The "2.7 GiB" seed size matches `a3/raw_timings.out` ("Seeded 7880 files (2.7 GiB)"). |
| 5 | A1 "worst case was 364 s" | `grep 'Running Python tests' logs/build_*.log` (main checkout) | WRONG (stale) | `logs/build_20261128_234207_1878838.log` has a **1220.11 s** Python step (Ran 638 tests); its slot waits are hidden because the tests patch `both_print`. 364 s was the worst only at inventory time. |
| 6 | My 14 waits: 1, 6, 15, 27, 29, 29, 34, 40, 372, 382, 721, 967, 1247, 1585 s | `grep 'acquired after' logs/build_2026112*.log` in the worktree | CONFIRMED | Exact match. |
| 7 | Machine-wide 2026-11-28: 186 runs, 12 433 s waited vs 8 078 s of steps | own parse (`/tmp/rev_parse.py`) of `logs/` + every `tmp/*/logs`, `tmp/*/*/logs` | WRONG (stale snapshot) | Same 186 files today give **17 186 s waited vs 9 794 s of steps**. The report's figures were taken while the late runs (started 23:42–23:59, ended up to 00:42) were still running; `…234207…` alone adds 2 270 s of wait. Direction holds, and gets stronger. Method notes below. |
| 8 | A3 loop table (7 rows: compile, test run, step, slot wait) | the 7 cited worktree logs | CONFIRMED | All 28 numbers match (`Finished … in`, `Summary [ … ]`, step line, `acquired after`). |
| 9 | Integration: compile 1m15s, run 60.401 s, step 136.66 s, 1754 tests, sum 180.8 s; per-binary 98.9/63.9/16.6/1.3 s | `logs/build_20261128_230314_1774390.log`; own parse of `junit-integ1.xml` | CONFIRMED | "733 under 0.05 s": I get 732 with a strict `<`. Trivial. |
| 10 | Browser: compile 19.84 s, run 214.035 s, step 234.43 s, 44 tests sum 638.7 s, wait 372 s | `logs/build_20261128_232735_1850228.log`, `junit-browser1.summary.txt` | CONFIRMED | — |
| 11 | Outlier test 16.2 s, 16 % of `http` | `junit-integ1.xml` | CONFIRMED | 16.157 s / 98.9 s = 16.3 %. |
| 12 | Same test "uses 12.9 s of user CPU alone" | searched `01-faster/` | UNVERIFIABLE | No output file records this run. Label it known only with a file. |
| 13 | A2 phase table (open 0.546 s, 63 %; 0.88 s per check; 21.06 s alone vs 45.0 s in tier) | `a2-phases.summary.txt`, `logs/build_20261129_001642_1892217.log`, `junit-browser1.summary.txt` | CONFIRMED | 18.41 s / 21 checks = 0.877 s; open 11.61/18.41 = 63 %; `Summary [21.057s]`; tier 44.99 s. |
| 14 | A3 raw `--timings`: 75.7 s / 16.6 s / 7.75 s and the per-unit times | `a3/raw_timings.out`, `a3/parse_timings.py` on the HTML | CONFIRMED | The fourth run "edit-lib-only" (`--lib --tests`, 15.54 s) actually builds all test targets; the report rightly leaves it out. |
| 15 | B1 turn table (51.08/52.41, 20.64/21.79, 3.59/4.73, 2.95/4.10, 2.79/3.42, 3.54/4.60) | `b1/turn*.json` events | CONFIRMED | — |
| 16 | "the writer ran 5 calls (51 s) before the Narration in turn 1" | `b1/calls-table.md` rows 1–5 | OVERSTATED | The 5 writer calls sum to **46.6 s** (8.97+10.91+12.65+11.36+2.75). 51.08 s is Send → Narration visible, narrator call included. Turn 2's 17.6 s is right (17.48 s). |
| 17 | B2: first content 0.96–1.89 s, total 2.46–3.28 s | `b1/calls-table.md` rows 13, 15, 17 | CONFIRMED | — |
| 18 | B2: text could start "about 1.2–1.5 s earlier", first word "2–2.5× sooner" | same rows | OVERSTATED | total − first = 1.39, **0.99**, 1.50 s; total / first = 1.73, **1.61**, 2.56. So 1.0–1.5 s and 1.6–2.6×. |
| 19 | B3: client build 0.084–0.541 s, median ≈ 0.21 s (12 calls); shared 0.000 s after first | `b1/calls-table.md` rows 1–12, 14–18, 20 | CONFIRMED | Median of the 12 = 0.2125 s. The Conclusion's "0.08–0.62 s" mixes in the first shared-client call (0.619 s); the B3 table is the precise one. |
| 20 | B4 benchmarks (`/changes` 1.61 ms, Game tab 34.9 ms, story-log 24.3 ms, commits 2.43/0.86/0.04 ms, read50 0.30/0.16 ms, `/screen` in a turn 38–106 ms) | `b4/screen_bench.out`, `b4/sqlite_bench.out`, `b1/turn*.json` `screen_median_ms` | CONFIRMED | All match. |
| 21 | B2/B3 probe is off by default | `B2-B3-stream-and-client-probe.patch` | CONFIRMED (one nit) | Without the env flags: same client builder (timeout 180 s), `stream: false`, `handle_response`. One behaviour change remains: an extra `PROBE client ready` info log line on every call. |
| 22 | The stream reassembly feeds the same parser | `probe.rs::handle_stream` → `response.rs::parse_chat_response` | CONFIRMED (measurement-grade) | Same parser, same `ChatCompletionResult`. It differs from production in three ways that do not affect the timing numbers: an SSE `error` chunk is skipped (no `choices`); reasoning deltas are counted, not kept; the stored `raw_response_json` has a synthetic shape. |
| 23 | Code citations: `build_slot.py:_acquire` polls `LOCK_NB` every 0.5 s; `client.rs` sets `start_time` before the client build; `build_history.tree_identity` hashes every untracked, non-ignored file | the three files; `.gitignore` ignores `target/`, not `target-raw/` | CONFIRMED | — |
| 24 | Kani holds the real slot through a raw `flock` | `ps` now: `flock /tmp/chronicler-engine-build-slot-1000.lock env CARGO_TARGET_DIR=…/target-kani cargo kani …` | CONFIRMED | Still true at 01:00. |
| 25 | Streaming sketch matches the code | `ports/llm_provider.rs:80-90` (one `complete` → `LlmCallResult`), `LlmCallRecorder` (`llm_recorder.rs:24`), `save_text` (`job.rs:376`, `gate.rs:794`), `ChangeKind` (`change.rs:67`), `SCREEN_PARTS` (13 parts), `DEFAULT_POLL_MS = 1000` | CONFIRMED (one gap) | The change counters are raised **after a commit**, in storage (`storage/changes.rs`). A "draft" kind that is not a storage write does not fit that registry. The sketch needs a separate in-memory counter, or the SSE route, and should say so. |
| 26 | "A fair slot that admits by memory … This alone removes the 10–100× gap" | `build_slot.py`; the waits of the night | OVERSTATED | FIFO order bounds starvation, not total wait: while demand exceeds one slot, the queue stays the same length. Admitting several builds at once helps only up to 3 CPUs; the report itself shows the browser tier is CPU-bound. The gap closes mostly by taking Kani and mutants off the slot (recommendation 2 already says this), not by fairness. |
| 27 | "headers after = total on 2924 OpenCode Go calls" | — | UNVERIFIABLE | No file or command cited. I did not recount. |

**Counts:** CONFIRMED 20, WRONG 2, OVERSTATED 3, UNVERIFIABLE 2.

## Method of the machine-wide wait number (item 7)

The method is sound in direction, but it has three biases. All three make the real gap larger
than reported, not smaller:

- **Waits inside the Python step are counted as step time.** The tests take the real slot, but they
  patch `both_print`, so their waits never print `acquired after`. On 2026-11-28 the Python step
  totals **2 433 s over 23 runs**. At about 12 s of real work per run, about 2 150 s of that is
  hidden slot wait (inferred).
- **Kani and mutants hold the slot outside `build.py`.** Their work is in no `build_*.log`, so
  "waits > steps" compares the waits against only part of what holds the slot.
- **Waits of concurrent processes are summed.** 17 186 s is the sum over runs, not wall time.
  The report's words "186 runs waited" are correct. Do not read the number as hours of wall clock.

## Required corrections

1. **Machine-wide wait (Conclusion A, A5 table, recommendation 2).** The report says "186 runs
   waited 12 433 s and spent 8 078 s in steps". The full logs give **17 186 s vs 9 794 s** (same
   186 files; the report took a snapshot while runs were still going). Add the Python-step caveat
   above. Evidence: `/tmp/rev_parse.py` over `logs/` and every `tmp/*/logs`, `tmp/*/*/logs`.
2. **A1 worst case (Conclusion A).** The report says "Its worst case was 364 s". A **1 220.11 s**
   Python step exists (`logs/build_20261128_234207_1878838.log`). Also restate A1's value at day
   level: the Python step was the largest step total of 2026-11-28 (2 433 s, ahead of browser
   2 048 s), and about 2 150 s of it was slot wait (inferred). The "0–340 s per gate" estimate in
   the recommendations table is too low; the observed range is 0 to about 1 210 s per gate.
3. **B1 writer time (Conclusion B).** The report says "5 calls (51 s)". The writer calls sum to
   **46.6 s**; 51.1 s includes the narrator call. Evidence: `b1/calls-table.md` rows 1–5.
4. **B2 gain (Conclusion B and recommendation 5).** The report says "about 1.2–1.5 s earlier" and
   "2–2.5× shorter". The data give **1.0–1.5 s** and **1.6–2.6×**. Evidence: `b1/calls-table.md`
   rows 13, 15, 17.
5. **"What 100× would take", item A1 (fair slot).** "This alone removes the 10–100× gap" is too
   strong. FIFO removes starvation and the variance of a wait, not the total wait. Say that the gap
   closes by removing the long non-build holders (Kani, mutants) and by running fewer heavy steps.
   Admission by memory adds little on 3 CPUs, because the CPU-bound tiers slow each other down.
6. **Label fixes.** "Run alone it uses 12.9 s of user CPU" and "headers after = total on 2924
   calls" have no evidence file. Add the command and its output, or label them inferred.
7. **Streaming sketch, step 3.** Say that the "draft" change kind cannot live in the storage
   change counters, because those are raised after a commit (`storage/changes.rs`). It needs a
   separate in-memory counter or the SSE route.

## Things the track missed (none changes an order of magnitude)

- **A1 matters more than ranked.** See correction 2: on the audit night, Python tests that waited for
  the slot were the single largest block of "step" time on the machine. A1 is still rank 1, and its
  stated benefit is understated.
- **A lead for the 16 s test (inferred, not profiled).** In `tests/http/story_memory.rs`,
  `cut_tokens_of` calls `story_of(&story.state)` once per Message id. `transcribed_ids` also reads
  the whole story. So the test reads the full padded story once per id in two writer calls. That is
  quadratic test-side work, and it fits "CPU, not waiting". Cheap to confirm: read the story once
  and pass it in.
- I saw no bigger lever in the logs or code than the ones the report lists.
