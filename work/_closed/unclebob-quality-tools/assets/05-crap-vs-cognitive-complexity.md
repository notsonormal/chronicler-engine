# Does CRAP flag what cognitive complexity and the nesting guardrail cannot?

Date: 2026-11-28. Ticket: [05 — does the CRAP report have value here](../issues/05-grilling-crap-report-value.md) (evidence beside [ticket 01](../issues/01-research-crap-report.md)).
Sibling asset: [01-crap-report.md](01-crap-report.md) (the CRAP numbers joined here).
Scratch evidence: `tmp/unclebob/cog/`, `tmp/unclebob/calib/`, `tmp/unclebob/nesttool/`, `tmp/cog-wt/` (all git-ignored).

## Answer

Short answer: **yes, but on a narrow band.** CRAP adds two inputs. It counts coverage, and it counts `?` branches. Cognitive complexity ignores coverage, and it scores `?` only in some positions. The nesting guardrail sees nothing at all on this tree.

- **The nesting guardrail has no signal here.** `MAX_NESTING_DEPTH = 3`, and **no function in the whole `src/` tree nests deeper than 3** (measured; the guardrail also passes today, 309 tests OK). So it flags **0 of the 917 CRAP-scored functions**, including every CRAP row at or above 10. It answers a depth question, and CRAP asks a breadth question.
- **Cognitive complexity agrees with CRAP only in part.** Spearman over all 917 functions: **0.57** when `?` counts as a branch (v1) and **0.73** when it does not (v2). The `?` rule costs the agreement.
- **At CRAP ≥ 15 (v1), 6 of the 10 rows are invisible to cognitive complexity** (`cognitive < 15`): three `from_row` column lists, `start_server`, `story_row`, `run`. Under the `?`-free rule only 2 rows reach 15, and both are visible.
- **The three `from_row` rows are not a real finding.** They are `?`-counting artefacts at 100 % line coverage. The three real ones are coverage gaps: `start_server` (0 %), `story_row` (55.6 %), `run` (35.7 %).
- **The reverse direction is mostly noise too.** Cognitive ranks `call_chat_completions` at 51 and `quantify_room_with_llm_call` at 76 while CRAP v2 ranks them 182nd and 28th (v1 ranks them 187th and 57th). **Stripping their `tracing::*` statements drops those scores to 2 and 6.** The score follows log volume, not shape.
- **Where CRAP is right and cognitive is silent, it is a threshold accident.** `init_logging` and `prepare_data` score **exactly 25**, and the lint fires only when the score is **greater than** the configured 25. So neither would be flagged by the lint as configured.

So the only thing CRAP measures that these two tools cannot see **and that points at a real problem** is **coverage**: 3 rows at CRAP ≥ 15 and 14 rows at CRAP ≥ 10 have both `cognitive < 15` and coverage below 100 %. The other CRAP-only rows are the `?`-counting artefacts, which are not problems.

## Evidence and scope

| Fact | Value | Label |
|---|---|---|
| CRAP rows joined | 917 production functions, `*_tests.rs`, `src/test_support/` and `src/main.rs` excluded | known |
| Join quality | all 917 rows matched a function by `(path, name)`, and the CRAP start line equals the `fn` token line for **all 917** | known |
| Tree the CRAP rows come from | `bf3b87a5` (2026-10-31) | known |
| Coverage data | **dated 2026-10-31** (95.2 % line, from the run in the sibling asset); no new coverage run was made for this ticket | known |
| Tree the cognitive and nesting readings come from | the same commit `bf3b87a5`, through a detached worktree `tmp/cog-wt` | known |
| Why a worktree | HEAD is `aa715e6f` (2026-11-28), 144 `src/` files and +8,814 lines away from `bf3b87a5`; a reading on HEAD is not the same code | known |
| Drift that mixing trees would cause | on HEAD `migrate_up_to` scores 103 cognitive against 93 at `bf3b87a5` | known |
| Clippy | rustc 1.88.0, `clippy::cognitive_complexity` (nursery), threshold 1 in a copy of `clippy.toml` | known |

## How the runs were made

| Step | Command | Result |
|---|---|---|
| Temp clippy config | `sed 's/^cognitive-complexity-threshold = 25$/cognitive-complexity-threshold = 1/' clippy.toml > tmp/unclebob/clippy_cog/clippy.toml` | threshold 1, so every function above 1 is named |
| Worktree at the CRAP commit | `git worktree add --detach tmp/cog-wt bf3b87a5` | clean tree, no tracked file edited in the main checkout |
| Cognitive survey | `python tmp/unclebob/run_cognitive_wt.py`, which holds the build slot and runs `cargo clippy --lib --all-features -- -W clippy::cognitive_complexity` with `CLIPPY_CONF_DIR=tmp/unclebob/clippy_cog` and `CARGO_TARGET_DIR=tmp/cog-wt-target` | **exit 0**, 378 warnings |
| Same survey on HEAD, for the drift check | `python tmp/unclebob/run_cognitive.py` | exit 0, 414 warnings |
| Parse the warnings | `python tmp/unclebob/parse_cog.py tmp/unclebob/cog/clippy_cog_bf3b87a5.log tmp/unclebob/cog/cog_old.tsv` | 378 function → score rows |
| Nesting recorder | `python tmp/unclebob/build_nest.py` (`cargo build --offline --release` in `tmp/unclebob/nesttool`, through the slot) | exit 0 |
| Nesting survey | `./tmp/unclebob/nesttool/target/release/nesttool tmp/cog-wt/src \| sed 's\|^tmp/cog-wt/\|\|' > tmp/unclebob/cog/nest_old.tsv` | exit 0, 2,178 functions including tests |
| Join | `python tmp/unclebob/analyze2.py` → `tmp/unclebob/cog/analysis2.json` | 0 unmatched rows |
| Tables | `python tmp/unclebob/tables.py` | the tables below |
| Calibration | `python tmp/unclebob/run_calib.py` over `tmp/unclebob/calib/` | exit 0, 21 warnings |
| Logging probes | `python tmp/unclebob/run_probe.py` after deleting the `tracing::*` statements in `tmp/cog-wt` | exit 0 |
| Guardrail today | `python build.py guardrails` | exit 0, 309 passed |

**The nesting recorder.** `tests/infrastructure/guardrails/nesting.rs` exposes only violations, not per-function depth. So `tmp/unclebob/nesttool` is a 190-line Rust program that copies that walker's `enter`/closure/async logic and records the **max depth per function** instead of pushing a violation. It is checked against three of the guardrail's own cases: a 4-deep `if` chain scores 4, three nested `if`s inside a closure score 4, and an `if` inside each of three match arms scores 2. The guardrail itself passes on HEAD, so it reports no violation either way.

## What clippy's cognitive complexity actually counts here

I calibrated the lint on a scratch crate (`tmp/unclebob/calib`), because the score decides the whole comparison. The findings (all known, from run warnings):

| Shape | Score |
|---|---|
| plain statements, no branch | ≤ 1 (not reported) |
| five `tracing::info!` calls, nothing else | 6 |
| three `?` in `let` bindings | 3 |
| `if`/`else` | 2 |
| three flat `if`s | 4 |
| the same three `if`s nested three deep | 4 |
| `match` with 10 arms | 2 |
| `for` loop with one `if` inside | 3 |
| five-term `else if` chain | 5 |
| struct literal whose five fields each end in `?` | ≤ 1 (not reported) |

Two of these matter:

1. **There is no nesting penalty.** Three flat `if`s and the same three `if`s nested score 4 each. Clippy's cognitive complexity is a **breadth** measure here, close to cyclomatic complexity plus `else`, logical operators and macros.
2. **Macro-expanded logging dominates.** `tracing::info!`/`debug!` expand before the lint runs, so a log statement is a branch to this lint. Five direct measurements confirm it:

| Function | Before | After deleting its `tracing::*` statements |
|---|---|---|
| `call_chat_completions` | 51 | **2** |
| `parse_chat_response` | 49 | not reported (≤ 1) |
| `handle_response` | 45 | **3** |
| `quantify_room_with_llm_call` | 76 | **6** |
| `process_quantifier_result` | 16 | **2** |

In `chronicler_engine` one log statement is worth about 5 to 7 points, against about 1 in the bare calibration crate. I did not establish why (guessed: feature unification changes the macro expansion). Over all 917 functions: mean score **18.25** for the 51 functions with any `tracing::*` call, **1.52** for the rest. So a high cognitive score in this codebase mostly says "this function logs a lot". That is why the reverse comparison below is short.

## (a) The top rows under each rule

### v1 — `?` counts as a branch (line coverage)

CRAP ≥ 30 (2 rows):

| Function | Location | CC | Cov % | CRAP | cognitive | max nesting | nesting guardrail |
|---|---|---|---|---|---|---|---|
| `migrate_up_to` | `src/adapters/driven/storage/utils/plumbing.rs:25` | 200 | 97.2 | 200.93 | 93 | 2 | ok |
| `init_logging` | `src/bootstrap/logging.rs:11` | 6 | 0.0 | 42.00 | 25 | 2 | ok |

CRAP ≥ 15 (10 rows):

| Function | Location | CC | Cov % | CRAP | cognitive | max nesting | nesting guardrail |
|---|---|---|---|---|---|---|---|
| `migrate_up_to` | `src/adapters/driven/storage/utils/plumbing.rs:25` | 200 | 97.2 | 200.93 | 93 | 2 | ok |
| `init_logging` | `src/bootstrap/logging.rs:11` | 6 | 0.0 | 42.00 | 25 | 2 | ok |
| `prepare_data` | `src/bootstrap/run.rs:44` | 13 | 63.9 | 20.96 | 25 | 2 | ok |
| `process_world_dir` | `src/bootstrap/load.rs:93` | 20 | 87.0 | 20.87 | 28 | 3 | ok |
| `start_server` | `src/bootstrap/run.rs:132` | 4 | 0.0 | 20.00 | ≤ 1 | 0 | ok |
| `DbGame::from_row` | `src/adapters/driven/storage/models/game.rs:30` | 19 | 100.0 | 19.00 | ≤ 1 | 0 | ok |
| `StoryReads::story_row` | `src/adapters/driven/storage/stories.rs:248` | 10 | 55.6 | 18.78 | ≤ 1 | 0 | ok |
| `DbCharacter::from_row` | `src/adapters/driven/storage/models/character.rs:28` | 17 | 100.0 | 17.00 | ≤ 1 | 0 | ok |
| `run` | `src/bootstrap/run.rs:28` | 6 | 35.7 | 15.56 | ≤ 1 | 1 | ok |
| `DbWorld::from_row` | `src/adapters/driven/storage/models/world.rs:25` | 15 | 100.0 | 15.00 | ≤ 1 | 0 | ok |

### v2 — `?` dropped (line coverage)

CRAP ≥ 30 (2 rows): `migrate_up_to` (CC 73, CRAP 73.12, cognitive 93) and `init_logging` (CC 6, CRAP 42.00, cognitive 25).
CRAP ≥ 15: **the same 2 rows.** Dropping `?` moves every `from_row` and every storage read below 15, so the v2 list at 15 is just these two.

Coverage at CRAP ≥ 10 is where v2 still has a list: 18 rows, of which 12 sit below 100 % coverage.

## (b) CRAP ranks high, cognitive ranks low

28 rows at CRAP ≥ 10 with `cognitive ≤ 5` under v1. The highest:

| Function | Location | CC | Cov % | CRAP | cognitive | nesting |
|---|---|---|---|---|---|---|
| `start_server` | `src/bootstrap/run.rs:132` | 4 | 0.0 | 20.00 | 1 | 0 |
| `DbGame::from_row` | `src/adapters/driven/storage/models/game.rs:30` | 19 | 100.0 | 19.00 | 1 | 0 |
| `StoryReads::story_row` | `src/adapters/driven/storage/stories.rs:248` | 10 | 55.6 | 18.78 | 1 | 0 |
| `DbCharacter::from_row` | `src/adapters/driven/storage/models/character.rs:28` | 17 | 100.0 | 17.00 | 1 | 0 |
| `run` | `src/bootstrap/run.rs:28` | 6 | 35.7 | 15.56 | 1 | 1 |
| `DbWorld::from_row` | `src/adapters/driven/storage/models/world.rs:25` | 15 | 100.0 | 15.00 | 1 | 0 |
| `Job::narrate` | `src/application/pipeline/job.rs:232` | 13 | 97.7 | 13.00 | 2 | 1 |
| `JobPlan::for_request` | `src/domain/model/generation.rs:234` | 13 | 100.0 | 13.00 | 3 | 1 |
| `ApplicationError::source` | `src/application/errors.rs:62` | 3 | 0.0 | 12.00 | 2 | 1 |
| `LlmCallRecorder::provider_label` | `src/application/llm_recorder.rs:43` | 3 | 0.0 | 12.00 | 2 | 1 |

Three separate reasons put these rows here, and none of them is a complexity the lint failed to see:

- **`?`-driven CC with 100 % coverage.** Every `from_row` is a column list: `DbGame::from_row` is 18 `?` for 18 columns, and cognitive complexity scores a `?` inside a struct literal at nothing (measured in the calibration). These are counting artefacts of CRAP's own CC rule, not blind spots.
- **Coverage-only.** `start_server` (0 %), `ApplicationError::source` (0 %) and `LlmCallRecorder::provider_label` (0 %) score CC 3 to 4: a few `?` and one or two match arms. Their CRAP score is the coverage factor alone. `source` and `provider_label` never run in a test by shape: one is trait plumbing, the other is read only inside a `tracing` field.
- **Both at once.** `story_row` is 9 `?` where one column parses a date and maps the error through a closure, so the command parts are `?` (ignored by the lint) and the uncovered part is one closure.

## (c) Cognitive ranks high, CRAP ranks low

23 functions score `cognitive ≥ 15`. Below are all of them with their CRAP standing:

| Function | Location | cognitive | CC v1 | CRAP v1 | Cov % | CRAP v2 | rank v1 |
|---|---|---|---|---|---|---|---|
| `migrate_up_to` | `src/adapters/driven/storage/utils/plumbing.rs:25` | 93 | 200 | 200.9 | 97.2 | 73.1 | 1 |
| `quantify_room_with_llm_call` | `src/application/agents/quantifier/utils/orchestration.rs:60` | 76 | 8 | 8.2 | 85.5 | 8.2 | 57 |
| `call_chat_completions` | `src/adapters/driven/llm/transport/utils/client.rs:7` | 51 | 4 | 4.7 | 64.9 | 3.4 | 187 |
| `parse_chat_response` | `src/adapters/driven/llm/transport/utils/response.rs:41` | 49 | 6 | 6.0 | 88.7 | 6.0 | 98 |
| `try_parse_json_full` | `src/application/agents/quantifier/utils/parser.rs:62` | 46 | 10 | 11.4 | 75.8 | 11.4 | 26 |
| `handle_response` | `src/adapters/driven/llm/transport/utils/response.rs:114` | 45 | 7 | 14.0 | 47.8 | 8.6 | 13 |
| `parse_with_movement` | `src/application/agents/quantifier/utils/parser.rs:142` | 37 | 5 | 5.1 | 85.5 | 5.1 | 123 |
| `Job::end` | `src/application/pipeline/job.rs:378` | 31 | 7 | 9.7 | 61.9 | 9.7 | 44 |
| `process_world_dir` | `src/bootstrap/load.rs:93` | 28 | 20 | 20.9 | 87.0 | 13.4 | 4 |
| `evaluate_triggers` | `src/domain/model/utils/game_rules.rs:166` | 27 | 7 | 7.0 | 90.3 | 7.0 | 70 |
| `init_logging` | `src/bootstrap/logging.rs:11` | 25 | 6 | 42.0 | 0.0 | 42.0 | 2 |
| `prepare_data` | `src/bootstrap/run.rs:44` | 25 | 13 | 21.0 | 63.9 | 7.7 | 3 |
| `resolve_boot_game` | `src/bootstrap/run.rs:97` | 23 | 6 | 6.3 | 80.0 | 4.1 | 90 |
| `AgentRunner::from_configs` | `src/application/agents/runner.rs:23` | 20 | 11 | 11.1 | 90.9 | 9.1 | 27 |
| `action_check_handler` | `src/adapters/driving/http/action/handlers/actions.rs:50` | 19 | 11 | 12.1 | 79.4 | 12.1 | 17 |
| `process_preset_file` | `src/bootstrap/run.rs:177` | 18 | 14 | 14.0 | 94.5 | 10.0 | 11 |
| `options_call_attempt` | `src/application/agents/options/utils/orchestration.rs:70` | 17 | 4 | 4.0 | 100.0 | 4.0 | — |
| `Narrator::narrate` | `src/application/narration/narrator.rs:99` | 16 | 7 | 7.0 | 100.0 | 5.0 | — |
| `options_with_llm_call` | `src/application/agents/options/utils/orchestration.rs:40` | 16 | 5 | 5.0 | 95.5 | 5.0 | — |
| `resolve_game_id` | `src/bootstrap/init_game.rs:8` | 16 | 5 | 5.0 | 100.0 | 3.0 | — |
| `process_quantifier_result` | `src/application/agents/quantifier/utils/orchestration.rs:158` | 16 | 3 | 3.0 | 95.7 | 3.0 | — |
| `seed_settings` | `src/bootstrap/load.rs:49` | 15 | 6 | 6.0 | 88.9 | 2.0 | — |
| `missing_message_error` | `src/adapters/driven/llm/transport/utils/response.rs:6` | 15 | 1 | 1.0 | 66.7 | 1.0 | — |

What separates the two lists:

- **The logging rows are log volume.** `quantify_room_with_llm_call` has 10 `tracing::*` calls and 97 lines; with the log lines deleted it scores 6. `call_chat_completions` scores 2 without its 7 log statements. `parse_chat_response` (7 log statements) and `parse_with_movement` (5) parse the model's reply and log as they read.
- **`migrate_up_to` is the one function both tools agree on.** 723 lines, 127 `?`, 66 `if`, 5 `for`. Cognitive 93 has almost no log contribution (3 calls).
- **`prepare_data`, `init_logging`, `process_world_dir`, `try_parse_json_full`, `action_check_handler`, `AgentRunner::from_configs` are real code** that CRAP also lists at 10–21. The two lists agree here; only the order differs.
- **At the configured threshold of 25 clippy would flag 10 functions**: `migrate_up_to`, `quantify_room_with_llm_call`, `call_chat_completions`, `parse_chat_response`, `try_parse_json_full`, `handle_response`, `parse_with_movement`, `Job::end`, `process_world_dir`, `evaluate_triggers`. Of these 10, the 4 I probed by deleting their log statements fall to 2, at most 1, 3 and 6, so the lint mostly names log-heavy code; the other 6 are equally log-heavy (inferred). **8 of the 10 sit below CRAP 15**, so the lint's list and the CRAP list barely overlap.

## (d) Rank correlation

Spearman over all 917 functions (ties averaged):

| Pair | Spearman |
|---|---|
| CC, `?` counted → cognitive | **0.571** |
| CC, `?` dropped → cognitive | **0.734** |
| CRAP v1 → cognitive | 0.566 |
| CRAP v2 → cognitive | 0.719 |
| CC (`?` counted) → max nesting depth | 0.786 |
| cognitive → max nesting depth | 0.657 |
| CC `?` counted → CC `?` dropped | 0.826 |

Top-20 overlap: **7 of 20** between cognitive and CRAP v1, 8 of 20 against v2. For comparison, the two CRAP rules share 6 of 20 with each other.

Reading (inferred): the two metrics rank the same code differently, but not because they see different problems. They differ on `?` (which cognitive counts in some positions only), on match arms (neither counts per arm), on nesting (neither penalises: three flat `if`s and three nested `if`s both score 4), and on logging macros (cognitive counts every call, CRAP cannot). `&&` adds nothing to either (measured).

## (e) How many rows are coverage-driven

A row is "driven by a coverage gap" when its coverage is below 100 %. That is the only input the two complexity tools cannot see.

| Rule and threshold | Rows | With coverage < 100 % | Both `coverage < 100 %` and `cognitive < 15` |
|---|---|---|---|
| v1 ≥ 30 | 2 | 2 | 0 |
| v1 ≥ 15 | 10 | **7** | **3** |
| v1 ≥ 10 | 43 | **23** | **14** |
| v2 ≥ 15 | 2 | 2 | 0 |
| v2 ≥ 10 | 18 | 12 | 6 |

Rows that both complexity tools miss, v1 ≥ 10 (14 rows): `start_server`, `story_row`, `run`, `Job::narrate`, `update_world_handler`, `ApplicationError::source`, `provider_label`, `prepare_state`, `HarperTextChecker::check`, `seed_personas`, `get_world_by_id`, `get_world`, and two `build_user_prompt`s.

Of these 14, **4 are 0 % coverage for a structural reason** (`start_server` blocks on the server loop; `source` and `provider_label` are trait plumbing and a `tracing` field; `prepare_state` is called from `run`). The other 10 are partially covered error and edge paths.

## Human reading of the top rows (inferred)

Top 3 of (b) — CRAP high, cognitive low:

1. `start_server` (`src/bootstrap/run.rs:132`, CRAP 20.0, cognitive 1, 0 %): **artefact.** Three `?` around two `block_on` calls. Coverage misses it because it runs the server forever and its only caller is `main.rs`.
2. `DbGame::from_row` (`src/adapters/driven/storage/models/game.rs:30`, CRAP 19.0, cognitive 1, 100 %): **artefact.** Eighteen column reads, one `?` each. A column list is not complex, and a human would not test it on its own.
3. `StoryReads::story_row` (`src/adapters/driven/storage/stories.rs:248`, CRAP 18.8, cognitive 1, 55.6 %): **half a real problem.** The score is `?` counting, but the uncovered closure at the timestamp column is a real gap: a bad timestamp becomes a `FromSqlConversionFailure`, and no test drives it.

Top 3 of (e) — coverage-driven rows:

1. `migrate_up_to` (`src/adapters/driven/storage/utils/plumbing.rs:25`, CRAP 200.9, cognitive 93, coverage 97.2 %): **real, but not a coverage problem.** The 2.8 % gap is noise; the 723-line migration list is the problem, and both metrics see it.
2. `init_logging` (`src/bootstrap/logging.rs:11`, CRAP 42.0, cognitive 25, 0 %): **real but low risk.** A 59-line boot function: a console branch, a directory branch and an appender `match` with a console fallback, and no test runs it because its only caller is `src/main.rs`, which coverage excludes. It scores exactly 25, so the lint as configured stays silent.
3. `prepare_data` (`src/bootstrap/run.rs:44`, CRAP 21.0, cognitive 25, 63.9 %): **real.** The boot path builds the DB pool, seeds presets, data and settings, falls back to the first world, and checks the persona. Untested at 63.9 % and exactly at the lint threshold. This is the row where CRAP is right and the complexity lint is silent by one point.

## Traps for a gate decision

1. **Do not lower the nesting limit to compensate.** At limit 2 it would flag 33 of the 917 production functions, 8 of them CRAP rows at 10 or more, but depth is not size: `migrate_up_to` (depth 2) would still pass while a 12-deep-if parser fails.
2. **Cognitive complexity needs a different threshold to mean anything here.** Every log statement costs about five points, so `call_chat_completions` (a straight line) scores 51 while `process_world_dir` (real seeding branches) scores 28. At 25 the lint names 10 functions, and 8 of them sit below CRAP 15.
3. **Two CRAP top-10 rows sit exactly on 25.** The lint compares `>`. Any threshold change should be decided on the CRAP list, not on the lint's own defaults.
4. **`?` decides the CRAP list, and the lint does not follow the same rule.** Cognitive counts `?` in `let` position, ignores it in a struct literal. So a `?`-heavy storage read is complex to CRAP and simple to the lint. Neither reading is wrong; they measure different things.
5. **The three tools are not substitutes.** Coverage is the only axis that is unique to CRAP. A gate that wants the coverage signal does not need a complexity number to carry it.
