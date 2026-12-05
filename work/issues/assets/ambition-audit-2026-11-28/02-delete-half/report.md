# 02-delete-half — phase 2 report

**Target:** delete half the codebase without breaking anything.
**Worktree:** `/workspace/chronicler-engine/tmp/ambition-wt/delete-half`, detached at `d0c84fc1`. Every change is uncommitted there and saved as a patch beside this file.
**Log paths:** every `logs/build_*.log` path below is relative to the worktree, except where the main checkout is named.
**Line counter:** `count_lines.py` (code lines = not blank, not comment, not doc comment), summed per tier by `summ.py`.
**Scope of "the codebase":** the Rust code lines under `src/` and `tests/` only (89,053 at `d0c84fc1`). The counter leaves out the non-Rust code. Non-blank lines of tracked files, outside `work/`: the dashboard's own JavaScript in `assets/` 1,537 and CSS 2,346; the Python of `build.py` and `scripts/` 15,539; agent tooling under `.pi/` and `.agents/` (TypeScript, JavaScript, Python) about 22,600. So "half" here means half of the Rust code. (known, `git ls-files` + `rg -c '\S'`)

## Conclusion first

1. **Measured: 824 code lines deleted, 0.9% of the Rust code (89,053 → 88,229).** Half is 44,527 lines. So the measured result is 1.9% of the target. The gates pass: `--no-browser` exit 0 (`logs/build_20261129_005509_1930222.log`) and `browser` 44/44 (`logs/build_20261129_013011_1950754.log`) ran on the combined patch before the review. After the review I restored one quarantined test; it passes (`logs/build_20261129_021200_2049225.log`), and the spec check reports 590 of 590 scenarios covered, quarantine 53/53. (known)
2. **Extrapolated, without owner decisions: about 5,000–7,000 lines (6–8%).** Nearly all of it is test deduplication, about 4,200–5,900 lines by a size-weighted estimate (`extrapolate.py`). The one cluster I rewrote (`tests/http/actions.rs`) lost 24% of its code with the same 27 tests and the same 27 scenario tags, but most files have far fewer duplicated lines. (inferred, from one sampled file)
3. **The structural reason half is out of reach:** 77% of the code is tests, and the spec suite (`docs/specs/`, 590 scenarios) requires a covering test for each scenario. Production code is only 18,790 lines and almost none of it is dead. Production deletion found only ~100 lines. Half needs owner decisions that delete specified behaviour: mainly the browser tier (~16,000 lines, 210 scenarios, the only check of client-side behaviour). (known for the counts; inferred for the conclusion)
4. **Two scout claims did not hold.** (a) "28 production items are called only by their own unit tests": most of them are the storage test double and the mock builders, used by dozens of tests. I found 10 items that were really dead. (b) "1,079 duplicated lines in actions.rs": jscpd counts each clone once per pair. The union of duplicated lines in that file is 522. Over the whole tree the union is 21,221 test lines and 1,512 production lines. (known)
5. **Mutant M2 (a one-shot Trigger fires again) survives `actions.rs`, but it is not a guard gap.** Spec test 1.8 cannot detect it, because its Trigger requires `times_met == 0`, and that requirement already fails on the second meeting. The one-shot guard itself is covered by lib unit tests `src/domain/model/utils/game_rules_tests.rs:491` and `:526`, which use a requirement that stays true. (inferred by reading; the mutant was not run against the lib target)

## Per-experiment results

Line deltas are code lines. Each patch touches its own files, and the four patches together are exactly `cumulative.patch` (checked: the file lists partition it, and A, B, C, D applied in order to a `git archive` of `d0c84fc1` reproduce the worktree).

| Patch | What it deletes | src Δ | tests Δ | Tests removed | Gate (log) | Spec coverage |
|---|---|---|---|---|---|---|
| `A-free.patch` | `parking_lot` dep; 4 unreferenced test helpers; 10 dead production items (`Action::is_steering`, 4 `Message` setters, `Storage::get_character`, `Storage::get_world_by_id`, `Transaction::clear_dock` and its write kind) with their own tests | −162 (prod −69, unit tests −73, test_support −20) | −42 | 10, each only with the code it covered | clippy 0 (`logs/build_20261128_230924_1797780.log`); lib 1126/0, storage 140/0 | 590/590 |
| `B-dedup-actions.patch` | Repeated setup and wait blocks in `tests/http/actions.rs`, moved to 8 local helpers | 0 | −249 (1,047 → 798) | 0 (27 → 27, same names) | in cumulative `--no-browser` | 590/590, same 27 tags |
| `C-traits.patch` | The three Agent hook traits, each with one impl; the runner holds `Option<QuantifierAgent>` / `Option<OptionsGeneratorAgent>`, the Job holds `Arc<StoryMemoryWriter>` | −36 | 0 | 0 | in cumulative `--no-browser`; the later doc fix passed `validate-docs` and `vale` (`logs/build_20261129_021154_2048268.log`) | 590/590 |
| `C-flatten` | Not attempted: blocked by the rules (see below) | — | — | — | — | — |
| `D-quarantine.patch` | 14 of the 67 quarantined tests in `tests/http/requires_migration/`, each proven to duplicate a spec-tagged test; pin 67 → 53 | 0 | −335 (1,766 → 1,431) | 14 (documented duplicates) | in cumulative `--no-browser` (with 15 removed); the restored test passes (`logs/build_20261129_021200_2049225.log`) | 590/590, quarantine 53/53 |
| **cumulative** | all of the above | **−198** | **−626** | 24 | `--no-browser` exit 0, 309 guardrail + 1,729 integration passed (`logs/build_20261129_005509_1930222.log`); browser passes, 44/44 (`logs/build_20261129_013011_1950754.log`) | 590/590 |

Totals by tier, before → after (known, `summ.py` on `lines-baseline.json` and `lines-cumulative.json`):

| Tier | Before | After | Δ |
|---|---|---|---|
| src production | 18,790 | 18,688 | −102 |
| src unit tests | 20,910 | 20,834 | −76 |
| src/test_support | 1,683 | 1,663 | −20 |
| tests/ | 47,670 | 47,044 | −626 |
| **Total** | **89,053** | **88,229** | **−824** |

The integration test count went from 1,757 (`--no-browser` at `d0c84fc1`, main `logs/build_history.txt`) to 1,732 in the gate run, and is 1,733 with the restored test. The 24 missing tests are the 10 of A and the 14 of D, and no others. (known for 1,732; 1,733 inferred from the one restored test)

### A — free deletions

- `parking_lot`: zero references in `src/`, `tests/`, `build.py`. Removed from `Cargo.toml`; `Cargo.lock` follows. (known)
- The 4 helpers (`with_rule`, `create_test_world`, `find_character`, `player_name`) appear only at their definition. (known, `rg`)
- The scout's 28 "test-only" items: I checked each for macro, askama and string-route use. 18 are live: `save_settings`, `set_write`, `clear_all`, `new_in_memory`, `with_failure`, `with_test_failures` (the storage test double), `with_connection_test_provider`, `build_app_graph_for_tests`, `AGENT_TRIGGER`, the 7 `MockBackend` builders, and three predicates used in test assertions. I kept them all. (known)
- Hidden cost: the dead storage items sat inside seam machinery. Deleting `clear_dock` also meant editing the `StorageCall` enum, the read-side change table, the `ALL_WRITES` list in `tests/storage/changes.rs` (its slot numbers shift), a match arm, and one CASE test. So 3 dead methods cost 17 files. (known)

### B — test dedup of `tests/http/actions.rs`

Anti-gaming evidence:

- Test names before and after: identical (27). Scenario tags: identical (27, `diff` of the sorted `SCENARIO:` lines). (known)
- Assertions: 153 `assert` lines before, 104 after. Expanding the helpers back (each `act` call holds 2 asserts, each `assert_ready` 1) gives 155 ≥ 153. (known count, inferred equivalence)
- One setup change: test 1.4 now builds its Character with `TestCharacter::with_times_met_trigger` instead of a hand-built card. The Trigger has the same requirement (`times_met == 0`) and `repeat: false`; only the sheet and the Trigger's name text differ, and no assertion reads them. (known)
- Hand mutants of the production behaviour that `actions.rs` covers, run with `mutants.sh` beside this report (`test-pattern "actions::" --test-target http`). The build logs are the record; `mutants-before.txt` and `mutants-after.txt` list them:

| Mutant | Change | Before (A only) | After (cumulative) |
|---|---|---|---|
| M1 | `impersonate_direction: None` in `domain/model/generation.rs` | killed by `test_slash_impersonate_produces_input_http` (`logs/build_20261128_232154_1834135.log`) | killed by the same test, 1 of 27 fails (`logs/build_20261129_013411_1966535.log`) |
| M2 | one-shot guard `if !trigger.repeat && …` → `if false && …` in `game_rules.rs` | survived, 27/27 pass (`logs/build_20261128_232232_1835980.log`); guarded at the lib tier instead (see conclusion 5) | not rerun: it survived before, so dedup cannot lose it |
| M3 | `StoryWindow::room_headers` always names the room | killed by `test_a_move_between_two_map_rooms_with_the_same_name_shows_no_room_http` (`logs/build_20261128_232733_1852096.log`) | killed by the same test and 3 more room tests, 4 of 27 fail (`logs/build_20261129_015329_1986835.log`) |
| M4 | `AGENT_CALL_TRIES` 2 → 1 in `llm_recorder.rs` | killed by both 2.5 tests (`logs/build_20261128_235617_1882189.log`) | killed by the same 2 tests (`logs/build_20261129_015547_1991138.log`) |

The M1 and M3 "before" runs stopped at the first failure; the "after" runs use `--no-fail-fast`. The claim is that each test that killed a mutant before still kills it after. (known for the logs)

### C — structure

- **C-traits** (patch passes). The three traits had one impl each and no test double. Removing them deletes `trait_def.rs`, the `Box<dyn …>` in `AgentRunner` and the `Arc<dyn …>` in the Job, and turns each `impl Trait for X` into inherent methods. Net −36 code lines. It also edits one sentence of `docs/diataxis/reference/narrative/agent_system.md`, the generated structure index in `AGENTS.md`, and (after the review) the first paragraph of `docs/diataxis/explanation/agent_system_design.md`, which still described "the trait-plus-runner shape". That paragraph now states the cost of the collapse: a second Agent type for one hook needs a change to the runner's field type. (known)
- **C-flatten** (not attempted). Flattening `http/action/handlers/` into `http/action.rs` saves about 8 lines per area. But two guardrails key on the path: `tests/infrastructure/guardrails/layers.rs:114` checks Form fields only in paths that contain `/handlers/`, so flattening silently turns that check off for `ActionForm`. And `unit_test_allowlist.rs:23` lists `…/action/handlers/actions_tests.rs`, so the move needs an allowlist edit. The rules forbid editing allowlists to make a deletion pass, and turning a check off is a loss of guard. Across all 11 areas the gain is about 90 lines. (known for the paths; the 90 is inferred from 11 × 8)

### D — quarantine (`tests/http/requires_migration/`)

I read 22 of the 67 tests and their candidate twins. 14 are proven duplicates: the spec-tagged twin makes the same request and asserts the same status and the same body text or a stricter one.

| Deleted quarantined test | Twin (spec-tagged) |
|---|---|
| `fragment::test_action_handler_accepts_command` | actions 1.1 (`assert_answers_nothing` on `look`) |
| `fragment::test_edit_history_handler_success` | story_log 8.15 |
| `fragment::test_edit_history_handler_not_found` | `story_log::test_edit_of_an_unknown_message_is_refused_http` (400 + "Message not found") |
| `fragment::test_delete_history_handler_success` | story_log 8.4 / 8.12 |
| `fragment::test_delete_history_handler_empty` | story_log 8.10 |
| `fragment::test_list_games_fragment_storage_error` | failure_display 38.18 (`games` part, 500) |
| `fragment::test_create_game_with_invalid_world_key` | games 17.2 |
| `fragment::test_switch_swipe_handler_success` | swipe_switch 36.4 |
| `fragment::test_reset_handler_success` | reset 7.5 |
| `fragment::test_switch_swipe_handler_concurrent` | swipe_switch 36.3 (409 "Still thinking...") |
| `worlds_fragment_handlers::test_create_world_handler_invalid_map_json` | worlds 25.19 (400 + "Invalid map JSON") |
| `text_check::test_action_check_finds_issues` | actions 1.12 (Spell mode, misspelling → `text-check-preview`) |
| `debug::test_debug_is_busy_returns_false_by_default` | dashboard 39.3 (`/debug/is_busy` = "false" on an idle Game) |
| `connections::test_set_narrator` | settings 20.8 (answers nothing, option `selected`) |

Kept, because no twin asserts the same thing: the two `/debug/state` shape tests (13 named fields), the `/debug/backend` shape test, the literal "Chronicler Engine" header title, the games-list HTML escaping, the `HX-Trigger`-absent check, the empty-command empty-body check, the reset-busy "reset" body on an idle Game, `test_update_world_handler_not_found` (its body check is not matched), and `test_create_game_with_world_key`. The last one was deleted first and restored after the review: games 17.1 never reads back the `world_key` of the new Game, and no other test checks it. It is back at its place in `fragment.rs`, byte-equal to `d0c84fc1`. (known)

`REQUIRES_MIGRATION_TEST_COUNT` in `scripts/validate_feature_spec.py` went from 67 to 53, which the gate allows (it may only go down). (known)

## Browser tier sample (measure only)

Details in `browser-sample.md`. Of 15 sampled browser scenarios, 0 are fully duplicated by an http test. 6 have an http test for the server half only; 9 check client-only behaviour (focus, DOM state, morphing, timeouts). Gate time from main `logs/build_history.txt`: full gate median 354 s, `--no-browser` median 132 s, so the browser tier is about 220 s (62%) of a full run. (known)

## How far from half

| Source | Lines | Status |
|---|---|---|
| A + B + C + D, measured | 824 | known |
| Rest of test dedup, size-weighted (`extrapolate.py`, table below) | ~4,200–5,900 | inferred, from one sampled file |
| Rest of the quarantine (45 tests not sampled, ~27 code lines each; assume 10–25% are duplicates, since the sample favoured likely ones) | ~100–300 | inferred |
| Flatten, remaining dead code, `save_settings` | ~0–150 | inferred; flatten is blocked by guardrails |
| **Without owner decisions** | **~5,000–7,000 (6–8%)** | inferred |
| Browser tier (owner decision; deletes 14 spec files and the only client checks) | ~16,000 | known size |
| Guardrail/architecture tier (owner decision) | ~8,200 | known size |
| **With both** | **~29,500–31,500 (33–35%)** | still short of 44,527 |

How the dedup estimate is made (`python3 extrapolate.py jscpd-base.json`). `jscpd-base.json` is a jscpd report of a `git archive` of `d0c84fc1`. Do not use `report/jscpd-report.json` in the worktree: the post-patch gate rewrote it (`actions.rs` union there is 147). Duplicated lines are counted as the union per file, as in `dup_union.py`. 197 test files have clones; the median file has 53 duplicated lines, and B's helper block alone cost 63 code lines.

| Band (union lines per file) | Files | Union lines | Rate | Estimate |
|---|---|---|---|---|
| ≥300 (without `actions.rs`, already done) | 19 | 8,127 (7,605) | 40–48% (48% measured in B) | 3,042–3,650 |
| 100–299 | 43 | 8,049 | 15–25% | 1,207–2,012 |
| <100 | 135 | 5,045 | 0–5% | 0–252 |
| **Total** | 197 | 21,221 | | **4,249–5,915** |

The scout's 12,000 "without owner decisions" is high: its dedup figure used jscpd's double-counted sum, and its 28 dead items were mostly live. My first extrapolation (7,000–11,000) was also high: it applied B's 48% to every file.

## Owner decisions, with sharper numbers

1. **Browser tier:** 13,009 code lines plus ~3,200 helper lines, 210 scenarios, ~220 s per full gate. The sample shows it is the only check of client behaviour, not a duplicate of the http tier.
2. **Guardrail/architecture tests:** ~8,200 lines, 309 tests, no spec. They also block structural simplifications (C-flatten above).
3. **Quarantine schedule:** 53 tests remain. At the sample rate, more of them are duplicates; the rest test things no spec names (debug JSON shape, HTML escaping).
4. **Optional:** spec test 1.8 could use a `Gte 0` Trigger, so the spec tier also isolates the one-shot guard. The lib tier already guards it.

## Recommendations

By lines saved per hour of agent work (build-slot waits excluded; inferred from this session):

| Rank | Action | Lines / hour | Risk |
|---|---|---|---|
| 1 | In-file test dedup, cluster by cluster, with the same tag/name/mutant check as B | ~150–250 | low |
| 2 | Quarantine: pair the remaining 53 with twins, delete proven ones | ~250 | low |
| 3 | Dead production code (A-style) | ~100, but exhausted | low |
| 4 | Collapse other one-impl abstractions (C-traits style) | ~30–40 | medium: docs and seam names change |
| 5 | Flatten handler chains | blocked | needs a guardrail change by the owner |

By risk, lowest first: 3, 2, 1, 4, 5.

## Re-verify

```bash
cd /workspace/chronicler-engine/tmp/ambition-wt/delete-half   # holds cumulative.patch applied
python build.py --no-browser
python build.py browser
python scripts/validate_feature_spec.py      # 590/590, quarantine 53/53
python build.py test-pattern "test_create_game_with_world_key" --test-target http   # the restored test
python3 ../../ambition-audit/02-delete-half/count_lines.py . > /tmp/l.json && python3 ../../ambition-audit/02-delete-half/summ.py /tmp/l.json
```

On a clean checkout of `d0c84fc1`: `git apply ~/.local/share/chronicler-evidence/issues/40/ambition-audit/02-delete-half/cumulative.patch`, then the same commands.

## Review corrections applied

The review (`review.md`) accepted the work with six corrections. I agree with all six.

| # | Correction | What I changed |
|---|---|---|
| 1 | The twin of `test_create_game_with_world_key` (games 17.1) never checks the stored `world_key` | Restored the test in `tests/http/requires_migration/fragment.rs`, byte-equal to `d0c84fc1` and at its old place. Pin 52 → 53. D is now 14 tests, −335 lines; the total is −824, not −860. Spec check 590/590, quarantine 53/53; the test passes (`logs/build_20261129_021200_2049225.log`). I did not edit spec test 17.1 |
| 2 | M2 is not a guard gap: `game_rules_tests.rs:491` and `:526` guard the one-shot check | Rewrote conclusion 5, the M2 row and owner decision 4 |
| 3 | The 7,000–11,000 extrapolation applied one file's rate to every file | Wrote `extrapolate.py` on a base jscpd report (`jscpd-base.json`). Dedup ~4,200–5,900; without owner decisions ~5,000–7,000 (6–8%); with both ~29,500–31,500 |
| 4 | `docs/diataxis/explanation/agent_system_design.md:8` still described the traits | Rewrote that paragraph in the worktree, with the cost of the collapse. Added to `C-traits.patch` and `cumulative.patch`. `validate-docs` and `vale` pass |
| 5 | "The codebase" is Rust only | Added the scope line at the top, with the size of the non-Rust code |
| 6 | `mutants-before.txt` was empty; the worktree jscpd report is post-patch | Filled `mutants-before.txt` from the build logs, which are the record. Noted that `dup_union.py` must read a base report |

Not re-run after the corrections: the full `--no-browser` and `browser` gates. The changes since those runs are one restored test (run on its own above), one constant in `scripts/validate_feature_spec.py` (run above), and one doc paragraph (doc checks run above). (known)
