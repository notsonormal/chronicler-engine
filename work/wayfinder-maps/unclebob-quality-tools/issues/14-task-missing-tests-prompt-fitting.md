# Task: write the missing tests for prompt fitting, the prompt cleaner and the game rule boundaries

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Write the missing tests that [asset 11](../assets/11-full-mutation-run.md) lists for these files (26 survivors classed missing-test): `application/prompting/assembler.rs` (10), `token_budget.rs` (6), `builders/sections.rs` (6), `domain/model/history_cut.rs` (1), `trigger.rs` (1), `utils/game_rules.rs` (2). Each row of the asset says what the test must check and whether it is an example or a property test.

## Context

Owner decision in [ticket 06](./06-grilling-mutation-testing-value.md), round 3 (2026-11-29): write all 92 missing tests, as task tickets grouped by area. This area goes first. Most rows want property tests (proptest is a dependency): the prompt fits the input limit and keeping one more older entry would not; the brace scan matches a simple reference scan; the history cut and the Trigger count hold at their exact boundaries.

## Done when

- Every missing-test row of these files has a test that kills its mutant, or a one-line reason in this ticket why the row was wrong.
- New tests follow `tests/STRATEGY.md`: no new test in a file on the legacy list of `tests/infrastructure/guardrails/unit_test_allowlist.rs`.
- Proof: the mutation command of [ticket 19](./19-task-build-mutation-command.md), run on these files, shows the rows caught. The tests can be written before ticket 19 lands (owner, 2026-11-29); the ticket resolves only after this proof.
- `python build.py --no-browser` passes.

## Update (2026-11-29)

[Ticket 21](./21-grilling-unit-test-rule.md) removed the one rule, so the tests of `token_budget.rs` and the prompt cleaner go into files beside those modules. [Ticket 22](./22-task-cut-test-strategy.md) creates those files first. After it lands, this branch is rebased, its new tests move to the new files, and its fix to `scripts/validate_seam_cases.py` is dropped, because ticket 22 deletes that script.

Ticket 22's report (2026-11-30): in `assembler_tests.rs`, `test_a_prompt_that_cannot_fit_the_window_fails` uses a window of 512 tokens, where any prompt fails, so its "user half too long" assertion does not test what it says. Ticket 22 left it as it was. Fix it here, or say why it holds.

## Work (2026-11-29, moved 2026-12-01)

Status stays claimed until the proof run with the mutation command of [ticket 19](./19-task-build-mutation-command.md) is read. The column "What kills it" names the assertion that each mutant fails. It comes from reading the code, not from a hand-run break. Line numbers are at `bc057a3c`. Ticket 22 changed none of the seven production files, so they are the same as at `5527e684`.

Each test sits beside the module whose decision it checks, at that module's interface (rule 2 of `tests/STRATEGY.md`), with no visibility widened:

- `A`: `src/application/prompting/assembler_tests.rs`. These tests cover what the assembler decides: the fixed parts it counts, and the overflow guard.
- `T`: `src/application/prompting/token_budget_tests.rs`. These tests call `TokenBudget` directly.
- `S`: `src/application/prompting/builders/sections_tests.rs`. These tests call `sanitize_for_prompt` and `render_present_relationships` directly.
- `M`: `src/application/prompting/builders/story_memory_tests.rs`. This test calls `render_story_memory_layer` directly.
- `H`: `src/domain/model/history_cut_tests.rs`.
- `R`: `src/domain/model/trigger_tests.rs`. This test calls `Encounters::check_condition`.
- `G`: `src/domain/model/utils/game_rules_tests.rs`.

| Asset row (mutant) | Test | What kills it |
|---|---|---|
| assembler.rs:309 `==`→`!=` in `cut_with_reserve` | dropped | The code changed: `reserve_tokens == 0` is now `match reserve` on `MemorySpace` (line 292), so no `==` is left to mutate. `prop_the_overflow_guard_drops_the_fewest_messages_that_fit` covers the behaviour: the guard keeps room for the opening only when a block renders. |
| assembler.rs:315 `+`→`-` (now 295, the opening chars plus the separator) | A `prop_the_overflow_guard_drops_the_fewest_messages_that_fit` | The guard then allows 4 more chars. When the newest dropped Message falls in that window, `measured <= allowed` fails. A temporary probe found 249 of 256 cases where the guard acts, and 38 of them in the window. |
| assembler.rs:315 `+`→`*` (now 295) | A, same property | The guard keeps room for about twice the opening and drops more Messages, so `allowed < measured + newest_dropped` fails. |
| assembler.rs:346 `*`→`+` (now 333, the rounding chars) | A, same property | `(parts-1) + 4` counts about 3 fewer chars per part, over hundreds of parts. The guard keeps too many Messages, so `measured <= allowed` fails. |
| assembler.rs:346 `*`→`/` (now 333) | A, same property | `(parts-1) / 4` gives almost no rounding, so `measured <= allowed` fails. |
| assembler.rs:379 `+`→`-` (now 365, the term for the blocks after the history in `fixed_tokens`) | A `prop_the_history_space_counts_the_fixed_parts_with_their_tags_and_overhead` | The space moves by twice the cost of those blocks, or the `usize` subtraction panics. The exact `prop_assert_eq!` against `budget.history_space(system, fixed)` fails. |
| assembler.rs:380 `+`→`-` (now 366, the tags term) | A, same property | The space moves by 38 tokens, twice the 19 tokens of the tags, so the exact `prop_assert_eq!` fails. |
| assembler.rs:380 `*`→`+` (now 367) | A, same property | `2 + 4 = 6` replaces `2 * 4 = 8`, so the space is 2 tokens larger and the exact `prop_assert_eq!` fails. |
| assembler.rs:380 `*`→`/` (now 367) | A, same property | `2 / 4 = 0`, so the space is 8 tokens larger and the exact `prop_assert_eq!` fails. |
| assembler.rs:653 `+`→`-` in `layer_tokens` (moved to `builders/story_memory.rs:100`, same meaning) | M `test_an_entry_shows_while_its_block_costs_at_most_the_space` | A block one char over its space costs `space` under the mutant, not `space + 1`, so it keeps its entry and `!over_space.contains("<MemoryEntries>")` fails. |
| token_budget.rs:23 `history_reserve_tokens` → 0 | T `test_a_large_window_reserves_1024_tokens_for_the_input_and_the_guide`, `test_a_small_window_reserves_an_eighth_of_itself` | The space grows by 1024 (or 512), so both `assert_eq!` checks against the literal sums fail. |
| token_budget.rs:23 → 1 | T, same two tests | The space grows by 1023 (or 511), so both `assert_eq!` checks fail. |
| token_budget.rs:23 `/`→`%` | T `test_a_small_window_reserves_an_eighth_of_itself` | `4096 % 8 = 0`, not 512, so the `assert_eq!` fails. |
| token_budget.rs:75 `>`→`>=` | T `test_a_system_part_at_the_limit_fits` | A system part of exactly 4096 − 256 − 512 = 3328 tokens fails under the mutant, and the `.expect("a system part at the limit fits")` panics. |
| token_budget.rs:78 `+`→`*` | T `test_a_system_part_over_the_limit_fails_naming_the_limit` | `max` becomes `4096.saturating_sub(256 * 512) = 0`, so `matches!(… max == LARGEST_SYSTEM_TOKENS)` fails. |
| token_budget.rs:84 `+`→`-` | T `test_a_short_prompt_in_a_small_window_leaves_the_minimum_input_budget` | At window 4096 with `max_tokens` 4000, the third clamp loosens, or `100 - 512` panics. The second clamp then binds at 3690 instead of 3228, so the `assert_eq!` fails. |
| sections.rs:15 `<`→`<=` (now 17) | S `prop_the_players_braces_filter_as_a_plain_search_does` | The drawn input `a{` reads `chars[i + 1]` past the end. The panic fails the property. |
| sections.rs:15 `+`→`*` (now 17) | S, same property | `i * 1 < len` always holds, so the same `a{` panics. |
| sections.rs:34 `<`→`<=` (now 36) | S, same property | The drawn input `{{a}` reads `chars[k + 1]` past the end and panics. |
| sections.rs:34 `+`→`*` (now 36) | S, same property | `k * 1 < len` always holds, so the same `{{a}` panics. |
| sections.rs:35 `+`→`*` (now 37) | S, same property | A single `}` closes the block: `{{a}b}}` gives `[FILTERED]b}}`, not `[FILTERED]`, so the `prop_assert_eq!` against the plain search fails. |
| sections.rs:145 `==`→`!=` (now 147) | S `test_a_relationship_line_names_the_partner_it_points_to` | Under the mutant, the first Character whose id differs from `p2` is `Self`, so the exact `assert_eq!` on `→ Partner: allies` fails. |
| history_cut.rs:40 `>`→`>=` (now 41) | H `prop_each_cut_keeps_the_most_messages_within_three_quarters_of_the_space` | With token sizes 1–5 and spaces 4–40, a cut often lands exactly on three quarters. The mutant then drops one Message more, so `three_quarters < kept + newest_dropped` fails. |
| trigger.rs:98 `<`→`<=` | R `prop_a_condition_compares_times_met_with_its_threshold` | `times_met` is drawn from `0..=threshold + 1`. With `Lt` and `times_met == threshold`, the condition holds under the mutant, so the `prop_assert_eq!` fails. |
| game_rules.rs:246 `assert_room_exists` → `Ok(())` (now 247) | G `test_a_state_in_a_room_the_map_lost_fails_the_check` | A state in a room the map does not have, with no destination, returns `Ok` under the mutant, so `matches!(Err(Internal …))` fails. |
| game_rules.rs:260 `assert_character_consistency` → `Ok(())` (now 258) | G `test_a_state_with_a_character_the_world_lost_fails_the_check` | A previous state that names a Character the World does not have returns `Ok` under the mutant, so `matches!(Err(Internal …))` fails. |

Counts: 25 rows are covered and 1 row is dropped. 13 tests are new:

- 5 property tests: 2 in A, and 1 each in S, H and R.
- 8 example tests: 5 in T, 1 in S, 1 in M and 2 in G.

**The weak test.** `test_a_prompt_that_cannot_fit_the_window_fails` used a window of 512 tokens. In that window the system check fails for every prompt, because 256 + 512 > 512. So its second assertion, that a user half which is too long fails, passed whatever the user half held. That assertion cannot be made to bite. A probe with a 4096-token window and a room description of 40,000 chars returned `Ok` with a prompt of 10,230 tokens against an input limit of 3,584, and asked for a response of 1 token. The assembler never fails on a long user half. `response_tokens` checks only the system part and clamps the response to at least 1 token. The test is now `test_a_system_part_that_cannot_fit_the_window_fails`: a 4096-token window, which fits the normal prompt, and a role of 16,000 chars, about 4,000 tokens, over the 3,328-token limit. It asserts `Err(ContextOverflow)`. The user-half assertion is removed, not kept as a false claim. Decided 2026-12-01: the engine keeps sending such a prompt and the provider refuses it. It needs fixed text larger than the whole input limit, which only a small window meets, so no check or trim is added.

Defects in production code: none fixed. `sanitize_for_prompt` and `scan_filtered_block` guard their reads (`i + 1 < len`, `k + 1 < len`), so the lone-`{` panic exists only under the mutants. Two findings needed a design choice:

- The oversized user half above, decided as it is.
- Open: the overflow guard measures the prompt once, before it drops anything. So the rounding of the Messages it drops stays counted, and it can drop one Message more than a fresh measure would need. The property pins this measure as it is.

## Proof (2026-12-02)

Run `20261201-223654-all` tested every mutant of the seven production files at commit `0bf5e0cb`: 319 tested, 289 caught, 28 unviable, 0 timeouts, 2 missed. Every row above was caught. Neither survivor is a row:

- `assembler.rs:300` `>` → `>=` in `LayerRenderer::cut_with_reserve`: equivalent. The `if excess_chars > 0` only skipped a call of `HistoryCut::drop_to_free`, which drops nothing and records no block when the excess is 0. The `if` is deleted, so the guard always calls it.
- `game_rules.rs:116` `!=` → `==` in `movement`: asset 11 classes it as dead code (inferred). It stays, because no row of this ticket names it.

Run `20261202-015904-changed` tested the changed `cut_with_reserve` after the `if` was deleted: 9 tested, 8 caught, 1 unviable, 0 missed.
