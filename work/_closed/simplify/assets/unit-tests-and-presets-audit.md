# Audit: unit tests and the Prompt Preset / Mode registry

Research output of [ticket 15](../issues/15-research-audit-unit-tests-and-prompt-preset-registry.md).
Every number below was measured on the current tree on 2026-12-13 with `wc -l`, `grep -cE '#\[(tokio::)?test'` and a Python walk of `src/`.
None was copied from an earlier audit. Timings come from the existing build logs named in each row.
This ticket changes no code or test.

## Executive headline

**Mostly healthy, with a few pockets of fat. This is not a structural problem.**

- `src/` holds **71 `*_tests.rs` files, 11,158 lines, 418 `#[test]` functions**. Beside them, `tests/http/` holds 60 files, 28,987 lines and 579 tests.
- Each of the 418 tests was read and classified against `tests/STRATEGY.md`. About 172 are exception-function edges (a), about 145 catch a mutant that no spec test catches (b), about 67 pin a mutant-proof fact (c), and **33 are redundant with a named `tests/http/` test (d)**. The (d) count was recounted row by row. The a/b/c split of the domain layer is off by one or two in the reviewer's tally, so those three numbers are approximate (see [the totals table](#a3-classification-totals)).
- **Realistic deletion savings: 33 tests and about 465 lines**, 4.2 % of the unit-test lines. About 90 more lines of orphaned helpers go with them. A second pass on duplicated fixtures and table-izable single cases could save about 600 to 900 more lines, but that is a refactor of test code, not a deletion.
- **Compile and run time savings are negligible.** The whole unit binary (`lib`) runs 418 tests in **17.7 s wall** (`logs/build_20261213_135437_3241053.log`). Four tests take 14.6 s of the 52.9 s CPU total: two `assembler_tests` proptests and the two `harper_text_checker_tests`. All four are class (a) or (b) and should stay. None of the (d) tests is slow.
- The **Prompt Preset / Mode registry stack is a sound data model with spread-out code.** Its rule "a Mode-tagged preset must allow the Mode" is written in **5 places** (4 Rust, 1 JS). The Options slot is the right model, but the API passes a dummy `NarratorMode::Novel` for Options in 2 places. The clean cuts are small, about 40 to 60 lines of production code. The one larger simplification, a two-field struct in place of `ModePresetRegistry(Vec<…>)`, needs a stored-format migration, so it is a real trade-off.

## Part A: Unit-test audit

### A.1 Measured totals

| Scope | Files | Lines | `#[test]` fns |
|---|---:|---:|---:|
| `src/**/*_tests.rs`, all | **71** | **11,158** | **418** |
| `src/domain/` | 23 | 3,179 | 156 |
| `src/application/` | 21 | 5,169 | 170 |
| `src/adapters/` | 22 | 1,917 | 69 |
| `src/bootstrap/` | 3 | 728 | 19 |
| `src/utils/` | 1 | 55 | 2 |
| `src/error_tests.rs` (crate root) | 1 | 110 | 2 |
| `src/test_support/` (helpers, no tests) | 10 | 2,032 | 0 |
| `tests/http/`, all (incl. `support/`, `requires_migration/`) | 60 | 28,987 | 579 |
| of which `tests/http/requires_migration/` | 10 | 1,966 | 66 |
| `tests/storage/` | 6 | 922 | 18 |
| `tests/bootstrap/` | 2 | 143 | 5 |
| `tests/browser/` (reference) | 37 | 17,478 | 49 |

**Inline `#[cfg(test)]` outside `*_tests.rs`:** 72 attributes. They are all `#[cfg(test)] mod x_tests;` declarations, except one: `src/adapters/driving/http/bootstrap/server.rs:20` holds a `#[cfg(test)] impl Default for ServerConfig`, which has no test function. No test body lives inline.

**Timing** (known, from logs):

| Run | Tests | Wall | Source |
|---|---:|---:|---|
| Unit binary `lib` (`test-pattern`) | 418 | 17.7 s (52.9 s summed per test) | `logs/build_20261213_135437_3241053.log` |
| Integration (every binary but browser/architecture/guardrails) | 1,020 | 22.1 s | `logs/build_20261213_132045_3122007.log` |
| Guardrails + architecture | 259 | 4.5 s | same log |

The slowest unit tests are `prop_the_overflow_guard_drops_the_fewest_messages_that_fit_the_input_limit` (6.7 s), `prop_the_overflow_guard_fits_the_input_limit_for_messages_of_mixed_lengths` (2.8 s), `ignored_words_take_effect_without_rebuilding_the_checker` (2.7 s), `test_a_full_list_fits_beside_a_player_input_of_any_length` (2.3 s) and `a_possessive_of_an_ignored_name_is_not_flagged` (2.2 s). All are class (a) or (b).

### A.2 The 15 largest unit-test files

| # | File | Lines | Tests | Subject | Dominant class |
|---:|---|---:|---:|---|---|
| 1 | `src/application/prompting/assembler_tests.rs` | 1,216 | 31 | `reserve_cut` + `assemble`: history cut, overflow guard, StoryMemory split, Rewrite block | a 15 / b 15 / d 1 |
| 2 | `src/domain/model/utils/game_rules_tests.rs` | 997 | 37 | `game_rules::apply` and `check_condition` | a 37 |
| 3 | `src/application/agents/memory/agent_tests.rs` | 626 | 24 | `StoryMemoryWriter::run`, `MemoryEntriesAnswer::read` | a 16 / b 7 / d 1 |
| 4 | `src/application/agents/quantifier/agent_tests.rs` | 443 | 15 | `QuantifierAgent::run`, prompt, recorder row | a 8 / b 7 |
| 5 | `src/application/agents/quantifier/utils/orchestration_tests.rs` | 422 | 8 | retry, confidence, recorder hop (hand-written fakes) | a 6 / b 1 / d 1 |
| 6 | `src/application/agents/options/agent_tests.rs` | 408 | 13 | `OptionsGeneratorAgent::run`, prompt, call settings | a 3 / b 10 |
| 7 | `src/domain/model/history_cut_tests.rs` | 404 | 30 | `HistoryCut::of`, `drop_until_fits`, `LeavingMessages::writer_calls` | a 19 / b 2 / d 9 |
| 8 | `src/bootstrap/run_tests.rs` | 385 | 9 | `resolve_boot_game`, `ensure_presets` | b 7 / c 2 |
| 9 | `src/domain/model/settings_tests.rs` | 378 | 19 | settings wire shape, registry serde, provider defaults | c 15 / b 1 / d 3 |
| 10 | `src/application/narration/narrator_tests.rs` | 359 | 4 | Narrator user message, Continue fallback, clamp, samplers | b 4 |
| 11 | `src/adapters/driven/llm/providers/chat_completions_tests.rs` | 356 | 11 | real backend against a local mock | b 10 / a 1 |
| 12 | `src/application/agents/quantifier/utils/parser_tests.rs` | 295 | 22 | `read_room_report` | a 22 |
| 13 | `src/domain/model/generation_tests.rs` | 292 | 8 | `JobPlan::for_request`, `GenerationOrder::write` | b 3 / d 5 |
| 14 | `src/bootstrap/load_tests.rs` | 285 | 9 | `seed_game_data`, `seed_settings` | b 6 / c 3 |
| 15 | `src/adapters/driven/storage/rewrite_tests.rs` | 237 | 6 | rewrite chat rows | b 4 / d 2 |

These 15 files hold 7,003 of the 11,158 lines (63 %) and 247 of the 418 tests.

### A.3 Classification totals

Classes from `tests/STRATEGY.md` "Where a test goes" and "Unit-test exceptions":
**a** is an edge input of a named exception function. **b** is a mutant, an internal invariant or an error branch that no `tests/http/` or `tests/storage/` test catches today. **c** is a mutant-proof fact: serde wire format, stored format, schema, static table or data file. **d** is redundant: a named `tests/http/` test asserts the same observable behaviour.

| Layer | Tests | a | b | c | d | d lines |
|---|---:|---:|---:|---:|---:|---:|
| `application` | 170 | 101 | 63 | 1 | 5 | 106 |
| `domain` + `error_tests.rs` + `utils` | 160 | 58 | about 23 (+3 mixed d/b, kept) | about 52 | 26 | 295 |
| `adapters` + `bootstrap` | 88 | 13 | 59 | 14 | 2 | 64 |
| **All** | **418** | **172** | **about 145 (+3 mixed)** | **about 67** | **33** | **465** |

How the classes were judged (inferred, stated so the owner can re-judge):

- The parser carve-out was applied literally. An agent test that goes through `parse_options`, `read_options`, `read_room_report` or `MemoryEntriesAnswer::read` and would catch a parser mutant is (a), even when a `tests/http/` test also covers it.
- (d) was given only after the covering `tests/http/` test body was read, not only its name.
- Nothing ran `python build.py mutants start`. "No spec test catches this mutant" is inferred from reading the `tests/http/` bodies, not taken from a mutation report.
- About 20 (b) tests are **weak b**: a `tests/http/` test could reach them through `ScriptedModel::calls()`, but no fixture varies the input today. Examples are `sections_tests::test_a_character_with_a_summary_renders_that_summary`, both `view_query_tests`, both `story_memory_tests`, and `quantifier/agent_tests::test_an_empty_report_replaces_the_scenes_characters`. They are kept, because moving them up a tier would add `tests/http/` lines, not remove them.

#### Per-group verdicts

| Group | Files | Verdict |
|---|---|---|
| Exception-function suites | `game_rules_tests`, `history_cut_tests` (cut half), `quantifier/utils/parser_tests`, `options/utils/parser_tests`, `token_budget_tests`, `sanitize_tests`, `sections_tests` (sanitize half), `view_models_tests`, `response_tests` | (a). Keep. `game_rules_tests` has internal duplication (see A.4). |
| Agent suites | `memory/agent_tests`, `options/agent_tests`, `quantifier/agent_tests`, `orchestration_tests`, `*/prompt_tests`, `narrator_tests` | (a) through the parser carve-out, or (b): prompt wording, call settings and recorder rows that no `tests/http/` test reads. Keep, except 2 (d) tests. |
| Assembler | `assembler_tests` | (a) for the cut and the guard, (b) for layer rendering. 1 (d). The Rewrite-block test is half (d) against SCENARIO 47.2. |
| Provider and transport | `chat_completions_tests`, `request_tests`, `harper_*` | (b). Every spec tier fakes the LLM port, so nothing else reaches this code. Keep. |
| Storage and migrations | `plumbing_tests`, `db_tests`, `characters_tests`, `rewrite_tests`, `storage/settings_tests`, `core_tests` | (b) or (c). `tests/storage/` has no settings, characters or migration test. Two `rewrite_tests` are (d). |
| Serde and data-file facts | `character_tests`, `scenario_tests`, `world_tests`, `map_tests`, `trigger_tests` (serde half), `settings_tests`, `template_tests`, `error_tests`, `agent_tests` (domain), `llm_backend_tests` | (c). Keep the facts, but about 11 serde tests are trivial or mirror pairs (see A.4). |
| Bootstrap | `run_tests`, `load_tests`, `wiring_tests` | (b) or (c). `tests/bootstrap/run_branches.rs` never asserts their results. Keep. |
| Domain plans | `generation_tests`, `rewrite_tests` (domain), `history_cut_tests` (writer half), `prompt_preset_tests` (type names) | **Most of the (d) tests sit here.** `tests/http/rewrite/*` and `tests/http/story_memory/` read the same observables. |

#### The 33 class-(d) tests, with the covering test

| Unit test | Lines | Covered by (`tests/http/…`, SCENARIO) |
|---|---:|---|
| `application/settings_service_tests.rs::test_update_connection_keeps_own_name` | 16 | `settings.rs::test_connection_edit_keeps_its_own_name` (20.11) |
| `application/prompt_preset_service_tests.rs::test_next_copy_name_skips_taken_names` | 18 | `prompt_presets.rs::test_duplicate_same_preset_twice_yields_distinct_copies` (21.33) |
| `application/agents/quantifier/utils/orchestration_tests.rs::test_quantifier_routes_through_recorder_for_llm_message` | 43 | `actions.rs::test_quantifier_unparseable_answer_completes_action_and_keeps_characters_http` (2.5): `llm_call_count("quantifier") == 2` |
| `application/prompting/assembler_tests.rs::test_a_system_part_that_cannot_fit_the_window_fails` | 18 | `failure_display.rs::test_context_overflow_clamps_with_the_prompt_too_long_line` (38.12). The exact `{requested, max}` stays pinned by `token_budget_tests` (a). |
| `application/agents/memory/agent_tests.rs::test_the_first_cut_has_no_previous_entry` | 11 | `races.rs::test_a_stop_at_each_model_call_keeps_the_records_of_that_step`, helper at `races.rs:1541`: `<PreviousEntry>\n(none` |
| `domain/model/generation_parameters_tests.rs::call_settings_carry_the_parameters_with_the_resolved_ceiling_and_game` | 19 | `prompt_presets.rs::test_preset_parameters_and_connection_ceilings_set_the_calls_http` (21.44) |
| `domain/model/generation_tests.rs::a_request_plans_a_draft_job_that_starts_as_a_retry_of_the_last_message` | 17 | `rewrite/writing.rs::test_the_draft_prompt_shows_the_story_as_a_retry_and_ends_with_the_closing_block` (47.2) |
| `domain/model/generation_tests.rs::another_draft_of_the_last_request_saves_no_request` | 9 | `rewrite/writing.rs::test_another_draft_from_the_same_point_leaves_the_drafts_of_the_last_request_out` (47.4) |
| `domain/model/generation_tests.rs::a_message_that_is_not_the_last_one_refuses_before_the_chat_checks` | 29 | `rewrite/refusals.rs::test_a_request_on_a_message_that_is_not_the_last_one_is_refused_on_each_route` (47.31) |
| `domain/model/generation_tests.rs::a_use_plans_a_retry_whose_text_is_the_draft` | 32 | `rewrite/using.rs` 47.10 and 47.11 |
| `domain/model/generation_tests.rs::the_first_step_of_a_draft_job_writes_the_draft_and_a_use_starts_at_the_quantifier` | 18 | status labels in `rewrite/failures.rs` (47.42), `rewrite/panel.rs` (47.63), `rewrite/using.rs` (47.10) |
| `domain/model/history_cut_tests.rs`: 9 `writer_calls` tests (`…takes_the_oldest_dropped_messages_that_fit_one_space`, `…fill_one_space_exactly`, `…end_at_the_kept_history`, `…entries_cover_make_no_call`, `messages_that_fit_one_call_are_one_call`, `…split_into_calls_that_each_fit_it`, `…no_gap_and_no_overlap`, `…split_only_the_uncovered_messages`, `a_cut_that_drops_nothing_makes_no_call`) | 77 | `story_memory/mod.rs` 46.3, 46.4, 46.13 and 46.14. `writer_calls` is not an exception function. |
| `domain/model/llm_message_tests.rs::test_an_old_row_falls_back_to_its_two_columns` | 9 | `llm_messages.rs::test_llm_message_record_answers_the_full_record_as_a_dialog_http` (33.4) |
| `domain/model/prompt_preset_tests.rs`: 6 `PresetType` `as_str`/`TryFrom` tests | 30 | `prompt_presets.rs` 21.9, 21.10, 21.11, 21.28, 21.42, 21.43 |
| `domain/model/rewrite_tests.rs::so_far_shows_each_earlier_request_with_its_shown_draft_then_the_last_request_alone` | 13 | `rewrite/writing.rs` 47.3 and 47.5 |
| `domain/model/settings_tests.rs`: `narrator_mode_as_str_round_trips`, `narrative_perspective_as_str_round_trips`, `narrative_tense_as_str_round_trips` | 42 | `games_settings.rs` 20.66 and 20.68, `games_fragment.rs` 20.69, `worlds.rs` 25.1 and 25.2 |
| `adapters/driven/storage/rewrite_tests.rs::a_new_draft_answers_the_last_request_and_becomes_its_shown_draft` | 34 | `rewrite/story.rs::test_the_chat_is_stored_so_a_new_server_shows_it_again` (47.50) |
| `adapters/driven/storage/rewrite_tests.rs::a_deleted_message_takes_its_chat_with_it` | 30 | `rewrite/story.rs` 47.51 |
| **Total** | **465** (33 tests) | |

Two calls are looser than the rest (judgement). `test_the_first_cut_has_no_previous_entry` is covered only by a `contains("<PreviousEntry>\n(none")` in a helper. `test_a_system_part_that_cannot_fit_the_window_fails` is covered by an HTTP test whose trigger is the connection window, not an oversized system part. Read strictly, both become (b), and the total drops to 31 tests and 436 lines.

### A.4 Bloat patterns inside the unit tests

**Copy-pasted fixture builders** (measured helper lines):

| Duplicate | Copies | Lines | Shared home |
|---|---|---:|---|
| `Fixture` (world, map, persona, characters, history) + `new()` + `context()` | `assembler_tests.rs:72-160`, `narrator_tests.rs:47-133` | 89 + 87 | a `PromptScene` builder in `src/test_support/fixtures.rs` |
| `WRITING_STYLE`, `OUTPUT_FORMAT`, `preset()` (byte-identical) | `assembler_tests.rs:29-45`, `narrator_tests.rs:29-45` | 17 + 17 | `TestPromptPreset` |
| `Scene`/`Turn` (`HookInput`, `WorldView`) | `options/agent_tests.rs:26-79`, `quantifier/agent_tests.rs:27-91` | 54 + 65 | one `HookScene` builder |
| `QuantifierPromptContext` literal | 5 copies in `orchestration_tests.rs`, 2 in `quantifier/prompt_tests.rs` | about 75 | `src/test_support/quantifier.rs` |
| Hand-written `LlmProvider` fakes | `orchestration_tests.rs` (4 fakes), `llm_recorder_tests.rs`, `connection_test_service_tests.rs` | about 110 | `MockBackend` / `ScriptedModel`. The same file already uses `MockBackend` in its first 2 tests. |
| `character_card(…)` | `assembler_tests.rs:47-70`, `sections_tests.rs:9-26` | 24 + 18 | `TestCharacter` |
| `numbered_scenes` / `memory_entry` / `entries_covering` / `covering_up_to` | `assembler_tests.rs`, `story_memory_tests.rs`, `memory_entry_tests.rs`, `history_cut_tests.rs` | about 85 | a `MemoryEntries` builder (none exists) |
| `make_character`, `make_trigger`, `make_trigger_with_room`, `swipe_with` | `game_rules_tests.rs:50-159` | 54 | `TestCharacter::with_times_met_trigger`, `with_room_scoped_trigger`, `TestSwipeState::in_room` |
| The six-key `carla` character JSON | 6 copies in `character_tests.rs` | about 55 | one `const` |
| `seed_library` (5 presets by hand) | `catalogue_tests.rs:107-156` | 50 | `test_support/context.rs::seed_default_preset` |
| App-state builders | `http/settings/handlers/settings_tests.rs:16-38`, `http/prompt_presets/handlers/prompt_presets_tests.rs:9-27` | 23 + 19 | `TestAppBuilder` |
| Temp data-dir writers | `load_tests.rs:170-249`, `utils/cli_tests.rs:3-48` | 58 + 46 | one `TempDataDir`. `cli_tests` also leaks a directory on panic. |

Together this is **about 1,000 lines**. A consolidation would remove about 600 of them (judgement: one copy of each stays, in `src/test_support/`).

**Trivial tests** (they assert a literal that one serde attribute or the compiler fixes, or they cannot fail as their name says):

- `agents/runner_tests.rs::test_runner_from_configs_keeps_one_agent_per_hook` asserts only `!is_empty()`. A runner that kept both configs passes, so the test does not test its name.
- `http/utils/handler_helpers_tests.rs::test_opt_string_non_empty_returns_some` tests only the branch that can hardly break. No tier tests the `is_empty() → None` branch.
- `http/history/handlers/history_tests.rs::test_edit_history_form_with_newlines` is tautological. The two `actions_tests.rs` serde tests decode JSON, while the route parses urlencoded.
- `storage/core_tests.rs`, 2 tests, test the failure-injection handle, which is test support.
- `storage/settings_tests.rs::…_sqlite` is byte-for-byte its neighbour with another constructor.
- `game_rules_tests.rs::prop_a_character_that_enters_or_leaves_keeps_the_state_consistent` asserts nothing beyond `expect`.
- Three passthrough "call settings reach the model call" tests: options, quantifier and memory `agent_tests`.
- Serde-default triplets in `settings_tests.rs` (`reasoning_effort` ×3), `scenario_tests.rs` and `world_tests.rs`.

**Sibling duplication** (the same assertion in 2 or more places):

- `game_rules_tests.rs`: the mutation-order invariant is asserted 3 times (`game_rules_times_met_before_encounters`, `test_state_mutation_order`, `prop_the_step_preserves_the_mutation_order`). About 10 of the 18 `trigger_case(…)` single cases are instances of a proptest in the same file. **One table test plus the existing proptests would keep the coverage in about 250 fewer lines.**
- Options and quantifier `agent_tests`: `…card_list(s)_render_in_character_id_order`, `test_a_cards_text_renders_its_placeholders` and `test_the_settings_preset_reaches_the_prompt` are the same 3 tests twice.
- The quantifier low-confidence retry and fallback are asserted at 3 levels: `parser_tests`, `orchestration_tests` and `agent_tests`.
- `scenario_tests.rs::test_starting_scenario_serde` and `world_tests.rs::test_starting_scenario_serde_roundtrip` assert the same thing.
- "An edited settings row survives a seed" is tested 3 times: `storage/settings_tests.rs` ×2 and `bootstrap/load_tests.rs`.
- `request_tests.rs` (body keys) and `chat_completions_tests.rs::chat_completions_complete_sends_the_call_settings` check the same keys one layer apart.
- `view_models_tests.rs` and `templates_tests.rs` both assert `<q>` from `markdown_to_html`.

### A.5 Structural observations

- `domain/model/settings_tests.rs` is 15 of 19 class (c): a stored-format suite in the domain module. The reason is that `tests/storage/` has **no settings test** (measured: 6 files, none on the `settings` row). The honest fix is a `tests/storage/settings_row.rs`, not more unit tests. It would hold the registry JSON list, the legacy shapes and `skip_serializing_if`. This adds lines rather than saving them.
- `prompt_preset_tests.rs`'s three `validate` tests and `prompt_preset_service_tests.rs::test_save_preset_refuses_an_engine_key…` are (b) only because `PresetForm` has no `parameters` or `option_count` field. Seed files reach `validate` (`bootstrap/run.rs`), so the branches are live, not dead.

## Part B: Prompt Preset and Mode registry audit

### B.1 Measured lines per layer

Production code (whole files, unless a range is named):

| Layer | File | Lines |
|---|---|---:|
| Domain | `src/domain/model/prompt_preset.rs` (`PresetType`, `PromptPreset`, `validate`, `allows*`, `assemble_text`) | 210 |
| Domain | `src/domain/model/settings.rs` lines 158-231 (`ModePresetBundle`, `ModePresetRegistry`) + 579-600 (`active_preset_id`, `set_active_preset`) | 96 of 689 |
| Domain | `src/domain/model/game.rs` lines 57-107 (`PresetSelection`) + 146-180 (`GameSettingsDefaults`) | 86 of 180 |
| Domain | `src/domain/model/utils/settings_defaults.rs` | 63 |
| Application | `src/application/prompt_preset_service.rs` | 158 |
| Application | `src/application/games/catalogue.rs` `check_presets` (lines 206-232) | 27 of 315 |
| HTTP | `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs` | 299 |
| HTTP | `src/adapters/driving/http/prompt_presets/templates/` (`mod.rs` + `prompt_presets.rs`) | 155 |
| HTTP | `src/adapters/driving/http/builders/presets.rs` | 231 |
| HTTP | `src/adapters/driving/http/games/forms.rs` (`GameSettingsFields`, `ModeDefaultFields`) | 109 |
| HTTP | `src/adapters/driving/http/games/templates/game_settings.rs` (`PresetOptionView` and the dialog) | 361 |
| Storage | `src/adapters/driven/storage/presets.rs` + `models/prompt_preset.rs` | 179 + 72 |
| Storage | `src/adapters/driven/storage/settings.rs` + `models/settings.rs` (registry column) | 125 + 66 |
| Storage | `src/adapters/driven/storage/models/game.rs` (4 preset columns ↔ `PresetSelection`) | 162 |
| Bootstrap | `src/bootstrap/run.rs` lines 152-283 (`ensure_presets`, `seed_field`, `process_preset_file`) | 132 of 283 |
| JS | `assets/dashboard-game-settings.js` (mode switch, preset hiding, World defaults) | 96 |
| Data | `data/prompt_presets/{system,quantifier,impersonate,options}/*.json` | 6 files |

Tests and spec:

| Kind | File | Lines | Tests |
|---|---|---:|---:|
| Spec test | `tests/http/prompt_presets.rs` | 1,922 | 48 |
| Spec test | `tests/http/games_settings.rs` | 329 | 7 |
| Browser | `tests/browser/stub/prompt_presets.rs` | 240 | 1 |
| Unit | `prompt_preset_tests.rs`, `prompt_preset_service_tests.rs`, `prompt_presets_tests.rs`, `presets_tests.rs` | 148 + 57 + 58 + 40 | 13 + 2 + 1 + 1 |
| Unit | `settings_tests.rs` (registry part: 4 of 19 tests) | 378 | 19 |
| Spec | `docs/specs/prompt_presets.md` | 584 | — |

**Total of the stack:** about 2,900 lines of production code (whole files) or about 2,000 lines (preset-only slices), about 2,600 lines of tests, and 584 lines of spec. The ticket's "~4,700" figure is in that range, but most of it is CRUD, forms and specs that any preset library needs. The registry itself (`ModePresetBundle`, `ModePresetRegistry`, `PresetSelection`, `GameSettingsDefaults`, `settings_defaults`) is **245 lines**.

### B.2 What each type is for (known, read from the code)

- `PromptPreset` is the stored library row. `allowed_modes: Vec<NarratorMode>` is used only by the 3 Mode-tagged types. `PresetType::is_mode_tagged()` is false for Options only.
- `ModePresetRegistry(Vec<ModePresetBundle>)` sits in `AppSettings`. It is the **per-Mode default for a new Game** (System, Quantifier, Impersonate). `active_options_prompt_preset_id` sits next to it for Options.
- `GameSettingsDefaults { registry, options_preset_id }` turns those two settings into `GameSettings` for a World (`of_world`) and into the per-Mode values that the dialog script swaps in (`mode_presets` → `ModeDefaultFields`).
- `PresetSelection` is a Game's **own 4 slots**. Generation reads only this (`pipeline/job.rs:875`). Nothing at generation time reads `AppSettings.active_preset_id`. That method serves the Presets panel badges and the delete guard only.

So the global registry and the per-Game selection are **not duplicate state**. One holds the defaults, the other holds the choice. This is the right model.

### B.3 Duplicated rules (verified locations)

**Rule 1: "a Mode-tagged preset must allow the Mode", in 5 places:**

| # | Place | Form |
|---|---|---|
| 1 | `application/games/catalogue.rs:206-232` `check_presets` | `mode_tagged && !preset.allows(mode)` → 400 |
| 2 | `http/prompt_presets/handlers/prompt_presets.rs:282` activate | `is_mode_tagged() && !allows(mode)` → 400 |
| 3 | `http/builders/presets.rs:193-197` `mode_slot_actions` | offers a Set Active button only `if preset.allows(mode)` |
| 4 | `http/games/templates/game_settings.rs:41` `PresetOptionView::mode_tagged` | `hidden: !selected && !preset.allows(mode)` |
| 5 | `assets/dashboard-game-settings.js:26` `showPresetsOf` | `option.hidden = !option.selected && !modes.includes(mode)` |

Places 1 and 2 are the authority, places 3 to 5 are views. Rules 4 and 5 are the same expression on purpose: the server renders the first state, and the script re-applies it when the Mode select changes without a round trip. The JS takes the allowed Modes from `data-modes`, which `PresetOptionView::modes_text` renders. The *data* has one source, but the *rule* is written twice.

**Rule 2: "which slots are Mode-tagged", in 4 places:** `PresetType::is_mode_tagged` (Rust), `ModePresetBundle::slot`/`slot_mut` returning `None` for Options, `PresetOptionView::mode_tagged` vs `every_mode` (chosen per field in `game_settings.rs:123-138`), and the JS constant `MODE_PRESET_FIELDS = ["system_preset_id", "quantifier_preset_id", "impersonate_preset_id"]`. The JS constant silently goes stale if a fifth Mode-tagged type appears.

**Rule 3: "the default preset of a slot under a Mode", in 2 Rust paths with the same result:**

- `ModePresetRegistry::bundle_for` falls back to `settings_defaults::default_bundle_for_mode(mode)`.
- `AppSettings::active_preset_id` falls back slot by slot to `settings_defaults::default_preset_id(type, mode)`.

`settings_defaults.rs:25` says "Must stay in step with `default_bundle_for_mode`". The 2 paths agree today because `default_bundle_for_mode` is built from `default_preset_id`. The second fallback exists only because `active_preset_id` returns `&str`, and `bundle_for` returns an owned bundle.

**Rule 4: the 4 slot shapes.** One set of preset ids is spelled out 5 times:

| Type | Slots | Where |
|---|---|---|
| `ModePresetBundle` | `mode` + 3 ids | domain, stored as JSON |
| `PresetSelection` | 4 ids | domain, 4 `games` columns |
| `GameSettingsFields` | 4 `Option<String>` | HTTP form |
| `ModeDefaultFields` | perspective + 3 ids | HTTP JSON for the script |
| `AppSettings.active_options_prompt_preset_id` | 1 id | the `settings` column |

Each conversion is a hand-written field-by-field mapper: `GameSettingsDefaults::of_world`, `GameSettingsFields::from` / `read`, `ModeDefaultFields::of`, and `models/game.rs` (both ways). Each mapper is short and explicit. This is boilerplate, but it is honest boilerplate across layer boundaries.

### B.4 The Options asymmetry

**Verdict: the data model is right, and the API around it leaks.** Options are mode-agnostic by design (spec section "Options prompts — mode-agnostic"). A bundle slot per Mode would add a choice that nobody asked for. The cost shows up in the API:

- `AppSettings::active_preset_id(preset_type, mode)` and `set_active_preset(preset_type, mode, id)` take a `mode` that they **ignore** for Options.
- So callers pass a dummy `NarratorMode::Novel`: `prompt_preset_service.rs:123` (delete guard) and `builders/presets.rs:211` (`options_slot_actions`, whose doc says "the Novel slot decides its button", which is not true, because Options has no Novel slot). `activate_preset_handler` defaults a missing `?mode=` to `"novel"` for the same reason (`prompt_presets.rs:277`).
- `ModePresetBundle::slot`/`slot_mut` return `Option` only so that Options can answer `None`, and `set_active_preset` then handles that `None` by doing nothing (dead in practice, because Options returns earlier).

A split API removes all of this: `active_options_preset_id()` plus a `ModeTaggedType` (or `active_preset_id(type, mode)` taking only the 3 tagged types). See Bucket A2.

### B.5 Unused fields, dead branches, thin wrappers

| Item | Finding | Evidence |
|---|---|---|
| `PromptPreset::allows_novel` / `allows_interactive_fiction` | 2 one-line wrappers around `allows(mode)`. Their only callers are `builders/presets.rs:143-144`. | grep: no other caller |
| `set_active_preset`'s `if let Some(slot) = bundle.slot_mut(…)` | The `None` arm cannot run: Options returns before it. | `settings.rs:590-600` |
| `ModePresetBundle.mode` field + `stored_bundle`/`set_bundle` linear search | They exist because the registry is a `Vec`. With 2 Modes, a struct keyed by field would need neither. | `settings.rs:159-230` |
| `ModePresetRegistry` "may be partial (or empty)" fallback | Needed only for old or hand-edited rows. The seed and `Default` always write both Modes. | `settings.rs:170-171`, `Default` impl |
| `PresetSelection::set_preset_id` | `#[cfg(feature = "testing")]` only. A test seam, not dead. | `game.rs:89` |
| `PresetForm` `allowed_mode_novel` / `allowed_mode_if` booleans | Necessary: `serde_urlencoded` cannot read a checkbox group into a `Vec` (documented at `prompt_presets.rs:107-112`). The create/update difference for "both unchecked" (all Modes vs keep) is intentional and spec'd. | — |
| `validate` engine-key and `option_count` branches | Unreachable from the form, reachable from seed files. **Not dead.** | `bootstrap/run.rs:260` |

## Part C: Ranked cuts

Line impacts are measured. "Lines" means lines removed net, unless marked.

### Bucket A — clear wins

#### A1. Delete the 33 class-(d) unit tests

- **Files:** the 18 rows of the [class-(d) table](#the-33-class-d-tests-with-the-covering-test). Most sit in `generation_tests.rs` (105 lines), `history_cut_tests.rs` (77), `rewrite_tests.rs` storage (64), `orchestration_tests.rs` (43), `settings_tests.rs` (42) and `prompt_preset_tests.rs` (30).
- **Lines:** −465 test lines, and about −90 lines of helpers that only those tests use (`settings_service_tests.rs` whole file −46, `mock_connection`/`make_service`, `chat_with_drafts`, the `generation_tests` draft builders). About **−555** in all.
- **Pros:** carries out `tests/STRATEGY.md` exactly. One fewer place to update when the draft or writer-call behaviour changes. Removes the only unit tests whose subject (`writer_calls`, `JobPlan` draft orders) is already a `tests/http/` scenario.
- **Cons:** A failure would point at an HTTP scenario, not a 10-line unit. For `writer_calls`, a regression shows up as a wrong message id in a prompt, which is harder to diagnose. Tiny run-time gain: none of these tests is slow.
- **Risk:** Low. Two calls are looser (see A.3): keep `test_the_first_cut_has_no_previous_entry` and `test_a_system_part_that_cannot_fit_the_window_fails` if in doubt. Run `python build.py mutants start` on `history_cut.rs` and `generation.rs` before and after, to prove that no mutant escapes. Inferred, not measured.
- **Verdict: Do it**, minus the 2 loose calls (31 tests, about 436 + 90 lines). This is the only cut that the strategy already mandates. It needs no design call, and a mutants run on 2 files settles the residual doubt cheaply.

#### A2. Split the Options slot out of `active_preset_id` / `set_active_preset`

- **Files:** `src/domain/model/settings.rs` (lines 579-600), `src/application/prompt_preset_service.rs:123`, `src/adapters/driving/http/builders/presets.rs:207-222`, `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs:270-299`.
- **Lines:** about −10 to −15 net. The point is to remove 2 dummy `NarratorMode::Novel` arguments, 1 misleading doc comment and 1 unreachable branch.
- **Pros:** the type says what the spec says, because Options has no Mode. `set_active_preset` loses its silent no-op arm. The activate handler stops defaulting `?mode=` for Options.
- **Cons:** It touches 4 files for a small gain. The activate route keeps 1 URL for both kinds, so the handler still branches on `is_mode_tagged`.
- **Risk:** Low. `tests/http/prompt_presets.rs` 21.35 to 21.39 and 21.37 cover the panel badges, activation and the delete guard.
- **Verdict: Do it** at the next change in this area. Bundle it with A3 and A4. It is a correctness-of-names fix, and `CODING_STANDARDS.md` and `CONTEXT.md` favour names that match the model.

#### A3. One fallback for "the default preset of a slot under a Mode"

- **Files:** `src/domain/model/settings.rs:580-588`, `src/domain/model/utils/settings_defaults.rs:25-42`.
- **Lines:** about −5. Write `active_preset_id` as `bundle_for(mode).slot(t)` returning `String`, or keep `&str` by reading `stored_bundle` and falling back to the bundle builder. This also drops the "must stay in step" comment.
- **Pros:** removes a documented must-stay-in-step pair.
- **Cons:** an owned `String` return, which is trivial at these call sites (badge rendering, delete guard).
- **Risk:** Very low.
- **Verdict: Do it** together with A2.

#### A4. Inline `allows_novel` / `allows_interactive_fiction`

- **Files:** `src/domain/model/prompt_preset.rs:134-142`, `src/adapters/driving/http/builders/presets.rs:143-144`, and 2 asserts in `prompt_presets_tests.rs`.
- **Lines:** −8.
- **Pros:** removes 2 thin wrappers with 1 caller each. `allows(NarratorMode::…)` reads the same.
- **Cons:** none of substance.
- **Risk:** None.
- **Verdict: Do it** with A2.

#### A5. Fix or delete the tests that cannot fail as named

- **Files:** `agents/runner_tests.rs::test_runner_from_configs_keeps_one_agent_per_hook` (assert the count), `http/utils/handler_helpers_tests.rs` (assert the `""` → `None` branch, or delete), `http/history/handlers/history_tests.rs` and `http/action/handlers/actions_tests.rs` (4 JSON-decoded form tests: delete, or decode urlencoded), `storage/settings_tests.rs::…_sqlite` (delete), `storage/core_tests.rs` (2 tests of test support: delete), and `game_rules_tests.rs::prop_a_character_that_enters_or_leaves_keeps_the_state_consistent` (assert something or delete).
- **Lines:** about −90 if deleted, about ±0 if fixed.
- **Pros:** `CODING_STANDARDS.md` asks that a test can fail when the behaviour breaks. These fail that bar, or test the wrong wire format.
- **Cons:** a small diff over 7 files.
- **Risk:** None for the deletions. The 2 fixes may expose a real bug in `from_configs` (inferred: its name promises "one per hook", and nothing checks it).
- **Verdict: Do it.** Fix `runner_tests` and `handler_helpers_tests`, and delete the rest.

### Bucket B — real trade-offs

#### B1. Consolidate the copied fixtures into `src/test_support/`

- **Files:** the 12 rows of the fixture table in A.4. Main targets are `assembler_tests.rs`/`narrator_tests.rs` (`Fixture` + preset, 210 lines across 2 copies), the 2 `agent_tests.rs` (`Scene`/`Turn`, 119), the `orchestration_tests.rs` fakes and contexts (about 185), and the `MemoryEntries` builders (about 85).
- **Lines:** about −600 net (judgement): about −1,000 copies, about +400 shared builders.
- **Pros:** the biggest real reduction available. New prompt tests get cheaper to write. It also removes the `MockBackend` vs hand-written-fake split inside one file.
- **Cons:** `src/test_support/` grows (it is already 2,032 lines in 10 files). Shared builders couple test files, so a change to one builder touches many tests. The local copies are readable in place today.
- **Risk:** Medium-low. Purely test code, but a shared builder that drifts can quietly weaken a dozen assertions.
- **Verdict: Do it in 2 slices, not as one sweep.** First do `assembler`/`narrator` `Fixture` + preset (identical copies, largest win). Then do the orchestration fakes → `MockBackend`/`ScriptedModel`. Leave the rest until a file is touched for another reason.

#### B2. Collapse `game_rules_tests.rs` single cases into one table test

- **Files:** `src/domain/model/utils/game_rules_tests.rs` (997 lines, 37 tests).
- **Lines:** about −250 (judgement). About 10 `trigger_case` single cases become rows. Keep 1 of the 3 mutation-order tests, plus the 8 proptests.
- **Pros:** the file is the second-largest unit-test file, and most of its single cases repeat a 5-line pattern that differs only in a 6-tuple.
- **Cons:** it is an exception-function suite, so the strategy keeps every edge. A table loses the descriptive test names in nextest output unless each row carries a label. Named single cases also document behaviour for a reader.
- **Risk:** Low for coverage if every tuple stays a row. Medium for readability.
- **Verdict: Worth doing only when `game_rules.rs` next changes.** It is a style refactor of code that is correct today. Do not schedule it alone.

#### B3. Replace `ModePresetRegistry(Vec<ModePresetBundle>)` with `{ novel, interactive_fiction }`

- **Files:** `src/domain/model/settings.rs:158-230`, `settings_defaults.rs`, `adapters/driven/storage/models/settings.rs`, `storage/settings.rs`, a new migration step, and `settings_tests.rs` (4 registry serde tests).
- **Lines:** about −40 production (drops `mode` from the bundle, `stored_bundle`, `set_bundle`, the partial-list fallback and its comment), about −20 tests, about +30 migration.
- **Pros:** "every Mode has a bundle" becomes a type fact. `bundle_for` becomes a match, and Rule 3 disappears entirely.
- **Cons:** It changes the stored JSON shape of the `mode_preset_registry` column, so it needs a migration and a legacy-read test. A third Narrator Mode would mean a struct change instead of a list entry. That is probably fine (inferred from `VISION.md`'s 2-Mode posture), but it is an owner call.
- **Risk:** Medium: a stored-format change on the settings row, which `tests/storage/` does not cover today (see A.5).
- **Verdict: Defer.** It is the right end state, but the saving is about 40 lines, and the stored-format risk lands on an untested column. Do it only together with the `tests/storage/` settings-row test of A.5, and only if a third Mode is ruled out.

#### B4. Drive the JS slot list and the hide rule from the server

- **Files:** `assets/dashboard-game-settings.js` (96 lines), `src/adapters/driving/http/games/templates/game_settings.rs`.
- **Lines:** about −3 JS, about +3 Rust: tag each Mode-tagged `<select>` with `data-mode-tagged` and drop `MODE_PRESET_FIELDS`. Removing the duplicated hide rule (Rule 1, places 4 and 5) would need a server round trip on every Mode change.
- **Pros:** a fifth Mode-tagged type would need no JS change.
- **Cons:** the duplicated expression is one line on each side, and it is deliberate. A round trip would make the dialog slower and add an endpoint.
- **Risk:** Low for the attribute. Medium for a round trip (a browser test is needed).
- **Verdict: Do only the `data-mode-tagged` attribute**, as part of A2, if convenient. Keep the client-side hide rule: it is a view mirror, not a second authority.

#### B5. Add a `tests/storage/` settings-row test, then delete the matching unit serde tests

- **Files:** new `tests/storage/settings_row.rs`. Candidates to move: `domain/model/settings_tests.rs` registry and legacy-shape tests (about 8 tests), `adapters/driven/storage/settings_tests.rs` (2), `bootstrap/load_tests.rs::test_seed_settings_does_not_overwrite_an_edited_row`.
- **Lines:** about ±0 (move, not delete). Possibly −50 from merging the 3 non-overwrite copies.
- **Pros:** puts stored-format facts in the tier that the strategy names for them, and makes B3 safe.
- **Cons:** no line saving. `tests/storage/` tests are slower than unit tests (inferred: SQLite file vs in memory).
- **Risk:** Low.
- **Verdict: Do it before B3**, and not for its own sake otherwise.

### Bucket C — skip, or keep as is

#### C1. Moving agent prompt-wording tests up to `tests/http/`

- **Files:** `options/agent_tests.rs`, `quantifier/agent_tests.rs`, `memory/agent_tests.rs`, `narrator_tests.rs`, the (b) half of `assembler_tests.rs`. About 60 (b) tests, about 1,500 lines.
- **Pros:** fewer unit tests on paper.
- **Cons:** each needs a whole app and a seeded Game per case. The `tests/http/` equivalents would be longer and slower, and every assertion would still read `ScriptedModel::calls()`, the same seam.
- **Risk:** It loses precise failure locations.
- **Verdict: Keep.** These are the strategy's case (b) working as intended.

#### C2. Provider and transport tests against the local mock

- **Files:** `chat_completions_tests.rs` (356), `request_tests.rs` (180), `response_tests.rs` (87).
- **Pros of cutting:** about 620 lines.
- **Cons:** No other tier reaches the real backend, because every spec test fakes the LLM port and `tests/llm/` is `#[ignore]`d. Headers, routing, body keys and error mapping would go untested.
- **Verdict: Keep.** The one overlap (`request_tests` body keys vs `chat_completions_complete_sends_the_call_settings`) is worth merging only when either file changes.

#### C3. Data-file and serde (c) suites

- **Files:** `character_tests.rs`, `world_tests.rs`, `scenario_tests.rs`, `map_tests.rs`, `trigger_tests.rs` (serde half), `template_tests.rs`, `error_tests.rs`, `settings_tests.rs` (c part). 67 tests, about 1,200 lines in all.
- **Pros of cutting:** size.
- **Cons:** They guard the World file format that authors write by hand, and the stored rows. No spec test reads the JSON, because the fixtures build structs.
- **Verdict: Keep.** Only dedupe the 6 `carla` JSON copies and the `StartingScenario` twin (about −60 lines) when the files are next touched.

#### C4. Slow tests

- **Files:** `assembler_tests.rs` proptests (6.7 s + 2.8 s), `harper_text_checker_tests.rs` (2.7 s + 2.2 s).
- **Pros of cutting:** about 14 s of CPU per unit run.
- **Cons:** The proptests are the exception-function evidence for the overflow guard. The Harper tests are the only check of per-call ignored words. The unit binary runs in parallel, so the wall time is 17.7 s.
- **Verdict: Keep.** If wall time ever matters, lower the proptest case count, and do not delete.

#### C5. Merging `PresetSelection`, `ModePresetBundle`, `GameSettingsFields` and `ModeDefaultFields`

- **Files:** `game.rs`, `settings.rs`, `games/forms.rs`, `storage/models/game.rs`.
- **Pros of merging:** fewer slot shapes (Rule 4).
- **Cons:** Each lives on its own boundary: stored defaults, a Game's choice, a urlencoded form with optional fields, a JSON payload for the script. Merging them would push `Option<String>` and serde attributes into the domain, which the layer rules forbid.
- **Verdict: Keep.** This is honest boilerplate across layers, not dead complexity.

#### C6. Unifying the 5 allowed-Mode checks into one function

- **Files:** the 5 places of Rule 1.
- **Pros:** one name for the rule.
- **Cons:** the 2 authority checks already share `PromptPreset::allows`. The 3 view uses differ in what they do with the answer (refuse, hide unless selected, offer a button). A shared helper would save about 2 lines each and hide that difference.
- **Verdict: Keep**, beyond what A2 already tidies.

#### C7. `system/default.json` vs `if_default.json` text

- **Verdict: Out of scope.** It is tracked in [prompt-evals ticket 14](../../../wayfinder-maps/prompt-evals/issues/14-options-preset-and-system-deduplication.md).

### Summary table

| Item | Lines (net) | Verdict |
|---|---:|---|
| **A1** Delete the class-(d) unit tests | −436 to −555 | Do: 31 tests, keep the 2 loose calls, and confirm with a mutants run on `history_cut.rs` and `generation.rs` |
| **A2** Split the Options slot out of `active_preset_id` / `set_active_preset` | −10 to −15 | Do: removes the dummy `NarratorMode::Novel` and a dead branch |
| **A3** One default-preset fallback | −5 | Do, with A2 |
| **A4** Inline `allows_novel` / `allows_interactive_fiction` | −8 | Do, with A2 |
| **A5** Fix or delete the tests that cannot fail as named | up to −90 | Do: fix 2, delete about 7 |
| **B1** Consolidate copied fixtures into `src/test_support/` | about −600 | Do in 2 slices: assembler/narrator `Fixture`, then the orchestration fakes |
| **B2** Table-ize the `game_rules_tests.rs` single cases | about −250 | Only when `game_rules.rs` next changes |
| **B3** `ModePresetRegistry` → a two-field struct | about −30 net (with migration) | Defer: needs B5 first and an owner call on a third Mode |
| **B4** Server-driven JS slot list | about ±0 | Only the `data-mode-tagged` attribute, with A2 |
| **B5** `tests/storage/` settings-row test | about ±0 | Do before B3 |
| **C1** Agent prompt tests → `tests/http/` | — | Keep (strategy case b) |
| **C2** Provider and transport tests | — | Keep (no other tier reaches the code) |
| **C3** Serde and data-file suites | — | Keep. Dedupe about 60 lines when touched |
| **C4** Slow proptests and Harper tests | — | Keep. Lower the case count if wall time matters |
| **C5** Merging the 4 slot shapes | — | Keep (layer boundaries) |
| **C6** One allowed-Mode helper | — | Keep |
| **C7** System preset text dedupe | — | Out of scope (prompt-evals 14) |

**Realistic total:** Bucket A removes about 560 to 670 lines, almost all of them test code. Adding B1 and B2 brings it to about 1,400 lines, about 12 % of the unit-test lines. The production code of the preset stack shrinks by about 25 lines in A and about 40 more in B3. Unit-test run time does not change measurably.
