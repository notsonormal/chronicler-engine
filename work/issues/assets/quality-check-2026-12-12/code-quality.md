# Code quality since 2026-10: did it degrade after the 2026-12-05 text prune and the 2026-12-07 model switch?

## Answer

1. **No, not clearly.** On every build-free metric the code is the same or better than in October: functions over 50 lines fell from 5.0 % to 1.9 % of functions, `clone()` from 15.9 to 11.7 per 1,000 lines, jscpd duplication from 11.0 % to 5.3 % of the tree with production clones down from 46 to 12, and no new allowlist entries (5 jscpd accept marks since 2026-11-29, arch-lint unchanged since 2026-12-05). *Known.*
2. **The two clear drops are deletions, not decay.** Comments fell 13.4 % at the prune itself (89.5 → 77.5 per 1,000 code lines, 225 lines removed with the code line count unchanged) and unit-test lines fell 56 % on 2026-12-05 (25,241 → 11,131) — both documented decisions: the module-summary rule and its guardrail were deleted, and 919 non-spec tests were deleted under the spec-first rule (`work/wiki/efforts/test-quality.md`). *Known.*
3. **Two small numbers did move the wrong way** since the prune: `clone()` density +8 % (10.9 → 11.7 per 1,000 lines), `#[allow(`/`.unwrap()`/`.expect(` density +13–19 % (0.26/0.26/0.31 → 0.31/0.31/0.35 per 1,000 lines, absolute 6/6/7 → 7/7/8), and test-only production seams (`#[cfg(feature = "testing")]`) 21 → 37 (15 of the 16 new ones arrived in the 2026-12-05..12-07 Games work, half of them in `domain/model/message.rs`). All are a few dozen sites on a 23 k-line tree, so this is noise-level, not a trend.
4. **The blinded read found no gap**: 4 files last touched 2026-11-15..12-04 score 4.55/5, 4 files last touched 2026-12-07..12-12 score 4.35/5; dropping the one after-file with little churn (11 %, `settings.rs`) makes it 4.56 vs 4.56. *Inferred* (n = 4 per side).
5. **Confidence that the 2026-12-07 subagent-model switch caused no code-quality change: inferred, weakly.** No metric is attributable to that commit: `69cb16e8` changes 0 production lines and 0 functions against its parent (22,622 lines, 1.9 % of functions over 50 on both), and the only post-switch mutation run (2026-12-07, 125 mutants) reported 0 missed.

## Sample commits

First-parent commits on `main`. `▶` marks `56415d33` (text prune) and `69cb16e8` (implementer model switch).

| commit | date | note | prod LOC | prod files | unit-test LOC | unit-test files | `tests/` LOC | fns | >50 lines | >100 lines | median fn | comments /kloc | `#[allow(` /kloc | `.unwrap()` /kloc | `.expect(` /kloc | `.clone()` /kloc | jscpd dup % | prod clones | guardrail rows | arch-lint lines |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| `f64f5d41` | 2026-10-18 | | 20,813 | 217 | 27,462 | 103 | 30,613 | 839 | 42 (5.0 %) | 4 | 9 | 72.0 | 0.58 | 0.19 | 0.34 | 15.95 | 11.00 | 46 | 269 | 193 |
| `6d2271e4` | 2026-10-22 | | 19,335 | 212 | 19,117 | 87 | 35,416 | 837 | 25 (3.0 %) | 2 | 9 | 91.2 | 0.41 | 0.31 | 0.41 | 12.21 | 7.89 | 28 | 261 | 193 |
| `f8a6f27a` | 2026-10-25 | | 19,445 | 212 | 19,450 | 87 | 36,114 | 842 | 25 (3.0 %) | 2 | 9 | 88.2 | 0.41 | 0.31 | 0.41 | 12.19 | 7.91 | 28 | 263 | 193 |
| `e6715c60` | 2026-11-05 | | 21,554 | 222 | 22,408 | 89 | 53,175 | 962 | 21 (2.2 %) | 2 | 8 | 93.8 | 0.28 | 0.28 | 0.32 | 11.74 | 6.86 | 23 | 309 | 193 |
| `4baba0a4` | 2026-11-11 | | 21,499 | 222 | 22,408 | 89 | 53,531 | 964 | 21 (2.2 %) | 2 | 8 | 89.4 | 0.28 | 0.28 | 0.33 | 11.77 | 6.88 | 23 | 309 | 194 |
| `0b5443d8` | 2026-11-22 | | 22,046 | 226 | 23,234 | 92 | 54,346 | 995 | 22 (2.2 %) | 2 | 8 | 89.2 | 0.27 | 0.27 | 0.32 | 11.52 | 6.84 | 23 | 311 | 194 |
| `81f7462d` | 2026-11-28 | duplicates gate lands | 22,525 | 227 | 24,040 | 92 | 54,899 | 1,025 | 22 (2.1 %) | 2 | 8 | 88.8 | 0.27 | 0.27 | 0.31 | 11.41 | 6.84 | 23 | 311 | 194 |
| `5202a557` | 2026-11-29 | | 22,700 | 229 | 24,268 | 92 | 55,067 | 1,072 | 20 (1.9 %) | 3 | 8 | 89.6 | 0.26 | 0.26 | 0.31 | 10.93 | 6.78 | 14 | 312 | 194 |
| `0aebe1a9` | 2026-12-03 | parent of `56415d33` | 22,712 | 229 | 25,241 | 97 | 54,915 | 1,069 | 21 (2.0 %) | 3 | 8 | 89.5 | 0.26 | 0.26 | 0.31 | 10.88 | 6.83 | 14 | 200 | 197 |
| ▶ `56415d33` | 2026-12-05 | **text prune + gate** | 22,487 | 229 | 25,241 | 97 | 55,809 | 1,069 | 21 (2.0 %) | 3 | 8 | 77.5 | 0.27 | 0.27 | 0.31 | 10.98 | 6.83 | 14 | 219 | 212 |
| `7970d872` | 2026-12-07 | parent of `69cb16e8` | 22,622 | 229 | 11,131 | 68 | 54,410 | 1,078 | 20 (1.9 %) | 3 | 9 | 73.9 | 0.31 | 0.31 | 0.35 | 10.87 | 5.60 | 14 | 220 | 212 |
| ▶ `69cb16e8` | 2026-12-07 | **implementer model switch** | 22,622 | 229 | 11,131 | 68 | 54,410 | 1,078 | 20 (1.9 %) | 3 | 9 | 73.9 | 0.31 | 0.31 | 0.35 | 10.87 | 5.60 | 14 | 220 | 212 |
| `1b1dd384` | 2026-12-12 | HEAD | 22,946 | 232 | 11,307 | 68 | 58,399 | 1,095 | 21 (1.9 %) | 3 | 9 | 70.1 | 0.31 | 0.31 | 0.35 | 11.72 | 5.28 | 12 | 223 | 212 |

Reading the row groups:

- **2026-12-05 → 2026-12-07** is the whole unit-test drop: −14,110 test lines in 29 files, from 919 non-spec tests deleted under the spec-first rule (`work/wiki/efforts/test-quality.md`, ticket 29, `d259b339`). No production metric moves with it.
- **The prune row itself** (`0aebe1a9` → `56415d33`): prod LOC −225 and comment lines −225 (1,678 → 1,453) with non-comment code lines exactly unchanged (18,754). That is the deleted module-summary rule plus the tautologies the comment audit found (206 of 409 summaries only restated the path, `work/wiki/audits.md` §2.11). `arch-lint.toml` grew 197 → 212 lines and gained `[[deny-scope-dep]]` / `[[restrict-use]]` rules: the gate got stricter, not looser. Guardrail allowlist rows +19 because `core_boundaries.rs` and typed walker rows arrived.
- **Allowlists overall**: guardrail allowlist rows 269 → 223 across the window, and the drop at `0aebe1a9` (312 → 200) is the guardrail-value audit, the legacy unit-test list and the header rule leaving the tier (`dafcf56c`, `8c055b4d`, `bc057a3c`, all between `5202a557` and `0aebe1a9`). jscpd accept marks: 0 until 2026-11-29, 5 since, never more. Clippy config: 23 → 26 lines once (2026-11-29), unchanged after.
- **Absolute escape counts at HEAD** (per 1000 lines in brackets): `#[allow(` 7 (0.31), `#[expect(` 0, `.unwrap()` 7 (0.31), `.expect(` 8 (0.35), `panic!` 0, `todo!` 0, `unimplemented!` 0, `unsafe` 0, `.clone()` 269 (11.72).

### Largest files and functions

| sample | largest production files | longest functions |
|---|---|---|
| `f64f5d41` | 728 `storage/utils/plumbing.rs`, 583 `pipeline/pipeline_run.rs`, 583 `pipeline/action_pipeline/core.rs` | 712 `plumbing.rs::run_migrations`, 199 `router.rs::build_router`, 170 `action_pipeline/core.rs::run_from_input` |
| `0aebe1a9` | 1,043 `plumbing.rs`, 943 `generation/gate.rs`, 678 `domain/model/settings.rs` | 149 `router.rs::build_router`, 140 `plumbing.rs::move_posture_to_...`, 110 `plumbing.rs::create_game_story_and_preset_tables` |
| `56415d33` | 1,042 `plumbing.rs`, 942 `gate.rs`, 677 `settings.rs` | same three |
| `1b1dd384` | 1,024 `plumbing.rs`, 986 `gate.rs`, 765 `pipeline/job.rs` | 140 `plumbing.rs::move_posture_to_...`, 133 `router.rs::build_router`, 109 `plumbing.rs::create_game_story_and_preset_tables` |

Two structural changes move the function columns. Between 2026-10-18 and 2026-10-22 the count of functions over 50 lines falls 42 → 25 (5.0 % → 3.0 %) while the tree only loses 7 files, so that week shortened many functions. The single largest function stays a migrations routine (`run_migrations` 712, `migrate_up_to` 723 → 800 by 2026-11-28) until it is split by 2026-11-29, after which the longest function in the tree is 149 lines (140 at HEAD). The over-100 column rises 2 → 3 at that split because one 800-line function became several 100–140-line ones.

## Process signals per week (first-parent `main`)

| week starts | commits | `fix`-prefixed | fix % | "review" in subject | revert | src+tests inserted | src+tests deleted | src+tests net | whole-tree inserted | whole-tree deleted |
|---|---|---|---|---|---|---|---|---|---|---|
| 2026-10-12 | 9 | 0 | 0 % | 1 | 0 | – | – | – | – | – |
| 2026-10-19 | 21 | 0 | 0 % | 5 | 0 | 19,051 | 23,077 | −4,026 | 38,047 | 26,745 |
| 2026-10-26 | 50 | 7 | 14 % | 13 | 0 | 24,612 | 6,760 | +17,852 | 55,307 | 30,158 |
| 2026-11-02 | 15 | 0 | 0 % | 0 | 0 | 5,447 | 1,193 | +4,254 | 44,499 | 1,716 |
| 2026-11-09 | 16 | 1 | 6 % | 1 | 0 | 2,921 | 722 | +2,199 | 35,398 | 1,689 |
| 2026-11-16 | 8 | 0 | 0 % | 0 | 0 | 1,927 | 1,619 | +308 | 2,436 | 1,866 |
| 2026-11-23 | 46 | 0 | 0 % | 8 | 0 | 6,249 | 2,228 | +4,021 | 32,822 | 3,150 |
| 2026-11-30 | 140 | 7 | 5 % | 4 | 0 | 8,096 | 22,656 | −14,560 | 137,597 | 29,012 |
| 2026-12-07 | 59 | 10 | 17 % | 6 | 0 | 8,096 | 2,943 | +5,153 | 22,583 | 5,266 |

- No reverts anywhere in the window (*known*).
- The last two weeks are the heavy ones: 199 of 364 commits. The 2026-11-30 week deletes 22,656 src+test lines (the test purge); the 2026-12-07 week adds 8,096 and deletes 2,943.
- The `fix` share rises in the last week (5 % → 17 %, 10 commits), and four of those name a review (`c034a831` "fix: code review findings of the follow-ups", `1154f3e5`, `92d84706` "refactor(games): branch review fixes", `e89bdbce` "comment pass"). A rising fix share after a big feature week is what the process predicts, not evidence of worse code; with 59 commits it carries no statistical weight.

## Blinded read

Method: 8 production files were copied to `blind/file-1.rs` … `blind/file-8.rs` under a shuffled, neutral label (`blind_prepare.py`, seed 20261212). The mapping was written to `blind/mapping.txt` and read only after every score was written. Criteria and rubric: `CODING_STANDARDS.md` and `VISION.md` were read first, plus `CONTEXT.md` for the term check. 1 = many violations, 3 = mixed, 5 = no violation found.

Group A = last touched 2026-11-15..2026-12-04 (read at `0aebe1a9`); group B = last touched 2026-12-07..2026-12-12 (read at `1b1dd384`).

| label | CONTEXT terms | fn size / nesting | errors | duplication | comments | sum | group | file (revealed) | churn in window / final size |
|---|---|---|---|---|---|---|---|---|---|
| file-2 | 4 | 5 | 4 | 4 | 3 | **20** | A | `adapters/driven/storage/models/character.rs` | 78 / 98 (80 %) |
| file-4 | 5 | 5 | 5 | 5 | 5 | **25** | A | `domain/model/history_cut.rs` | 166 / 158 (rewritten) |
| file-6 | 5 | 3 | 5 | 4 | 5 | **22** | A | `application/pipeline/job.rs` | 256 / 621 (41 %) |
| file-8 | 5 | 5 | 5 | 5 | 4 | **24** | A | `domain/model/memory_entry.rs` | 80 / 66 (rewritten) |
| file-1 | 4 | 4 | 4 | 4 | 3 | **19** | B | `domain/model/settings.rs` | 74 / 688 (11 %) |
| file-3 | 4 | 4 | 5 | 3 | 5 | **21** | B | `application/games/catalogue.rs` | 406 / 315 (rewritten) |
| file-5 | 5 | 4 | 5 | 4 | 5 | **23** | B | `adapters/driven/storage/models/game.rs` | 136 / 162 (84 %) |
| file-7 | 5 | 5 | 5 | 4 | 5 | **24** | B | `domain/model/game.rs` | 416 / 180 (rewritten) |

| criterion | group A mean | group B mean | B mean without `settings.rs` |
|---|---|---|---|
| CONTEXT terms | 4.75 | 4.50 | 4.67 |
| function size / nesting | 4.50 | 4.25 | 4.33 |
| error handling | 4.75 | 4.75 | 5.00 |
| duplication | 4.50 | 3.75 | 3.67 |
| comments | 4.25 | 4.50 | 5.00 |
| **total** | **4.55** | **4.35** | **4.56** |

Scores were written before the mapping was read, and the first-pass numbers were not revised after it. The one B file below 4.5 is `settings.rs`, which was barely touched in the window (74 of 688 lines) — it is a 2026-05 file, so it does not test the after-window writing. With it out, the two groups are equal.

One quoted example per criterion, both sides:

| criterion | group A quote | group B quote |
|---|---|---|
| CONTEXT terms | `history_cut.rs`: `pub fn of(entry_tokens: &[usize], history_space: usize) -> Self` — "History space" and "Message" exactly as `CONTEXT.md` has them. | `domain/model/game.rs`: `pub struct DisplayName(String);` with "a blank text is no name" — the glossary's Display name. One slip in `catalogue.rs`: `let player = storage.get_persona(persona_key)?` names a Persona `player`, a word `CONTEXT.md` reserves for the human. |
| fn size / nesting | `memory_entry.rs`: every function is 1–10 lines; `first_uncovered` is 6 lines with one `match`. | `domain/model/game.rs`: every function 3–12 lines. `catalogue.rs::create_game` is 48 lines, and `create_game`/`reset` repeat the same 15-line load sequence. |
| error handling | `character.rs`: the three JSON columns each map their own `EngineError::Parse("Failed to deserialize triggers: {e}")`, so the failing column is named. | `storage/models/game.rs`: `parse_datetime(&self.created_at, "created_at")?` — the field is named in the error. `catalogue.rs` refuses with `ApplicationError::validation("World not found")` for every missing row. |
| duplication | `character.rs` lists its 8 sheet fields three times (struct, `from_row`, `to_sheet`), which is what its `COLUMN_COUNT` guard is for. | `catalogue.rs` `create_game` and `reset` build the same request from the same four loads; `domain/model/game.rs` repeats one 4-arm `match` in `preset_id`, `set_preset_id` and `slots`. |
| comments | `character.rs`: `pub inventory: String,     // JSON: Vec<String>` — a comment that says what the type already says (the standard's "never say what the code does"). Next to it, `/// Equals the number of columns from_row reads; the callers place their next column after it.` is a real constraint. | `settings.rs`: `/// Spell-check only.`, `/// Light reasoning.` — tautologies; but `catalogue.rs`: "The pointer moves only after the create landed, so a failed create leaves the previous Game active." and `storage/models/game.rs`: "The destructure names every field, so a new Game setting does not compile until it has its column here." are hidden-reason comments of the kind the standard asks for. |

## Records with a date that bear on the question

- `work/wiki/audits.md` (written 2026-12-06, code as of `7c448716`): the agent-text audit of 2026-12-03..12-04 measured 1,523 claims and 18 trial runs; its recommendation became `56415d33`. The guardrail-value audit of 2026-11-29 judged 61 guardrails (keep 37, speed up 5, replace 11, delete 8). The architecture review of 2026-12-05 found 8 shallow-module candidates and no work record took its findings.
- `work/wiki/efforts/test-quality.md`: on 2026-12-04 the owner made spec tests the main layer; on 2026-12-05 "919 non-spec tests were deleted under that rule (ticket 29)".
- `work/wiki/mutation-testing.md` scores, all dated: 2026-11-10 fable audit 218 mutants / 22 survivors; 2026-11-28 ticket 03 106 mutants / 6 missed; 2026-11-29 full run 2,455 mutants / 166 missed (8.8 % of viable, with 95.2 % line coverage); 2026-12-04 kill matrix 2,360 mutants / 38 missed. Those cover different code and exclusions, so the page itself says they are no trend.
- One run is after the model switch: `20261207-213138-changed` (2026-12-07, base `7970d872`, 20 files of the Games work) — **125 mutants, 92 caught, 33 unviable, 0 missed**. The 2026-12-05 scoped runs on the same kind of code had 3–4 missed each, which those runs' tickets then closed with tests. No mutation run exists after 2026-12-07.

## Method

Everything runs on extracted trees; no `cargo`, no `python build.py`, no writes to tracked files.

```bash
C=/workspace/chronicler-engine
OUT=$C/tmp/quality-check-2026-12-12
S=f64f5d41 6d2271e4 f8a6f27a e6715c60 4baba0a4 0b5443d8 81f7462d 5202a557 0aebe1a9 56415d33 7970d872 69cb16e8 1b1dd384

# 1. extract each sample
for c in $S; do mkdir -p /tmp/research/quality-trend/$c; (cd $C && git archive $c) | tar -x -C /tmp/research/quality-trend/$c; done

# 2. size, function sizes, escapes, comment density, allowlists (per tree)
python $OUT/metrics.py /tmp/research/quality-trend/<commit>          # -> metrics-<commit>.json
python $OUT/gate_allowlists.py /tmp/research/quality-trend/<commit>  # -> allow-<commit>.json (merged into metrics-*.json)

# 3. duplication, same flags as scripts/healthcheck.py (pinned jscpd 5.4.2 from the npx cache)
python $OUT/dup.py <commit>     # runs: node ~/.npm/_npx/072155953170cb75/node_modules/jscpd/run-jscpd.js
                                #       --min-lines 8 --min-tokens 30 --format rust ... <tree>

# 4. process signals
python $OUT/process.py

# 5. blinded read
python $OUT/blind_prepare.py    # writes blind/file-N.rs + blind/mapping.txt (seed 20261212)
python $OUT/candidates.py 2026-11-15 2026-12-04   # how the 8 files were chosen, by churn
python $OUT/candidates.py 2026-12-07 2026-12-13
```

Definitions, so the numbers can be compared with someone else's:

- production = `src/**/*.rs` minus `*_tests.rs`, `src/test_support/**` and `src/adapters/driven/storage/test_support.rs` (the same set as `scripts/healthcheck.py::is_test_path`). `unit-test LOC` = `src/**/*_tests.rs`; `tests/` LOC = `tests/**/*.rs`.
- function length: line-based brace scan. A line whose first tokens are `[pub[(..)]] [const] [async] [unsafe] [extern ".."] fn NAME` opens a function; the body ends where the file's brace depth returns to the depth before the `fn` line. The length is `end − start + 1`, so it includes the signature and the closing brace. Cross-check at HEAD: 1,114 `fn` lines, 1,095 with a body (19 are trait declarations or nested functions).
- escapes and `.clone()` are plain regex counts over the production lines (`#\[allow\(`, `\.unwrap\(\)`, `\.expect\(`, `\bpanic!\(`, …), so a call inside a string literal would be counted; none was found by hand-check.
- comments = lines whose first non-space characters are `//` (so `///` and `//!` count); the denominator is non-blank, non-comment lines.
- jscpd `%` is its own `statistics.total.percentage` over the whole extracted tree with tests included; `prod clones` is my split of `duplicates[]` using the test-path rule above, at the gate's `min-lines 8`.
- guardrail rows = string literals that open a line in the non-test sources of `tests/infrastructure/guardrails/`; it counts path rows of the allowlists, so a refactor that moves a list between files moves this number (that is why it drops at `0aebe1a9`, where 9 rules were deleted).

## Limits

- **No build, so no gate.** Whether `clippy`, the guardrails or the tests were green at any sample is unknown; a red gate or a rising warning count would not show here.
- **Line counts are not effort.** The 2026-12-05 test purge and the header deletion each move a headline number by a factor; every conclusion above reads production and test lines separately for that reason.
- **`n = 4` per side in the blinded read**, so a one-point difference is one file. The scores are one reader's, not two, so no inter-rater check exists.
- **Attribution is weak by construction.** `69cb16e8` changed the subagent model and nothing in the code; the only way that commit reaches the code is through the work of later subagents, mixed with a Games feature push that started on 2026-12-06 and dominated the last week. If quality moved, this data cannot separate the model from the feature or from the owner's own sessions.
- **The function scanner is line-based**: a `fn` inside a comment, a string or a macro body would be counted; nested functions are counted only inside their parent. Both are rare here and were spot-checked, but not proven absent.
- **`.clone()` is not a defect count.** It correlates with the amount of ownership passing a module needs; a rising clone density can be a sign of a simpler design.
- **The last two days are thin in code**: the 22 commits of 2026-12-11..12-12 are mostly `docs(work)`, agent configuration and small edits, and HEAD itself is a docs commit. A regression introduced in the last two days would show only statistically.

## Environment problems hit

1. `tokei`, `scc`, `rust-code-analysis-cli` and `cloc` are all absent from the machine, so the size and function metrics come from the Python scripts above (the task anticipated this fallback).
2. `npx jscpd` would have needed the network; the pinned 5.4.2 was already in the npx cache, so the scripts call `run-jscpd.js` in `~/.npm/_npx/072155953170cb75/node_modules/jscpd/` directly. `~/.npm/_npx/652ead47bf63fe99` holds a second copy; either works. Calling the package's `bin/jscpd` entry fails with `MODULE_NOT_FOUND` (the package ships `run-jscpd.js`, and `package.json` maps `bin` to it).
3. `git log --first-parent --numstat` interleaves headers and stats; my first awk pass silently produced nothing. Replaced by a Python parser (`candidates.py`, `process.py`).
4. `git show --numstat` shows the 2026-12-05 test deletion as ~14,500 deleted lines in files that still exist (no rename detection fired), which first reads as "files deleted". Verified per file with `git show <commit>:<path>` before using the number.
5. No mutation run exists after 2026-12-07, so the post-switch mutation evidence is one scoped run, not a full run.
6. Everything ran in `/tmp/research/quality-trend/` and in the git-ignored `tmp/quality-check-2026-12-12/`; no tracked file in the checkout was written, no branch was switched and nothing was built.
