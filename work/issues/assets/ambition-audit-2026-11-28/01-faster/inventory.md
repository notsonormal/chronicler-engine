# Track 01-faster — phase 1 inventory

Read-only measurements, all on this machine, from the main checkout's `logs/` and from
`tmp/ambition-wt/faster` at base commit `d0c84fc1`. No cargo or `build.py` compiling step was run.
Every row cites its source. Labels: **known** = read or ran it; **inferred** = follows from known
facts by a stated rule; **guessed** = a belief I did not verify.

## Headline

1. **The development loop is dominated by waiting for one machine-wide token, not by compiling.**
   Across the 110 build logs, steps waited **54 times for a total of 4588 s** (median 49 s per
   wait) and one holder — a `cargo-mutants` run in `tmp/mut-wt`, holding since 19:59 today — owns
   **143** of the 185 "Held by" lines. The per-step timing summary does not count this wait.
   *(known: `grep -c 'Build slot acquired after' logs/build_*.log`)*

2. **The gate's Python step sometimes measures the build-slot queue, not the tests.** 32 tests in
   `scripts/tests/` call `build._run_step`, which takes the real slot through
   `build.py:915 _cargo_slot` → `scripts/build_slot.py:178 _acquire`. So the 638-test Python suite
   costs **9.1 s** at p10, **11.6 s** at median, **174 s** at p90 and **364 s** at worst.
   *(known: step-timing table below; and a faulthandler dump inside
   `test_build_cli_summary.RunStepReadsOutputTests`) *

3. **The request path is 95 %+ model latency; the engine's own work between calls is ~0.1 s.**
   From 3789 real calls in `logs/chronicler_*.log`: narration median **3.80 s**, Quantifier median
   **1.69 s**, Options median **2.48 s**, story-memory writer median **14.14 s** (rare). The gap
   from the end of one call to the send of the next has median **0.10–0.17 s**.
   *(known: parser over `logs/chronicler_*.log`, command in B3)*

## Part A — the development loop

### A1. Subcommand cost, last 30 days, passing runs only

Source: `logs/build_history.txt` (999 rows, `2026-10-31T00:24:08` … `2026-11-28T22:43:21`),
`exit_code == 0`, `timestamp >= 2026-10-28`. Script: parse `timestamp | duration_s | exit_code |
args | tree | tests`, group by the first word of `args`. Wall time includes any build-slot wait.

| subcommand | n | median s | p90 s | max s |
|---|---|---|---|---|
| `test-pattern …` (any pattern) | 170 | 7.2 | 33.8 | 143.4 |
| `validate-docs` | 133 | 0.7 | 1.6 | 2.9 |
| `clippy` | 101 | 19.7 | 39.0 | 237.8 |
| `vale` | 84 | 0.6 | 1.5 | 5.4 |
| full gate (no step name) | 51 | 322.5 | 399.0 | 572.1 |
| `fmt` | 49 | 1.5 | 2.0 | 4.0 |
| `guardrails` | 28 | 28.3 | 46.4 | 71.8 |
| `integration` | 27 | 69.8 | 105.1 | 120.6 |
| `--no-browser` | 24 | 129.4 | 300.5 | 723.2 |
| `run` (dev server) | 15 | 20.2 | 129.8 | 147.3 |
| `py-tests` | 11 | 10.1 | 523.4 | 679.1 |
| `duplicates` | 6 | 1.6 | 2.0 | 2.9 |
| `pi-tests` | 7 | 1.0 | 2.5 | 3.6 |
| `browser` | 1 | 256.5 | — | 256.5 |
| `--coverage …` | 4 | 647.9–1251.6 | — | 1251.6 |

### A2. Per-step cost, from the step timing summary every log carries

Source: `--- Step Timing Summary ---` block of each `logs/build_*.log` (20 full-gate runs carry
both tiers). Figures are the step timer, which **excludes any build-slot wait**.

| step | n | median s | p10 | p90 | max |
|---|---|---|---|---|---|
| Running browser tests | 9 | 201.3 | 179.3 | 237.7 | 237.7 |
| Running integration tests | 13 | 68.7 | 58.8 | 97.9 | 100.9 |
| Running guardrail tests | 22 | 34.6 | 22.9 | 48.7 | 143.1 |
| Running clippy | 41 | 16.3 | 0.6 | 28.3 | 67.9 |
| Running Python tests | 20 | 11.6 | 9.1 | **174.0** | 364.0 |
| Checking formatting / Formatting | 23 | 2.5 / 1.9 | 1.4 | 3.9 | 8.2 |
| Checking for duplicate code | 27 | 1.9 | 1.3 | 4.2 | 4.3 |
| Running pi extension tests | 22 | 1.6 | 0.8 | 2.5 | 2.7 |
| Validating markdown docs | 34 | 0.7 | 0.5 | 1.5 | 2.0 |
| Linting prose with Vale | 29 | 0.7 | 0.4 | 1.6 | 1.7 |
| all 15 remaining check steps together | 20 | ≈1.5 | — | — | — |

### A3. The three newest passing full-gate logs

| log | row wall s | step total s | slot wait s | browser | integration | guardrails | clippy | python |
|---|---|---|---|---|---|---|---|---|
| `build_20261128_195823_838494.log` | 443 | 440.08 | 0 | 237.71 | 97.86 | 41.32 | 0.77 | 16.95 |
| `build_20261128_214602_1385922.log` | 300 (`--no-browser`) | 209.75 | 88 | skipped | 100.87 | 23.74 | 13.56 | 57.53 |
| `build_20261128_222958_1621305.log` | 449 (`--no-browser`) | 258.23 | 187 | skipped | 54.39 | 31.33 | 1.54 | 156.22 |

The 195823 run is the only recent full gate with **no** slot wait: 443 s wall = 440 s of steps.
Browser tier = 54 % of it. `--no-browser` uncontended ≈ 210–258 s.

Compile vs link vs run, as the logs show it (nextest prints `Finished test profile …` and then its
own `Summary`):

| log | step | compile+link | run | step total |
|---|---|---|---|---|
| 124046 (standalone `integration`) | integration | 27.98 | 61.30 | 89.99 |
| 214602 | integration | 40.23 | 59.93 | 100.87 |
| 222958 | integration | 0.32 | 53.41 | 54.39 |
| 222958 | guardrails | 3.86 | 25.87 | 31.33 |
| 195823 | browser | 0.73 | 235.11 | 237.71 |

So a source change costs **28–40 s of test-tree compile and link** before the integration tests can
run; a no-change run is pure test time.

Totals per test binary: **not in any log.** nextest prints only "N tests across M binaries". The
integration step is 1754 tests across 6 binaries; guardrails 309 across 2; browser 44 across 1; the
lib unit tests run inside the integration selection. Per-binary totals and the 40 slowest
integration tests need:
`python build.py integration --test-timings` (flag at `build.py:548`, reads nextest's
`target/nextest/default/junit.xml`, `duration` is per test).

The 40 slowest **browser** tests are on record in `tmp/browser_timing.out` (44 tests, 61 stub
checks, sum of check time 1553 s). Slowest 12: `stub::screen::run_screen_checks` 54.56 s,
`stub::dialog::run_dialog_checks` 46.84, `stub::failure_display::run_failure_display_slot_checks`
39.79, `stub::game_header::run_game_header_checks` 38.60, `stub::action_controls::…` 31.34,
`stub::layout::run_layout` 29.80, `stub::story_log_edit::…failure…` 28.50, `…mode…` 27.30,
`stub::reports::run_report_checks` 27.05, `stub::dashboard::run_dashboard_action_area_checks`
26.85, `stub::games::run_games_checks` 26.18, `stub::form_failures::…` 22.11.

### A4. Structure that drives cost

| fact | value | source |
|---|---|---|
| test targets | **9** (the lib test, the `chronicler_engine` bin, plus the 7 `[[test]]` binaries `architecture`, `guardrails`, `storage`, `bootstrap`, `http`, `browser`, `llm`) — nextest counts 1 browser + 8 skipped | `Cargo.toml:58-93`; browser step log line `(8 binaries skipped)` |
| size of one test executable | 66–103 MB (`http` 102.8 MB, `browser` 94.9 MB, `bootstrap` 94.5 MB, `chronicler_engine` 87.1 MB) | `ls -la target/debug/deps` |
| lib rlib | 49–51 MB | same |
| each test binary links the whole lib | yes, by construction | `known` |
| `[[test]]` entries vs test files | 7 entries; `tests/` holds 138 `.rs` files, all pulled into those 7 roots | `find tests -name '*.rs' \| wc -l` |
| crates in `Cargo.lock` | **437** | `grep -c '^\[\[package\]\]' Cargo.lock` |
| proc-macro crates | 16 named, incl. `syn`, `quote`, `proc-macro2`, `thiserror-impl` ×2, `tokio-macros`, `yoke/zerovec/zerofrom/zerocopy-derive`; `askama` and `harper-core` bring their own derive trees | same |
| `build.rs` in the repo | **none** | `find . -name build.rs` (excluding `target/`) |
| dev profile | `opt-level = 0`, `debug = "line-tables-only"` | `.cargo/config.toml` |
| release profile | `lto = "thin"`, `codegen-units = 1`, `opt-level = 3` | same |
| incremental | not set (cargo default on for dev) | same |
| rustc wrapper | `scripts/sccache-wrapper.sh`, sccache present at `~/.local/bin/sccache` | same; `command -v sccache` |
| linker | `scripts/lld-linker.sh`, ~4× faster than GNU ld | `ENVIRONMENT.md:30` |
| special opts | `harper-core` and `fst` at `opt-level = 2` in dev: 3.9 s → 0.4 s per Harper test | `Cargo.toml:99-104` |
| nextest | `test-threads = 3`, browser `threads-required = 1`, `slow-timeout 60 s` (180 s for `architecture` and `run_*` browser tests) | `.config/nextest.toml` |
| source size | 48 875 lines / 332 files in `src`, 54 901 lines in `tests` | `wc -l` |

### A5. Sleeps, timeouts, polling in tests

Overall the tests wait on events, not on the clock. Browser helpers poll a settled-swap counter
(`tests/test_utils/htmx_settle.rs`, `SETTLE_TIMEOUT = 5 s`), and the screen script's poll is paused
with `data-poll-ms="3600000"` (`tests/test_utils/screen.rs:14`). Items that do add fixed time:

| site | wait | added time |
|---|---|---|
| `tests/http/support/http_requests.rs:211-273` | `wait_idle`/`wait_settled`/`wait_for_jobs` poll every 10–15 ms up to a caller timeout | bounded by the work, not by the poll |
| `tests/llm/flow_llm_tests.rs:41` | `sleep(500ms)` in a 30 s outer poll | skipped in the default gate (2 LLM tests skipped) |
| `tests/test_utils/wait.rs:14-40` | `wait_for_llm_idle` polls `/screen` every 200 ms up to 180 s | only in autoplay tests |
| `src/test_support/chat_completions_mock.rs:14-15` | 5 s socket timeouts | none in the happy path |
| `scripts/tests/test_build_slot.py:29` | holder process sleeps **60 s** while holding the machine-wide slot | up to 60 s, and it blocks every other checkout |
| `tests/infrastructure/guardrails/*` | 12 sleep references | guardrail step is 34.6 s median for 309 tests |

The perceived wall-time cost of sleeps is small. The cost that matters is the slot hold above.

### A6. Browser tier

Runs Playwright **from Rust** (`playwright-rs = "0.9"`, `Cargo.toml`); playwright-rs starts the Node
driver and Chromium itself, so a gate run needs both. Concurrency: 3 tests at once
(`threads-required = 1` against `test-threads = 3`; the comment records that 4 at once exhausted the
8 GiB limit). Each test drives a page against a stub server (`tests/test_utils/stub_server.rs`), not
a real Job. Wall time 195.8–237.7 s over 9 runs for 44 tests; per-test 9.1 s to 54.6 s.
The dominant cost is per-check browser round trips: 61 checks take 1553 s of check time in total.

### A7. Python and docs steps

| step | median | p90 | root cause |
|---|---|---|---|
| Python tests (638 tests, 23 modules) | 11.6 s | 174 s | 32 tests take the machine-wide cargo slot (see headline 2) |
| pi extension tests | 1.6 s | 2.5 s | node test run |
| validate-docs | 0.7 s | 1.5 s | `scripts/validate_docs.py` |
| Vale | 0.7 s | 1.6 s | `scripts/vale_lint.py` |
| duplicate code | 1.9 s | 4.2 s | jscpd on changed files |
| data validation | 0.3 s | 1.4 s | `scripts/validate_data.py` |
| doc generators (2) | 0.1 s each | 0.4 s | rewrite tracked files |

Measured per module when the slot is free (my run in the worktree, `python3 -m unittest discover
scripts/tests -p <module>.py`, output in `~/.local/share/chronicler-evidence/issues/40/ambition-audit/01-faster/pymod-timing.txt`):

| module | tests | s |
|---|---|---|
| `test_build_cli_summary` | 39 | 36.87 (**slot-bound**; user CPU 0.33 s) |
| `test_remove_worktrees` | 37 | 15.38 |
| `test_prepare_review_bundle` | 18 | 7.67 |
| `test_validate_docs` | 57 | 5.38 |
| `test_build_slot` | 19 | 3.49 |
| `test_trial` | 70 | 2.01 |
| every other module | — | ≤1.7 |
| **sum of all 23 modules** | 638 | **≈85** |

The gate's 9.1 s p10 means most of that 85 s is parallel-ish only because modules run back to back;
the real spread is slot contention, not test work.

## Part B — the request path that does not wait for the model

### B1. Routes and the hot ones

60 routes (`docs/diataxis/reference/frontend/http_routes.md`, generated from
`src/adapters/driving/http/builders/router.rs`). The hot ones:

| route | handler | what it does | cost |
|---|---|---|---|
| `GET /changes` | `endpoints.rs:37` → `GameViewQuery::change_versions` → `ChangeCounters::versions` | reads in-memory counters under one `Mutex` | microseconds, **no DB** (known) |
| `GET /screen?parts=…` | `screen/handlers/screen.rs`, 13 parts in `parts.rs:27` | renders only the visible tab's parts; each part is its own DB read | 8 parts for the Game tab; includes `story_window(50)` + world + persona + characters |
| `POST /action` | `action/handlers/actions.rs:40` | parses the command, accepts a Job, answers the control fragment immediately | microseconds + one accept; the model call is not in the request (known) |
| `POST /action/check` | `actions.rs:50` | optional Harper text check before send | Harper dictionary cached (`harper_text_checker.rs:29`), ~0.4 s first call in dev |
| `POST /message/:id/swipe/:index`, `POST /swipe/new`, `POST /retrigger` | core router | start a Job like `/action` | same as `/action` |
| `POST /history/:id`, `/history/delete` | history handlers | writes plus a Job | write-bound |
| `GET /debug/state`, `/debug/is_busy` | debug handlers | diagnostics | cheap |

### B2. Polling

The page polls **every 1000 ms**: `assets/index.html:2` (`data-poll-ms="1000"`) and
`assets/dashboard-screen.js:9-11, 374-377` (`screenTick` → `runAsk` when the tab is visible and no
ask is pending). One poll is `GET /changes` (no DB). When `server:revision` differs from the stamp
the script calls `GET /screen?parts=<visible parts>` and morphs each part
(`dashboard-screen.js:249-370`).

The busy state is re-raised on **every Job step** (`gate.rs:177-191` `hold` compares the busy
snapshot before and after each write, `gate.rs:858` `step`), and every committed write raises the
counters (`storage/changes.rs:24-42`), so the revision moves on each committed write and each busy
change — 4 to 8 times for a Narration turn (inferred from the write list in `job.rs:184-215`). Each such change causes a full screen
load of the visible parts. One poll therefore costs ~0 s when idle and one `/screen` render when
busy. The 1 s interval also adds up to 1 s to the perceived latency of every answer.

### B3. One player turn, Send click to Narration on screen

`POST /action` → `GameWriter::accept` → `Job::start` → `tokio::task::spawn_blocking` →
`Job::run` (`pipeline/job.rs:124-166`). The plan is `JobPlan { first, options }`
(`domain/model/generation.rs`). For a normal Send with default settings the calls are **strictly
sequential**:

| # | step (`generation_status::Step`) | model call | which agent | the person waits? |
|---|---|---|---|---|
| 1 | `Narrating` | `LlmCallRecorder::complete` for the Narration (`narrator.rs:142`) | narrator | **yes** |
| 2 | `WritingMemory` | 0..n calls, one per block of leaving Messages (`job.rs:334-365`) | story memory writer | **yes — blocks the Narration** |
| 3 | `WritingStoryMemory` → `Narrating` | the Narration itself | narrator | **yes** |
| 4 | save text | one transaction | — | — |
| 5 | `Quantifying` | the Quantifier agent (`runner.rs:68`) | quantifier | no (after the text is saved) but the busy holder still holds |
| 6 | `update_state` | none (pure rules, `utils/game_rules.rs`) | — | — |
| 7 | `Options` | the Options agent (`job.rs:428`) | options | no, but the Send control stays busy |
| 8 | (if a Trigger fired) `GeneratingEvent` | one more Narration + one more Quantifier, in the same loop (`job.rs:151-176`) | narrator, quantifier | **yes** |

Evidence for the call counts in practice: the trial packs hold exactly 200 narrator + 200 quantifier
calls for 200 turns, plus 1 trigger call (`work/wayfinder-maps/…/lt15/new/trial-1/calls.jsonl`), i.e.
**2 calls per turn with Options off**; `AgentConfig::defaults()` (`domain/model/agent.rs:187-200`)
enables both agents, so a default install makes **3 calls per turn**.

Real durations (known, `logs/chronicler_*.log`, 28 days):

| step | calls | median | p90 | median chars out |
|---|---|---|---|---|
| `Narrating` | 1858 | **3.80 s** | 5.12 | 761 |
| `Quantifying` | 1808 | **1.69 s** | 2.49 | 62 |
| `GeneratingEvent` | 23 | 4.68 s | 10.11 | 1035 |
| `Options` | 7 | **2.48 s** | 3.29 | 475 |
| `WritingMemory` | 6 | **14.14 s** | 17.95 | 4337 |
| gap: end of a call → next send | 1882 / 1754 | **0.10 / 0.12 s** | 0.30 / 0.28 | — |

Parser used: match `^<ts>` and the **last** `step=(\w+)` on the line (the tracing span nests
`step=Narrating}:run_step{… step=Quantifying}`), then `Success: N chars in T s total` for the
duration and `Sending request` for the next send.

**Is Narration streamed? No.** `src/adapters/driven/llm/transport/utils/request.rs:78` sets
`payload["stream"] = json!(false)`, and `Narrator::narrate` calls the blocking
`LlmCallRecorder::complete`. The client sees the whole text at once, after the full call.

Perceived latency model (inferred from the numbers above): the Narration row is committed at
`save_text`, so it appears on the **next** poll — narration 3.80 s + engine 0.2 s + up to 1.0 s of
poll = **≈4–5 s** to see the text, and the Send control is enabled only when the Job ends:
+1.69 s (Quantifier) + 2.48 s (Options) ≈ **8 s** total. A turn that cuts the history adds a
**14 s** writer call before the narration even starts.

### B4. CPU work per turn that is not a model call

| item | cost | source |
|---|---|---|
| token counting | `estimate_tokens` = `chars().count().div_ceil(4)`, no tokenizer, no model | `token_budget.rs:99` |
| prompt assembly | the assembler runs **twice** per narration: `plan_cut` (`job.rs:299`) then `assemble` (`narrator.rs:142`) | `known`, and both are in the measured 0.1 s gap |
| story read | `STORY_LIMIT = i32::MAX` (`storage/stories.rs:18`): every Message with all its Swipes is loaded, then cut in memory | `known`; indexed by `UNIQUE(message_id, swipe_index)` |
| world/persona/characters | `world_bundle_for` parses world, map, persona and 8 character JSON docs; called **once per step** — up to 5× per turn (`job.rs:237, 266, 397, 418, 436`) | `known` |
| full story N+1 | `StoryReads::messages` = 1 id query + 2 queries per Message (`stories.rs:114-127, 361-371`); only caller is `view_query.rs:191` | `known` |
| Harper text check | only on `/action/check` when `effective_enable_auto_check()`; dictionary cached against the ignored-word list | `actions.rs:69`, `harper_text_checker.rs:29-49` |
| sanitize / template substitution | string work on the answer | negligible at the measured gaps |

Total non-model CPU per turn, measured as the inter-call gap: **0.10 s median, 0.19 s mean**.

### B5. SQLite

| fact | value | source |
|---|---|---|
| "pool" | **one** `Mutex<rusqlite::Connection>` for the whole process | `storage/db.rs:11-36` |
| journal mode | not set → SQLite default (`delete`); no WAL | `db.rs` |
| `synchronous` | not set → default `FULL`, one fsync per commit | `db.rs` |
| `busy_timeout` | not set | `db.rs` |
| foreign keys | on | `db.rs:20` |
| indexes | `messages(game_id, id)`, `message_swipes` UNIQUE `(message_id, swipe_index)`, `llm_messages(created_at DESC)`, `maps(world_id)`, `characters(world_id)`, `prompt_presets(preset_type)`, `game_state_snapshots(game_id, created_at DESC)` | `storage/utils/plumbing.rs:200-366` |
| per-row subquery on the hot read | `(SELECT COUNT(*) FROM message_swipes WHERE message_id = m.id)` in `ENTRY_COLUMNS` (`stories.rs:20-21`) — indexed, ~µs per row | `known` |
| full-story read on a hot path | yes: the Job reads the whole story every turn (`STORY_LIMIT`) | `known` |
| N+1 | yes, in `StoryReads::messages` only (not on the turn path) | `known` |

Not measured (needs a running server): the share of a turn spent in SQLite. The inter-call gap of
0.10 s bounds it, so it is at most a few percent of a turn. Writes are one fsync each under
`journal_mode=delete` + `synchronous=FULL` (inferred from the pragmas above).

### B6. Server startup

`logs/chronicler_20261122.2026-11-22.log:1-7`: logging init `18:39:35.413`, settings seeded
`35.425`, game loaded `35.426`, provider resolved `35.430`, "HTMX Dashboard running" `35.433`.
**20 ms from first log line to listening** with an existing DB (known).
Seeding walks `data/` — 25 JSON files, 8 character files, 26 MB — and is idempotent
(`docs/diataxis/reference/startup.md`). Cold-DB seeding time: **I don't know**; measure with
`python build.py run` against a fresh DB and the two log timestamps.

### B7. Real model numbers already on disk

Two independent sources, no new calls:

**`logs/chronicler_*.log`** — per call: `[LLM][req:N] Response status: 200 OK (headers after X s)`,
`Success: N chars in T s total`, plus the tracing span with the step and the job id. This is the
richest source; the tables in B3 come from it.

**`work/wayfinder-maps/weekly-retro-2026-11-04/assets/local-only/tmp-evidence/**/calls.jsonl`** — 14
files, 3464 consecutive-call deltas. Fields: `id, agent_name, backend_name, model_name,
system_prompt, user_prompt, raw_request_json, raw_response_json, parsed_response, error_message,
created_at`. Tokens and timing come from `raw_response_json.usage` (`prompt_tokens`,
`completion_tokens`, `prompt_tokens_details.cached_tokens`, an `opencode` block with cost and
`cache_read`). There is **no duration field** — delta of `created_at` is the only timing.

| agent (trial packs) | n | median Δ | p90 Δ | max Δ | median in tokens | median out tokens |
|---|---|---|---|---|---|---|
| narrator | 1713 | 3.86 s | 5.08 | 27.56 | **14 295** | 188 |
| quantifier | 1739 | 1.67 s | 2.07 | 13.03 | 2 041 | 20 |
| trigger | 12 | 4.55 s | 5.24 | 6.34 | 4 582 | 253 |

The narrator prompt is ~14 k input tokens per call, with partial cache reads
(`cached_tokens: 1664` in the sampled call).

## Ranked hypotheses

Share = estimated part of the relevant total wall time. "Ceiling" = what the whole factor could
reach if the item were fixed and nothing else changed.

| id | part | hypothesis | evidence (label) | share | how phase 2 measures it | ceiling |
|---|---|---|---|---|---|---|
| H1 | A | One machine-wide build slot, held in a loop by a background `cargo-mutants` run, is the largest single cost of the loop | 54 waits / 4588 s across 110 logs; 143 of 185 "Held by" lines name `cargo-mutants ticket-11`; 449 s wall vs 258 s of steps (known) | 20–45 % of gate wall time while contended | sum `Build slot acquired after Ns` per log (`grep -o` + awk); compare a gate run with and without `cargo-mutants` running | uncontended gate is 443 s (195823), i.e. 2–3× better than the median 322–449 s rows |
| H2 | A | The Python test step takes the cargo slot, so it measures the queue and blocks other checkouts | `build.py:915`, `build_slot.py:178` in the fault trace of `test_build_cli_summary`; step p10 9.1 s vs p90 174 s; 85 s of real work (known) | 0–40 % of a gate run, 0 % when idle | `python build.py py-tests` twice, once while another checkout holds the slot | step becomes a stable ~10 s; removes a 60 s slot hold too |
| H3 | A | The browser tier is 54 % of the full gate and cannot go below ~195 s at 3-way concurrency | 195823: 237.71 s of 440.08 s; 44 tests, 61 stub checks, 1553 s of check time; `threads-required = 1` (known) | ~54 % of the full gate | `python build.py browser --test-timings`; try `threads-required = 2` under the memory cap | 4–6× if the per-check browser cost is removed; 1.5× from concurrency alone |
| H4 | A | 9 test targets × 66–103 MB, each linking a 50 MB rlib, is the compile/link cost of every source change | `Cargo.toml:58-93`; `ls -la target/debug/deps`; integration compile 28–40 s after a change, 0.3 s without (known) | 20–40 s per changed-source run | `python build.py clippy --test-timings` and time the `Finished test profile` line before/after merging binaries in the worktree | 28–40 s → one link (~5 s, guessed) per run |
| H5 | A | The `--test-timings`-less logs hide where test time goes, so optimisation is blind | no per-test data in any of the 110 logs; only `Nextest run ID` and a summary (known) | 0 % (a metering gap) | add `--test-timings` to the default gate, or keep the junit report per run | makes H3/H4/H6 measurable rather than guessed |
| H6 | A | Clippy lints all 9 targets (lib, bin, 7 test binaries) for a one-file change | median 16.3 s, p90 28.3 s, max 67.9 s; `cargo clippy --all-targets` (known from the step's cmd in the log) | ~5 % of a `--no-browser` run, 100 % of a `clippy` run | `python build.py clippy` before/after restricting to `--lib` for a non-test edit | 16 s → ~4 s (guessed) |
| H7 | B | The request path is model-bound; no engine speedup can move it | inter-call gap median 0.10 s vs calls of 3.80 + 1.69 + 2.48 s (known) | ≥95 % of a turn | already measured; confirm with one span per phase in a tier-1 test | fixing all engine CPU saves ≤5 % of a turn |
| H8 | B | The Narration is not streamed, so the person waits the whole 3.8 s for the first character | `request.rs:78` `stream=false`; `narrator.rs:142` blocking `complete` (known) | the whole visible wait to first text | drive one real call through the dev server, log the first chunk time; or a stub server that streams | 3.8 s → first token at ~0.3–0.8 s, so ~5× perceived (guessed) |
| H9 | B | The Quantifier (1.69 s) and Options (2.48 s) hold the busy state after the Narration is already visible | `job.rs:151-190` runs them inside the same `hold`; `gate.rs:177-191` releases only at the end (known) | ~50 % of the "controls usable" wait | time `/status` from `save_text` to idle in a scripted-model test | 8 s → 4.2 s to usable controls |
| H10 | B | The story-memory writer runs synchronously before the Narration, costing 14 s when a cut happens | `job.rs:299-318` (writer call before `narrate`); 6 calls, median 14.14 s (known) | 100 % of those turns, rare | `WritingMemory` span duration in a long played Game | turns with a cut go from ~18 s to ~4 s |
| H11 | B | A new `reqwest::blocking::Client` per call pays a TCP+TLS handshake every call | `transport/utils/client.rs:26-33` builds the client inside `call_chat_completions` (known) | unknown, 0.05–0.3 s per call (guessed) | reuse one client behind a `OnceLock` in the worktree, compare `headers after X s` in the server log | up to 0.3 s × 3 calls per turn |
| H12 | B | The narrator prompt is ~14 k input tokens per call, which raises time-to-first-token | trial usage `prompt_tokens` median 14 295 (known); whole-story read then cut in memory (known) | with H8, most of the 3.8 s | compare `headers after` against `prompt_tokens` across the 1858 logged calls | unknown without a provider measurement (I don't know) |
| H13 | B | One mutex-guarded connection with `journal_mode=delete` + `synchronous=FULL` serialises all DB work | `db.rs:12-36` sets none of the three pragmas (known) | ≤5 % of a turn, but all of a concurrent load | `PRAGMA journal_mode`/`synchronous` probes, then a 20-request concurrency test on `/screen` | per-turn cost unchanged; concurrency ceiling lifted (inferred) |
| H14 | B | The 1 s poll plus the revision bumps of one turn re-render the whole visible screen up to once per second | `index.html:2` (1000 ms), `dashboard-screen.js:374`, `gate.rs:858` (known) | up to 1 s of perceived latency; 4–8 renders per turn | count `/screen` requests per turn in the dev server log; time one `/screen` | perceived latency −1 s; render CPU −80 % (guessed) |

## What phase 2 must not do

- Do not treat the p90 of the Python step as a property of the tests (H2).
- Do not compare two build times taken while a slot wait is in progress; the wall time of a row is
  not the sum of its steps. The `Step Timing Summary` total excludes the wait.
- Do not claim a request-path speedup from engine CPU work without first showing the model share of
  a turn (H7): 0.1 s of engine time cannot be the reason a turn takes 8 s.
