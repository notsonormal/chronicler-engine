# Track 04-invariants, phase 2: checked results

## Conclusion

The codebase is far from "all implicit invariants proven or refuted". Of the 60 invariants in `catalogue.md`, this phase checked about 25 with a tool (the table below has one row per check). **9 checks found counterexamples**, covering C6, C8, D1, D3, G3, F7 and the new B7. 9 checks hold under search, none is formally proven *(overturned by phase 2b: Kani proved 3 invariants and broke D2; see Final verdicts)*, and the storage shape rules hold in all 13 recorded databases. B7 is a new invariant that is not in the catalogue, and it is broken. About 35 catalogue entries stay unchecked.

The structural reason is unchanged from phase 1, and the checks confirm it. Most rules live only as a doc comment next to the code that is meant to keep them (`history_cut.rs:105`, `assembler.rs:266`, `story_memory.rs:25`). No type, assert or test holds the code to the comment. Every counterexample found here is of that kind: a sentence in a comment or a spec that no check reads. A second reason is that three facts are each computed in two places without a shared owner: the active Game (two reads per request), the token count of the prompt (character-based guard against token-based limit), and the Characters present (parser list against game-rule set).

Label key: **known** = run here, with the log cited; **inferred** = read from code, not run.

## Final verdicts (after review)

This section replaces the conclusions of both phases. An independent review (`review.md`) re-ran every check and accepted the results with corrections, which are applied here. Of the 60 catalogue invariants: 3 proven (bounded, Kani), 10 hold under search, 3 hold by example, **9 broken**, 9 hold in the recorded databases, 26 not checked. One more rule outside the catalogue (B7) is broken too. "Proven" means Kani checked every input inside small stated bounds, not all inputs.

### Broken rules, most valuable first

| Id | Rule | Can it happen in real play? | Method | Evidence |
|---|---|---|---|---|
| B7 | No Character is present twice | Yes: one model answer `["carla","carla"]` makes Carla present twice and met twice | proptest + example | `test_audit_b7_*`, `checks-run.log` |
| G3 | Stored or authored text cannot close a prompt block | Yes: a Player Input or an edit holding `</ConversationHistory>`. The effect on the model is unknown | proptest + examples | `test_audit_g3_*`, `prop_audit_g3_*` |
| F7 | A request acts on the Game its header names | Yes, in a narrow window: a Game switch in another tab between two reads. Exposed: `/action`, `/action/check`, `/reset` (rebuilds the wrong Game, the worst case), Autoplay start, `/status/reset-busy` | TLA+ / TLC | `tla/F7TwoReads.out` |
| D1, D1b | The prompt fits its limit, and prompt + response fit the window | Yes, with a very long Player Input (about 120 000 characters at the default window) or a small window | proptest + examples | `test_audit_d1_*` |
| C6, C8 | A memory-writer call holds at most its limit; one cut writes at most one history space | Yes, with one Message above about 16 000 characters. Not seen in the databases yet (longest 8435) | proptest + Kani | `test_audit_c6_*`, `kani/logs/kani_c6_*.log` |
| G2 | Every key of an authored JSON file is used | Yes: a typo in a World or Character file is silently ignored by the loader and by `validate_data.py` | example tests + script | `test_audit2_g2_*`, `g2/check_unknown_keys.out` |
| D3b | One pass of the output cleaner leaves no turn marker | Plausible with Gemma-style models: a marker stays in the stored Narration. (D3, "the cleaner is idempotent", is also false, but the cleaner runs only once, so it has no effect) | proptest | `prop_audit_d3_*` |
| D2 | The response clamp keeps the call inside the window | Hardly: needs a preset `max_tokens` of 0 from a seed file or a DB edit (the HTTP form cannot set it), plus a prompt that fills the limit exactly | Kani + examples | `kani/logs/kani_d2_response_*.log`, `test_audit2_d2_*` |
| G1 | Reading a Message back gives every stored field | Only from a corrupt row: an out-of-range active Swipe index silently reads back as 0. Both writers check the bound | proptest + example | `test_audit2_g1_*`, `checks2-run.log` |

### Rules that hold

| Id | Rule | Verdict | Method and bounds | Evidence |
|---|---|---|---|---|
| D5 | The memory reserve leaves the history at least half its space | PROVEN (bounded) | Kani, all budget fields over full u32 | `kani/logs/kani_d5_reserve_*.log` |
| C4 | `first_uncovered` counts the covered front (rows in story order) | PROVEN (bounded) | Kani, ≤ 5 rows (the saved patch reproduces ≤ 3) | `kani/logs/batch1.txt` |
| S2 | The active Swipe index is inside the Swipes | PROVEN (bounded) for the domain methods only; the stored index holds in data and rests on two gate writers | Kani, 0..=2 Swipes | `kani/logs/kani_s2_the_active_*.log` |
| C6r, C8r, C5 (kept half) | C6/C8 when every Message fits; the kept history fits the space | PROVEN (bounded), not counted as catalogue rows | Kani, ≤ 3 Messages of ≤ 16 tokens | `kani/logs/kani_c6r_*`, `kani_c8r_*`, `kani_c5b_*` |
| C1, C2, C3, C5, C7, D4, B2, B3, E6, G4 | memory entries, history cut, memory block, scene state, change counters, timestamps | HOLDS UNDER SEARCH | proptest or stress loop | `checks-run.log`, `checks2-run.log` |
| C9, E4, E14 | memory entries land with their Swipe; one Test layer; a deleted Game keeps no numbers | HOLDS BY EXAMPLE | fixed tests | `tests/storage/story_storage.rs:1345`, `test_audit2_e4_*`, `test_audit2_e14_*` |
| S1, S3, S5, S6, E9-E13 | storage shape rules | HOLDS IN DATA | SQL over 13 real databases | `sql/check_dbs.out` |

### Fixes, ranked

1. **B7**: remove repeats in the Quantifier parser, or make the present list a set type.
2. **G3**: escape `<` and `>` (or neutralise closing tags) in one function that every prompt layer uses for stored and authored text.
3. **F7**: let the Game header layer put the Game it checked into the request, and have `CurrentGame` read that (`tla/F7OneRead.tla` holds).
4. **D1**: re-check the assembled total against the input limit and fail with a clear error. Cap the Player Input length at the HTTP edge.
5. **C6/C8**: decide what happens to one Message above the writer limit (split it, or refuse such long input), then make `writer_calls` keep its comment true.
6. **G2**: add `#[serde(deny_unknown_fields)]` to the authored structs and `additionalProperties: false` to the schemas.
7. **D3b**: remove every marker in one pass (loop to a fixed point, or one regex).
8. **D2**: return `ContextOverflow` when the free room is 0, instead of `.max(1)`.
9. **G1**: log or refuse an out-of-range stored Swipe index instead of repairing it silently.
10. Move the passing properties (C1/C2, C4, C5, C7, D5) into the regular test files, so the comments they check stay true.

## Results

Tests: `src/domain/model/invariants_audit_tests.rs` and `src/application/prompting/invariants_audit_tests.rs` in the worktree, saved in `checks.patch`. Run log: `checks-run.log` (copy of `logs/build_20261128_232204_1834608.log`): 28 tests, 10 pass, 18 fail. Every failure is a counterexample listed below. The SQL sweep: `sql/check_dbs.py` over the 13 databases in `sql/dbs.txt`, output `sql/check_dbs.out`. The TLA+ models: `tla/`.

| Id | Statement | Method | Bounds | Verdict | Evidence |
|---|---|---|---|---|---|
| C6 | A writer call holds at most `call_limit` tokens | proptest over `LeavingMessages::writer_calls` | 20 000 cases, ≤12 Messages, token sizes 0..2000 | **COUNTEREXAMPLE** | `prop_audit_c6_*`: tokens `[1002, 0, …]`, limit 1. Pinned: `test_audit_c6_one_message_above_the_call_limit_goes_alone` (known) |
| C6r | C6 when every Message ≤ `call_limit` | proptest | 20 000 cases | HOLDS UNDER SEARCH | `prop_audit_c6_restricted*` passes, so `past.max(1)` at `history_cut.rs:142` is the only cause (inferred: a passing search does not prove it) |
| C8 | One cut writes at most one history space | proptest | 20 000 cases | **COUNTEREXAMPLE** | tokens `[254, 0, …]`, space 1; pinned by `test_audit_c8_*` (3 tokens in a 2-token space) (known). Same cause as C6 |
| C8r | C8 when every Message ≤ the space | proptest | 20 000 cases | HOLDS UNDER SEARCH | passes (known) |
| C5 | Blocks of a cut cover `0..kept_from` with no gap; kept history fits the space | proptest over `HistoryCut::of` | 20 000 cases | HOLDS UNDER SEARCH | passes (known) |
| C7 | The calls of one cut are one contiguous run of the uncovered dropped Messages, each once | proptest | 20 000 cases | HOLDS UNDER SEARCH | passes (known) |
| C4 | `first_uncovered` on rows in story order counts the covered front | proptest | 20 000 cases | HOLDS UNDER SEARCH | passes (known) |
| C1, C2 | The entries of one writer answer cover its Messages once, with `from ≤ to` | proptest over `MemoryEntriesAnswer::read` with random `from` values | 20 000 cases, ≤12 Messages with id gaps, ≤8 entries | HOLDS UNDER SEARCH | `prop_audit_c1_c2_*` passes (known). Also holds in the DB sweep where `memory_entries` exists (C1-db, E12) |
| D3 | `sanitize_llm_output` is idempotent | proptest over a marker alphabet + scout witness | 20 000 cases | **COUNTEREXAMPLE** | minimal `"<channel|><channel|>"`: pass 1 → `"<channel|>"`, pass 2 → `""`. Scout witness `"<thought>x</thought><channel|>text"` also fails (known) |
| D3b | One pass leaves no `<channel|>`, `<|turn>`, `<turn|>` | proptest | 20 000 cases | **COUNTEREXAMPLE** | minimal `"<thought><channel|>"` keeps `<channel|>` (known) |
| D1 | The assembled prompt is at most `input_limit()` | proptest over `PromptAssembler::plan_cut` + `assemble` | 3 000 cases, ≤12 Messages up to 6 000 chars, window 2048..16384 | **COUNTEREXAMPLE** | with a short Player Input: one 3380-char Message, window 2048, `max_tokens` 707 → 1086 tokens vs limit 1085 (`test_audit_d1_one_long_opening_*`). With a long Player Input: 2738 vs 1776 (known) |
| D1b | Prompt + response ≤ window − safety margin (what the provider rejects) | same | same | **COUNTEREXAMPLE** | Player Input of 6960 chars, window 2048 → prompt 1964 + response 1 > 1792. History alone: one 9552-char Message → 2629 + 1 > 1792 (known) |
| D2 | When the prompt fits `input_limit`, the clamped response keeps the call in the window | proptest over `TokenBudget::response_tokens` | 3 000 cases, all fields 0..70 000 | HOLDS UNDER SEARCH — **overturned by phase 2b** (Kani counterexample; this proptest also tested a weaker restatement than the catalogue's D2) | `prop_audit_d2_*` passes (known). ~~So D1b comes from D1 (the prompt passes its limit), not from the response clamp~~ *(overturned by phase 2b: the clamp's `.max(1)` also passes the window)* |
| D5 | The memory reserve leaves the history at least half its space, never zero | proptest over `TokenBudget::history_space` | 3 000 cases | HOLDS UNDER SEARCH | passes (known) |
| D4 | The `<StoryMemory>` block fits its space, or is the opening alone | one example test | opening only | NOT CHECKED (with entries) | the opening-only fallback passes; building random `MemoryEntries` was not done in time. The fallback is by design (`story_memory.rs:50`) |
| G3 | Authored or stored text never closes a prompt block | proptest over `assemble`; example over `wrap_xml` | 3 tags × 3 positions (exhaustive) | **COUNTEREXAMPLE** | a Message holding `</ConversationHistory>` makes it close twice; a preset `role` holding `</role>` closes `<role>` twice (known) |
| B7 *(new)* | No Character is present twice; one rule step meets a Character at most once | proptest over `game_rules::apply` + parser test | 20 000 cases | **COUNTEREXAMPLE** | Quantifier answer `{"characters_present":["carla","carla"]}` passes `read_answer` as `["carla","carla"]`; the step leaves Carla present twice and raises `times_met` by 2 (known) |
| B1-B3 | The step keeps the state consistent (with a duplicate-free result) | proptest | 20 000 cases | HOLDS UNDER SEARCH for B2, B3 only *(phase 2b review: no check asserts B1; B1 is NOT CHECKED)* | passes; already covered by `game_rules_tests.rs` (known) |
| F7 | A request acts on the Game its `X-Chronicler-Game` header names | TLA+ / TLC | 2 Games, 1 request; fix variant 3 Games, 2 requests | **COUNTEREXAMPLE** | `tla/F7TwoReads.out`: 4-state trace layer-read g1 → switch g2 → `CurrentGame` reads g2. Fix variant (`F7OneRead`): 675 distinct states, no error (known) |
| S1, S2/E11, S3, S5, S6, E10, E13 | storage shape rules | SQL over real DBs | 13 DBs, user_version 25-35, ≤1529 Messages | HOLDS (no violation in data) | `sql/check_dbs.out` (known). This is evidence, not proof: S2 rests on callers (`gate.rs:502-537`, `:883-897`), `set_active_swipe` has no bounds check (inferred) |
| E9 | `games.world_key` / `persona_key` name existing rows | SQL + reading | 13 DBs | HOLDS in data; scout wrong on cause | `storage/worlds.rs:351-362` refuses with `WorldHasGames`; no Persona delete path exists (inferred, `rg "DELETE FROM personas"` empty) |
| G2 | Every authored JSON key reaches a field | reading | — | NOT CHECKED (confirmed by reading only) | `additionalProperties` only in `map.schema.json` and `settings.schema.json`; no `deny_unknown_fields` in `src/` (inferred) |
| E6/E14, C3, C9, G1, E4 | — | — | — | NOT CHECKED | time. E6/E14: `forget_game` runs after the hold (`gate.rs:585,593`), but a later raise needs a write by a removed holder, which the guard refuses; game ids are never reused (inferred low risk) |

## Counterexamples

### C6 and C8: one long Message breaks the writer-call limit and the one-space rule
`leading_within` returns `past.max(1)` (`history_cut.rs:142`), so a Message larger than the limit goes alone into a call. Repro: `python build.py test-pattern "audit_c6" --test-target lib`. Real play: reachable (inferred). No input length cap exists in `src/`, so a long typed Player Input or an edited Message reaches the writer. The 13 recorded DBs hold no Swipe above 16 000 chars (longest 8435), so it has not happened yet (known). Effect: the writer call can pass `MEMORY_WRITER_CALL_TOKENS` (4 000) and the provider can reject it.

### D3: the output cleaner is not idempotent
The leading-marker regex (`sanitize.rs:18`) runs before the thought block is removed (`:19`), and removes only one marker. Repro: `python build.py test-pattern "audit_d3" --test-target lib`. Real play: reachable when a model emits Gemma-style markers (inferred). The DB sweep found no stored markers (known). *Narrowed after review:* the cleaner runs once (`llm_recorder.rs:123`), so non-idempotence alone has no effect. The real-play defect is D3b: a marker stays in the stored Narration after the one pass.

### D1 and D1b: the prompt can pass its limit
The overflow guard (`assembler.rs:288-302`) drops whole history Messages. It cannot shrink the Player Input, the system layers or the opening in `<StoryMemory>`, and no check of the total follows it. `response_tokens` then clamps to 1 token instead of raising `ContextOverflow`. Repro: `python build.py test-pattern "audit_d1" --test-target lib`. Real play: the Player Input case is reachable at any window size with a long enough input (inferred). The opening case needs a small window or a very long opening (inferred). Effect: a one-token narration or a provider error.

### G3: text from the story can close a prompt block
No layer escapes `<` in history, names, World text, memory entries or preset fields (`sections.rs:12` only filters `{{…}}`). Repro: `python build.py test-pattern "audit_g3" --test-target lib`. Real play: model-written tags such as `</br>` and `</Jezebel>` are already stored in `target/ui-investigator/debug/chronicler_3001.db` (known). A closing prompt tag has not been seen yet (known).

### B7 (new): a Character can be present twice
`known_ids_among` (`quantifier/utils/parser.rs:32-37`) filters but does not dedupe. `CharacterTransitions::from_diff` (`quantifier.rs:49-73`) pushes one `Entered` per list entry. Repro: `python build.py test-pattern "audit_b7" --test-target lib`. Real play: reachable from one malformed model answer (inferred). `assert_state_consistency` does not catch it.

### F7: two reads of the active pointer
`refuse_stale_game` (`request_layers.rs:46`) and `CurrentGame` (`current_game.rs:34`) each read the pointer. Repro: `cd ~/.local/share/chronicler-evidence/issues/40/ambition-audit/04-invariants/tla && java -cp <tla2tools.jar> tlc2.TLC -deadlock F7TwoReads`. Real play: a Game switch in a second tab between the layer and the handler (inferred, narrow window). Handlers that name a Message id are safe, because the gate checks the Message belongs to the Game (inferred). `action_handler`, `reset_handler` and the Autoplay start carry no such id, so a Player Input or a reset can land on the other Game (inferred). *Added after review:* `/action/check` (`action_check_handler` calls the same `dispatch_action` with the `CurrentGame` id, `actions.rs:50-93`) and `/status/reset-busy` (`reset_busy_handler` calls `game_writer.stop` on the `CurrentGame` id, `endpoints.rs:110-118`) are exposed too; both sit behind the same `refuse_stale_game` layer (`router.rs:62`) (known). `/reset` rebuilds the wrong Game, so it is the most harmful case (inferred).

## Where the scout was wrong
- **G3 mechanism**: `wrap_xml` is used only for preset fields (`prompt_preset.rs:174-202`). The history and other text reach the prompt through raw `format!` in `assembler.rs` and `sections.rs`. The exposure is real, but the cause is wider than `wrap_xml` (known).
- **B1**: "every Character present is in the current Room" is not a rule of the code. Characters carry no Room, and `assert_state_consistency` never checks it (known).
- **Diagnostics asserts are not compiled out in release**: `default = ["testing"]`, `testing = ["diagnostics"]`, and nothing in the repo builds with `--no-default-features` (known).
- **E9**: `delete_world` does check for Games (`storage/worlds.rs:351-362`) (known).
- **Kani** is installed and works (known). I did not use it: proptest was faster to wire, and the arithmetic rules either hold under search or broke at once. *(Overturned by phase 2b: Kani ran on the real crate and found the D2 counterexample this search missed.)*
- **Side finding**: `target/ui-investigator/debug/chronicler_3001.db` has `user_version` 35 with a `scene_entries` table and no `memory_entries`. Two branches used the same migration number (known).

## Recommendations (ranked)
1. **C6/C8**: decide the rule for a Message above the limit (split it, or refuse such long input), then make `writer_calls` keep the comment true. Keep the proptest as the gate.
2. **D1**: re-check the assembled total against `input_limit` and fail with `PromptTooLong`. Cap the Player Input length at the HTTP edge.
3. **G3**: escape `<` and `>` (or neutralise closing tags) in one function that every layer uses for authored and stored text.
4. **B7**: dedupe in the parser, or make `QuantifierResult.present` a set type, so the game rules never see a repeat.
5. **F7**: let the layer put the Game it checked into request extensions, and have `CurrentGame` read that. `F7OneRead.tla` shows the fix holds.
6. **D3**: loop the cleaner to a fixed point, or remove all markers in one regex.
7. Move the passing properties (C4, C5, C7, C1/C2, ~~D2~~ *(D2 overturned by phase 2b)*, D5) into the regular test files, so the comments they check stay true.

Note: `src/application/prompting/invariants_audit_tests.rs` is not on the unit-test allowlist, so `build.py guardrails` would reject it as placed (inferred). It is an audit file, not a merge candidate.

## Phase 2b: Kani proofs and remaining checks

### Counts over the 60 catalogue invariants (after phase 2b)

*Corrected after review (`review.md`).* Sum: 3 + 10 + 3 + 9 + 9 + 26 = 60.

- **PROVEN (bounded, Kani): 3** — S2 (for the domain methods only; the stored index rests on the two gate writers, `gate.rs:516-520` and `gate.rs:893-898`, and holds in data), C4, D5.
- **HOLDS UNDER SEARCH: 10** — B2, B3, C1, C2, C3, C5, C7, D4, E6, G4 (proptest or a stress loop).
- **HOLDS BY EXAMPLE: 3** — C9, E4, E14 (fixed example tests, not search).
- **COUNTEREXAMPLE: 9** — C6, C8, D1, **D2 (new: Kani overturned the phase-2 "holds")**, D3, **G1 (new)**, **G2 (new)**, G3, F7. B7 is broken too, but it is not in the catalogue.
- **HOLDS IN DATA: 9** — S1, S3, S5, S6, E9, E10, E11, E12, E13.
- **NOT CHECKED: 26**. The reasons:
  - B1: the catalogue statement is not a rule of the code, and the nearby rule "present ⊆ known Characters" (`game_rules.rs:256-269`) is asserted by no check.
  - S4: the mapper order test with shuffled rows was not written (time).
  - S7: only the C4 counterexample shows that story order is load-bearing. Id order itself was not checked (time).
  - S8: held by the type system (`SavedText` is consumed). Nothing to run.
  - B4, B5, B6: time.
  - C10: time.
  - D6, D7, D8: time.
  - E1: covered for one write kind only, through C9.
  - E2, E3: time.
  - E5: time. A static list check would do.
  - E7: time.
  - E8: enforced by `#[deny(clippy::wildcard_enum_match_arm)]`. Nothing to run.
  - F1, F2, F3, F5, F6, F8, F9: concurrency. Kani models atomics and thread-locals as sequential, so it cannot prove them. TLC models exist in the repo, but this track did not run them.
  - F4: the Kani harness on `Budget::parse` timed out twice (600 s, then 500 s; `kani/logs/timeout-f4-with-drop.log`, `kani_f4_budget_parse_bounds.log`). The `str::trim` and `parse::<u32>` code is too big for CBMC at 4 bytes of input.
  - G5: time.

### How Kani ran

Kani 0.68 ran on the real crate in the worktree, so no scratch copy was needed (known). The command is `CARGO_TARGET_DIR=<wt>/target-kani cargo kani --lib --exact --harness domain::model::kani_proofs::<name> -Z unstable-options --harness-timeout <N>s -Z stubbing`, run one harness at a time through `kani/run_kani.sh`. There is one log per harness in `kani/logs/`, and batch summaries in `batch1.txt` to `batch5.txt`. The harnesses are in `src/domain/model/kani_proofs.rs` (`kani.patch`). Each run checks every reachable assertion, overflow, out-of-bounds index and unwinding bound. A **proof is bounded**: it covers every input inside the stated bounds and nothing outside them.

Three limits were measured on this machine (known):
- **Memory:** CBMC stops at about 3.7 GB. Every harness that reads back the `Vec<HistoryBlock>` of `HistoryCut::of` ran out of memory, even at 3 Messages of at most 16 tokens: C5 (full), C5a, C7, and both B7 harnesses (`kani/logs/oom-*.log`). A scratch probe isolates the cause (`kani/logs/scratch-probe.txt`). The same cut with only `kept_from` read verifies in 39 s.
- **Drop glue:** dropping an `EngineError`, or a Message with Swipe states, timed out CBMC. Those harnesses call `mem::forget` on values that the property does not read.
- **`RandomState`:** Kani does not model the `getrandom` syscall. The harnesses that build a `HashMap` stub `RandomState::new` with fixed keys. The keys change only the hash order, which no property reads.

### Results

| Id | Statement | Method | Bounds | Verdict | Evidence |
|---|---|---|---|---|---|
| D2 | When the prompt fits `input_limit`, the clamped response keeps the call in the window | Kani, `kani_d2_response_keeps_call_in_window` | all 3 budget fields over the full u32 range; system and after tokens ≤ u32::MAX | **COUNTEREXAMPLE** | Kani FAILED in 183 s (`kani/logs/kani_d2_response_keeps_call_in_window.log`; the first, timed-out run of this harness is `kani/logs/timeout-d2-first-run.log`). Pinned by `test_audit2_d2_*`: window 4096, preset `max_tokens` 0, prompt 3840 → total 4097. Window 768, `max_tokens` 1024, prompt 512 → 769 (known, `checks2-run.log`). Cause: when the prompt fills the free room exactly, `.max(1)` at `token_budget.rs:85` still asks for 1 token. Phase-2 proptest missed it because it drew random fields from 0..70 000 and never hit an exact fill, and it tested a weaker restatement: the catalogue form of D2 fails at once (`kani_d2_full`). Reachability, narrowed after review: the HTTP preset form cannot set `max_tokens` (it writes `Default` parameters, `prompt_presets.rs:156`); only a preset seed file (`run.rs:230`, no preset schema) or a DB edit can. The prompt must also fill `input_limit` exactly. The 768-window case needs zero system tokens (`token_budget.rs:75`), so it is not reachable with a real system prompt (inferred) |
| D2-full | `input_limit + max_tokens ≤ window − margin`, as the catalogue states it | Kani | full u32 | COUNTEREXAMPLE (expected) | FAILED in 20 s. `.max(MIN_INPUT_BUDGET_TOKENS)` raises the limit above the free room (known) |
| D5 | The memory reserve leaves the history at least half its space, and never zero when the unreserved space is not zero | Kani, `kani_d5_reserve_leaves_history_half` | all budget fields over the full u32 range; system and fixed tokens ≤ u32::MAX | **PROVEN (bounded)** | SUCCESSFUL in 20 s (known). The negative harness `kani_d5_literal_history_never_zero` FAILS: "never zero" with no precondition is false when the free room is 0 |
| C4 | `first_uncovered` on rows in story order counts the covered front | Kani | ≤ 5 rows with id gaps 0..=2; the cover mark over the full u64 range. Run with the batch-1 constants N=5, T=64, unwind 7. The saved `kani_proofs.rs` (N=3, unwind 5) reproduces only the N=3 proof (review rerun: SUCCESSFUL, 59 s); the N=5 proof cannot be reproduced from the patch | **PROVEN (bounded)** | SUCCESSFUL in 124 s (`batch1.txt`). The negative harness with unsorted rows FAILS in 91 s, so story order (S7) is load-bearing (known) |
| S2 | The active Swipe index is inside the Swipes, after `ensure_valid_swipe_index` and after `set_active_swipe` | Kani | 0..=2 Swipes; stored and requested index over the full usize range | **PROVEN (bounded)** for the domain methods only. The stored index rests on the two gate writers (`gate.rs:516-520`, `gate.rs:893-898`), which are not in the proof, and holds in data | SUCCESSFUL in 24 s. At 0..=4 Swipes it timed out at 900 s (`timeout-s2-4swipes.log`). The negative harness FAILS: a Message with no Swipe keeps index 0, so S2 rests on S1 (known) |
| C6r, C8r | C6 and C8 when every Message fits the limit or the space | Kani | ≤ 3 Messages of 0..=16 tokens, no memory entry (`MemoryEntries::none()`, so the id gaps play no part) | PROVEN (bounded) | SUCCESSFUL in 122 s and 118 s. At 5 Messages × 64 tokens CBMC ran out of memory (`oom-n5-*.log`) (known) |
| C6, C8 | A writer call holds at most `call_limit` tokens; one cut writes at most one space | Kani | same | COUNTEREXAMPLE (confirms phase 2) | FAILED in 105 s and 186 s (known) |
| C5 | The blocks cover `0..kept_from`; the kept history fits the space | Kani for the second half; proptest (phase 2) for the first | ≤ 3 Messages of 0..=16 tokens, space 0..=64 | HOLDS UNDER SEARCH. The kept-history half is PROVEN (bounded) | `kani_c5b_the_kept_history_fits_the_space` SUCCESSFUL in 62 s. Every harness that reads the blocks ran out of memory (known) |
| C7, B7-deduped | — | Kani | ≤ 3 Messages; lists of ≤ 2 ids | not proven: out of memory | phase-2 proptest verdicts stand |
| — *(extra)* | The saved-games page is 1..=page_count, and page_count ≥ 1 | Kani | requested page and total over the full u64 range | PROVEN (bounded) | SUCCESSFUL in 175 s |
| G1 | Row → domain → row keeps every field | proptest through the in-memory SQLite storage, `prop_audit2_g1_*` | 150 cases each. 1-3 Messages of 1-3 Swipes, every Message type and kind, timestamps over years 1-9999 with nanoseconds, text with NUL, CR and quotes, random encounters and event records. `SceneState` default, no dynamic Rooms. Game: every field and every failure kind | **COUNTEREXAMPLE** | Every generated field round-trips (known, `checks2-run.log`). But a stored `active_swipe_index` of 3 on a one-Swipe Message reads back as 0 without a word (`test_audit2_g1_*` fails; `mappers/message.rs` drops the result of `ensure_valid_swipe_index`) (known). Reachability, narrowed after review: only a corrupt row reaches the repair. Both writers check the bound (`gate.rs:516-520`, `gate.rs:893-898`), and the SQL sweep found no such row. The finding is "the repair logs nothing", not a real-play reset |
| G4 | An RFC 3339 DateTime parses back to the same instant | same G1 proptest | same | HOLDS UNDER SEARCH | the timestamp is part of the compared Message (known) |
| G2 | Every authored JSON key reaches a struct field | `serde_json::from_value` on the real data files, each with one unknown key added; `validate_data.py` on a scratch copy | 2 files | **COUNTEREXAMPLE** | `world.json` + `opening_txt` and `bartender.json` + `persnality` both load without an error (`test_audit2_g2_*` fail). `validate_data.py` exits 0 for both (`g2/check_unknown_keys.out`). No `deny_unknown_fields` in `src/` (known) |
| C3 | The memory entries read oldest first with no overlap, and `covers_up_to` is the largest `to` | proptest over random story steps (new Message with a cut, new Swipe with a cut, switch, delete) on in-memory storage | 60 cases × 1-24 steps; each cut covers 0..=3 Messages in 1..=2 entries | HOLDS UNDER SEARCH | passes (known). C2 is asserted on the stored entries too |
| D4 | The `<StoryMemory>` block fits its space, or is the opening alone, and keeps as many newest entries as fit | proptest over `render_story_memory_layer` | 5 000 cases; opening of 0-300 chars; 0-7 entries of 0-200 chars; space 0..400 | HOLDS UNDER SEARCH | passes (known). An opening larger than the space is kept whole by design |
| C9 | The memory entries and their Swipe land in one transaction | existing test `tests/storage/story_storage.rs:1345` (injects a `TxWrite::InsertMemoryEntries` failure), plus reading `gate.rs` `write_swipe` | one injected failure | HOLDS BY EXAMPLE | storage level known. The Job path is inferred: `write_swipe` puts the Swipe, the entries and the dock in one `in_tx` unit |
| E4 | The Test layer wraps one Direct backend, never another Test layer | examples, `test_audit2_e4_*` | 2 | HOLDS BY EXAMPLE | a second failure joins the one Test layer. A second wrap trips the `debug_assert` (known). `BackendKind::Test { base: Box<Backend> }` makes nesting impossible by type (inferred) |
| E6 | A number never rises before its data | stress test: 300 committed units against a reader thread | 1 run | HOLDS UNDER SEARCH | the reader never saw story number > Message count (known). This is weak evidence: the raise follows the commit inside one call |
| E14 | A deleted Game keeps no numbers, and no later write raises them | example, `test_audit2_e14_*` | delete, then `stop` and `save_config` | HOLDS BY EXAMPLE | the numbers stay at zero (known) |

### New counterexamples
- **D2**: an exact fill of the free room gives a 1-token response, one token past the window. Fix: return `ContextOverflow` when the room is 0, instead of `.max(1)`. Repro: `python build.py test-pattern "audit2_d2" --test-target lib`.
- **G1**: an out-of-range active index is repaired on read, without a warning. Only a corrupt row reaches it. Fix: return an error, or log the repair.
- **G2**: a typo in an authored key is ignored at both gates. Fix: `#[serde(deny_unknown_fields)]` on the authored structs, and `additionalProperties: false` in the schemas.

Test run: `checks2-run.log` (copy of `logs/build_20261129_015008_1974612.log`): 13 tests, 8 pass, 5 fail. Every failure is a counterexample listed above. Test file: `src/adapters/driven/storage/invariants_audit2_tests.rs` (`checks2.patch`). Like the phase-2 audit files, it is not a merge candidate.
