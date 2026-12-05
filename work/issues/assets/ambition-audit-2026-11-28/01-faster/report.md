# Track 01-faster — phase 2 report: "make this 100x faster"

Base commit `d0c84fc1`, worktree `tmp/ambition-wt/faster`, run on 2026-11-28/29 between 23:00 and 01:00 UTC.
Machine: 4 cores (3-CPU quota), 13 GB host / 8 GiB cgroup. Three other audit agents built at the same
time. A `cargo-mutants` loop and a Kani run (invariants track, 400–900 s per harness under the slot)
held the build slot for most of the night. Labels: **known** (measured or read, source cited),
**inferred**, **guessed**.

## Conclusion

### A — the development loop

- **The loop is not slow because of compile time. It is slow because of waiting for the one build slot.** My 14 build steps waited 1, 6, 15, 27, 29, 29, 34, 40, 372, 382, 721, 967, 1247 and 1585 s for the slot (known, `grep 'acquired after' logs/build_2026112*.log` in the worktree). The work behind the slot was 8–11 s for a one-line edit and a narrow test, 60 s of test run for the integration tier, and 214 s for the browser tier. Across every checkout's logs of 2026-11-28, 186 runs waited **17 186 s** for the slot and spent **9 794 s** in their steps (known; `slot_waits.py`, computed 2026-11-29 01:05:59 UTC, output `slot_waits.out`; all agents together, mine included). The wait is a sum over runs that overlapped, not wall-clock time. It also undercounts: the Python step's tests take the real slot but hide their wait lines, so about 2 150 s of the 2 433 s Python step total was slot wait (inferred: 23 runs at about 12 s of real work each).
- **Measured realistic speedup:**
  - **A1:** the Python step went from 81.3 s to 22.4 s while another holder held the slot for 60 s (reviewer rerun: 71.3 → 14.2 s). The ratio only reflects the 60 s holder; the real effect is that the holder's time is removed. The worst Python step of 2026-11-28 was **1 220.11 s** (`logs/build_20261128_234207_1878838.log`). The Python step was the largest step total of that day, 2 433 s, ahead of the browser tier's 2 048 s (known, `slot_waits.out`). With A1 it is bounded by the test work, about 10–22 s.
  - The edit→test loop is **8–11 s when the slot is free**. Of that, about 3–5 s compiles the lib and 3.7–8 s compiles and links one test target. The test run is 0.1–0.25 s (known, A3).
  - A merged test binary would make a full-tree relink 16.6 s → ≈ 8 s (inferred from the per-unit times).
- **Ceiling without architecture change:** with no slot wait, an uncontended full gate is about 440 s, and the work cannot go below about 300 s on this machine:
  - browser 214–237 s, CPU-bound at three Chromiums;
  - integration 60 s of run plus 28–75 s of compile;
  - guardrails 26–34 s.
  The realistic gain is 2–3× on the median contended gate and about 1.3× on an uncontended one (inferred).
- **What 100× would take** (443 s → 4.4 s for the gate, or 10 s → 0.1 s for the edit loop):
  1. **Fewer and shorter holders of the slot, and a fair queue.** Today the slot is one flock that waiters poll every 0.5 s. It has no queue order, so a waiter can starve. I measured a 1585 s wait while shorter steps from other checkouts got in. A FIFO queue removes the starvation and the spread of the waits, but not the total wait: while demand exceeds one slot, the queue stays as long. The gap between wall time and work time closes mainly by taking the long non-build holders (Kani, `cargo-mutants`) off the slot and by running fewer heavy steps. Admitting several builds by memory adds little on 3 CPUs, because the CPU-bound tiers slow each other down (A2).
  2. **Run only the tests that the change can reach.** The 1754 integration tests and 206 browser checks run on every gate, whatever changed. A module→test map would make most gates run a few dozen tests. This is the only lever that is of order 100× for the test run. It needs a dependency map that nobody keeps today (guessed effort: large).
  3. **A compile that does not touch nine targets.** A domain edit rebuilds the lib twice (lib and lib-test units, 4–8 s each) and relinks eight test executables of 66–103 MB. Split the domain into its own crate, merge the integration test roots into one binary, and use the Cranelift or a faster codegen backend for dev. Together these could bring the loop to about 2–3 s. That is 3–5×, not 100× (guessed).
  4. **A browser tier that does not open a fresh Chromium page per check.** Alone, a check costs 0.88 s, and 0.55 s of it opens the page (A2). In the full tier the same check costs about 2.2 s, because three Chromiums share three CPUs. Two options would cut most of the 214 s: a page kept per module, or the pure poll and ask logic of `dashboard-screen.js` moved to Node unit tests. But either option changes what the checks prove (guessed effort: large).

### B — the request path and a player turn

- **A turn is model time. The engine's own work is under 0.15 s per turn.**
  - *Normal turn* (no history cut, DeepSeek V4.1 Flash via OpenCode Go): Send → Narration visible 2.8–3.6 s, Send → controls usable 3.4–4.7 s (known, B1).
  - *Turn with a history cut:* the story memory writer ran 5 calls (46.6 s of model time) before the Narration in turn 1, and 3 calls (17.5 s) in turn 2. The text appeared after 51.1 s and 20.6 s, narrator call included (known, B1, `b1/calls-table.md` rows 1–5 and 8–10).
- **Measured realistic speedups:**
  - *Streaming (B2):* the first Narration text arrives at 0.96–1.89 s, against a total of 2.46–3.28 s. Text on screen could start about 1.0–1.5 s earlier, so the wait to the first word is 1.6–2.6× shorter (`b1/calls-table.md` rows 13, 15, 17).
  - *One shared HTTP client (B3):* building a `reqwest` client costs **0.08–0.54 s, median 0.21 s, per call** in the dev build (12 calls; the first call of a shared client cost 0.29 s and 0.62 s). A shared client costs 0.00 s after the first call. That is about 0.4 s per two-call turn, 8–12 % of a normal turn.
  - *Network handshake:* DNS+TCP+TLS to opencode.ai is only 0.05–0.09 s (curl). So the client build, not the handshake, is the cost.
  - *SQLite pragmas (B4):* WAL + `synchronous=NORMAL` makes a commit 2.43 ms → 0.04 ms. That is about 15 ms per turn, under 0.5 %.
- **Ceiling without architecture change:** about 1.15× on "controls usable" (client reuse plus the poll interval). Removing the 1 s poll adds up to 1 s more (inferred).
- **What 100× would take:** 100× on a 4 s turn is 40 ms. That is impossible while a remote model writes a ~600-character Narration in 2.5–3.8 s. The orders of magnitude that are reachable:
  1. **Take the story memory writer off the Send path.** Run it after the Narration, or in the background between turns, and accept that the next Narration may miss the newest entry. Cut turns go from 21–52 s to about 4 s. That is 5–13× on those turns, and they are the turns that hurt.
  2. **Stream the Narration to the screen** (the architecture is below). The first word comes 1.6–2.6× sooner.
  3. **Release the Send control when the Narration is saved.** Today the Quantifier (0.6–1.2 s) and Options keep the Job busy after the text is on screen (H9). The Game rules need the Quantifier result before the next Narration, so the next accept would have to wait for it, or chain it.
  4. Smaller and lower-priority: a shared client, a push channel instead of the 1 s `/changes` poll, and fewer prompt tokens (the Narration request is 89–97 KB of JSON, known from `llm_messages`).

## Experiment tables

### A1 — Python tests stop taking the machine-wide build slot (H2)

Fix: `scripts/tests/build_cli_support.py::make_ctx` points `CHRONICLER_BUILD_SLOT_LOCK` at a private temp lock for each test. Patch: `A1-pyslot.patch`. The "other holder" is a `flock <lock> sleep 60` on a private lock that the run also uses. So the measurement blocked no other agent.

| run | command | Python step | log/output | load |
|---|---|---|---|---|
| before, holder 60 s | `CHRONICLER_BUILD_SLOT_LOCK=/tmp/faster-fake-slot.lock python build.py py-tests` (patch reversed) | **81.34 s** [OK] | `a1-before.out` | load avg ~3–8; no real slot involved |
| after, holder 60 s | same, patch applied | **22.44 s** [OK], all 638 tests pass | `a1-after.out` | same |
| one module, holder 40 s, before | `python -m unittest discover scripts/tests -p test_build_cli_summary.py` | 39.29 s | `a1-before-summary.txt` | — |
| one module, free private lock | same | 0.228 s | — | — |

Known side finding: these tests run `_seed_cold_target` and `_stamp_target` against the real `target/` of the checkout (`build.py:893-911`). In a fresh worktree with a cold target, a Python test run would seed 2.7 GiB (inferred from the code; not run).

### A2 — where the integration and browser time goes (H3, H5)

`--test-timings` works only on the full gate (`build.py: error: --test-timings only apply to the full gate`), which the inventory had wrong. nextest writes `target/nextest/default/junit.xml` on every run, so I parsed that (`parse_junit.py`).

| tier | command | result | log | load |
|---|---|---|---|---|
| integration (seeded cold) | `python build.py integration` | compile 75 s (`Finished … in 1m 15s`), run 60.4 s, step 136.66 s; 1754 tests, sum of test time 180.8 s | `logs/build_20261128_230314_1774390.log`, `junit-integ1.summary.txt` | slot wait 29 s |
| browser (full tier) | `python build.py browser` | compile 19.8 s, run **214.0 s**, step 234.4 s; 44 tests, sum 638.7 s; 206 stub checks, sum 455 s | `logs/build_20261128_232735_1850228.log`, `junit-browser1.summary.txt` | slot wait 372 s; other agents active |
| one browser test, phase timer | `python build.py test-pattern run_screen_checks --test-target browser` with `A2-browser-phase-timer.patch` | test 21.06 s alone (45.0 s inside the full tier) | `logs/build_20261129_001642_1892217.log`, `a2-phases.summary.txt` | slot wait 1247 s |

Per-binary test time, integration tier (known, junit): `http` 474 tests 98.9 s, lib 1134 tests 63.9 s, `storage` 142 tests 16.6 s, `bootstrap` 4 tests 1.3 s. Most tests take under 0.25 s each: 733 take under 0.05 s, and 1688 take under 0.25 s. One test is an outlier: `story_memory::test_a_cut_over_one_call_makes_several_writer_calls_before_the_narration` takes 16.2 s, which is 16 % of the `http` binary.

**A6 — the cause of the outlier: the test's own assertions, quadratic in the story length.** Verdict: confirmed by code reading and by a comparison run; the fix itself is not measured.

- Known, run: the prebuilt test binary (no build; `a6/run_outlier.py`, output `a6/run_outlier.out`, 2026-11-29 01:05 UTC, load average 1.70) runs the outlier in 12.59 s wall with **12.23 s user CPU** and 0.06 s sys. A sibling test with the same `SPLITTING` story (400 padded Messages), the same Action and *three* writer calls, `test_a_failed_call_in_a_split_keeps_the_entries_of_the_calls_before_it`, takes **0.53 s**. So the engine's Job over this story costs about 0.5 s, and about 12 s is in what only the outlier does.
- Known, read: only the outlier sums tokens with `cut_tokens_of` (`tests/http/story_memory.rs:485-492`). It is called once per transcribed Message id (`:520-521`, `:527`). Each call runs `story_of`, which reads the whole story through `GameViewQuery::story_messages` → `StoryReads::messages` (`stories.rs:116-127`). That read is the known N+1: one query for the ids, then one Message query and one Swipe query per Message (`load_message`, `stories.rs:362-372`). Then it scans for one id.
- Inferred: a padded Message is about 105 characters, about 31 tokens with overhead, so the two writer calls of 4 000 tokens hold about 200 ids. That is about 200 full reads of about 400 Messages, roughly 160 000 SQLite queries and 80 000 `Message` builds in a debug build. The work is O(cut × story), so quadratic in the story length.
- Test-side fix (not production): read the story once with `story_of`, build an id → tokens map, and pass it to the sums. Expected: 16 s → under 1 s, like the sibling test. I did not measure it, because the build slot was held at 01:04 (`build_slot.py --status`: held, recorded holder `Running integration tests...` in `tmp/ambition-wt/delete-half`), and the task said not to wait. No patch was made.
- `transcribed_ids` also reads the whole story, but only once per writer call, so it is linear and cheap.

One stub check of `run_screen_checks`, alone (known, 21 checks):

| phase | median s | share |
|---|---|---|
| stub server start | 0.002 | 0 % |
| open page: `new_page` 0.170, init scripts 0.015, `goto` 0.165, story-log wait 0.128, screen wait 0.045 | **0.546** | 63 % |
| the check itself | 0.245 | 31 % |
| convergence check | 0.040 | 5 % |
| close | 0.004 | 0 % |

Inside the full tier the same module took 45 s against 21 s alone. Three Chromiums on three CPUs make every check about 2× slower. So the tier is CPU-bound, and a higher concurrency cannot help (inferred; `ENVIRONMENT.md` records 2/3/4 at once = 75/66/65 s). I did not try a fix, because each browser run waited 6–21 minutes for the slot tonight. The cheapest candidate is to keep one browser context and page per runner and reset its state between checks. It would save up to about 0.3 s of the 0.55 s open per check, which is about 20–25 % of the tier (guessed). The cost is weaker isolation between checks.

### A3 — the edit→test loop and the crate breakdown (H4)

Narrow loop through `build.py` (script `a3/loop.sh`; edit = toggling `.min(u64::MAX)` on one line of `src/domain/model/saved_games_page.rs`, or one string in `src/adapters/driving/http/games/handlers/games.rs`):

| case | compile+link (`Finished`) | test run | step | slot wait | log |
|---|---|---|---|---|---|
| no edit, lib target | 0.81 s | 0.134 s | 1.67 s | 382 s | `logs/build_20261128_231103_1802559.log` |
| domain edit → `history_cut` in lib | 10.20 s | 0.110 s | 10.89 s | 29 s | `logs/build_20261128_231727_1821318.log` |
| same | 9.11 s | 0.216 s | 11.10 s | 27 s | `logs/build_20261128_231844_1824628.log` |
| same | 6.60 s | 0.110 s | 8.36 s | 6 s | `logs/build_20261128_231923_1827147.log` |
| handler edit → `games_pages` in `http` | 10.06 s | 0.231 s | 10.83 s | 1 s | `logs/build_20261128_231938_1827784.log` |
| same | 8.83 s | 0.246 s | 10.85 s | 40 s | `logs/build_20261128_231950_1828643.log` |
| no edit, `http` | 0.98 s | 0.229 s | 1.85 s | 34 s | `logs/build_20261128_232042_1830604.log` |

Raw `cargo build --timings`: `a3/raw_timings.py`. It holds the real slot (the slot was acquired after 133 s), uses the `build.py` lld env, and builds into `CARGO_TARGET_DIR=<worktree>/target-raw`, seeded from the main checkout. The HTML reports are in `a3/timings-*.html`, and `a3/parse_timings.py` reads them. Only workspace units compiled, because the seed covered the third-party crates.

| build | wall | per unit (s) |
|---|---|---|
| seeded, all test targets | 75.7 s | lib-test 39.3, lib 26.3 (rmeta at 15.6), `browser` 29.6, `http` 27.6, `guardrails` 13.4, `bootstrap` 13.2, `llm` 8.6, `storage` 8.0, `architecture` 2.0, bin 1.8 |
| one-line domain edit, all test targets | 16.6 s | lib-test 8.0, `http` 6.6, `browser` 5.3, lib 5.0 (rmeta 3.3), `llm` 3.1, `guardrails` 2.9, bin 2.0, `bootstrap` 2.0, `storage` 1.9 |
| one-line domain edit, `--test http` only | 7.75 s | lib 3.7 (rmeta 2.6), `http` 3.7, bin 1.35 |

Reading (inferred): after an edit, each test executable costs 2–7 s, mostly the link of a 66–103 MB file. The lib is compiled twice, once as the lib and once as the lib-test unit. One merged integration binary would remove about 6 of the 9 links from a full-tree build, so 16.6 s → about 8–10 s. I did not prototype the merge. It touches the nextest filters (`binary(browser)`, `binary(architecture)`), the `build.py` tiers and `check_test_structure.py`. Each measured run also waited 6–26 minutes for the slot. Third-party crates did not show up, because they are seeded and cached by sccache. I did not measure a fully cold breakdown, which would need about 12 minutes holding the slot.

Side finding (known): the raw target dir `target-raw/` is untracked. While it existed, `build.py` stalled before it wrote a log, because `build_history.tree_identity` runs `git hash-object` on every untracked, non-ignored file, and here that was 4 GB. Any big untracked file in a checkout slows every `build.py` run in the same way. Normally `tree_identity` costs 0.04–0.10 s, and `build.py --help` costs 0.28–0.30 s.

### A4 — clippy scope for a non-test edit (H6)

Not measured. My `python build.py clippy` after a domain edit failed at `cargo fmt --check` on my own probe code (`logs/build_20261129_005222_1924387.log`). Another try would have waited 20+ minutes for the slot. Inferred from A3: the lib reaches rmeta in 2.6–3.3 s after an edit, and clippy of the lib alone stops there. Clippy of all targets also checks the 8 test targets, and the step median is 16.3 s (inventory). So a `--lib` clippy for a src-only edit would be about 4–6 s, saving about 10 s per clippy (guessed until measured).

### A5 — other findings

| finding | evidence | effect |
|---|---|---|
| The slot is not fair. Waiters poll `flock(LOCK_NB)` every 0.5 s, so the first poller after a release wins, not the oldest waiter. | `scripts/build_slot.py:_acquire`; my waits of 967, 1247 and 1585 s while other checkouts' shorter steps ran | starvation on a busy night |
| The slot is held for long non-build work: Kani harnesses run 400–900 s each under a raw `flock` of the slot lock, and the `cargo-mutants` loop runs too. | `ps` during the night: `flock /tmp/chronicler-engine-build-slot-1000.lock … run_kani.sh 900 …` | the main cause of tonight's waits |
| Slot waits exceed step time machine-wide | 2026-11-28: 17 186 s waited vs 9 794 s of steps over 186 runs (`slot_waits.py`, computed 2026-11-29 01:05:59 UTC, `slot_waits.out`; every `build_*.log` of every checkout). A sum over overlapping runs, not wall time. It undercounts the wait: Python-step slot waits (about 2 150 s, inferred) show as step time, and Kani and mutants hold the slot outside `build.py` logs | waits are the biggest share of loop time |

### B1 — real turn timeline (DB copy with 202-Message Game 10)

Server: the worktree dev build (`python build.py run -- --port 3105 --host 127.0.0.1`, then the same binary restarted with environment flags). DB: a copy of `target/ui-investigator/debug/chronicler_3001.db`. It came from another branch: its `user_version` was 35 but it had no `memory_entries` table. I set `user_version=34` on my copy, so migration 35 created the table. The driver is `b1/turn_timeline.py`. It polls `/changes` every 50 ms and loads `/screen?parts=story-log,status-display,send-control` on each change. The real page polls every 1000 ms, which adds 0–1 s to each moment below.

| turn | client | Send → Narration visible | Send → controls usable | writer calls before the Narration |
|---|---|---|---|---|
| 1 | new client per call, no stream | 51.08 s | 52.41 s | 5 (8.97 + 10.91 + 12.65 + 11.36 + 2.75 s) |
| 2 | new client per call, no stream | 20.64 s | 21.79 s | 3 (7.97 + 4.64 + 4.87 s) |
| 3 | stream + shared client | 3.59 s | 4.73 s | 0 |
| 4 | stream + shared client | 2.95 s | 4.10 s | 0 |
| 5 | stream + shared client | 2.79 s | 3.42 s | 0 |
| 6 | shared client, no stream | 3.54 s | 4.60 s | 0 |

The first two turns caught up the memory entries that this copied DB lacked. The main checkout's logs show 6 writer calls in 28 days, so turns like these are rare in normal play (inferred). `POST /action` answered in 7–45 ms. The Narration still shows only when the call ends, because the screen does not stream yet. The Narration request is 88.9–97.2 KB of JSON and the Quantifier request is 6.2–7.2 KB (known, `llm_messages.raw_request_json`). The per-call table is in `b1/calls-table.md`.

### B2 — streaming probe (H8)

Patch `B2-B3-stream-and-client-probe.patch`. It changes the transport only. `CHRONICLER_PROBE_STREAM=1` sends `stream: true` with `include_usage`, reads the SSE lines, adds the `delta.content` pieces into the same text, and builds a non-stream-shaped JSON for the normal parser. The rest of the engine is unchanged.

| call | first chunk = first content | total | first / total |
|---|---|---|---|
| Narration, turn 3 | 1.893 s | 3.28 s | 0.58 |
| Narration, turn 4 | 1.628 s | 2.62 s | 0.62 |
| Narration, turn 5 | 0.962 s | 2.46 s | 0.39 |
| Quantifier ×3 | 1.026 / 1.075 / 0.569 s | 1.11 / 1.11 / 0.66 s | 0.92 / 0.97 / 0.86 |

No reasoning deltas came (`first_reasoning=None`). In the main checkout's server logs, `headers after` is within 0.02 s of `total` on 3 502 of 3 518 OpenCode Go calls (median body after headers 0.000 s), against 3 of 263 for OpenRouter (median 2.16 s body after headers) (known; `headers_vs_total.py`, output `headers_vs_total.out`, computed 2026-11-29 01:06 UTC over 28 logs; the earlier "2924 calls" came from an uncited parse at 23:58 and is replaced). So OpenCode sends the headers only with the whole body (inferred), and no log on disk could show time to the first token before.

What streaming to the screen would take (architecture only, not built):

1. **Port:** `LlmProvider` returns one text. It needs a second, streaming call that gives the pieces to a sink while it also returns the final text. The recorder (`LlmCallRecorder`) records the final text only.
2. **Job:** the narrate step would publish the partial text to an in-memory "draft" per Game. This is not a storage write, because a partial Narration must never be a Message. `save_text` stays the only write, so the writer rule and the transactions do not change.
3. **Change numbers:** the page needs to learn about each piece (throttled to about 100 ms). The "draft" cannot be a new kind in the storage change counters, because those are raised after a commit (`storage/changes.rs`), and a draft is never committed. It needs a separate in-memory counter next to them, or the SSE route of step 4. Otherwise `/changes` would make a full `/screen` load for each token.
4. **Screen:** a new `draft` part, rendered from the in-memory draft. Or, better, a Server-Sent-Events route that the page reads while the Game is busy, because the 1 s poll would eat most of the 1.4 s gain. When the Message lands, the story log replaces the draft.
5. **Failure rules:** a call that fails half-way must clear the draft. The failure banner stays as it is.

The effort is medium. The parts are new: the port method, the draft registry, the change kind, the screen part or SSE route, and the browser checks.

### B3 — one shared HTTP client (H11)

| measure | value | source |
|---|---|---|
| `reqwest` client build, new client per call (12 calls) | 0.084–0.541 s, median ≈ 0.21 s | `PROBE client ready` lines, `b1/calls-table.md` |
| first call of a server with the shared client | 0.293 s, 0.619 s | same |
| later calls with the shared client (5 calls) | 0.000 s | same |
| DNS+TCP+TLS to opencode.ai | 0.046–0.087 s; reused connection 0 s | `curl -w` on `/zen/go/v1/models` (no model call) |

So the client build costs more than the handshake. The build is slow in the debug dev server, probably because it loads the TLS root certificates (guessed; not profiled). Today the "headers after" time includes the client build, because `start_time` is set before it (`client.rs`).

### B4 — engine-side costs

| measure | value | command / output |
|---|---|---|
| `GET /changes` | median 1.61 ms, p90 2.26 ms | `b4/screen_bench.py`, `b4/screen_bench.out` (dev build, Game 10 with 202 Messages, idle) |
| `GET /screen` of the 8 parts of the Game tab | median 34.9 ms, p90 43.7 ms, 128 KB | same |
| largest part: `story-log` | 24.3 ms, 127 KB | same |
| other parts | 2.2–8.4 ms each | same |
| `/screen` during a turn (3 parts) | median 38–106 ms | `b1/turn*.json` |
| commit of one small write, `journal_mode=delete` + `synchronous=FULL` (today) | median 2.43 ms | `b4/sqlite_bench.py` (Python sqlite3 on a copy, same disk) |
| WAL + FULL | 0.86 ms | same |
| WAL + NORMAL | 0.04 ms | same |
| read of the newest 50 Messages with the swipe count | 0.30 ms (delete) / 0.16 ms (WAL) | same |
| screen loads per normal turn with a 50 ms poll | 3–4 | `b1/turn3-6*.json` |

Per turn (inferred): 4–8 commits × 2.4 ms is about 15 ms, and 4 screen loads × 40–100 ms is 0.2–0.4 s of server CPU. Both are off the model's critical path, except the poll delay of up to 1 s.

## Real model calls

**20 calls in total, under the cap of 24.** All went through the worktree dev server, with OpenCode Go and `deepseek-v4.1-flash`, driven by `POST /action`.

| # | turn | what | purpose |
|---|---|---|---|
| 1–5 | 1 | story memory writer ×5 | B1 baseline (catch-up of the copied DB) |
| 6–7 | 1 | narrator, Quantifier | B1 baseline, B3 client cost |
| 8–10 | 2 | story memory writer ×3 | B1 baseline |
| 11–12 | 2 | narrator, Quantifier | B1 baseline, B3 |
| 13–18 | 3–5 | narrator + Quantifier ×3 | B2 stream + B3 shared client |
| 19–20 | 6 | narrator, Quantifier | B3 shared client, no stream |

## Recommendations, ranked by (owner time saved per day) / effort

| rank | change | saves (estimate) | effort |
|---|---|---|---|
| 1 | **Land A1** (private slot lock in the Python tests) | 0 to about 1 210 s per gate on a busy day (worst Python step 1 220 s); on 2026-11-28 about 2 150 s of the 2 433 s Python step total was slot wait (inferred). It also stops blocking other checkouts (known: 81 → 22 s with a 60 s holder) | 5 lines, done (`A1-pyslot.patch`) |
| 2 | **A slot policy, then a fair queue.** Keep long non-build jobs (Kani, mutants) off the shared slot, or give them a separate low-priority lane; this is what cuts the total wait. Make the slot a FIFO ticket queue; this removes the starvation, not the total | tonight's waits of 6–26 min per step shrink to the build work ahead in the queue; the machine-wide waits were at least 17 186 s summed over the runs of 2026-11-28 | small–medium, `scripts/build_slot.py` |
| 3 | **Share one `reqwest` client** (one per provider, built at wiring) | 0.2 s per call, about 0.4–0.6 s per turn (8–12 %); for Autoplay, about 10 % more turns per hour | small; the probe shows the shape. The clean version builds the client once in the provider adapter |
| 4 | **Move the story memory writer off the Send path** | 17–51 s on each cut turn (rare in normal play, common in long stories) | medium–large: a domain decision about entries that arrive late |
| 5 | **Stream the Narration to the screen** | about 1.0–1.5 s to the first word per turn (1.6–2.6× sooner) | medium (the 5 parts above) |
| 6 | **Merge the integration test roots into one binary** | about 6–8 s per full-tree relink, several times a day | medium: nextest filters, `build.py` tiers, structure checks |
| 7 | **Fix the 16 s `story_memory` test (A6):** read the story once and sum tokens from an id map instead of calling `cut_tokens_of` per id | about 12–15 s of CPU per integration run, and the longest single test drops from 16 s to under 1 s (inferred, not measured) | small, test-side only, no production change |
| 8 | Browser tier: keep a page per runner, or move the poll and ask logic to Node tests | about 20–25 % of 214 s per browser run (guessed) | medium–large, and it weakens isolation |
| 9 | `clippy --lib` for a src-only change | about 10 s per clippy (guessed) | small, but needs a rule for when tests changed |
| 10 | SQLite WAL + `synchronous=NORMAL` | about 15 ms per turn; it matters only under concurrency | small, but it needs a durability decision |

## Reproduce the two key measurements

1. A1, Python tests under a held slot (no real slot is touched):
   ```bash
   cd tmp/ambition-wt/faster; L=/tmp/fake.lock
   (flock $L sleep 60) & sleep 1; CHRONICLER_BUILD_SLOT_LOCK=$L python build.py py-tests   # with the patch: about 22 s
   git apply -R ../../ambition-audit/01-faster/A1-pyslot.patch
   (flock $L sleep 60) & sleep 1; CHRONICLER_BUILD_SLOT_LOCK=$L python build.py py-tests   # without: about 81 s
   ```
2. B2/B3, the stream and the client cost on real calls (2 calls per turn):
   ```bash
   cd tmp/ambition-wt/faster; git apply ../../ambition-audit/01-faster/B2-B3-stream-and-client-probe.patch
   python build.py run -- --port 3105 --host 127.0.0.1   # once, to build and link .env; then stop it
   ~/.local/share/chronicler-evidence/issues/40/ambition-audit/01-faster/b1/server.sh probe CHRONICLER_PROBE_STREAM=1 CHRONICLER_PROBE_REUSE=1
   python3 ~/.local/share/chronicler-evidence/issues/40/ambition-audit/01-faster/b1/turn_timeline.py http://127.0.0.1:3105 "I look around." /tmp/t.json
   python3 ~/.local/share/chronicler-evidence/issues/40/ambition-audit/01-faster/b1/calls.py   # first content vs total, client build time
   ```

## Files

- Patches:
  - `A1-pyslot.patch`
  - `A2-browser-phase-timer.patch` (measurement only)
  - `B2-B3-stream-and-client-probe.patch` (measurement only, switched on by environment flags)
- Data:
  - `junit-integ1.xml` and `junit-browser1.xml`, with their `.summary.txt` files
  - `junit-a2-phases.xml` and `a2-phases.summary.txt`
  - `a3/` (the loop script, raw timings, and timing HTML)
  - `b1/` (the turn JSONs, the call table, and the scripts)
  - `b4/` (the benchmarks and their output)
  - `slot_waits.py` / `slot_waits.out`, `headers_vs_total.py` / `headers_vs_total.out`, `a6/run_outlier.py` / `a6/run_outlier.out` (added after review)
- Server logs: `tmp/ambition-wt/faster/logs/chronicler_20261129*.log`.

## Review corrections applied

The review (`review.md`, verdict ACCEPT WITH CORRECTIONS) asked for seven corrections. All are applied.

1. **Machine-wide wait.** Recomputed with `slot_waits.py` at 2026-11-29 01:05:59 UTC: 186 runs, 17 186 s waited vs 9 794 s of steps (was 12 433 / 8 078 s, a snapshot taken while runs were still going). Added that the sum is over overlapping runs and undercounts, because Python-step slot waits show as step time. Applied in Conclusion A (first bullet), the A5 table, and recommendation 2.
2. **A1 worst case and day-level value.** "364 s" replaced by the 1 220.11 s Python step of `logs/build_20261128_234207_1878838.log`. Added that the Python step was the largest step total of 2026-11-28 (2 433 s vs browser 2 048 s), about 2 150 s of it slot wait (inferred), and the reviewer's rerun (71.3 → 14.2 s). Applied in Conclusion A (A1 bullet) and recommendation 1 ("0–340 s" → "0 to about 1 210 s").
3. **B1 writer time.** "5 calls (51 s)" → "5 calls (46.6 s of model time)"; 51.1 s is Send → Narration visible with the narrator call. Turn 2 corrected to 17.5 s. Applied in Conclusion B; "20–52 s" in the 100× list → "21–52 s".
4. **B2 gain.** "1.2–1.5 s earlier, 2–2.5×" → "1.0–1.5 s earlier, 1.6–2.6×". Applied in Conclusion B (measured speedups and the 100× list) and recommendation 5. Also fixed the client-build range in Conclusion B (0.08–0.54 s; 0.62 s was the first shared-client call).
5. **Fair slot claim.** "This alone removes the 10–100× gap" removed. Item 1 of "What 100× would take" now says FIFO removes starvation, not the total wait, and the gap closes by removing Kani and mutants from the slot and running fewer heavy steps. Recommendation 2 reordered the same way.
6. **Unsupported claims.** "12.9 s user CPU" replaced by a recorded run: 12.23 s user, 12.59 s wall (`a6/run_outlier.out`). "Headers after = total on 2924 calls" replaced by a recorded parse: 3 502 of 3 518 OpenCode Go calls (`headers_vs_total.out`). Applied in A2 and B2.
7. **Streaming sketch step 3.** Now says the draft cannot be a storage change kind, because those counters are raised after a commit (`storage/changes.rs`), and needs a separate in-memory counter or the SSE route. Applied in B2.

Also added from the review's lead: **A6**, the cause of the 16.2 s outlier test (in A2), and recommendation 7 rewritten to its test-side fix.
