# Asset 20: which tests catch no mutant that another test does not also catch

Ticket: [20](../issues/20-research-redundant-tests.md), phase 2. Data: the kill matrix of commit `2c629fe0` (`~/.local/state/chronicler-mutants/matrix-20/full/out/matrix.json`): 1,825 tests, 2,360 mutants, 1,768 of them caught. Scripts and their output are in [20-run/](20-run/).

## Headline

- **Smallest set: 226 tests catch all 1,768 caught mutants. This size is exact (proved).** 222 of the 226 are forced: each is the only test that catches some mutant. The other 4 come from an exact search. There are 60 equally small choices for those 4 tests, so the set is not unique.
- **Outside the smallest set: 1,599 tests (88 % of the suite).** 152 of them catch no mutant at all. 1,006 catch only mutants that one other single test also catches (dominated). The other 441 are not dominated, but the tests of the smallest set share their catches.
- **Delete verdicts: 86 tests (4.7 % of the suite).** 33 catch no mutant and 53 are dominated. 77 are unit tests in `src/`, 8 are in `tests/storage/` and 1 is in `tests/http/`. **Keep verdicts: 1,513.** These are candidates, not deletions.
- **Suite time saved: about 4.1 s of 145.5 s summed test time (2.8 %).** Summed time adds up the time of each test. nextest runs tests in parallel, so the wall-clock saving is smaller (inferred; not measured). The suite takes 51–58 s wall clock.
- **If every spec-scenario test must stay:** the 421 tagged tests plus 129 other tests catch every caught mutant (550 tests, also exact).

The main finding: mutation data alone calls 88 % of the suite redundant, but a reading of the test bodies confirms only 86 of those tests. Most of the other tests guard something that mutants cannot express, or they pin their own case of a rule that a wider test also runs.

## What the 86 delete verdicts are

| Pattern | Tests | Example |
|---|---|---|
| A copy of another test of the same case, with fewer or the same assertions | 32 | `test_parse_north_as_free_action`: text without a slash takes the same branch as `test_parse_free_action` |
| A test of the language or of a derive, not of engine code: serde derive on a form struct, derived `Clone`, `Debug` or `Default`, a struct field set and read back, a one-line `From` impl, trait-object dispatch | 26 | the 10 form tests of `actions_tests.rs` and `history_tests.rs`; the 6 `test_server_config_*` tests |
| A storage unit test whose twin (the same body on the same SQLite `:memory:` store) lives in `tests/storage/` or beside it in the same file | 25 | the 9 settings tests of `storage/settings_tests.rs` with their `_sqlite` twins; the 9 `test_llm_message_*` tests |
| A "table exists" check that every round trip of that table already fails without | 3 | `test_db_llm_messages_table_exists` |

The storage twins are a structural pattern, not single slips: `src/adapters/driven/storage/*_tests.rs` and `tests/storage/` hold the same CRUD bodies. tests/STRATEGY.md names `tests/storage/` as the home of these tests. Ticket 21 (the unit test rule) can decide this pattern as a whole.

## Counts per test binary

| Binary | Tests | Zero catches | Dominated | In smallest set | Outside | Delete verdicts |
|---|---|---|---|---|---|---|
| `chronicler_engine` (unit tests in `src/`) | 1,187 | 151 | 736 | 123 | 1,064 | 77 |
| `chronicler_engine::http` (tier 1) | 488 | 0 | 160 | 91 | 397 | 1 |
| `chronicler_engine::storage` | 144 | 0 | 110 | 9 | 135 | 8 |
| `chronicler_engine::bootstrap` | 6 | 1 | 0 | 3 | 3 | 0 |
| Total | 1,825 | 152 | 1,006 | 226 | 1,599 | 86 |

[20-run/summary.txt](20-run/summary.txt) has the same counts for each of the 145 test files, and a table for each of the 232 mutated source files: caught mutants, mutants that only one test catches, the number of distinct catching tests, how many of those are in the smallest set, and the median number of catchers per mutant.

## Method

1. **Caught sets.** [cover.py](20-run/cover.py) reads `matrix.json`. The caught set of a test is the set of `CaughtMutant` entries that list the test in `failing_tests`. Unviable, missed and timed-out mutants are not in any set.
2. **Zero catches and dominance.** A zero-catch test has an empty set. A test is dominated when its set is a subset of the set of one other test. When two sets are equal, one test stays as the representative (the lower tier first, then the faster test, then the name), so deleting every dominated test still catches every mutant. `cover.json` names one dominator for each dominated test, the closest one: same file first, then same binary.
3. **Smallest set.** The forced tests are in every smallest set, so the script fixes them first. Then it reduces the rest to a fixpoint: it drops dominated tests, fixes newly forced tests, and drops each mutant whose catchers include all the catchers of another open mutant. A branch-and-bound search solves what is left. Its lower bound is a set of open mutants whose catcher sets do not overlap; each of them needs its own test.
4. **Times.** Per-test times come from the nextest JUnit report of the mutation worktree (see the limits).
5. **Verdicts.** [verdicts.py](20-run/verdicts.py) gives each test outside the smallest set a keep or delete verdict. The delete verdicts are a hand-written list in that script. The keep verdicts come from rules, applied in order: a spec-scenario tag, a property test, the binary (`tests/http/`, `tests/storage/`, `tests/bootstrap/`), the reason a zero-catch test catches nothing, and the closeness of the dominated test to its dominators. [pairs.py](20-run/pairs.py) measures that closeness: for each dominated test, the same-file dominator with the most similar body.
6. **Reading.** Every delete verdict comes from reading the test body beside the test that re-checks it. I read all 152 zero-catch tests. I read every dominated test that has a near copy in its own file: an equal caught set with a body similarity of 0.7 or more, or any caught set with a similarity of 0.9 or more (298 tests in all). For each delete I also checked that the re-checking test still exists and asserts at least as much.

## Exactness

**Known.** After the 222 forced tests, 7 tests and 7 mutants are left. The lower bound is 3, the greedy answer is 4, and branch-and-bound proves 4 optimal after 7 nodes. So 226 is the minimum. A separate brute-force check confirms it: after the forced tests, 27 caught mutants are still open, and no 3 of their 36 catching tests catch all 27. A check of the 226 against `matrix.json` finds every caught mutant caught. The second search, with all 421 tagged tests fixed, leaves 3 tests and 3 mutants and proves 2 optimal.

## How sure the keep verdicts are

| Keep reason | Tests | Status |
|---|---|---|
| Spec-scenario tag (`validate_feature_spec.py` needs a tag on each declared scenario) | 332 | known: the rule |
| Property test | 10 | known: the rule |
| Untagged HTTP test (tier 1) | 64 | known: the rule. Ticket 21 decides `requires_migration/` |
| Storage adapter test in `tests/storage/` | 127 | known: the rule |
| Boot wiring test in `tests/bootstrap/` | 3 | known: the rule |
| Zero catches, but the code under test can only give unviable mutants or is excluded from mutation (mock provider, templates, serde attributes, error texts, struct or enum returns) | 118 | known: read one by one |
| Not dominated: its catches are split over several tests | 175 | known from the matrix; not read one by one |
| Dominated, read beside a near copy, pins its own input or assertion | 148 | known: read one by one |
| Dominated, its body differs from every same-file dominator | 350 | inferred: not read one by one |
| Dominated only by tests in other files, which are usually wider tests | 186 | inferred: not read one by one |

The last two rows (536 tests) are the soft part of the result. A body that differs from its dominator can still re-check the same case. So a reading of those tests could add delete verdicts. Among the near copies I read, 48 of 196 dominated tests got a delete verdict. I guess that the rate in these two rows is lower, because their bodies differ more from their dominators (guessed; not checked).

## Limits

- **One commit.** The data is one run at `2c629fe0`. A test that is redundant today can become the only catcher after a code change, and the other way round.
- **The mutant model.** cargo-mutants makes small, local breaks: a replaced return value, a deleted match arm, a flipped operator. It does not break wiring, an HTTP contract, template markup, a serde attribute or an error text. 553 of the 2,360 mutants (23 %) did not compile, so the code they target counts as caught by no test. A zero-catch test is therefore not a useless test, and a dominated test is not a redundant test without a reading.
- **Tiers not run.** The browser, guardrails and architecture binaries were not in the run. Their tests got no verdict, and a mutant that only those tiers catch counts as missed. Some keep verdicts point to the browser tier (for example, the mock provider tests).
- **Times.** The only per-test times are in the JUnit report of the last nextest run in the mutation worktree. That run tested one mutant, so one test failed in it (`worlds::test_world_edit_form_renders_posture_selects_http`). One changed line does not change the time of the other tests much (inferred), but the times are not those of a clean run. The baseline log has only the total (56.6 s wall clock).
- **Exclusions.** `.config/mutation.toml` excludes some files and functions from mutation (for example `mock.rs`). Their tests can only catch mutants in other code.

## The smallest set (226 tests)

All are forced (the only catcher of some mutant) except the ones marked (chosen), which the exact search picked.

<details><summary>The 226 tests, by test file</summary>

- `src/adapters/driven/llm/providers/chat_completions_tests.rs`: `chat_completions_a_long_refusal_is_cut_before_a_split_character`, `chat_completions_complete_answers_with_the_completion_and_its_names`, `chat_completions_empty_answer_names_its_finish_reason`, `chat_completions_gemma4_close_goes_on_the_last_message`, `chat_completions_opencode_go_sends_the_game_session_with_the_agent_name`, `chat_completions_openrouter_sends_the_key_and_the_app_title`, `chat_completions_openrouter_sends_the_provider_order`, `chat_completions_single_user_message_sends_no_system_message`
- `src/adapters/driven/llm/providers/mock_tests.rs`: `test_mock_with_failing_trigger_narration`
- `src/adapters/driven/llm/transport/utils/request_tests.rs`: `transport_empty_system_prompt_omits_the_system_message`
- `src/adapters/driven/llm/transport/utils/response_tests.rs`: `test_length_finish_reason_with_usage_but_no_reasoning_details`
- `src/adapters/driven/storage/changes_tests.rs`: `a_forgotten_game_reads_as_zeros_and_another_game_keeps_its_numbers`
- `src/adapters/driven/storage/characters_tests.rs`: `prop_a_stored_character_sheet_reads_back_whole`
- `src/adapters/driven/storage/core_tests.rs`: `test_clear_all_removes_all_overrides`, `test_with_test_failures_shared_handle`
- `src/adapters/driven/storage/settings_tests.rs`: `test_migration_v20_v21_reshapes_registry_and_backfills_flags`
- `src/adapters/driven/storage/utils/plumbing_tests.rs`: `test_v12_adds_the_world_key_to_an_old_games_table_and_backfills_it_from_the_world_name`, `test_v14_drops_the_starting_room_column_of_an_old_worlds_table_and_keeps_the_rows`, `test_v25_backfills_game_display_name_from_stable_name`, `test_v26_splits_merged_steering_instruction_into_its_two_columns`, `test_v28_deletes_saved_games_and_drops_the_snapshot_tables`, `test_v29_drops_the_room_report_and_keeps_the_swipes`, `test_v30_deletes_the_saved_games`, `test_v31_renames_the_character_ids_tag_in_stored_presets`, `test_v32_renames_the_latest_narration_tag_in_stored_presets`
- `src/adapters/driven/text_check/harper_text_checker_tests.rs`: `ignored_words_take_effect_without_rebuilding_the_checker`
- `src/adapters/driven/utils/harper_tests.rs`: `apply_suggestions_applies_an_empty_span_lint_as_an_insertion`, `apply_suggestions_skips_out_of_bounds_spans`, `char_span_to_byte_span_multibyte_boundary`
- `src/adapters/driving/http/builders/presets_tests.rs`: `test_preset_card_html_preview_drops_punctuation_before_the_ellipsis`
- `src/adapters/driving/http/games/handlers/games_tests.rs`: `test_update_game_presets_handler_unknown_preset_returns_error_span`
- `src/adapters/driving/http/prompt_presets/handlers/prompt_presets_tests.rs`: `test_edit_default_preset_returns_error`, `test_update_preset_sets_allowed_modes_from_form`
- `src/adapters/driving/http/settings/handlers/settings_tests.rs`: `test_add_connection_handler_adds_connection`, `test_delete_connection_handler_refuses_while_a_role_uses_it`, `test_delete_connection_handler_refuses_while_quantifier_uses_it`, `test_save_text_check_handler_grammar_mode`, `test_save_text_check_handler_spell_grammar_mode`, `test_set_quantifier_handler_not_found`
- `src/adapters/driving/http/templates_tests.rs`: `test_markdown_to_html_mixed_content (chosen)`
- `src/adapters/driving/http/utils/fragment_tests.rs`: `test_a_template_that_fails_to_render_answers_500_with_the_template_error`
- `src/adapters/driving/http/utils/view_models_tests.rs`: `markdown_to_html_escapes_raw_html_but_renders_curly_quote_tags (chosen)`
- `src/application/agents/memory/agent_tests.rs`: `test_a_refused_try_is_recorded_with_its_failure_text`, `test_the_prompt_holds_the_cast_the_previous_entry_and_the_messages`, `test_the_ranges_come_from_the_scene_starts`
- `src/application/agents/options/agent_tests.rs`: `test_the_option_count_of_the_settings_sets_the_text_and_the_cap`
- `src/application/agents/options/prompt_tests.rs`: `user_prompt_carries_room_character_and_history_sections`
- `src/application/agents/quantifier/prompt_tests.rs`: `test_quantifier_prompt_builder_basic`, `test_the_override_text_and_the_character_list_are_one_blank_line_apart`
- `src/application/agents/quantifier/utils/orchestration_tests.rs`: `test_determine_characters_high_confidence`, `test_determine_characters_medium_confidence`
- `src/application/agents/quantifier/utils/parser_tests.rs`: `test_a_brace_outside_the_code_fence_does_not_stop_the_fence_from_reading`
- `src/application/agents/runner_tests.rs`: `test_runner_from_configs_disabled_skipped`, `test_runner_from_configs_keeps_one_agent_per_hook`
- `src/application/connection_test_service_tests.rs`: `test_the_probe_asks_the_provider_for_eight_tokens`
- `src/application/games/catalogue_tests.rs`: `test_reset_names_the_fresh_game_after_the_sibling_games_of_its_world`, `test_reset_replaces_current_game`, `test_switch_mode_retargets_presets_and_nudges_perspective`
- `src/application/games/view_query_tests.rs`: `test_get_character_headshots_gives_the_image_and_name_of_the_present_character_only`
- `src/application/llm_recorder_tests.rs`: `complete_records_a_spent_token_budget_for_role_health`
- `src/application/narration/narrator_tests.rs`: `test_a_continue_answers_the_input_that_ends_the_window`, `test_a_continue_whose_input_left_the_history_still_sends_that_input`, `test_each_generation_makes_its_user_message_and_flags`, `test_the_response_length_is_clamped_to_the_room_the_prompt_leaves`
- `src/application/prompt_preset_service_tests.rs`: `test_next_copy_name_skips_taken_names`
- `src/application/prompting/assembler_tests.rs`: `prop_the_history_space_counts_the_fixed_parts_with_their_tags_and_overhead`, `prop_the_overflow_guard_drops_the_fewest_messages_that_fit_the_input_limit`, `test_a_cut_history_with_no_entries_shows_only_the_opening`, `test_a_middle_window_gives_the_list_half_the_history_size_and_the_history_the_rest`, `test_a_present_card_labels_its_scenario_field`, `test_an_impersonate_direction_keeps_its_block`, `test_every_prompt_layer_renders`, `test_the_blocks_after_the_history_join_the_first_user_message_with_no_entry`, `test_the_story_memory_ends_the_first_user_message`
- `src/application/prompting/builders/sections_tests.rs`: `prop_the_players_braces_filter_as_a_plain_search_does`, `test_a_character_with_a_summary_renders_that_summary`, `test_a_relationship_line_names_the_partner_it_points_to`
- `src/application/prompting/builders/story_memory_tests.rs`: `test_an_entry_shows_while_its_block_costs_at_most_the_space`
- `src/application/prompting/token_budget_tests.rs`: `test_a_system_part_at_the_limit_fits`, `test_a_system_part_over_the_limit_fails_naming_the_limit`
- `src/application/settings_service_tests.rs`: `test_update_connection_keeps_own_name`, `test_update_connection_refuses_another_connections_name`
- `src/bootstrap/load_tests.rs`: `test_seed_game_data_seeds_a_new_character_file_once_on_a_later_boot`, `test_seed_settings_dangling_optional_slot_fails`, `test_shipped_settings_file_seeds_the_settings_row`
- `src/bootstrap/run_tests.rs`: `resolve_game_id_auto_creates_with_persona`, `test_ensure_presets_keeps_an_existing_preset_that_has_only_one_text_field`, `test_ensure_presets_skips_a_refused_seed_file_and_seeds_the_others`
- `src/bootstrap/wiring_tests.rs`: `openrouter_connection_without_key_reports_missing_api_key`
- `src/domain/model/action_tests.rs`: `test_is_steering_false_for_free_action`, `test_is_steering_true_for_guide_and_impersonate`, `test_parse_options_with_argument_falls_back_to_free_action`
- `src/domain/model/generation_tests.rs`: `plan_input_retry_not_analysed`, `plan_retry_of_the_opening_applies_no_guide`, `write_event_marks_one_shot`
- `src/domain/model/history_cut_tests.rs`: `prop_each_cut_keeps_the_most_messages_within_three_quarters_of_the_space`, `test_calls_after_the_cover_mark_split_only_the_uncovered_messages`, `test_drop_until_fits_searches_from_the_earlier_cut`
- `src/domain/model/llm_backend_tests.rs`: `test_only_openrouter_sends_the_game_session`, `test_only_openrouter_supports_routing`
- `src/domain/model/message_tests.rs`: `test_message_swipe_fields_roundtrip`, `test_set_stored_inputs_on_active_swipe`
- `src/domain/model/prompt_preset_tests.rs`: `test_assemble_prompt_text_with_all_sections`, `validate_refuses_an_option_count_of_zero`
- `src/domain/model/scenario_tests.rs`: `test_starting_scenario_missing_starting_room_id_defaults_to_start`
- `src/domain/model/settings_tests.rs`: `a_stored_bundle_without_its_slots_reads_the_default_preset_ids`, `a_stored_text_check_without_the_auto_check_flag_reads_it_as_on`, `connection_resolve_base_url`, `narrator_mode_as_str_round_trips`, `slot_field_names_the_field_of_each_slot`
- `src/domain/model/state/generation_status_tests.rs`: `test_network_failure_is_unreachable`, `test_spent_token_budget_is_its_own_kind`
- `src/domain/model/state/swipe_state_tests.rs`: `starting_state_marks_each_starting_character_met_once_and_met_now`
- `src/domain/model/trigger_tests.rs`: `prop_a_condition_compares_times_met_with_its_threshold`
- `src/domain/model/utils/game_rules_tests.rs`: `prop_characters_that_leave_are_removed`, `test_a_state_in_a_room_the_map_lost_fails_the_check`, `test_a_state_with_a_character_the_world_lost_fails_the_check`
- `src/domain/model/world_tests.rs`: `a_world_card_without_options_always_on_reads_it_as_off`, `test_world_manifest_defaults`, `test_world_manifest_serde`
- `src/error_tests.rs`: `test_llm_error_string_maps_user_facing_messages`, `test_token_budget_spent_display_counts_the_spend`
- `src/utils/cli_tests.rs`: `test_scan_worlds_valid`
- `tests/bootstrap/run_branches.rs`: `test_engine_output_teed_to_file`, `test_run_names_the_database_after_the_port_in_the_db_folder`, `test_run_opens_the_database_file_the_db_flag_names`
- `tests/http/actions.rs`: `test_missing_persona_answers_500_with_the_missing_data_line_http`, `test_quantifier_unparseable_answer_completes_action_and_keeps_characters_http`, `test_slash_command_bypasses_text_check_http`, `test_text_check_preview_lists_each_issue_with_its_kind_http`, `test_trigger_narration_failure_preserves_main_sets_failed_http`
- `tests/http/answer_words.rs`: `test_a_long_rejection_reaches_the_second_line_whole`, `test_a_request_that_names_no_last_message_is_invalid_on_each_route_that_needs_one`, `test_each_kind_of_failed_request_answers_its_status_and_one_body`, `test_the_first_line_of_a_failed_answer_says_what_was_not_done`
- `tests/http/autoplay/fragments.rs`: `test_between_two_jobs_of_a_run_the_story_log_and_the_dock_render_disabled`, `test_the_games_fragment_marks_a_game_that_a_run_holds`, `test_while_a_run_holds_the_game_the_action_controls_render_send_and_autoplay_disabled_and_stop_present`
- `tests/http/autoplay/run.rs`: `test_a_budget_of_the_maximum_starts_a_run`, `test_a_budget_that_is_zero_above_the_maximum_or_not_a_whole_number_answers_400`, `test_a_failed_narrator_call_ends_the_run_and_its_failure_line_stays`, `test_the_end_of_a_stopped_run_does_not_release_the_run_that_started_after_it`, `test_the_status_load_answers_with_the_progress_while_a_run_holds_the_game`, `test_the_status_load_names_no_step_between_two_jobs_of_a_run`, `test_while_a_run_holds_the_game_every_story_write_is_refused_between_two_jobs`
- `tests/http/changes.rs`: `test_a_job_moves_the_busy_state_when_it_starts_and_when_it_ends`, `test_a_new_a_switched_and_a_reset_game_change_the_active_game`, `test_a_save_of_a_game_moves_the_games_list_only`, `test_a_save_of_a_prompt_preset_moves_the_presets_and_an_activate_moves_the_settings`, `test_a_save_of_a_world_moves_the_worlds_only`, `test_a_save_of_the_story_log_moves_the_story_and_a_delete_also_the_games_list`
- `tests/http/dashboard.rs`: `test_the_debug_state_names_a_step_only_while_a_job_runs`
- `tests/http/failure_display.rs`: `job_read_names_record_world`, `test_context_overflow_clamps_with_the_prompt_too_long_line`, `test_contradiction_clamps_with_its_own_line_and_keeps_the_text`, `test_failed_load_answers_non_2xx_and_reswap_none`, `test_failure_banner_marks_only_the_failed_role_as_degraded`, `test_header_carries_the_game_name_only_and_settings_renders_its_own_role_health`
- `tests/http/games_config.rs`: `test_options_preset_selection_persists_http`, `test_posture_autosave_answers_nothing_and_the_fragment_renders_the_new_tense_http`, `test_posture_save_failure_surfaces_500_error_span_http`
- `tests/http/games_fragment.rs`: `test_new_game_form_lists_the_worlds_and_the_personas`, `test_the_preset_pickers_list_the_presets_of_the_mode_and_keep_the_selected_one_http`
- `tests/http/games_pages.rs`: `test_a_game_moves_to_the_first_page_when_a_write_updates_it`, `test_a_games_page_that_is_not_a_page_number_answers_400_and_renders_nothing`
- `tests/http/llm_messages.rs`: `test_failed_narration_attempt_records_and_renders_failure_http`, `test_llm_message_record_answers_the_full_record_as_a_dialog_http`
- `tests/http/narrator_mode.rs`: `test_deliberate_perspective_survives_mode_switch_http`
- `tests/http/options.rs`: `test_impersonate_keeps_offered_set_http`, `test_options_dock_icons_are_defined_by_the_shell`, `test_options_without_scene_history_errors_http`, `test_the_options_preset_sets_how_many_options_the_dock_offers_http`
- `tests/http/prompt_presets.rs`: `test_activate_options_preset_sets_the_settings_default`, `test_activate_system_preset_renders_active_badge`, `test_create_with_one_mode_checked_saves_the_preset_for_that_mode_only`, `test_delete_refuses_a_preset_named_only_by_the_quantifier_or_impersonate_slot`, `test_delete_refuses_a_preset_that_a_game_uses_and_names_the_count`, `test_each_list_of_the_panel_shows_the_presets_of_its_own_type`, `test_edit_form_checks_only_the_modes_the_preset_allows`, `test_preset_parameters_and_connection_ceilings_set_the_calls_http`, `test_prompt_preset_add_form_is_a_dialog_fragment_for_its_type`, `test_prompt_preset_edit_form_renders_for_non_default`, `test_prompt_preset_view_form_renders_for_default`, `test_update_preset_onto_sibling_name_is_refused`
- `tests/http/races.rs`: `test_a_stop_at_each_model_call_keeps_the_records_of_that_step`
- `tests/http/requires_migration/worlds_fragment_handlers.rs`: `test_new_world_form_handler_returns_form`, `test_update_world_preserves_default_scenario_id`
- `tests/http/retrigger.rs`: `test_retrigger_on_an_impersonate_input_runs_http`, `test_retrigger_that_names_a_message_that_is_not_the_last_is_refused_http`
- `tests/http/screen.rs`: `test_a_busy_refusal_answers_409_with_the_wait_line_and_writes_nothing`
- `tests/http/screen_load.rs`: `test_with_no_active_game_the_game_parts_render_empty_and_the_others_render`
- `tests/http/settings.rs`: `test_a_gone_connection_is_invalid_and_a_setup_fault_is_a_failure`, `test_delete_connection_of_an_optional_slot_empties_the_slot`, `test_failed_saved_connection_test_renders_the_error_disclosure`, `test_form_connection_test_uses_the_typed_values_before_save`, `test_impersonate_connection_slot_decides_the_impersonate_call_model`, `test_narrator_role_select_applies_at_once`, `test_text_check_autosave_stores_mode_and_check_before_sending`, `test_text_check_disabled_clears_check_before_sending`
- `tests/http/settings_connection_form.rs`: `test_connection_forms_list_the_providers_and_mark_the_stored_one`, `test_context_window_that_is_not_a_positive_whole_number_is_refused (chosen)`, `test_editing_a_connection_keeps_its_ceiling`, `test_form_connection_test_hands_the_typed_provider_order_to_the_provider`, `test_history_field_sets_the_history_the_next_narration_holds (chosen)`, `test_reasoning_effort_field_stores_the_chosen_effort`
- `tests/http/story_log.rs`: `test_delete_of_the_only_message_is_refused_http`, `test_the_swipe_controls_of_the_story_log_send_through_htmx`
- `tests/http/story_memory.rs`: `test_a_failed_call_in_a_split_keeps_the_entries_of_the_calls_before_it`, `test_the_writer_call_asks_for_no_more_than_the_connection_ceiling_and_names_the_game`
- `tests/http/swipe_new.rs`: `test_event_retry_after_a_deleted_action_keeps_its_own_trigger_http`, `test_guided_retry_shows_the_room_its_redo_arrives_in_http`, `test_retry_re_impersonate_uses_current_preset_content_http`
- `tests/http/worlds.rs`: `test_world_create_with_a_map_that_does_not_parse_names_the_typed_name_http`, `test_world_default_room_image_field_saves_a_path_and_drops_an_empty_value_http`, `test_world_edit_form_renders_posture_selects_http`, `test_world_rules_field_saves_one_rule_per_non_blank_line_http`, `test_worlds_fragment_pluralises_game_count_http`
- `tests/storage/changes.rs`: `each_kind_of_write_raises_exactly_its_kinds`
- `tests/storage/story_storage.rs`: `a_write_to_another_game_message_is_refused`, `an_active_swipe_index_past_the_swipes_reads_as_the_first`, `tail_answers_the_state_of_the_active_swipe_of_the_message_before_the_last`, `the_window_read_carries_whether_the_end_of_the_story_allows_a_retrigger`
- `tests/storage/world_storage.rs`: `test_create_world_failing_for_another_reason_is_a_database_error_not_a_duplicate`, `test_sqlite_create_world_duplicate_key_refused`, `test_sqlite_get_world_by_id`, `test_sqlite_seed_world_replaces_existing_key`

</details>

## Delete verdicts

Every row was read beside the test that re-checks it. Time is the nextest time of one full run.

| # | Test | Class | Reason | Time (s) |
|---|---|---|---|---|
| 1 | `src/adapters/driven/llm/providers/mock_tests.rs` `test_mock_backend_name` | zero | test_mock_backend_reports_the_model_it_was_given asserts the same name() == "Mock" | 0.013 |
| 2 | `src/adapters/driven/llm/providers/mock_tests.rs` `test_mock_complete_very_long_input` | dominated | test_mock_complete_multiline pins the same echo of the user prompt; the mock ignores length | 0.011 |
| 3 | `src/adapters/driven/llm/transport/utils/response_tests.rs` `test_empty_json_object_is_a_parse_error` | zero | test_missing_choices_is_a_parse_error also sends a JSON object without choices, and asserts more | 0.010 |
| 4 | `src/adapters/driven/llm/transport/utils/response_tests.rs` `test_missing_message_is_a_parse_error` | zero | test_null_message_is_a_parse_error pins the same absent-message branch (serde reads null and missing alike for an Option) | 0.012 |
| 5 | `src/adapters/driven/llm/transport/utils/response_tests.rs` `test_whitespace_only_input_is_a_parse_error` | zero | its own comment says it takes the malformed-JSON path that test_malformed_json_is_a_parse_error pins | 0.012 |
| 6 | `src/adapters/driven/storage/core_tests.rs` `test_config_error_variant` | dominated | test-support override plumbing; test_internal_error_variant pins the same path with the other variant | 0.082 |
| 7 | `src/adapters/driven/storage/db_tests.rs` `test_db_llm_messages_table_exists` | dominated | every llm_messages round trip (test_save_llm_message_sqlite and others) fails without the table | 0.089 |
| 8 | `src/adapters/driven/storage/db_tests.rs` `test_db_message_swipes_table_exists` | dominated | every swipe round trip in the storage tests fails without the table | 0.069 |
| 9 | `src/adapters/driven/storage/db_tests.rs` `test_db_prompt_presets_table_exists` | dominated | every preset round trip in presets_tests.rs fails without the table | 0.067 |
| 10 | `src/adapters/driven/storage/games_tests.rs` `test_update_game_display_name_persists` | dominated | test_update_game_display_name_persists_sqlite is the same body on the same SQLite :memory: store (plus a seeded Game row) | 0.101 |
| 11 | `src/adapters/driven/storage/llm_messages_tests.rs` `test_list_latest_llm_messages_limit_applied` | dominated | test_sqlite_list_latest_limit (tests/storage) applies the same limit and also asserts which records come back | 0.101 |
| 12 | `src/adapters/driven/storage/llm_messages_tests.rs` `test_llm_message_agent_name` | dominated | test_sqlite_save_and_list (tests/storage) round-trips every field of the record, this one included | 0.080 |
| 13 | `src/adapters/driven/storage/llm_messages_tests.rs` `test_llm_message_backend_name` | dominated | test_sqlite_save_and_list (tests/storage) round-trips every field of the record, this one included | 0.075 |
| 14 | `src/adapters/driven/storage/llm_messages_tests.rs` `test_llm_message_cap_prunes` | dominated | test_sqlite_global_cap_prunes_oldest (tests/storage) is the same 55-record body and also asserts the newest record | 0.098 |
| 15 | `src/adapters/driven/storage/llm_messages_tests.rs` `test_llm_message_cap_prunes_oldest` | dominated | test_sqlite_global_cap_prunes_oldest (tests/storage, the home of storage CRUD tests) is the same body with the same assertions | 0.095 |
| 16 | `src/adapters/driven/storage/llm_messages_tests.rs` `test_llm_message_error_message_some` | dominated | test_sqlite_error_message_preserved (tests/storage) pins the same Some(error) round trip | 0.084 |
| 17 | `src/adapters/driven/storage/llm_messages_tests.rs` `test_llm_message_model_name` | dominated | test_sqlite_save_and_list (tests/storage) round-trips every field of the record, this one included | 0.075 |
| 18 | `src/adapters/driven/storage/llm_messages_tests.rs` `test_llm_message_raw_json_blobs` | dominated | SQLite TEXT has no length limit to guard; test_sqlite_save_and_list round-trips both JSON fields exactly | 0.082 |
| 19 | `src/adapters/driven/storage/llm_messages_tests.rs` `test_llm_message_system_prompt` | dominated | test_sqlite_save_and_list (tests/storage) round-trips every field of the record, this one included | 0.083 |
| 20 | `src/adapters/driven/storage/llm_messages_tests.rs` `test_llm_message_user_prompt` | dominated | test_sqlite_save_and_list (tests/storage) round-trips every field of the record, this one included | 0.082 |
| 21 | `src/adapters/driven/storage/llm_messages_tests.rs` `test_save_llm_message` | dominated | test_save_llm_message_sqlite is the same body on the same SQLite :memory: store | 0.083 |
| 22 | `src/adapters/driven/storage/personas_tests.rs` `test_list_personas_seeded` | dominated | test_seed_persona_idempotent seeds and lists the same way and asserts the same list | 0.091 |
| 23 | `src/adapters/driven/storage/settings_tests.rs` `test_save_settings_updates_existing` | dominated | the _sqlite twin is the same body on the same SQLite :memory: store | 0.090 |
| 24 | `src/adapters/driven/storage/settings_tests.rs` `test_save_then_get_settings_preserves_agents` | dominated | the _sqlite twin is the same body on the same SQLite :memory: store | 0.092 |
| 25 | `src/adapters/driven/storage/settings_tests.rs` `test_save_then_get_settings_preserves_connection_fields` | dominated | the _sqlite twin is the same body on the same SQLite :memory: store | 0.080 |
| 26 | `src/adapters/driven/storage/settings_tests.rs` `test_save_then_get_settings_preserves_text_check` | dominated | the _sqlite twin is the same body on the same SQLite :memory: store | 0.097 |
| 27 | `src/adapters/driven/storage/settings_tests.rs` `test_save_then_get_settings_roundtrip` | dominated | the _sqlite twin is the same body on the same SQLite :memory: store | 0.075 |
| 28 | `src/adapters/driven/storage/settings_tests.rs` `test_seed_settings_does_not_overwrite_an_existing_row` | dominated | the _sqlite twin is the same body on the same SQLite :memory: store | 0.069 |
| 29 | `src/adapters/driven/storage/settings_tests.rs` `test_seed_settings_idempotent` | dominated | the _sqlite twin is the same body on the same SQLite :memory: store | 0.084 |
| 30 | `src/adapters/driven/storage/settings_tests.rs` `test_update_settings_applies_the_closure_and_persists` | dominated | the _sqlite twin is the same body on the same SQLite :memory: store | 0.087 |
| 31 | `src/adapters/driven/storage/settings_tests.rs` `test_update_settings_error_aborts_the_write` | dominated | the _sqlite twin is the same body on the same SQLite :memory: store | 0.081 |
| 32 | `src/adapters/driving/http/action/handlers/actions_tests.rs` `test_action_check_handler_check_result_none` | dominated | asserts only status 200; the other check-handler tests make the same call and assert more | 0.115 |
| 33 | `src/adapters/driving/http/action/handlers/actions_tests.rs` `test_action_form_deserialization` | zero | re-tests serde's derive on a one-field form struct; the HTTP tests post the real form | 0.013 |
| 34 | `src/adapters/driving/http/action/handlers/actions_tests.rs` `test_action_form_deserialize_unicode` | zero | re-tests serde's derive on a one-field form struct; the HTTP tests post the real form | 0.013 |
| 35 | `src/adapters/driving/http/action/handlers/actions_tests.rs` `test_action_form_empty_command` | zero | re-tests serde's derive on a one-field form struct; the HTTP tests post the real form | 0.009 |
| 36 | `src/adapters/driving/http/action/handlers/actions_tests.rs` `test_action_form_roundtrip` | zero | JSON round trip of a form struct that only ever arrives URL-encoded; re-tests serde's derive | 0.012 |
| 37 | `src/adapters/driving/http/action/handlers/actions_tests.rs` `test_action_form_with_special_characters` | zero | re-tests serde's derive on a one-field form struct; the HTTP tests post the real form | 0.009 |
| 38 | `src/adapters/driving/http/action/handlers/actions_tests.rs` `test_action_form_with_whitespace_command` | zero | re-tests serde's derive on a one-field form struct; the HTTP tests post the real form | 0.009 |
| 39 | `src/adapters/driving/http/action/handlers/actions_tests.rs` `test_action_handler_guide_command_dispatches` | dominated | same handler call and assertion as test_action_handler_impersonate_command_dispatches; action_tests.rs pins the command parse | 0.129 |
| 40 | `src/adapters/driving/http/action/handlers/actions_tests.rs` `test_action_handler_narrator_command_dispatches` | dominated | same handler call and assertion as test_action_handler_impersonate_command_dispatches; action_tests.rs pins the command parse | 0.118 |
| 41 | `src/adapters/driving/http/action/handlers/actions_tests.rs` `test_action_handler_started` | dominated | asserts only status 200; the dispatch tests call the same handler and also check the empty answer | 0.120 |
| 42 | `src/adapters/driving/http/debug/handlers/debug_tests.rs` `test_debug_state_handler_has_current_room` | dominated | its extra assertion (`!x.is_empty() // x.is_empty()`) is always true; test_debug_state_handler_returns_ok checks the same is_ok() | 0.088 |
| 43 | `src/adapters/driving/http/error_tests.rs` `validation_into_response_returns_400_with_message` | dominated | html_escape_in_body asserts the same 400 and the (escaped) message in the body | 0.012 |
| 44 | `src/adapters/driving/http/history/handlers/history_tests.rs` `test_edit_history_form_deserialization` | zero | re-tests serde's derive on a one-field form struct; the HTTP tests post the real form | 0.011 |
| 45 | `src/adapters/driving/http/history/handlers/history_tests.rs` `test_edit_history_form_empty_text` | zero | re-tests serde's derive on a one-field form struct; the HTTP tests post the real form | 0.010 |
| 46 | `src/adapters/driving/http/history/handlers/history_tests.rs` `test_edit_history_form_roundtrip` | zero | JSON round trip of a form struct that only ever arrives URL-encoded; re-tests serde's derive | 0.011 |
| 47 | `src/adapters/driving/http/history/handlers/history_tests.rs` `test_edit_history_form_with_newlines` | zero | re-tests serde's derive on a one-field form struct; the HTTP tests post the real form | 0.011 |
| 48 | `src/adapters/driving/http/mod_tests.rs` `test_server_config_clone` | zero | re-tests the derived Clone of a two-field struct | 0.011 |
| 49 | `src/adapters/driving/http/mod_tests.rs` `test_server_config_custom_port` | zero | sets a struct field and reads it back; no engine code runs | 0.012 |
| 50 | `src/adapters/driving/http/mod_tests.rs` `test_server_config_debug` | zero | re-tests the derived Debug of a two-field struct | 0.012 |
| 51 | `src/adapters/driving/http/mod_tests.rs` `test_server_config_default_is_consistent` | zero | compares two calls of the same Default; test_server_config_default pins the actual values | 0.009 |
| 52 | `src/adapters/driving/http/mod_tests.rs` `test_server_config_max_port` | zero | sets a struct field and reads it back; no engine code runs | 0.010 |
| 53 | `src/adapters/driving/http/mod_tests.rs` `test_server_config_min_port` | zero | sets a struct field and reads it back; no engine code runs | 0.013 |
| 54 | `src/adapters/driving/http/templates_tests.rs` `test_markdown_to_html_basic_quote` | dominated | test_markdown_to_html_mixed_content asserts the same <q> wrap with text around it | 0.011 |
| 55 | `src/adapters/driving/http/templates_tests.rs` `test_markdown_to_html_blockquote` | dominated | view_models_tests.rs::test_markdown_to_html_blockquotes renders the same input and asserts more | 0.010 |
| 56 | `src/adapters/driving/http/templates_tests.rs` `test_markdown_to_html_bold` | dominated | test_markdown_to_html_mixed_markdown asserts the same <strong> wrap | 0.012 |
| 57 | `src/adapters/driving/http/templates_tests.rs` `test_markdown_to_html_italic` | dominated | test_markdown_to_html_mixed_markdown asserts the same <em> wrap | 0.012 |
| 58 | `src/adapters/driving/http/templates_tests.rs` `test_story_log_template_swipe_controls_on_last_input` | dominated | exact copy of test_story_log_template_swipe_controls_on_last_input_with_one_swipe; only the row text differs | 0.012 |
| 59 | `src/adapters/driving/http/view_models_tests.rs` `test_markdown_to_html_renders_mixed_elements` | dominated | test_markdown_to_html_headers and test_markdown_to_html_lists assert the same <h1> and <ul> | 0.011 |
| 60 | `src/application/ports/text_checker_tests.rs` `trait_dispatch_between_impls` | zero | exercises only Rust trait-object dispatch over three test stubs; no engine code runs | 0.011 |
| 61 | `src/bootstrap/run_tests.rs` `test_ensure_presets_creates_quantifier_preset` | dominated | test_ensure_presets_both_types seeds a quantifier preset file the same way and checks its id | 0.102 |
| 62 | `src/domain/model/action_tests.rs` `test_parse_mixed_case_commands` | zero | text without a leading slash takes the same first branch of Action::parse as test_parse_free_action; case plays no part there | 0.011 |
| 63 | `src/domain/model/action_tests.rs` `test_parse_north_as_free_action` | zero | text without a leading slash takes the same first branch of Action::parse as test_parse_free_action | 0.010 |
| 64 | `src/domain/model/action_tests.rs` `test_parse_quoted_dialogue_free_action` | zero | text without a leading slash takes the same first branch of Action::parse as test_parse_free_action; quotes play no part there | 0.010 |
| 65 | `src/domain/model/agent_tests.rs` `test_agent_config_serde_roundtrip` | zero | round trip of a derived serde impl; test_agent_config_stored_with_a_backend_key_still_loads reads the stored form | 0.010 |
| 66 | `src/domain/model/game_tests.rs` `test_generate_game_name_increments` | dominated | test_generate_game_name_max_plus_one runs the same rule on a list that also has a gap (1, 3 -> 4) | 0.013 |
| 67 | `src/domain/model/history_cut_tests.rs` `test_a_history_that_fits_drops_nothing` | dominated | test_a_history_equal_to_the_space_drops_nothing makes the same assertions at the boundary, the stronger case | 0.010 |
| 68 | `src/domain/model/prompt_preset_tests.rs` `test_prompt_preset_serialization_roundtrip` | zero | test_prompt_preset_impersonate_serialization_roundtrip does the same serde round trip and also checks the type | 0.010 |
| 69 | `src/domain/model/trigger_tests.rs` `test_character_encounter_state_update` | zero | inserts into a HashMap field and reads it back; no engine code runs | 0.012 |
| 70 | `src/domain/model/trigger_tests.rs` `test_encounter_default` | zero | re-tests the derived Default of Encounter | 0.009 |
| 71 | `src/domain/model/trigger_tests.rs` `test_encounters_character_tracking` | zero | inserts into a HashMap field and reads it back; no engine code runs | 0.012 |
| 72 | `src/domain/model/trigger_tests.rs` `test_encounters_default` | zero | re-tests the derived Default of Encounters | 0.012 |
| 73 | `src/domain/model/utils/game_rules_tests.rs` `game_rules_times_met_before_encounters` | dominated | test_state_mutation_order runs the same first-encounter step and asserts the same fired Trigger and times_met == 1 | 0.015 |
| 74 | `src/domain/model/world_tests.rs` `test_starting_scenario_serde_roundtrip` | zero | round trip of a derived serde impl; scenario_tests.rs pins the read form and the written key | 0.012 |
| 75 | `src/error_tests.rs` `test_llm_failure_into_engine_error` | zero | a one-line From impl; every LLM-failure test that goes through `?` exercises it | 0.012 |
| 76 | `src/error_tests.rs` `test_narrative_failure_into_engine_error` | zero | a one-line From impl; every narration-failure test that goes through `?` exercises it | 0.015 |
| 77 | `src/utils/cli_tests.rs` `test_scan_worlds_missing_dir` | dominated | despite its name it creates the folder first, so it repeats test_list_available_worlds_empty | 0.011 |
| 78 | `tests/http/requires_migration/games_fragment_handlers.rs` `test_list_games_fragment_returns_html` | dominated | test_list_games_fragment_shows_active_game fetches the same part and asserts a game item inside it | 0.093 |
| 79 | `tests/storage/preset_storage.rs` `test_get_preset_quantifier_type` | dominated | test_save_preset_insert_quantifier is the same save, get and type check | 0.069 |
| 80 | `tests/storage/preset_storage.rs` `test_preset_with_long_content` | dominated | SQLite TEXT has no length limit to guard; the other content tests do the same round trip | 0.079 |
| 81 | `tests/storage/preset_storage.rs` `test_save_preset_refuses_duplicate_name_in_same_category` | dominated | the test_sqlite_ twin is the same body on the same SQLite :memory: store | 0.079 |
| 82 | `tests/storage/preset_storage.rs` `test_save_preset_update_preserves_id` | dominated | it reads the preset back by that same id, so the id assertion repeats the lookup; test_save_preset_update_existing does the same upsert | 0.063 |
| 83 | `tests/storage/world_storage.rs` `test_create_world_after_delete_does_not_reuse_id` | dominated | the test_sqlite_ twin is the same body on the same SQLite :memory: store | 0.078 |
| 84 | `tests/storage/world_storage.rs` `test_create_world_duplicate_key_refused` | dominated | the test_sqlite_ twin is the same body on the same SQLite :memory: store | 0.082 |
| 85 | `tests/storage/world_storage.rs` `test_delete_world_drops_its_characters` | dominated | the test_sqlite_ twin is the same body on the same SQLite :memory: store | 0.083 |
| 86 | `tests/storage/world_storage.rs` `test_seed_world_keeps_id_and_dependents` | dominated | the test_sqlite_ twin is the same body on the same SQLite :memory: store | 0.063 |

## Keep verdicts, by reason

Each group gives its reason once, then names its tests by test file. `verdicts.tsv` holds the same verdicts one row per test.

### Spec-scenario tag (332)

The test carries a `// [file] SCENARIO: n.m` tag. `scripts/validate_feature_spec.py` needs a tag on each declared scenario, so the test stays while its scenario stays.

<details><summary>The 332 tests</summary>

- `tests/http/actions.rs`: `test_a_move_between_two_map_rooms_with_the_same_name_shows_no_room_http`, `test_a_preview_send_dispatches_and_answers_nothing`, `test_action_succeeds_one_narration_idle_http`, `test_action_without_a_quantifier_agent_keeps_characters_http`, `test_async_action_sequence_then_retry_http`, `test_bare_slash_impersonate_produces_input_http`, `test_delayed_llm_completes_without_deadlock_http`, `test_empty_command_continuation_no_input_http`, `test_failing_narrator_sets_failed_status_http`, `test_input_persisted_before_narration_http`, `test_moving_narration_shows_the_room_it_arrives_in_http`, `test_narration_that_names_the_current_room_shows_no_room_http`, `test_no_trigger_character_produces_narration_no_event_http`, `test_nonexistent_room_sets_failed_status_http`, `test_quantifier_character_fires_trigger_http`, `test_quantifier_transport_failure_completes_action_and_keeps_characters_http`, `test_sequential_execute_retry_execute_http`, `test_slash_guide_does_not_persist_input_http`, `test_slash_impersonate_produces_input_http`, `test_three_actions_in_sequence_http`, `test_trigger_continuation_reruns_quantifier_detects_new_character_http`, `test_trigger_does_not_refire_on_second_encounter_http`, `test_two_added_rooms_with_the_same_name_show_one_room_name_http`
- `tests/http/answer_words.rs`: `test_a_busy_refusal_names_what_was_not_done_on_each_config_save_during_an_autoplay_run`, `test_a_busy_refusal_names_what_was_not_done_on_each_route_that_a_job_refuses`, `test_a_form_post_with_no_content_type_answers_415_with_the_words_of_its_route`, `test_a_message_that_is_not_a_number_answers_422_with_the_words_of_its_route`, `test_a_stale_game_refusal_names_what_was_not_done_on_each_game_bound_route`, `test_each_row_of_the_words_table_words_its_route`, `test_the_second_line_of_a_failed_answer_holds_only_the_engine_text`
- `tests/http/autoplay/fragments.rs`: `test_while_a_run_holds_the_game_its_config_controls_render_disabled`, `test_while_a_run_holds_the_game_next_swipe_renders_disabled`, `test_while_a_run_holds_the_game_retrigger_renders_disabled`, `test_while_a_run_holds_the_game_the_story_log_renders_its_controls_disabled`
- `tests/http/autoplay/run.rs`: `test_a_bad_budget_answers_400_also_on_a_busy_game`, `test_a_delete_of_the_game_ends_its_run`, `test_a_failed_options_run_writes_its_options_failure_and_the_run_goes_on`, `test_a_reset_of_the_game_ends_its_run`, `test_a_run_goes_on_when_the_client_switches_the_active_game`, `test_a_run_on_a_fresh_game_plays_its_cycles_and_the_game_is_then_idle`, `test_a_run_on_a_game_with_an_old_failure_line_plays_its_whole_budget_and_clears_the_line`, `test_a_run_whose_last_message_is_an_unanswered_input_starts_with_a_continue`, `test_a_run_whose_quantifier_fails_at_each_attempt_plays_its_whole_budget`, `test_a_run_whose_start_state_cannot_be_read_ends_with_the_failure_line_of_that_record`, `test_a_run_whose_story_cannot_be_read_ends_with_the_failure_line_of_the_story`, `test_a_start_on_a_busy_game_answers_still_thinking`, `test_a_start_on_a_game_that_a_run_holds_answers_still_thinking`, `test_a_start_with_no_cycles_field_runs_with_a_budget_of_ten`, `test_a_stop_between_two_jobs_of_a_run_ends_the_run`, `test_a_stop_during_a_job_of_a_run_ends_the_run`, `test_a_trigger_in_a_continue_job_adds_its_event_narration_to_the_cycle`, `test_a_trigger_in_an_impersonate_job_answers_the_input_and_ends_the_cycle`, `test_an_action_after_a_stop_between_two_jobs_keeps_the_game_when_the_stopped_run_comes_to_its_next_job`, `test_the_run_that_a_stop_ended_starts_no_job_on_the_game_of_the_run_that_started_after_it`, `test_while_a_run_holds_the_game_the_config_writes_are_refused_and_the_config_stays`
- `tests/http/changes.rs`: `test_a_change_of_the_step_of_a_run_moves_the_busy_state_and_not_the_games_list`, `test_a_message_saved_in_a_game_that_is_not_active_moves_the_games_list`, `test_a_read_moves_no_number`, `test_a_save_of_the_settings_moves_the_settings_only`, `test_a_save_that_fails_moves_no_number`, `test_a_transaction_whose_later_write_fails_moves_none_of_its_own_numbers`, `test_changes_answer_holds_the_server_id_the_game_and_a_number_for_each_kind`, `test_the_revision_goes_up_with_every_number_that_moves_and_stays_with_none`, `test_the_server_id_is_the_same_in_one_server_and_differs_between_two`, `test_the_start_and_the_end_of_an_autoplay_run_move_the_busy_state_and_the_games_list`
- `tests/http/dashboard.rs`: `status_read_fails`, `status_with_no_active_game`, `stop_dock_read_fails`, `stop_with_no_active_game`, `test_a_game_with_a_failure_line_is_not_busy_so_its_action_controls_render_enabled`, `test_a_status_that_cannot_be_read_does_not_fail_the_action_controls`, `test_a_stop_of_an_idle_game_clears_its_failure_line`, `test_busy_status_answers_from_live_registry`, `test_every_referenced_icon_is_defined_once_by_the_shell`, `test_the_action_controls_render_send_and_autoplay_enabled_while_the_game_is_idle`, `test_the_debug_state_answers_500_on_a_storage_failure`, `test_the_dock_and_the_debug_endpoint_answer_from_the_live_registry`, `test_while_a_job_runs_send_renders_as_a_generating_indicator_and_autoplay_renders_disabled`, `test_with_no_active_game_the_action_controls_render_as_for_an_idle_game`
- `tests/http/failure_display.rs`: `job_read_names_record_accept_start_state`, `job_read_names_record_preset`, `job_read_names_record_story_and_saved_state`, `preset_game_read_fails`, `state_update_refused`, `test_a_failed_request_is_not_a_failed_load`, `test_a_failure_line_that_cannot_be_saved_leaves_the_game_idle_with_no_failure_line`, `test_degraded_role_raises_header_banner_and_clears_on_recovery`, `test_degraded_trigger_role_raises_the_banner`, `test_empty_answer_keeps_its_own_line_clamps`, `test_failed_panel_loads_answer_non_2xx_with_an_error_fragment`, `test_generation_error_clamps_with_raw_text_in_disclosure`, `test_missing_preset_failure_clamps_with_the_missing_data_line`, `test_save_failure_clamps_with_the_save_line_and_saves_no_narration`, `test_spent_token_budget_clamps_with_its_own_line`
- `tests/http/games_config.rs`: `test_a_config_save_with_a_rejected_value_answers_400_http`, `test_mode_switch_failure_surfaces_500_error_span_http`, `test_presets_save_failure_surfaces_500_error_span_http`
- `tests/http/games_create.rs`: `test_create_game_handler`, `test_create_game_handler_unknown_persona_key`, `test_create_game_handler_unknown_world_key`
- `tests/http/games_delete.rs`: `test_a_delete_while_a_job_holds_the_game_answers_success_and_leaves_the_active_game_idle`, `test_delete_game_answers_nothing_and_the_panel_shows_the_empty_state_after_the_last`, `test_delete_game_handler_active_game`, `test_delete_game_handler_success`, `test_delete_game_handler_unknown_id_is_idempotent`
- `tests/http/games_fragment.rs`: `test_games_fragment_is_the_panel_content_with_stable_row_ids_http`, `test_games_fragment_lists_only_other_saved_games_http`, `test_games_fragment_lists_other_saved_games_http`, `test_games_fragment_renders_posture_controls_http`, `test_new_game_form_has_no_form_when_no_world_exists`, `test_rename_form_is_a_dialog_fragment_with_the_display_name`, `test_rename_form_of_an_unknown_game_is_refused`
- `tests/http/games_pages.rs`: `test_a_list_of_50_saved_games_is_one_page_with_no_pager`, `test_a_page_past_the_end_shows_the_last_page`, `test_the_first_page_lists_50_saved_games_and_offers_the_next_page`, `test_the_last_page_lists_the_games_that_remain_and_offers_the_previous_page`
- `tests/http/games_rename.rs`: `test_rename_game_answers_nothing_and_updates_display_name_in_header_and_fragment`, `test_rename_game_blank_display_name_is_rejected`
- `tests/http/games_switch.rs`: `test_switch_game_handler_not_found`, `test_switch_game_handler_success`, `test_switch_the_storage_rejects_keeps_the_active_game_http`
- `tests/http/llm_messages.rs`: `test_failed_attempt_survives_a_later_success_http`, `test_llm_message_record_of_a_missing_id_is_a_404_http`, `test_llm_message_record_shows_the_messages_of_the_payload_http`, `test_llm_messages_list_sends_a_header_for_each_attempt_http`
- `tests/http/narrator_mode.rs`: `test_if_world_game_inherits_posture_and_bundle_http`, `test_impersonate_works_in_if_game_http`, `test_mode_switch_renders_if_bundle_and_nudges_perspective_http`, `test_mode_switch_retargets_system_preset_http`
- `tests/http/options.rs`: `options_after_event_text_save_failed`, `options_after_state_save_failed`, `test_a_dangling_options_slot_ends_the_job_with_the_settings_failure_http`, `test_a_job_that_fails_before_its_narration_keeps_the_options_failure_http`, `test_always_on_generates_after_narration_turn_http`, `test_always_on_without_an_agent_empties_set_and_reports_http`, `test_failed_always_on_options_run_clears_set_and_reports_http`, `test_failed_options_run_keeps_prior_set_http`, `test_mode_switch_keeps_offered_set_http`, `test_narration_turn_clears_offered_set_http`, `test_narration_turn_clears_the_options_failure_http`, `test_new_options_replace_set_without_history_http`, `test_numbered_list_response_parses_http`, `test_on_demand_options_render_in_dock_http`, `test_on_demand_options_without_an_agent_reports_unavailable_http`, `test_options_run_follows_a_failed_event_narration_http`, `test_options_work_in_if_mode_http`, `test_using_offered_option_submits_as_input_http`
- `tests/http/prompt_presets.rs`: `test_activate_if_only_preset_via_if_mode_populates_if_bundle`, `test_activate_missing_preset_returns_error`, `test_activate_refuses_preset_not_allowed_for_mode`, `test_allowed_modes_duplicate_edit_save_chain_http`, `test_create_preset_case_and_space_variant_is_refused`, `test_create_preset_duplicate_name_in_category_is_refused`, `test_create_preset_invalid_type_returns_error`, `test_create_preset_missing_type_returns_422`, `test_create_preset_reports_save_failure`, `test_create_preset_same_name_in_another_category_is_allowed`, `test_create_quantifier_preset_renders_panel`, `test_create_system_preset_renders_panel`, `test_delete_default_preset_returns_error`, `test_delete_missing_preset_returns_error`, `test_delete_non_default_preset_returns_empty_body`, `test_delete_preset_storage_failure_answers_non_2xx_and_keeps_the_preset`, `test_delete_refuses_a_preset_referenced_as_a_mode_default`, `test_delete_refuses_the_active_options_default`, `test_duplicate_missing_preset_returns_error`, `test_duplicate_preset_renders_panel_with_copy`, `test_duplicate_same_preset_twice_yields_distinct_copies`, `test_panel_gates_activation_buttons_by_allowed_modes`, `test_prompt_preset_add_form_of_an_unknown_type_is_refused`, `test_prompt_preset_edit_form_default_returns_error`, `test_prompt_preset_edit_form_missing_returns_error`, `test_prompt_preset_view_form_missing_returns_error`, `test_prompt_presets_add_controls_open_the_dialog`, `test_prompt_presets_panel_renders_full_surface`, `test_prompt_presets_panel_renders_options_section`, `test_update_default_preset_returns_error`, `test_update_missing_preset_returns_error`, `test_update_preset_ignores_form_preset_type`, `test_update_preset_keeps_its_own_name`, `test_update_preset_renders_card_with_new_name`, `test_update_preset_storage_failure_answers_non_2xx_and_keeps_the_preset`
- `tests/http/races.rs`: `test_a_job_goes_on_for_its_own_game_while_another_game_is_active`, `test_a_stopped_job_writes_nothing_and_the_next_job_saves_its_own_text`, `test_action_while_job_runs_is_refused_http`, `test_edit_and_delete_while_job_runs_are_refused`, `test_options_while_job_runs_is_refused_http`, `test_reset_while_job_runs_keeps_only_the_new_game_opening`, `test_swipe_switch_while_job_runs_is_refused`, `test_the_busy_refusal_comes_before_the_other_checks_of_a_swipe_switch`, `test_the_busy_refusal_comes_before_the_other_checks_of_an_edit_and_a_delete`, `test_the_event_narration_call_uses_the_preset_active_when_it_runs`, `test_two_actions_at_the_same_moment_save_one_input_http`
- `tests/http/reset.rs`: `test_reset_answers_nothing_and_makes_a_new_game_active_http`, `test_reset_clears_history_http`, `test_reset_then_execute_works_http`, `test_reset_with_no_active_game_answers_400_http`
- `tests/http/retrigger.rs`: `test_retrigger_concurrent_generation_returns_still_thinking_http`, `test_retrigger_creates_new_event_narration_no_rollback_http`, `test_retrigger_does_not_move_the_player_http`, `test_retrigger_last_message_is_a_typed_input_returns_400_http`, `test_retrigger_last_message_is_event_continuation_returns_400_http`, `test_retrigger_no_event_record_returns_400_http`, `test_retrigger_no_game_context_returns_400_http`, `test_retrigger_sends_the_rendered_direction_to_the_model_http`, `test_retrigger_trigger_narration_failure_sets_failed_http`
- `tests/http/screen.rs`: `test_a_header_that_names_no_game_is_refused_and_a_read_ignores_the_header`, `test_a_request_without_the_header_or_with_the_active_game_acts_on_the_active_game`, `test_a_stale_game_header_is_refused_on_each_game_bound_route`, `test_a_stale_stop_does_not_stop_the_job_of_the_active_game`, `test_every_post_route_answers_with_the_revision_stamp`, `test_the_revision_stamp_of_an_answer_is_the_stamp_after_its_write`
- `tests/http/screen_load.rs`: `test_a_missing_unknown_or_repeated_part_name_answers_400_and_renders_nothing`, `test_a_part_whose_read_fails_answers_the_failure_of_that_read_not_a_configuration_error`, `test_a_screen_carries_the_revision_of_the_changes_route_and_a_write_moves_it`, `test_a_screen_load_answers_one_template_for_each_named_part_in_the_order_asked`, `test_one_part_that_fails_to_render_fails_the_whole_screen`, `test_the_worlds_part_fails_when_the_games_that_it_counts_cannot_be_read`
- `tests/http/settings.rs`: `test_connection_add_case_and_space_variant_is_refused`, `test_connection_add_duplicate_name_is_refused`, `test_connection_add_unknown_provider_answers_non_2xx`, `test_connection_add_with_an_invalid_form_names_the_typed_name`, `test_connection_edit_failure_names_the_typed_name`, `test_connection_edit_keeps_its_own_name`, `test_connection_edit_unknown_provider_answers_non_2xx`, `test_connection_edit_with_an_invalid_form_names_the_typed_name`, `test_connection_forms_answer_dialog_fragments`, `test_delete_connection_used_by_a_role_is_refused`, `test_failed_settings_panel_load_reports_inside_the_panel`, `test_failed_text_check_save_answers_non_2xx_and_swaps_no_card`, `test_options_connection_slot_decides_the_options_call_model`, `test_panel_controls_swap_nothing_into_the_panel`, `test_quantifier_role_select_applies_at_once`, `test_role_rows_connection_rows_and_the_text_check_card_hold_no_error_slot`, `test_role_rows_show_each_roles_health`, `test_saved_connection_test_reports_success_and_records_nothing`, `test_settings_panel_renders_the_sub_tabs_and_role_rows`, `test_unknown_connection_edit_form_answers_not_found_and_opens_no_dialog`
- `tests/http/settings_connection_form.rs`: `test_adding_a_connection_stores_the_chosen_reasoning_effort`, `test_connection_context_window_applies_from_the_next_narration`, `test_edit_that_changes_the_provider_keeps_an_explicit_context_window`, `test_empty_context_window_field_uses_the_provider_default`, `test_empty_history_field_stores_no_history_size`, `test_empty_provider_order_field_stores_no_order`, `test_empty_reasoning_effort_field_stores_no_effort`, `test_form_connection_test_hands_the_typed_reasoning_effort_to_the_provider`, `test_history_size_that_is_not_a_positive_whole_number_is_refused`, `test_provider_order_field_stores_the_typed_order`, `test_unknown_reasoning_effort_is_refused`
- `tests/http/story_log.rs`: `test_a_delete_that_names_a_message_that_is_not_the_last_is_refused`, `test_delete_input_then_retry_fails_gracefully_http`, `test_delete_last_between_actions_http`, `test_delete_last_in_a_long_story_removes_the_entry_the_player_sees`, `test_delete_mid_sequence_http`, `test_delete_removes_entry_from_fragment_http`, `test_edit_answers_nothing_and_the_log_shows_the_new_text_http`, `test_edit_of_an_unknown_message_is_refused_http`, `test_in_a_long_story_the_oldest_entry_shows_its_room`, `test_story_log_fragment_declares_no_log_container`, `test_story_log_icon_buttons_have_accessible_names`, `test_story_log_shows_the_text_while_the_analysis_holds_the_job`, `test_the_story_log_of_a_long_story_ends_at_the_last_message`, `test_the_story_log_offers_retrigger_on_an_impersonate_input`, `test_the_story_log_sends_its_requests_through_htmx_and_renders_the_edit_controls`
- `tests/http/story_memory.rs`: `test_a_cut_over_one_call_makes_several_writer_calls_before_the_narration`, `test_a_cut_writes_a_memory_entry_before_the_narration`, `test_a_delete_of_the_last_message_gives_the_older_entries_back`, `test_a_failed_writer_keeps_the_earlier_memory_entries`, `test_a_history_inside_its_space_shows_no_story_memory`, `test_a_later_cut_gives_the_writer_the_last_entry_and_only_the_uncovered_messages`, `test_a_memory_entry_cut_off_at_the_limit_on_both_tries_keeps_the_earlier_one`, `test_a_retry_shows_the_entries_of_the_messages_before_the_last_message`, `test_a_swipe_switch_gives_the_entries_of_that_swipe_back`, `test_a_writer_call_that_fails_once_is_tried_again`, `test_an_action_that_drops_no_new_message_shows_the_memory_entries_again`, `test_one_cut_writes_at_most_one_history_space`, `test_the_event_narration_call_shows_the_story_memory`, `test_the_impersonate_call_shows_the_story_memory`
- `tests/http/swipe_new.rs`: `test_event_retry_after_retrigger_adds_a_swipe_http`, `test_event_retry_does_not_carry_the_previous_swipes_encounter_http`, `test_event_retry_does_not_move_the_player_http`, `test_event_retry_keeps_the_room_name_off_the_event_swipe_http`, `test_event_retry_matches_with_a_prior_swipe_switch_http`, `test_event_retry_replaces_event_narration_with_new_swipe_http`, `test_event_retry_trigger_narration_failure_sets_failed_http`, `test_failed_retry_does_not_roll_the_movement_back_http`, `test_retry_completes_when_quantifier_returns_no_movement_http`, `test_retry_concurrent_generation_returns_still_thinking_http`, `test_retry_empty_narration_sets_failed_http`, `test_retry_llm_failure_sets_failed_http`, `test_retry_no_game_context_returns_400_http`, `test_retry_of_a_bare_impersonate_runs_http`, `test_retry_preserves_input_message_http`, `test_retry_re_impersonate_generates_input_swipe_http`, `test_retry_re_impersonate_preserves_record_http`, `test_retry_reevaluates_triggers_http`, `test_retry_replaces_narration_with_new_swipe_http`, `test_retry_reruns_quantifier_moves_player_http`, `test_retry_room_not_found_sets_failed_http`, `test_retry_swipe_without_movement_shows_no_room_http`, `test_retry_that_names_a_message_that_is_not_the_last_is_refused_http`, `test_retry_that_wrote_its_narration_keeps_that_world_http`, `test_retry_typed_input_generates_input_swipe_http`, `test_retry_uses_edited_input_text_http`
- `tests/http/swipe_switch.rs`: `test_switch_swipe_clears_the_failure_line_and_the_options_failure_http`, `test_switch_swipe_drops_the_offered_option_set_http`, `test_switch_swipe_gives_back_the_state_of_that_swipe_http`, `test_switch_swipe_leaves_the_game_idle_http`, `test_switch_swipe_on_a_message_that_is_not_the_last_is_refused_http`, `test_switch_swipe_past_the_last_swipe_is_refused_http`
- `tests/http/visual_sidebar.rs`: `test_visual_sidebar_escapes_character_name_label_http`, `test_visual_sidebar_shows_character_name_label_http`
- `tests/http/worlds.rs`: `test_unknown_world_edit_form_answers_not_found_and_opens_no_dialog_http`, `test_world_create_existing_key_is_refused_http`, `test_world_create_storage_failure_renders_error_fragment_http`, `test_world_create_with_scenarios_that_do_not_parse_names_the_typed_name_http`, `test_world_delete_refusal_pluralises_the_game_count_http`, `test_world_delete_removes_a_world_with_no_games_http`, `test_world_delete_storage_failure_renders_error_fragment_http`, `test_world_posture_autosave_returns_saved_span_http`, `test_world_posture_invalid_value_returns_error_span_http`, `test_world_posture_storage_failure_returns_500_http`, `test_world_posture_unknown_world_returns_bad_request_http`, `test_world_row_shows_a_shortened_description_http`, `test_world_update_of_a_gone_world_names_the_typed_name_http`, `test_world_update_options_toggle_checkbox_grammar_http`, `test_world_update_partial_posture_merges_per_field_http`, `test_world_update_storage_failure_names_the_typed_name_http`, `test_world_update_unknown_posture_value_falls_back_to_default_http`, `test_world_update_with_a_map_that_does_not_parse_names_the_typed_name_http`, `test_world_update_with_scenarios_that_do_not_parse_names_the_typed_name_http`, `test_world_update_without_posture_fields_preserves_posture_http`

</details>

### Property test (10)

A property test checks a rule over many generated inputs; a mutant samples one break.

<details><summary>The 10 tests</summary>

- `src/adapters/driven/llm/transport/utils/response_tests.rs`: `prop_a_failed_answer_keeps_a_head_of_its_body_whatever_the_characters`
- `src/application/prompting/assembler_tests.rs`: `prop_the_overflow_guard_fits_the_input_limit_for_messages_of_mixed_lengths`
- `src/domain/model/utils/game_rules_tests.rs`: `prop_a_character_that_enters_or_leaves_keeps_the_state_consistent`, `prop_a_one_shot_trigger_fires_at_most_once`, `prop_a_room_limited_trigger_fires_only_in_its_room`, `prop_a_trigger_never_breaks_the_state`, `prop_one_state_fires_the_same_trigger_on_every_read_of_the_world`, `prop_the_step_keeps_the_state_consistent`, `prop_the_step_preserves_the_mutation_order`, `prop_times_met_rises_by_exactly_one_on_each_entry_and_never_otherwise`

</details>

### HTTP contract, untagged (tier 1) (64)

An untagged `tests/http/` test reads the answer of the real router: status, fragment text, headers. Ticket 21 decides the fate of `requires_migration/`; this list does not pre-empt it.

<details><summary>The 64 tests</summary>

- `tests/http/requires_migration/connections.rs`: `test_add_connection_openrouter`, `test_add_connection_with_single_user_message`, `test_delete_connection`, `test_delete_connection_not_found`, `test_edit_connection`, `test_edit_connection_form`, `test_edit_connection_form_has_single_user_message_checkbox`, `test_edit_connection_form_not_found`, `test_edit_connection_not_found`, `test_edit_connection_preserves_single_user_message`, `test_set_narrator`, `test_set_narrator_not_found`, `test_set_quantifier`
- `tests/http/requires_migration/core.rs`: `test_reset_handler_failure_returns_internal_server_error`
- `tests/http/requires_migration/debug.rs`: `test_debug_backend_returns_json`, `test_debug_is_busy_returns_false_by_default`, `test_debug_state_endpoint_includes_all_documented_fields`, `test_debug_state_endpoint_returns_json`
- `tests/http/requires_migration/fragment.rs`: `test_action_async_inventory`, `test_action_handler_accepts_command`, `test_action_handler_empty_command`, `test_basic_fragments_return_html`, `test_create_game_with_invalid_world_key`, `test_create_game_with_world_key`, `test_delete_history_handler_empty`, `test_delete_history_handler_success`, `test_edit_history_handler_not_found`, `test_edit_history_handler_success`, `test_header_fragment_displays_game_title`, `test_header_fragment_has_no_hardcoded_connection_status`, `test_list_games_fragment_escapes_html`, `test_list_games_fragment_populated`, `test_list_games_fragment_shows_world_badge`, `test_list_games_fragment_storage_error`, `test_reset_busy_handler`, `test_reset_handler_success`, `test_story_log_fragment_renders_action_buttons_after_actions`, `test_switch_swipe_handler_concurrent`, `test_switch_swipe_handler_success`, `test_visual_sidebar_renders_room_image`
- `tests/http/requires_migration/games_fragment_handlers.rs`: `test_list_games_fragment_empty_list`, `test_list_games_fragment_shows_active_game`
- `tests/http/requires_migration/index_handler.rs`: `test_index_handler_returns_dashboard`
- `tests/http/requires_migration/server_impl_wiring.rs`: `run_server_binds_and_accepts_connections`, `run_server_propagates_bind_error_for_occupied_port`
- `tests/http/requires_migration/text_check.rs`: `test_action_check_auto_check_disabled`, `test_action_check_disabled_forwards_to_action`, `test_action_check_empty_command`, `test_action_check_finds_issues`, `test_action_check_no_issues`, `test_async_action_saves_input_to_story_log_with_sqlite`
- `tests/http/requires_migration/worlds_fragment_handlers.rs`: `test_create_world_handler_invalid_map_json`, `test_create_world_handler_invalid_scenarios_json`, `test_create_world_handler_missing_key`, `test_create_world_handler_valid_data`, `test_edit_world_form_handler_not_found`, `test_list_worlds_fragment_returns_html`, `test_list_worlds_fragment_shows_world_count`, `test_new_world_form_handler_has_no_persona_dropdown`, `test_update_world_clears_default_scenario_id_when_scenario_removed`, `test_update_world_handler_invalid_json`, `test_update_world_handler_not_found`, `test_update_world_handler_valid_data`, `test_update_world_partial_posture_preserves_unsent_fields`

</details>

### Storage adapter contract (127)

A `tests/storage/` test runs the real SQLite adapter; tests/STRATEGY.md names this folder as the home of these tests.

<details><summary>The 127 tests</summary>

- `tests/storage/changes.rs`: `a_committed_unit_raises_each_kind_of_its_writes_once`, `a_dock_write_raises_options_only`, `a_failed_write_call_raises_nothing`, `a_read_raises_nothing`, `a_snapshot_names_its_game_and_a_new_game_reads_as_zeros`, `a_successful_write_call_raises_its_kind`, `a_unit_raises_nothing_before_its_commit`, `a_unit_raises_the_numbers_of_its_own_game_only`, `a_unit_whose_later_write_fails_raises_nothing`, `a_write_of_the_failure_line_raises_the_busy_state_only`, `the_server_id_is_stable_for_one_storage_and_differs_between_two`
- `tests/storage/games_pages_storage.rs`: `a_failed_page_read_and_a_failed_count_return_the_error`, `the_limit_and_the_offset_cut_the_ordered_list`, `the_page_and_the_count_leave_out_the_active_game`, `the_page_lists_the_newest_first_and_breaks_a_tie_by_the_greater_id`
- `tests/storage/llm_message_storage.rs`: `test_sqlite_empty_list`, `test_sqlite_error_message_preserved`, `test_sqlite_get_returns_the_stored_record_and_none_for_a_missing_id`, `test_sqlite_global_cap_prunes_oldest`, `test_sqlite_list_latest_limit`, `test_sqlite_save_and_list`, `test_sqlite_whole_window_holds_every_roles_newest_attempt`
- `tests/storage/preset_storage.rs`: `test_a_negative_option_count_is_a_parse_error`, `test_allowed_modes_round_trip`, `test_concurrent_save_preset_admits_exactly_one_name`, `test_count_games_using_preset_counts_each_game_once`, `test_delete_preset_clears_from_list`, `test_delete_preset_existing`, `test_delete_preset_nonexistent`, `test_delete_preset_only_deletes_target`, `test_get_preset_found`, `test_get_preset_not_found`, `test_get_preset_returns_all_fields`, `test_get_preset_system_type`, `test_list_presets_does_not_return_other_type`, `test_list_presets_empty`, `test_list_presets_lists_the_newest_save_first`, `test_list_presets_quantifier_only`, `test_list_presets_system_only`, `test_preset_list_filtered_by_type_across_operations`, `test_preset_upsert_multiple_times`, `test_preset_with_empty_optional_fields`, `test_preset_with_special_characters`, `test_preset_with_unicode_content`, `test_save_preset_insert_new`, `test_save_preset_insert_quantifier`, `test_save_preset_overwrites_the_parameters_of_a_stored_preset`, `test_save_preset_roundtrips_the_generation_parameters_and_the_option_count`, `test_save_preset_update_changes_type`, `test_save_preset_update_existing`, `test_save_preset_update_toggles_default`, `test_save_preset_with_default_flag_false`, `test_save_preset_with_default_flag_true`, `test_sqlite_list_presets_ordered_by_updated_at_desc`, `test_sqlite_opens_database_holding_preexisting_duplicate_names`, `test_sqlite_save_preset_refuses_duplicate_name_in_same_category`
- `tests/storage/story_storage.rs`: `a_cleared_dock_record_keeps_its_row`, `a_cleared_failure_line_reads_back_as_none`, `a_delete_of_the_message_removes_its_memory_entries`, `a_deleted_message_leaves_the_story`, `a_dock_stored_in_the_notice_column_still_loads`, `a_failed_read_names_its_method_in_the_database_error`, `a_memory_entry_write_to_another_game_message_is_refused`, `a_message_with_no_swipe_is_a_load_error`, `a_state_read_of_another_game_is_refused`, `a_story_of_empty_text_answers_that_it_has_none`, `a_story_with_text_answers_that_it_has_some`, `a_swipe_state_is_written_with_the_old_keys`, `a_swipe_state_stored_with_the_old_keys_still_loads`, `a_swipe_state_stored_with_the_removed_story_memory_key_still_loads`, `a_swipe_the_story_does_not_hold_answers_none`, `an_edited_text_lands`, `an_entry_carries_the_active_swipe_and_its_headers`, `an_inserted_message_kind_reads_back_through_the_entries_read`, `tail_answers_none_for_a_game_with_no_message`, `tail_answers_the_last_message_with_all_its_swipes_and_the_count`, `tail_answers_the_state_before_the_last_message_with_its_swipe`, `the_active_swipe_of_a_message_reads_back`, `the_dock_record_carries_its_options_failure`, `the_dock_record_lands_whole_and_reads_back`, `the_entries_read_takes_the_newest_messages_before_a_message`, `the_failed_memory_entry_write_rolls_the_whole_unit_back`, `the_failed_state_update_rolls_the_whole_unit_back`, `the_failure_line_lands_on_the_game_and_reads_back`, `the_memory_entries_of_one_swipe_keep_their_written_order`, `the_memory_entries_read_holds_only_the_entries_of_its_game`, `the_memory_entries_read_takes_only_active_swipes_before_the_place`, `the_memory_entries_written_with_a_swipe_read_back_in_order_with_every_field`, `the_options_failure_only_write_keeps_the_offered_set`, `the_options_failure_only_write_with_no_dock_row_leaves_no_offered_set`, `the_state_a_unit_wrote_reads_back`, `the_stored_inputs_of_a_swipe_read_back`, `the_whole_story_reads_back_with_all_swipes`, `the_window_read_takes_the_newest_entries_oldest_first`
- `tests/storage/transaction_storage.rs`: `newest_game_of_world_breaks_a_tie_on_the_higher_id`, `newest_game_of_world_falls_back_to_updated_at`, `newest_game_of_world_ignores_other_worlds`, `newest_game_of_world_uses_the_newest_message`, `transaction_new_game_refuses_when_the_game_row_write_fails`, `transaction_new_game_rolls_back_when_a_later_write_fails`, `transaction_new_game_writes_the_game_row`, `tx_config_mode_leaves_the_tense_and_the_options_preset`, `tx_config_posture_leaves_the_mode_and_the_presets`, `tx_config_presets_leaves_the_mode_and_the_posture`, `tx_delete_game_removes_the_game_and_its_records`, `tx_rollback_leaves_no_row_when_the_second_write_fails`
- `tests/storage/world_storage.rs`: `test_create_world_with_full_data`, `test_delete_world_blocked_by_games`, `test_delete_world_no_games`, `test_delete_world_nonexistent_idempotent`, `test_delete_world_success`, `test_get_world_by_key_found`, `test_get_world_by_key_not_found`, `test_list_worlds_multiple`, `test_sqlite_create_world_after_delete_does_not_reuse_id`, `test_sqlite_delete_world_blocked_by_games`, `test_sqlite_delete_world_drops_its_characters`, `test_sqlite_get_world_found`, `test_sqlite_get_world_not_found`, `test_sqlite_list_worlds`, `test_sqlite_seed_world_idempotent`, `test_sqlite_seed_world_keeps_id_and_dependents`, `test_update_world`, `test_update_world_nonexistent_is_refused`, `test_world_stored_with_the_old_scenario_key_still_loads`, `test_world_with_empty_optionals`, `test_world_with_scenarios`

</details>

### Boot wiring (3)

A `tests/bootstrap/` test boots against the real data folder.

<details><summary>The 3 tests</summary>

- `tests/bootstrap/run_branches.rs`: `test_list_available_worlds_lists_seeded_worlds`, `test_run_persona_not_found_after_world_fallback`, `test_run_persona_not_found_errors_cleanly`

</details>

### Zero catches: the mock provider (10)

`mock.rs` is excluded from mutation in `.config/mutation.toml`, so no mutant can be caught here. The mock serves offline play and the browser tier.

<details><summary>The 10 tests</summary>

- `src/adapters/driven/llm/providers/mock_tests.rs`: `mock_backend_fail_first_n_then_succeeds`, `test_mock_backend_builders_compose`, `test_mock_backend_defaults_to_the_bare_model_name`, `test_mock_backend_reports_the_model_it_was_given`, `test_mock_complete`, `test_mock_complete_empty`, `test_mock_complete_per_call_responses`, `test_mock_options_canned_response_when_unseeded`, `test_mock_options_seeded_response_wins_over_canned`, `test_mock_options_with_fail_fails`

</details>

### Zero catches: template markup (16)

cargo-mutants does not mutate Askama templates. These tests are the only unit check of that markup.

<details><summary>The 16 tests</summary>

- `src/adapters/driving/http/prompt_presets/templates/prompt_presets_tests.rs`: `test_prompt_presets_template_has_add_forms`
- `src/adapters/driving/http/settings/templates/settings_tests.rs`: `test_connection_form_template_add_and_edit`, `test_connection_form_template_escapes_the_name`, `test_connection_form_template_shows_the_stored_context_window`, `test_narrator_badge_renders`, `test_quantifier_badge_renders`
- `src/adapters/driving/http/templates_tests.rs`: `test_header_template_escapes_html`, `test_header_template_has_no_hardcoded_connection_status`, `test_header_template_renders_game_name`, `test_options_dock_busy_disables_all_controls`, `test_options_dock_empty_set_renders_empty_body`, `test_options_dock_renders_escaped_option_rows`, `test_story_log_template_empty`, `test_visual_sidebar_no_image`, `test_visual_sidebar_with_characters`, `test_visual_sidebar_with_image`

</details>

### Zero catches: a serde attribute of a stored or data-file format (25)

A `#[serde(default)]`, `rename` or `skip_serializing_if` has no mutant. A wrong attribute breaks old databases or data files.

<details><summary>The 25 tests</summary>

- `src/adapters/driving/http/prompt_presets/handlers/prompt_presets_tests.rs`: `test_preset_form_urlencoded_defaults_flags_to_false`, `test_preset_form_urlencoded_parses_checked_flags`
- `src/adapters/driving/http/worlds/handlers/worlds_tests.rs`: `test_world_form_options_always_on_checkbox_grammar`
- `src/domain/model/character_tests.rs`: `test_character_card_relationships_deserialize`, `test_character_card_serde`, `test_player_card_serde`
- `src/domain/model/generation_parameters_tests.rs`: `parameters_read_from_a_json_object_with_missing_fields`
- `src/domain/model/map_tests.rs`: `test_map_serde`
- `src/domain/model/prompt_preset_tests.rs`: `serde_missing_parameters_and_option_count_default_to_unset`, `test_prompt_preset_deserialization_from_json`, `test_prompt_preset_impersonate_serialization_roundtrip`
- `src/domain/model/scenario_tests.rs`: `test_starting_scenario_serde`, `test_starting_scenario_serializes_its_characters_under_the_characters_key`
- `src/domain/model/settings_tests.rs`: `connection_json_with_reasoning_effort_reads_the_value`, `connection_json_with_unknown_reasoning_effort_fails`, `connection_json_without_reasoning_effort_reads_as_none`, `connection_without_reasoning_effort_does_not_serialize_the_field`, `mode_preset_registry_list_serde_round_trips`
- `src/domain/model/trigger_tests.rs`: `test_comparison_operator_serde`, `test_trigger_narration_serde`, `test_trigger_requirement_serde`, `test_trigger_serde_with_room_id`, `test_trigger_serde_without_room_id`
- `src/domain/model/world_tests.rs`: `test_world_card_deserializes_missing_top_level_starting_room_id`, `test_world_manifest_deserializes_missing_top_level_starting_room_id`

</details>

### Zero catches: an error text or error mapping (19)

Format strings and `From` impls give only unviable mutants. Some of these texts reach the player.

<details><summary>The 19 tests</summary>

- `src/adapters/driven/llm/transport/utils/response_tests.rs`: `test_api_error_body_is_an_http_failure`, `test_api_error_without_message_names_the_unknown_error`, `test_empty_choices_is_a_parse_error`, `test_malformed_json_is_a_parse_error`, `test_missing_choices_is_a_parse_error`, `test_null_message_is_a_parse_error`
- `src/adapters/driven/storage/mappers/llm_message_tests.rs`: `test_llm_message_with_error_roundtrip`
- `src/adapters/driving/http/error_tests.rs`: `validation_into_engine_error_keeps_the_reason_as_validation`
- `src/application/agents/quantifier/utils/orchestration_tests.rs`: `test_quantifier_low_confidence_then_error_fallback`
- `src/application/llm_recorder_tests.rs`: `complete_propagates_closure_save_error`, `complete_returns_provider_error_even_when_failure_save_fails`, `resolver_error_fails_the_call_instead_of_falling_back`
- `src/domain/model/state/generation_status_tests.rs`: `test_unlisted_error_is_other`
- `src/error_tests.rs`: `test_answer_too_long_display_names_the_size_limit`, `test_engine_error_display_not_found_variants`, `test_engine_error_from_io_error`, `test_internal_error_from_helper`, `test_llm_failure_display`, `test_narrative_failure_display`

</details>

### Zero catches: the code under test got only unviable mutants (48)

A function that returns a struct, an enum or a `Default` gets only unviable mutants (they do not compile). Zero catches says nothing about the value of the test.

<details><summary>The 48 tests</summary>

- `src/adapters/driven/storage/db_tests.rs`: `test_db_new_invalid_path`
- `src/adapters/driven/storage/mappers/llm_message_tests.rs`: `test_llm_message_roundtrip`
- `src/adapters/driven/utils/harper_tests.rs`: `lint_kind_to_issue_kind_maps_each_variant`
- `src/adapters/driving/http/mod_tests.rs`: `test_server_config_default`
- `src/adapters/driving/http/utils/view_mappers_tests.rs`: `games_per_world_empty_list_returns_empty_map`
- `src/application/agents/quantifier/prompt_tests.rs`: `test_quantifier_prompt_builder_token_budget`
- `src/application/agents/quantifier/utils/orchestration_tests.rs`: `test_quantifier_all_attempts_fail_fallback`
- `src/application/llm_recorder_tests.rs`: `provider_accessor_returns_injected_provider`, `resolver_is_consulted_on_every_call`
- `src/domain/model/action_tests.rs`: `test_parse_extra_whitespace`, `test_parse_free_action`, `test_parse_unknown_slash_falls_back_to_free_action_verbatim`
- `src/domain/model/agent_tests.rs`: `test_agent_config_stored_with_a_backend_key_still_loads`
- `src/domain/model/character_tests.rs`: `test_character_card_headshot_image`, `test_character_card_headshot_image_none`, `test_character_card_relationships_default_empty`, `test_player_card_headshot_image`
- `src/domain/model/generation_tests.rs`: `plan_action_no_story`, `plan_bare_impersonate`, `plan_guide_carries_the_direction`, `plan_impersonate_carries_the_direction`, `plan_retrigger_no_story`, `plan_retry_no_story`, `write_input_retry_not_analysed`, `write_the_record_of_each_kind`
- `src/domain/model/history_cut_tests.rs`: `test_leaving_messages_refuse_an_empty_slice`
- `src/domain/model/llm_backend_tests.rs`: `test_default_is_openrouter`, `test_selectable_providers_leave_out_mock`
- `src/domain/model/map_tests.rs`: `test_new_dynamic_room`
- `src/domain/model/message_tests.rs`: `test_message_new_generates_timestamp`
- `src/domain/model/prompt_preset_tests.rs`: `test_preset_type_try_from_system`
- `src/domain/model/quantifier_tests.rs`: `character_transitions_from_diff_both_empty`, `keeping_present_with_no_one_present_gives_the_empty_result`
- `src/domain/model/scenario_tests.rs`: `test_starting_scenario_optional_text`
- `src/domain/model/settings_tests.rs`: `an_empty_optional_slot_is_not_stored`, `narrator_mode_default_is_novel`, `narrator_mode_parse_or_default_falls_back_to_novel`, `seed_settings_turn_reasoning_off_for_every_deepseek_flash`, `settings_schema_reasoning_effort_enum_lists_every_effort`
- `src/domain/model/state/generation_status_tests.rs`: `test_a_named_failure_carries_its_kind_and_raw_text`
- `src/domain/model/state/swipe_state_tests.rs`: `starting_state_holds_the_starting_room_and_no_added_rooms`
- `src/domain/model/tail_tests.rs`: `current_at_names_the_active_swipe_of_the_last_message`, `current_state_is_none_when_the_active_swipe_is_missing`, `start_at_names_the_active_swipe_of_the_message_before_the_last_one`, `start_at_names_the_first_swipe_of_the_opening`
- `src/domain/model/template_tests.rs`: `template_vars_from_persona_defaults_to_third_person_past_tense`, `template_vars_new_defaults_option_count_to_three`, `template_vars_new_defaults_to_third_person_past_tense`

</details>

### Not dominated: its catches are split over several tests (175)

No single other test catches every mutant it catches. Deleting it loses no mutant only because two or more cover tests share its set.

<details><summary>The 175 tests</summary>

- `src/adapters/driven/llm/providers/chat_completions_tests.rs`: `chat_completions_complete_sends_each_part_as_one_message`, `chat_completions_gemma4_marker_is_for_ollama_only`, `chat_completions_ollama_closes_the_thinking_channel_of_a_gemma4_model`, `chat_completions_ollama_sends_no_key_and_no_app_title`, `chat_completions_opencode_go_sends_the_connection_id_and_agent_as_the_session`, `chat_completions_openrouter_sends_one_session_id_for_each_game`, `chat_completions_other_providers_send_no_session_id`, `chat_completions_provider_order_is_for_openrouter_only`
- `src/adapters/driven/llm/transport/utils/request_tests.rs`: `transport_system_prompt_goes_before_the_user_message`
- `src/adapters/driven/storage/characters_tests.rs`: `test_get_character_failure`, `test_list_characters_failure`, `test_seed_character_sqlite`
- `src/adapters/driven/storage/core_tests.rs`: `add_failure_reuses_map_does_not_nest`
- `src/adapters/driven/storage/llm_messages_tests.rs`: `test_list_latest_llm_messages_failure`, `test_save_llm_message_failure`
- `src/adapters/driven/storage/personas_tests.rs`: `test_get_persona_failure`, `test_list_personas_failure`, `test_seed_persona_idempotent`, `test_seed_persona_sqlite`
- `src/adapters/driven/storage/settings_tests.rs`: `test_save_then_get_settings_roundtrip_sqlite`
- `src/adapters/driven/storage/utils/plumbing_tests.rs`: `test_v19_defaults_posture_for_game_with_missing_world`, `test_v23_backfills_game_posture_from_world`, `test_v33_moves_the_response_length_into_the_system_presets_and_adds_the_slots`, `test_v34_adds_the_preset_parameters_and_option_count_and_keeps_the_rows`, `test_v35_adds_the_memory_entries_table_and_keeps_the_stored_story`
- `src/adapters/driven/storage/worlds_tests.rs`: `world_bundle_for_assembles_all_four_pieces`
- `src/adapters/driven/text_check/harper_text_checker_tests.rs`: `detects_two_unambiguous_misspellings`
- `src/adapters/driven/utils/harper_tests.rs`: `apply_suggestions_skips_an_inverted_span_and_applies_the_rest`
- `src/adapters/driving/http/builders/presets_tests.rs`: `test_preset_card_html_active_preset`, `test_preset_card_html_disallowed_mode_has_no_activate_button`
- `src/adapters/driving/http/error_tests.rs`: `engine_displayable_into_response_returns_400_with_engine_message`, `refused_into_engine_error_keeps_the_refusal_line_as_validation`
- `src/adapters/driving/http/games/handlers/games_tests.rs`: `test_posture_fragment_renders_preset_load_error_span`, `test_switch_game_mode_handler_answers_nothing_and_nudges`, `test_switch_game_mode_handler_invalid_mode_returns_error_span`, `test_switch_game_ok`, `test_update_game_posture_handler_invalid_value_returns_error_span`, `test_update_game_presets_handler_saves_selection`
- `src/adapters/driving/http/prompt_presets/handlers/prompt_presets_tests.rs`: `test_activate_nonexistent_preset_returns_error`, `test_activate_preset_does_not_update_memory_when_save_fails`, `test_activate_refuses_preset_not_allowed_for_mode`, `test_activate_with_mode_param_writes_that_modes_slot`, `test_activate_writes_novel_slot_for_allowed_preset`, `test_delete_default_preset_returns_error`, `test_delete_refuses_preset_referenced_as_any_mode_default`, `test_duplicate_preset_handler_not_found`, `test_duplicate_preset_storage_error_returns_error`, `test_save_preset_defaults_to_both_modes_when_form_omits_flags`, `test_save_preset_invalid_type_returns_error`, `test_update_default_preset_returns_error`, `test_update_preset_preserves_flags_when_form_omits_them`, `test_view_preset_form_handler_not_found`
- `src/adapters/driving/http/settings/handlers/settings_tests.rs`: `test_delete_connection_handler_cannot_delete_last`, `test_edit_connection_form_not_found`, `test_save_text_check_handler_disabled_clears_and_disables_checkbox`, `test_set_narrator_handler_not_found`
- `src/adapters/driving/http/settings/templates/settings_tests.rs`: `test_degraded_role_renders_the_details_disclosure_and_marks_the_subtab`
- `src/adapters/driving/http/templates_tests.rs`: `test_story_log_template_edit_path_hooks`
- `src/adapters/driving/http/utils/template_helpers_tests.rs`: `narrator_mode_options_mark_the_selected_mode`
- `src/adapters/driving/http/utils/view_models_tests.rs`: `render_quote_events_emits_q_tags_for_curly_quotes`
- `src/adapters/driving/http/worlds/handlers/worlds_tests.rs`: `test_update_world_handler_flips_options_always_on_from_form`, `test_world_posture_invalid_value_renders_error_and_mutates_nothing`, `test_world_posture_omitted_field_keeps_stored_value`
- `src/application/agents/memory/agent_tests.rs`: `test_a_good_call_is_recorded_with_its_prompts`, `test_a_later_scene_start_at_the_first_message_fails`
- `src/application/agents/options/agent_tests.rs`: `test_a_cards_option_count_renders_the_preset_count`, `test_a_failed_call_is_recorded_with_its_failure_text`, `test_a_good_call_is_recorded_with_its_prompts`, `test_an_answer_with_no_option_is_recorded_with_the_readers_error`
- `src/application/agents/quantifier/agent_tests.rs`: `test_a_cards_text_renders_its_placeholders`, `test_a_failed_call_is_recorded_with_its_failure_text`, `test_a_good_call_is_recorded_with_its_prompts`, `test_a_low_confidence_answer_is_read_again`, `test_a_low_confidence_answer_is_recorded_with_the_readers_error`, `test_both_card_lists_render_in_character_id_order`, `test_the_settings_preset_reaches_the_prompt`
- `src/application/agents/quantifier/utils/orchestration_tests.rs`: `test_quantifier_retry_on_low_confidence`
- `src/application/agents/quantifier/utils/parser_tests.rs`: `test_parse_json_embedded_in_text`
- `src/application/agents/runner_tests.rs`: `test_runner_from_configs_empty_uses_defaults`
- `src/application/games/catalogue_tests.rs`: `test_create_game_generates_unique_names`, `test_create_game_inherits_world_posture_and_mode_matched_bundle`, `test_create_game_sets_readable_display_name`, `test_delete_game_errors_when_deleting_active_game`, `test_delete_game_removes_non_active_game`, `test_rename_game_updates_display_name_and_keeps_stable_name`, `test_reset_propagates_persist_failure`, `test_set_posture_updates_perspective_and_tense`, `test_set_preset_selection_ignores_an_options_presets_allowed_modes`, `test_set_preset_selection_rejects_mode_disallowed_preset`, `test_set_preset_selection_updates_ids`, `test_switch_mode_same_mode_is_a_noop`
- `src/application/llm_recorder_tests.rs`: `complete_records_the_raw_body_of_an_empty_response`
- `src/application/narration/narrator_tests.rs`: `test_a_call_carries_the_role_of_its_generation`, `test_a_continue_after_a_narration_has_an_empty_user_message`, `test_a_failed_call_is_recorded_with_its_failure_text`, `test_a_guide_after_a_narration_renders_the_guide_and_no_player_input_layer`, `test_an_impersonate_calls_its_own_recorder`, `test_every_generation_shows_the_story_memory`, `test_the_narrator_hands_over_the_resolved_posture`, `test_the_narrator_hands_over_the_room_the_characters_and_the_persona`, `test_the_narrator_hands_over_the_world_global_rules`, `test_the_preset_samplers_and_the_game_reach_the_model_call`
- `src/application/prompt_preset_service_tests.rs`: `test_save_preset_refuses_an_engine_key_in_the_custom_parameters_and_names_it`
- `src/application/prompting/assembler_tests.rs`: `test_a_blank_user_message_renders_no_player_input_block`, `test_a_connection_history_size_cuts_the_history_at_that_size`, `test_a_cut_history_keeps_the_requested_response_length`, `test_a_cut_history_keeps_whole_entries`, `test_a_full_list_fits_beside_a_player_input_of_any_length`, `test_a_full_list_fits_the_input_limit`, `test_a_history_past_the_default_size_keeps_its_newest_entries`, `test_a_history_with_no_kept_message_holds_the_marker`, `test_a_known_entry_renders_the_bare_name_whether_present_or_absent`, `test_a_preset_with_no_fields_renders_no_sections`, `test_a_small_budget_drops_the_oldest_history`, `test_a_small_window_splits_its_room_evenly`, `test_a_system_injection_in_the_players_text_is_filtered`, `test_a_system_part_that_cannot_fit_the_window_fails`, `test_a_turn_that_fits_passes_through_untrimmed`, `test_both_card_lists_render_in_character_id_order`, `test_each_history_entry_is_one_message_with_its_role`, `test_no_story_memory_renders_no_block`, `test_only_the_presets_present_fields_render`, `test_the_assembler_stamps_the_posture`, `test_the_blocks_after_the_history_join_a_last_user_message`, `test_the_blocks_after_the_history_make_a_new_message_after_a_narration`, `test_the_blocks_before_the_history_make_the_first_user_message`, `test_the_history_space_keeps_room_for_the_story_memory_once_it_is_needed`, `test_the_history_start_holds_between_cuts`, `test_the_history_tags_wrap_the_entries`, `test_the_impersonate_preset_renders_its_persona_macros`, `test_the_relationships_block_renders_the_present_characters_name`
- `src/application/prompting/builders/story_memory_tests.rs`: `test_an_opening_larger_than_the_space_of_the_block_stays_whole`
- `src/application/prompting/token_budget_tests.rs`: `test_a_short_prompt_in_a_small_window_leaves_the_minimum_input_budget`
- `src/application/settings_service_tests.rs`: `test_add_connection_refuses_case_and_space_variant`
- `src/application/world_catalogue_tests.rs`: `test_create_and_get_world_roundtrip`, `test_delete_world`
- `src/bootstrap/load_tests.rs`: `test_seed_game_data_idempotent`
- `src/bootstrap/run_tests.rs`: `test_ensure_presets_all_fields_mapped`, `test_ensure_presets_applies_allowed_modes_at_insert`, `test_ensure_presets_reads_the_option_count_of_an_options_preset`, `test_ensure_presets_refresh_preserves_existing_flags`, `test_restart_with_existing_game_does_not_duplicate_scenario`
- `src/bootstrap/wiring_tests.rs`: `a_dangling_impersonate_slot_fails_the_boot_and_names_the_id`, `mock_backend_recorder_persists_llm_message_to_storage`, `ollama_path_returns_recorder`, `openrouter_path_returns_recorder`
- `src/domain/model/action_tests.rs`: `test_parse_slash_commands_are_case_insensitive`
- `src/domain/model/history_cut_tests.rs`: `test_drop_until_fits_finds_the_smallest_fitting_drop`, `test_drop_until_fits_of_a_cut_that_dropped_every_message_checks_nothing`, `test_drop_until_fits_of_a_cut_that_fits_checks_once_and_records_no_block`, `test_drop_until_fits_of_a_cut_that_never_fits_drops_all_without_offering_the_empty_cut`, `test_drop_until_fits_records_one_block_after_an_earlier_cut`, `test_the_writer_takes_messages_that_fill_one_space_exactly`
- `src/domain/model/llm_message_tests.rs`: `test_a_payload_with_no_messages_falls_back_to_the_columns`
- `src/domain/model/message_tests.rs`: `test_is_guided_truth_table`, `test_message_from_db`
- `src/domain/model/prompt_preset_tests.rs`: `a_preset_allows_only_the_modes_it_lists`, `allows_true_only_for_listed_modes`
- `src/domain/model/settings_tests.rs`: `active_preset_id_falls_back_when_the_mode_has_no_bundle`, `active_preset_id_reads_the_slot_for_its_type_and_mode`, `check_api_key_available`, `narrative_perspective_as_str_round_trips`, `set_active_preset_touches_only_its_own_slot`, `text_check_set_mode_and_auto_check_normalises_the_pair`, `the_registry_refuses_to_lose_a_preset_that_any_one_slot_names`
- `src/domain/model/utils/game_rules_tests.rs`: `game_rules_event_no_movement`, `game_rules_fired_record_rendered`, `test_a_one_shot_trigger_does_not_fire_again_from_the_state_of_its_event`, `test_a_repeatable_trigger_matches_again`, `test_state_mutation_order`, `test_the_step_matches_no_trigger_when_the_requirement_is_past`, `test_the_step_removes_a_character_that_left`, `test_the_step_sets_the_characters_it_names`, `test_the_trigger_index_skips_the_triggers_before_it`
- `src/domain/model/world_tests.rs`: `test_world_manifest_to_card`

</details>

### Dominated, read beside a near copy, kept (148)

The body was read beside its closest same-file dominator. It pins another input or another assertion.

<details><summary>The 148 tests</summary>

- `src/adapters/driven/llm/providers/chat_completions_tests.rs`: `chat_completions_complete_returns_the_payload_it_sent`, `chat_completions_ollama_sends_the_user_text_of_another_model_unchanged`, `chat_completions_pinned_provider_order_allows_no_fallbacks`
- `src/adapters/driven/llm/providers/mock_tests.rs`: `test_mock_backend_logs_multiple_calls`
- `src/adapters/driven/llm/transport/utils/request_tests.rs`: `transport_sends_the_temperature_and_the_top_p`
- `src/adapters/driven/llm/transport/utils/response_tests.rs`: `test_empty_string_content_is_an_empty_response`, `test_missing_content_is_an_empty_response`, `test_null_content_with_reasoning_content_is_an_empty_response`, `test_null_content_with_reasoning_is_an_empty_response`, `test_parse_chat_response_success_content`
- `src/adapters/driven/storage/characters_tests.rs`: `test_list_characters_empty`
- `src/adapters/driven/storage/db_tests.rs`: `test_db_creates_empty_games_table`, `test_db_messages_has_game_id`
- `src/adapters/driven/storage/games_tests.rs`: `test_game_timestamps_created_at`
- `src/adapters/driven/storage/llm_messages_tests.rs`: `test_llm_message_cap_prunes_exact_50`
- `src/adapters/driven/storage/presets_tests.rs`: `test_list_presets_filters_by_type`
- `src/adapters/driven/storage/worlds_tests.rs`: `test_seed_world_idempotent`
- `src/adapters/driven/utils/harper_tests.rs`: `char_span_to_byte_span_ascii_identity`
- `src/adapters/driving/http/action/handlers/actions_tests.rs`: `test_action_check_handler_auto_check_disabled`, `test_action_check_handler_disabled_mode`, `test_action_check_handler_empty_command`, `test_action_handler_impersonate_command_dispatches`, `test_action_handler_whitespace_command`
- `src/adapters/driving/http/builders/presets_tests.rs`: `test_preset_card_html_preview_drops_the_space_a_cut_full_stop_sat_behind`, `test_preset_card_html_preview_keeps_a_short_text_whole`, `test_preset_card_html_preview_truncates`, `test_preset_view_form_html_with_json_content`
- `src/adapters/driving/http/settings/handlers/settings_tests.rs`: `test_add_connection_handler_empty_base_url_is_none`, `test_save_text_check_handler_unknown_mode_defaults_to_disabled`
- `src/adapters/driving/http/templates_tests.rs`: `test_markdown_to_html_ampersand_escaped_once`, `test_markdown_to_html_mixed_markdown`, `test_markdown_to_html_multiple_quotes`, `test_markdown_to_html_xss_prevention`, `test_story_log_template_escapes_html`, `test_story_log_template_no_swipe_controls_on_non_last_narration`, `test_story_log_template_renders_the_room_header`, `test_story_log_template_retrigger_button_hidden_when_the_window_refuses_it`, `test_story_log_template_retrigger_button_shown_when_the_window_allows_it`, `test_story_log_template_swipe_controls_on_last_narration_with_one_swipe`, `test_story_log_template_with_entries`
- `src/adapters/driving/http/utils/response_tests.rs`: `error_fragment_escapes_html_in_message`
- `src/adapters/driving/http/utils/template_helpers_tests.rs`: `narrator_mode_options_select_novel_by_default`
- `src/adapters/driving/http/view_models_tests.rs`: `test_markdown_to_html_code_blocks`, `test_markdown_to_html_headers`, `test_markdown_to_html_links`, `test_markdown_to_html_lists`
- `src/application/agents/memory/agent_tests.rs`: `test_a_good_answer_gives_its_entries_over_the_call`, `test_an_entry_with_a_missing_field_fails`, `test_text_around_the_answer_is_ignored`
- `src/application/agents/options/agent_tests.rs`: `test_a_cards_text_renders_its_placeholders`, `test_an_answer_with_no_option_is_read_again`, `test_without_an_option_count_the_default_of_three_applies`
- `src/application/agents/options/prompt_tests.rs`: `override_system_prompt_is_rendered_with_macros`
- `src/application/agents/options/utils/parser_tests.rs`: `accepts_fewer_than_requested`, `empty_tag_bodies_are_skipped`, `first_matching_strategy_wins_no_shape_mixing`, `parses_numbered_list_with_parenthesis_delimiter`, `parses_suggestion_prefix_fallback`, `parses_suggestion_tags_case_insensitive_and_multiline`
- `src/application/agents/quantifier/agent_tests.rs`: `test_a_hook_input_without_a_room_fails`, `test_an_answer_with_the_old_field_name_still_parses`, `test_an_unknown_character_id_is_dropped`
- `src/application/agents/quantifier/utils/orchestration_tests.rs`: `test_determine_characters_backend_error_fallback`, `test_quantifier_no_retry_when_high_confidence`
- `src/application/agents/quantifier/utils/parser_tests.rs`: `test_parse_json_response`, `test_parse_movement_empty_movement_object`, `test_parse_movement_json_invalid_characters_filtered`, `test_parse_movement_text_fallback_no_movement`, `test_parse_movement_unknown_type_becomes_none`, `test_parse_quantifier_response_no_movement`, `test_parse_response_json_with_movement_null_type`, `test_parse_text_fallback_case_insensitive`
- `src/application/connection_test_service_tests.rs`: `test_spent_token_budget_still_proves_the_provider_is_reachable`
- `src/application/games/catalogue_tests.rs`: `test_set_preset_selection_rejects_unknown_options_preset`
- `src/application/narration/narrator_tests.rs`: `test_a_channel_thought_block_is_stripped`, `test_a_clean_answer_passes_through`, `test_a_thought_block_is_stripped`, `test_an_impersonate_with_no_direction_has_an_empty_user_message`, `test_every_artifact_in_one_answer_is_stripped`, `test_leading_whitespace_is_trimmed_on_every_line`, `test_orphan_turn_markers_are_stripped`, `test_two_thought_blocks_are_both_stripped`
- `src/application/prompt_preset_service_tests.rs`: `test_save_preset_refuses_case_and_space_variant`
- `src/application/prompting/assembler_tests.rs`: `test_a_long_player_input_drops_more_messages_to_fit`, `test_an_event_continuation_keeps_its_block`, `test_an_input_that_is_not_the_last_entry_keeps_its_block`
- `src/application/prompting/builders/sections_tests.rs`: `test_a_char_injection_in_the_players_text_is_filtered`, `test_plain_player_text_passes_through`
- `src/application/prompting/token_budget_tests.rs`: `test_a_large_window_reserves_1024_tokens_for_the_input_and_the_guide`
- `src/application/settings_service_tests.rs`: `test_add_connection_refuses_duplicate_name`
- `src/bootstrap/load_tests.rs`: `test_seed_game_data_seeds_the_character_files_next_to_a_world`, `test_seed_settings_dangling_narration_id_fails`
- `src/bootstrap/run_tests.rs`: `test_ensure_presets_both_types`, `test_ensure_presets_creates_system_preset`, `test_ensure_presets_idempotent`
- `src/domain/model/action_tests.rs`: `test_parse_guide_command`, `test_parse_guide_command_preserves_internal_spacing`, `test_parse_impersonate_command_with_direction`, `test_parse_impersonate_command_without_direction`, `test_parse_slash_after_leading_whitespace_is_recognized`
- `src/domain/model/character_tests.rs`: `test_preferred_image_headshot_first`, `test_preferred_image_none_when_both_absent`, `test_relationship_display_text_both_empty`, `test_relationship_display_text_uses_dynamic_when_present`
- `src/domain/model/game_tests.rs`: `test_default_display_name_formats_world_date_and_ordinal`, `test_default_display_name_passes_through_a_plain_name`, `test_default_display_name_preserves_underscores_in_world_name`, `test_new_game_display_name_renders_the_stable_name`
- `src/domain/model/generation_tests.rs`: `plan_retry_bare_impersonate`, `plan_retry_keeps_the_direction_of_an_impersonate_input`
- `src/domain/model/history_cut_tests.rs`: `test_an_empty_history_drops_nothing`, `test_the_start_moves_again_when_the_space_is_passed_again`
- `src/domain/model/llm_message_tests.rs`: `test_an_old_row_falls_back_to_its_two_columns`
- `src/domain/model/memory_entry_tests.rs`: `test_a_mark_between_ids_covers_the_older_ones`, `test_entries_past_every_dropped_message_leave_none_uncovered`, `test_the_entries_cover_the_messages_up_to_their_mark`
- `src/domain/model/prompt_preset_tests.rs`: `test_preset_type_quantifier_as_str`, `test_preset_type_system_as_str`, `test_preset_type_try_from_impersonate`, `validate_refuses_each_engine_key_in_the_free_object_and_names_it`
- `src/domain/model/quantifier_tests.rs`: `character_transitions_from_diff_character_left`
- `src/domain/model/settings_tests.rs`: `connection_for_gives_each_call_kind_its_own_slot`, `max_tokens_for_lowers_the_default_to_a_small_ceiling`, `max_tokens_for_uses_the_default_when_the_preset_sets_none`, `max_tokens_for_uses_the_preset_value_below_the_ceiling`, `quantifier_connection_resolves_a_listed_id`
- `src/domain/model/state/generation_status_tests.rs`: `test_empty_response_is_unreadable_answer`, `test_http_status_failure_is_unreachable`, `test_narration_generation_failure_is_unreadable_answer`, `test_prompt_build_failure_is_prompt_too_long`, `test_timeout_is_unreachable`
- `src/domain/model/story_window_tests.rs`: `room_marker_by_name_shows_nothing_for_an_entry_with_no_name_and_resumes_after_it`
- `src/domain/model/tail_tests.rs`: `retrigger_allowed_is_false_for_an_event_narration_with_an_event_record`, `retrigger_allowed_is_false_without_a_event_record`, `retrigger_allowed_is_true_for_an_impersonate_input_with_an_event_record`
- `src/domain/model/template_tests.rs`: `render_multiple_same_key`, `render_replaces_narrative_tense`, `render_replaces_option_count`, `render_replaces_persona_macros_from_persona_card`, `render_replaces_user`, `render_unknown_narrative_placeholder_left_as_is`, `render_unknown_placeholder_left_as_is`, `system_preset_writing_style_renders_coherently_for_all_voices`
- `src/domain/model/utils/game_rules_tests.rs`: `test_a_global_trigger_matches_in_any_room`, `test_a_room_scoped_trigger_is_skipped_in_another_room`, `test_the_step_without_a_movement_keeps_the_room`
- `src/domain/model/utils/xml_tests.rs`: `test_wrap_xml_indents_non_empty_lines_keeps_empty`
- `src/utils/cli_tests.rs`: `test_scan_worlds_mixed`

</details>

### Dominated, body differs from every same-file dominator (350)

Not read one by one (inferred keep): the closest same-file dominator has a body similarity under 0.7 (or under 0.9 with a different caught set), so the test pins its own case.

<details><summary>The 350 tests</summary>

- `src/adapters/driven/llm/providers/chat_completions_tests.rs`: `chat_completions_a_refused_call_returns_the_payload_it_sent`, `chat_completions_answer_stopped_at_the_limit_says_so`, `chat_completions_complete_names_ollama_for_an_ollama_connection`, `chat_completions_complete_sends_the_call_settings`, `chat_completions_complete_sends_the_reasoning_effort_of_the_connection`, `chat_completions_opencode_go_names_the_session_of_an_unsaved_connection`, `chat_completions_opencode_go_sends_another_session_for_another_game`, `chat_completions_opencode_go_sends_one_session_for_each_agent`, `chat_completions_openrouter_call_without_a_game_sends_no_session_id`, `chat_completions_openrouter_sends_no_session_header`, `chat_completions_single_user_message_marks_the_roles_of_a_list`, `chat_completions_single_user_message_skips_the_empty_parts_of_a_list`, `chat_completions_without_a_provider_order_sends_no_provider_field`
- `src/adapters/driven/llm/transport/utils/request_tests.rs`: `transport_engine_keys_win_over_the_custom_parameters`, `transport_sends_max_tokens_as_an_integer`, `transport_sends_the_custom_parameters`, `transport_sends_the_reasoning_effort`, `transport_sends_the_session_id_only_when_it_has_one`, `transport_user_agent_names_the_engine_and_its_version`, `transport_without_a_reasoning_effort_sends_no_reasoning_field`, `transport_without_samplers_sends_only_the_engine_keys`
- `src/adapters/driven/llm/transport/utils/response_tests.rs`: `test_a_failed_answer_of_501_bytes_is_cut`, `test_a_failed_answer_of_exactly_500_bytes_stays_whole`, `test_length_finish_reason_with_empty_content_is_a_spent_token_budget`, `test_length_finish_reason_without_usage_reports_no_counts`, `test_missing_finish_reason_with_empty_content_is_an_empty_response`, `test_parse_chat_response_keeps_content_verbatim`, `test_whitespace_only_content_is_an_empty_response`
- `src/adapters/driven/storage/characters_tests.rs`: `test_a_stored_empty_summary_or_image_reads_as_none`, `test_get_character_found`, `test_get_character_not_found`, `test_list_characters_seeded`, `test_seed_character_failure`, `test_seed_character_idempotent`
- `src/adapters/driven/storage/core_tests.rs`: `test_clear_restores_operation`, `test_internal_error_variant`, `test_with_failure_single_operation`, `with_failure_adds_does_not_nest`
- `src/adapters/driven/storage/db_tests.rs`: `test_db_cascade_delete_game`, `test_db_message_swipes_flat_input_columns`, `test_db_v14_drops_starting_room_id_column`
- `src/adapters/driven/storage/games_tests.rs`: `require_game_returns_canonical_not_found_when_absent`, `test_get_game_found`, `test_get_game_not_found`, `test_get_game_sqlite`, `test_update_game_display_name_failure`, `test_update_game_display_name_missing_returns_not_found`
- `src/adapters/driven/storage/llm_messages_tests.rs`: `test_failed_llm_attempt_persists_through_sqlite`, `test_list_latest_llm_messages_empty`, `test_list_latest_llm_messages_multiple`, `test_list_latest_llm_messages_ordered_by_created_at`, `test_list_latest_llm_messages_single`, `test_llm_message_all_fields_preserved`
- `src/adapters/driven/storage/personas_tests.rs`: `test_get_persona_found`, `test_get_persona_not_found`, `test_list_personas_empty`
- `src/adapters/driven/storage/presets_tests.rs`: `test_corrupt_allowed_modes_in_db_errors_as_parse`, `test_get_preset_not_found`
- `src/adapters/driven/storage/settings_tests.rs`: `test_corrupt_mode_preset_registry_in_db_errors_as_parse`, `test_get_settings_defaults_when_empty`, `test_get_settings_defaults_when_empty_sqlite`, `test_save_settings_updates_existing_sqlite`, `test_save_then_get_settings_preserves_agents_sqlite`, `test_save_then_get_settings_preserves_connection_fields_sqlite`, `test_save_then_get_settings_preserves_text_check_sqlite`, `test_seed_settings_does_not_overwrite_an_existing_row_sqlite`, `test_settings_table_singleton_constraint`, `test_update_settings_applies_the_closure_and_persists_sqlite`, `test_update_settings_error_aborts_the_write_sqlite`
- `src/adapters/driven/storage/utils/plumbing_tests.rs`: `test_pre_v21_database_restores_posture_and_keeps_rows`, `test_v22_backfills_swipe_inputs_from_replay_blob_and_drops_column`, `test_v22_is_noop_on_fresh_databases`, `test_v28_requires_the_kind_the_state_and_the_maker`, `test_v33_without_a_settings_row_or_with_an_empty_length_appends_nothing`, `test_v34_runs_over_a_database_that_already_has_the_columns`, `test_v35_runs_over_a_database_that_already_has_the_table`
- `src/adapters/driven/storage/worlds_tests.rs`: `require_world_returns_canonical_not_found_when_absent`, `require_world_returns_entity_when_present`, `test_get_world_found`, `test_get_world_not_found`, `test_list_worlds_empty`, `world_bundle_for_propagates_missing_game`
- `src/adapters/driven/text_check/harper_text_checker_tests.rs`: `detects_misspelling`, `detects_multiple_misspellings`, `disabled_returns_none`, `ignored_words_are_respected`, `no_issues_on_clean_text`, `spellgrammar_finds_spelling_and_grammar_issues`
- `src/adapters/driven/utils/harper_tests.rs`: `apply_suggestions_applies_non_overlapping_lints`, `apply_suggestions_replaces_text_in_span`, `char_span_to_byte_span_end_beyond_text_defaults_to_text_len`
- `src/adapters/driving/http/app_state_tests.rs`: `test_render_llm_messages_empty`
- `src/adapters/driving/http/builders/presets_tests.rs`: `test_preset_card_html_active_in_if_mode_only`, `test_preset_card_html_default_and_active_preset`, `test_preset_card_html_default_preset`, `test_preset_card_html_escapes_special_chars`, `test_preset_card_html_inactive_preset`, `test_preset_card_html_no_instructions_uses_empty_preview`, `test_preset_card_html_non_default_preset`, `test_preset_card_html_preview_cuts_at_a_word_boundary`, `test_preset_edit_form_html_renders`, `test_preset_edit_form_html_with_all_optional_fields_none`, `test_preset_view_form_html_renders`, `test_preset_view_form_html_with_all_optional_fields_none`
- `src/adapters/driving/http/error_tests.rs`: `engine_non_displayable_into_response_returns_500_with_generic_body`, `html_escape_in_body`
- `src/adapters/driving/http/prompt_presets/handlers/prompt_presets_tests.rs`: `test_update_preset_ignores_form_preset_type`
- `src/adapters/driving/http/prompt_presets/templates/prompt_presets_tests.rs`: `test_prompt_presets_template_renders_system_presets`, `test_prompt_presets_template_shows_default_badge`
- `src/adapters/driving/http/settings/handlers/settings_tests.rs`: `test_add_connection_handler_non_empty_base_url_is_some`, `test_delete_connection_handler_not_found`
- `src/adapters/driving/http/settings/templates/settings_tests.rs`: `test_no_calls_yet_health_renders_for_each_role`
- `src/adapters/driving/http/templates_tests.rs`: `test_markdown_to_html_no_quotes`, `test_story_log_template_has_message_actions`, `test_story_log_template_no_swipe_controls_on_system`, `test_story_log_template_renders_event_header`
- `src/adapters/driving/http/utils/handler_helpers_tests.rs`: `test_opt_string_empty_returns_none`
- `src/adapters/driving/http/utils/response_tests.rs`: `error_fragment_preserves_long_messages`, `html_escape_is_not_idempotent`, `html_escape_table`
- `src/adapters/driving/http/utils/template_helpers_tests.rs`: `option_values_and_labels_are_html_escaped`
- `src/adapters/driving/http/utils/view_models_tests.rs`: `render_quote_events_preserves_text_without_curly_quotes`, `sanitize_markdown_event_converts_raw_html_to_text`
- `src/application/agents/memory/agent_tests.rs`: `test_a_character_with_no_name_is_not_labelled_player_in_the_prompt`, `test_a_fenced_answer_is_read`, `test_a_key_written_twice_keeps_the_last_value`, `test_a_persona_with_no_name_is_labelled_player_in_the_prompt`, `test_a_scene_start_outside_the_call_fails`, `test_a_second_try_after_a_failed_one_gives_its_entries`, `test_an_answer_stopped_at_the_limit_fails`, `test_an_answer_that_does_not_parse_fails`, `test_an_answer_with_no_entry_fails`, `test_an_empty_answer_fails`, `test_every_recorded_writer_answer_reads_to_the_same_scenes`, `test_scene_starts_that_do_not_go_up_fail`, `test_the_call_keeps_the_call_settings_it_gets`, `test_the_first_cut_has_no_previous_entry`, `test_the_first_scene_starts_at_the_first_message`, `test_two_failed_calls_fail_the_writer`
- `src/application/agents/options/agent_tests.rs`: `test_a_hook_input_without_a_room_fails`, `test_a_parsed_answer_is_the_offered_set`, `test_a_transport_failure_fails_the_call`, `test_the_call_settings_reach_the_model_call`, `test_the_card_list_renders_in_character_id_order`, `test_the_closing_line_names_no_count`, `test_the_settings_preset_reaches_the_prompt`, `test_without_a_preset_the_fallback_prompt_renders_its_macros`
- `src/application/agents/options/prompt_tests.rs`: `fallback_system_prompt_substitutes_macros`, `user_prompt_omits_character_section_when_area_is_empty`
- `src/application/agents/options/utils/parser_tests.rs`: `parses_numbered_list`, `parses_suggestion_tags`, `trims_to_requested_count`, `unparseable_response_yields_empty`
- `src/application/agents/quantifier/agent_tests.rs`: `test_a_hook_input_without_text_fails`, `test_a_transport_failure_keeps_the_scenes_characters`, `test_an_empty_report_replaces_the_scenes_characters`, `test_parsed_report_names_the_characters_present`, `test_parsed_report_names_the_room_the_player_enters`, `test_the_call_settings_reach_the_model_call`, `test_the_newest_message_renders_in_the_latest_message_block`
- `src/application/agents/quantifier/prompt_tests.rs`: `test_a_prompt_without_an_override_starts_with_the_character_list`, `test_quantifier_prompt_builder_all_rooms`, `test_quantifier_prompt_builder_empty_characters`, `test_quantifier_prompt_includes_navigation`
- `src/application/agents/quantifier/utils/orchestration_tests.rs`: `test_determine_characters_filters_unknown_backend_ids`, `test_quantifier_retry_on_llm_error`, `test_static_character_result_fallback_to_scene_characters`, `test_static_character_result_preserves_movement`
- `src/application/agents/quantifier/utils/parser_tests.rs`: `test_parse_completely_invalid_response`, `test_parse_empty_response`, `test_parse_filters_unknown_characters`, `test_parse_json_empty_array`, `test_parse_json_with_markdown_code_fence`, `test_parse_movement_case_insensitive_type`, `test_parse_movement_leaving_with_destination`, `test_parse_movement_no_movement_field`, `test_the_parser_grades_json_text_and_noise_differently`
- `src/application/agents/runner_tests.rs`: `test_runner_from_configs_rejects_unknown_type`
- `src/application/connection_test_service_tests.rs`: `test_provider_failure_propagates_and_records_nothing`, `test_saved_connection_loads_the_provider_from_its_config`, `test_saved_connection_reports_the_provider_result`, `test_unknown_connection_is_refused`
- `src/application/games/catalogue_tests.rs`: `test_create_game_errors_when_world_missing`, `test_create_game_restores_current_game_on_persist_failure`, `test_create_game_returns_positive_id`, `test_delete_game_succeeds_silently_for_nonexistent_game`, `test_list_games_returns_all_games`, `test_rename_game_allows_colliding_display_names`, `test_rename_game_rejects_blank_display_name`, `test_set_posture_errors_on_missing_game`, `test_set_preset_selection_accepts_unchanged_stored_ids`, `test_set_preset_selection_rejects_unknown_preset`, `test_switch_game_errors_when_game_missing`, `test_switch_mode_keeps_a_deliberate_perspective`
- `src/application/games/view_query_tests.rs`: `test_get_character_headshots_returns_typed_error_when_game_missing`, `test_get_character_headshots_scene_only_empty`, `test_get_current_room_view_returns_typed_error_when_game_missing`, `test_get_debug_state_populates_fields`, `test_list_latest_llm_messages_empty`, `test_story_window_empty`
- `src/application/llm_recorder_tests.rs`: `complete_failed_then_succeeded_leaves_both_rows`, `complete_propagates_provider_error_and_records_failure_row`, `complete_success_row_has_no_failure_marker`, `recorder_with_configurable_mock_backend`
- `src/application/narration/narrator_tests.rs`: `test_a_failed_call_fails_the_narration`, `test_a_preset_without_parameters_sends_no_sampler`, `test_an_empty_or_whitespace_only_answer_fails`
- `src/application/persona_catalogue_tests.rs`: `test_list_personas_empty`
- `src/application/ports/llm_provider_tests.rs`: `test_merge_single_user_message_preserves_multiline`
- `src/application/prompt_preset_service_tests.rs`: `test_save_preset_allows_same_name_in_another_category`
- `src/application/prompting/assembler_tests.rs`: `test_a_large_window_gives_the_list_half_the_history_size`, `test_a_long_history_of_short_entries_fits_with_the_cost_of_each_message`, `test_a_plain_turn_and_a_blank_guide_render_no_guide_layer`, `test_an_empty_history_keeps_its_placeholder_in_the_first_user_message`, `test_an_impersonate_prompt_drops_the_player_layer_and_the_guide`, `test_no_relationships_block_renders_while_the_related_character_is_away`, `test_the_changing_blocks_follow_the_history`, `test_the_default_window_carries_the_whole_history`, `test_the_output_format_layer_is_the_preset_text`, `test_the_player_input_does_not_move_the_history_start`, `test_the_size_of_the_list_does_not_move_the_history_start`
- `src/application/prompting/builders/sections_tests.rs`: `test_a_character_without_a_summary_renders_three_description_lines`, `test_empty_braces_in_the_players_text_pass_through`, `test_every_injection_in_the_players_text_is_filtered`, `test_nested_braces_in_the_players_text_filter_the_outer_pattern`, `test_single_braces_in_the_players_text_pass_through`, `test_unclosed_braces_in_the_players_text_pass_through`
- `src/application/prompting/builders/story_memory_tests.rs`: `test_a_list_over_its_space_drops_the_oldest_entries`
- `src/application/settings_service_tests.rs`: `test_add_connection_allows_distinct_name`
- `src/application/text_check_service_tests.rs`: `checker_error_propagates`, `disabled_mode_returns_none`, `happy_path_issues_found`
- `src/application/world_catalogue_tests.rs`: `test_get_world_missing`, `test_list_worlds_empty`
- `src/bootstrap/load_tests.rs`: `test_seed_game_data_empty_worlds_dir`, `test_seed_game_data_invalid_world_json_skips`, `test_seed_game_data_scans_personas_dir`, `test_seed_settings_is_a_noop_without_a_file`, `test_seed_settings_malformed_file_fails`, `test_seed_settings_writes_the_file_into_an_empty_row`
- `src/bootstrap/run_tests.rs`: `test_ensure_presets_empty_data_dir`, `test_ensure_presets_handles_invalid_json`, `test_ensure_presets_ignores_non_json_files`, `test_ensure_presets_invalid_allowed_modes_falls_back_to_all`, `test_ensure_presets_skips_existing_preset_with_content`, `test_ensure_presets_updates_empty_preset`, `test_ensure_presets_uses_default_id_for_missing_id`
- `src/bootstrap/wiring_tests.rs`: `mock_backend_path_returns_recorder_with_mock_provider`
- `src/domain/model/action_tests.rs`: `test_parse_guide_command_empty_argument`, `test_parse_impersonate_command_trailing_whitespace_is_empty`
- `src/domain/model/character_tests.rs`: `test_in_id_order_sorts_the_cards_by_id`
- `src/domain/model/game_tests.rs`: `test_default_display_name_passes_through_a_bad_date`, `test_generate_game_name_max_plus_one`
- `src/domain/model/generation_tests.rs`: `plan_action_saves_the_input_and_narrates_from_the_current_state`, `plan_retrigger_without_a_record_is_a_bad_request`, `plan_retry_by_last_kind`, `write_bare_impersonate_stores_no_direction`, `write_narration_clears_the_event_record`
- `src/domain/model/history_cut_tests.rs`: `test_a_cut_that_drops_nothing_makes_no_call`, `test_a_history_equal_to_the_space_drops_nothing`, `test_a_large_message_drops_the_ones_before_it_too`, `test_a_space_of_zero_drops_all`, `test_drop_until_fits_halves_the_candidates`, `test_dropped_messages_that_the_entries_cover_make_no_call`, `test_messages_over_the_bound_split_into_calls_that_each_fit_it`, `test_messages_that_fit_one_call_are_one_call`, `test_one_message_larger_than_the_space_drops_all`, `test_one_message_over_the_bound_is_a_call_alone`, `test_one_more_message_after_a_cut_keeps_the_same_start`, `test_the_calls_cover_their_messages_with_no_gap_and_no_overlap`, `test_the_first_pass_of_the_space_drops_to_three_quarters`, `test_the_same_input_gives_the_same_cut`, `test_the_writer_calls_end_at_the_kept_history`, `test_the_writer_takes_one_message_larger_than_the_space`, `test_the_writer_takes_the_oldest_dropped_messages_that_fit_one_space`
- `src/domain/model/llm_backend_tests.rs`: `test_from_str_deepseek_is_no_longer_a_provider`, `test_from_str_unknown_is_error`, `test_wire_ids_are_what_the_connection_form_sends`
- `src/domain/model/llm_message_tests.rs`: `test_a_failure_before_any_send_shows_no_message`, `test_a_message_of_an_unknown_role_is_left_out`
- `src/domain/model/memory_entry_tests.rs`: `test_no_entry_has_no_cover_mark_and_no_last_entry`, `test_with_no_entry_every_dropped_message_is_uncovered`
- `src/domain/model/message_tests.rs`: `test_message_new_sets_fields`, `test_message_set_event_header`, `test_message_text_roundtrip`
- `src/domain/model/prompt_preset_tests.rs`: `serde_missing_allowed_modes_defaults_to_all_modes`, `test_assemble_prompt_text_order`, `test_assemble_prompt_text_skips_empty_sections`, `test_preset_type_try_from_unknown_errors`, `validate_accepts_a_preset_with_no_parameters`, `validate_accepts_samplers_and_a_free_object_with_other_keys`
- `src/domain/model/quantifier_tests.rs`: `character_transitions_from_diff_all_left`, `character_transitions_from_diff_empty_previous`, `character_transitions_from_diff_multiple_entered`, `character_transitions_from_diff_no_changes`
- `src/domain/model/saved_games_page_tests.rs`: `a_full_page_is_one_page_and_one_more_game_adds_a_page`, `a_list_with_no_saved_game_is_one_page`, `a_page_past_the_end_is_the_last_page`, `page_zero_is_the_first_page`
- `src/domain/model/settings_tests.rs`: `a_new_install_text_check_has_auto_check_on`, `a_refused_removal_names_every_role_that_requires_the_connection`, `app_settings_deserializes_old_json_without_registry`, `app_settings_serde_round_trips_registry`, `bundle_for_falls_back_to_constructed_defaults`, `connection_for_falls_back_to_narration_for_an_empty_optional_slot`, `connection_resolve_api_key`, `connection_resolve_max_context_tokens_override`, `max_tokens_for_without_a_ceiling_sends_the_preset_value_or_the_default`, `mode_preset_registry_default_points_each_mode_at_its_system_preset`, `narration_connection_errors_on_a_dangling_id`, `narration_connection_resolves_a_listed_id`, `narrative_perspective_from_str_unknown_errors`, `narrative_tense_from_str_unknown_errors`, `opencode_go_connection_falls_back_to_its_own_env_var`, `quantifier_connection_errors_on_a_dangling_id`, `reasoning_effort_from_str_unknown_errors`, `resolve_api_key_blank_counts_as_absent`, `set_active_preset_adds_a_bundle_for_an_absent_mode`, `set_bundle_replaces_matching_mode_and_pushes_missing_mode`, `settings_stored_with_every_connection_key_still_load`, `text_check_effective_auto_check_keeps_an_enabled_mode`
- `src/domain/model/state/generation_status_tests.rs`: `every_failure_kind_has_a_line`, `test_an_invalid_room_names_the_room`
- `src/domain/model/story_window_tests.rs`: `room_marker_by_name_always_shows_the_oldest_entry`, `room_marker_by_name_of_an_empty_window_is_empty`
- `src/domain/model/tail_tests.rs`: `current_state_is_the_state_of_the_active_swipe`, `retrigger_allowed_is_false_without_a_current_state`
- `src/domain/model/template_tests.rs`: `impersonate_preset_instructions_render_coherent_perspective_and_tense`, `impersonate_preset_writing_style_renders_coherently_for_all_voices`, `render_option_count_survives_preset_seed_render`, `template_vars_new_has_empty_persona_macros`
- `src/domain/model/trigger_tests.rs`: `test_check_condition_missing_character_defaults_to_zero`, `test_increment_times_met_always_increments`
- `src/domain/model/utils/game_rules_tests.rs`: `game_rules_event_no_trigger`, `game_rules_narration_replaces_the_event_record`, `test_a_global_trigger_matches_for_a_character_outside_the_scene`, `test_the_step_adds_a_room_the_map_does_not_know`, `test_the_step_counts_each_return_of_a_character_as_one_more_visit`, `test_the_step_does_not_meet_a_character_again`, `test_the_step_matches_a_first_encounter_trigger`, `test_the_step_matches_no_trigger_without_one`, `test_the_step_skips_a_one_shot_trigger_that_fired`, `test_the_step_uses_a_room_the_rules_added`, `test_the_step_walks_into_a_room_of_the_map`, `test_two_matching_triggers_fire_the_one_of_the_first_character_in_id_order`
- `src/domain/model/world_tests.rs`: `a_manifest_without_its_posture_keys_reads_the_novel_defaults`, `test_world_card_serde`, `test_world_manifest_with_the_old_scenario_key_still_loads`
- `src/utils/cli_tests.rs`: `test_list_available_worlds_empty`, `test_scan_worlds_bad_json`

</details>

### Dominated only by tests in other files (186)

Not read one by one (inferred keep): every dominator lives in another file, usually a wider test. The narrow test names the broken unit when it fails.

<details><summary>The 186 tests</summary>

- `src/adapters/driven/llm/providers/mock_tests.rs`: `test_mock_backend_logs_to_storage`, `test_mock_complete_multiline`
- `src/adapters/driven/llm/transport/utils/response_tests.rs`: `test_length_finish_reason_with_content_is_an_answer_that_says_it_stopped_at_the_limit`
- `src/adapters/driven/storage/core_tests.rs`: `test_non_overridden_operations_unaffected`
- `src/adapters/driven/storage/db_tests.rs`: `test_db_games_table_has_persona_columns`, `test_db_reopen_idempotent`
- `src/adapters/driven/storage/games_tests.rs`: `require_game_returns_entity_when_present`, `test_game_row_reports_the_derived_display_name`, `test_get_game_failure`, `test_update_game_display_name_persists_sqlite`
- `src/adapters/driven/storage/llm_messages_tests.rs`: `test_save_llm_message_sqlite`
- `src/adapters/driven/storage/personas_tests.rs`: `require_persona_returns_canonical_not_found_when_absent`, `require_persona_returns_entity_when_present`, `test_seed_persona_failure`
- `src/adapters/driven/storage/presets_tests.rs`: `test_allowed_modes_round_trip_sqlite`, `test_delete_preset_failure`, `test_get_preset_failure`, `test_list_presets_failure`, `test_list_presets_quantifier_returns_correct_id`, `test_save_preset_failure`
- `src/adapters/driven/storage/settings_tests.rs`: `test_get_settings_failure`, `test_save_settings_failure`, `test_seed_settings_idempotent_sqlite`
- `src/adapters/driven/storage/utils/plumbing_tests.rs`: `test_fresh_database_has_game_posture_columns`
- `src/adapters/driven/storage/worlds_tests.rs`: `test_get_world_failure`, `test_list_worlds_failure`, `test_list_worlds_seeded`, `test_seed_world_failure`, `test_seed_world_sqlite`
- `src/adapters/driving/http/action/handlers/actions_tests.rs`: `test_action_handler_empty_command`, `test_action_handler_returns_500_on_pipeline_error`
- `src/adapters/driving/http/app_state_tests.rs`: `test_render_llm_messages_with_data`, `test_settings_reads_stored_row`, `test_settings_survive_a_rebuilt_app_state`
- `src/adapters/driving/http/builders/presets_tests.rs`: `test_preset_edit_form_html_escapes_special_chars`, `test_preset_view_form_html_escapes_special_chars`
- `src/adapters/driving/http/chat_window/handlers/chat_window_tests.rs`: `test_switch_swipe_handler`
- `src/adapters/driving/http/debug/handlers/debug_tests.rs`: `test_debug_state_handler_returns_ok`
- `src/adapters/driving/http/games/handlers/games_tests.rs`: `test_update_game_posture_handler_saves_perspective_and_tense`
- `src/adapters/driving/http/history/handlers/history_tests.rs`: `test_edit_history_handler_ok`
- `src/adapters/driving/http/layout/handlers/endpoints_tests.rs`: `test_reset_busy_ok`
- `src/adapters/driving/http/mod_tests.rs`: `test_app_settings_default`, `test_app_state_struct_fields`
- `src/adapters/driving/http/prompt_presets/handlers/prompt_presets_tests.rs`: `test_duplicate_preset_handler`, `test_view_preset_form_handler_default_preset`
- `src/adapters/driving/http/prompt_presets/templates/prompt_presets_tests.rs`: `test_prompt_presets_template_shows_active_badge`, `test_prompt_presets_template_truncates_preview`
- `src/adapters/driving/http/settings/handlers/settings_tests.rs`: `test_delete_connection_handler_removes_connection`, `test_edit_connection_form_returns_form`, `test_edit_connection_handler_updates_connection`, `test_new_connection_form_returns_the_add_form`, `test_save_text_check_handler_spell_mode`, `test_set_narrator_handler_updates_id`, `test_set_quantifier_handler_updates_id`, `test_settings_panel_returns_html`
- `src/adapters/driving/http/settings/templates/settings_tests.rs`: `test_healthy_role_renders_healthy`, `test_settings_template_renders_the_sub_tabs_and_role_rows`, `test_text_check_card_disabled_mode_renders_the_checkbox_unchecked`
- `src/adapters/driving/http/templates_tests.rs`: `test_story_log_template_swipe_controls_on_last_input_with_one_swipe`, `test_story_log_template_swipe_navigation_between_existing_swipes`
- `src/adapters/driving/http/utils/handler_helpers_tests.rs`: `test_opt_string_non_empty_returns_some`
- `src/adapters/driving/http/utils/response_tests.rs`: `bad_request_returns_400_with_body`, `error_fragment_wraps_in_error_div`, `internal_error_returns_500_with_body`, `ok_returns_200_with_body`
- `src/adapters/driving/http/utils/view_mappers_tests.rs`: `games_per_world_aggregates_counts_by_world_key`
- `src/adapters/driving/http/view_models_tests.rs`: `test_markdown_to_html_blockquotes`
- `src/application/agents/memory/agent_tests.rs`: `test_a_good_second_try_is_recorded_after_the_refused_one`
- `src/application/agents/options/prompt_tests.rs`: `whitespace_only_override_falls_back`
- `src/application/agents/options/utils/parser_tests.rs`: `zero_count_still_returns_one_option`
- `src/application/agents/quantifier/agent_tests.rs`: `test_an_unparseable_answer_keeps_the_scenes_characters`, `test_the_agent_returns_a_quantifier_result`
- `src/application/agents/quantifier/utils/orchestration_tests.rs`: `test_determine_characters_low_confidence_fallback`, `test_quantifier_routes_through_recorder_for_llm_message`
- `src/application/agents/quantifier/utils/parser_tests.rs`: `test_parse_movement_entering_with_destination`, `test_parse_text_fallback`
- `src/application/agents/runner_tests.rs`: `test_after_narration_keeps_the_state_when_the_agent_fails`
- `src/application/games/catalogue_tests.rs`: `test_create_game_errors_when_persona_missing`, `test_create_game_persists_scenario_message_and_swipe`, `test_current_game_returns_the_seeded_game`, `test_rename_game_errors_when_game_missing`, `test_switch_game_changes_current_game`
- `src/application/games/view_query_tests.rs`: `test_game_display_name_unknown_when_no_game`, `test_get_current_room_view_succeeds_with_valid_state`, `test_role_health_reads_each_roles_true_newest_attempt`
- `src/application/llm_recorder_tests.rs`: `complete_happy_path_calls_provider_and_persists_llm_message`, `complete_strips_thought_tags_from_parsed_response`
- `src/application/narration/narrator_tests.rs`: `test_a_good_call_is_recorded_with_its_prompts`, `test_a_leading_channel_close_is_stripped`, `test_a_prompt_that_cannot_fit_the_window_fails_the_narration`
- `src/application/persona_catalogue_tests.rs`: `test_list_personas_returns_seeded_personas`
- `src/application/ports/llm_provider_tests.rs`: `test_merge_single_user_message_format`
- `src/application/ports/text_checker_tests.rs`: `issue_kind_display_formats_as_lowercase_snake_case`
- `src/application/prompt_preset_service_tests.rs`: `test_preset_crud_roundtrip`, `test_save_preset_refuses_duplicate_name_in_same_category`, `test_save_preset_update_keeps_own_name`
- `src/application/prompting/assembler_tests.rs`: `test_the_guide_renders_last_in_its_wrapper`, `test_the_player_input_block_is_dropped_when_the_history_ends_with_it`
- `src/application/prompting/builders/sections_tests.rs`: `test_the_global_rules_render_into_the_system_prompt`
- `src/application/prompting/token_budget_tests.rs`: `test_a_prompt_that_fits_gets_the_budgets_response_length`, `test_a_small_window_reserves_an_eighth_of_itself`
- `src/application/text_check_service_tests.rs`: `active_modes_route_to_checker_with_expected_mode`
- `src/application/world_catalogue_tests.rs`: `test_create_world_duplicate_key_is_refused`, `test_update_world`
- `src/bootstrap/load_tests.rs`: `test_seed_game_data_no_personas_dir_ok`, `test_seed_settings_does_not_overwrite_an_edited_row`
- `src/bootstrap/run_tests.rs`: `resolve_game_id_inherits_world_posture_and_mode_matched_bundle`
- `src/domain/model/action_tests.rs`: `test_is_engine_command_false_for_free_action`, `test_is_engine_command_true_for_slash_commands`, `test_parse_options_command_no_argument`
- `src/domain/model/agent_tests.rs`: `test_memory_hook_input_names_its_oldest_and_newest_message`, `test_role_agent_names_are_the_recorded_names`, `test_the_cast_names_the_persona_and_the_characters_in_id_order`
- `src/domain/model/character_tests.rs`: `test_in_id_order_keeps_the_input_order_of_equal_ids`, `test_preferred_image_fallback_to_profile`, `test_relationship_display_text_fallback_to_static`
- `src/domain/model/game_tests.rs`: `test_active_preset_id_round_trips_every_preset_type`, `test_generate_game_name_first`, `test_new_game_display_name_passes_a_plain_name_through`, `test_preset_selection_slots_pairs_every_field_with_its_type`
- `src/domain/model/generation_parameters_tests.rs`: `call_settings_carry_the_parameters_with_the_resolved_ceiling_and_game`
- `src/domain/model/generation_tests.rs`: `a_cycle_ends_where_no_input_waits_for_its_narration`, `next_in_autoplay_continues_an_unanswered_input`, `next_in_autoplay_impersonates_after_any_other_end_of_the_story`, `options_follow`, `plan_continue_saves_no_input`, `plan_first_step_of_an_event_retry_is_the_event_step`, `plan_names_a_message_that_is_not_the_last_one`, `plan_options_no_text`, `plan_options_runs_alone`, `plan_other_kinds_are_analysed`, `plan_retrigger_copies_record`, `plan_retry_keeps_the_guide_of_a_narration`, `preset_type_by_kind`, `write_event_stores_its_header`, `write_impersonate_stores_its_direction_and_flag`, `write_narration_stores_its_guide`
- `src/domain/model/llm_backend_tests.rs`: `test_api_key_env_vars`, `test_default_base_urls`, `test_default_max_context_tokens`, `test_display_labels`, `test_from_str_known_variants`, `test_only_opencode_go_names_a_session_header`, `test_only_openrouter_sends_an_attribution_title`
- `src/domain/model/llm_message_tests.rs`: `test_a_new_row_shows_the_messages_of_its_payload_in_order`
- `src/domain/model/memory_entry_tests.rs`: `test_a_cut_that_shrank_after_a_delete_leaves_none_uncovered`, `test_the_cover_mark_is_the_to_of_the_newest_entry`, `test_the_list_after_a_writer_call_ends_with_the_entries_it_wrote`
- `src/domain/model/prompt_preset_tests.rs`: `preset_type_marks_options_as_mode_agnostic`, `test_preset_type_impersonate_as_str`, `test_preset_type_try_from_quantifier`, `validate_accepts_an_option_count_on_an_options_preset`, `validate_refuses_a_sampler_with_its_own_field_in_the_free_object_and_names_it`, `validate_refuses_an_option_count_on_a_preset_that_is_not_an_options_preset`
- `src/domain/model/quantifier_tests.rs`: `character_transitions_from_diff_mixed`, `keeping_present_gives_the_ids_in_order_and_no_destination`
- `src/domain/model/saved_games_page_tests.rs`: `a_page_inside_the_range_stays`
- `src/domain/model/settings_tests.rs`: `a_refused_removal_leaves_the_whole_settings_unchanged`, `a_removal_refuses_an_unknown_id_and_the_last_connection`, `check_connection_slots_names_the_dangling_slot`, `clearing_a_deleted_connection_empties_only_the_slots_that_name_it`, `connection_resolve_max_context_tokens_defaults`, `connection_resolve_max_history_tokens_defaults_and_overrides`, `max_tokens_for_lowers_a_preset_value_above_the_ceiling`, `narrative_tense_as_str_round_trips`, `narrator_mode_display_label_is_the_rendered_copy`, `options_slot_ignores_the_narrator_mode`, `reasoning_effort_serializes_as_the_provider_value`, `text_check_effective_auto_check_drops_disabled_mode`
- `src/domain/model/state/generation_status_tests.rs`: `failure_of_event`, `record_names`, `test_context_overflow_is_prompt_too_long`, `test_parse_error_is_unreadable_answer`
- `src/domain/model/state/swipe_state_tests.rs`: `room_added_room_finds_a_map_room_else_an_added_room_else_none`, `starting_state_without_a_scenario_holds_no_character`
- `src/domain/model/story_window_tests.rs`: `room_marker_by_name_shows_a_changed_name_and_hides_a_repeat`
- `src/domain/model/tail_tests.rs`: `can_delete_is_false_with_one_message`, `can_delete_is_true_with_more_than_one_message`, `retrigger_allowed_is_false_for_a_typed_input_with_an_event_record`, `retrigger_allowed_is_true_for_a_narration_with_an_event_record`
- `src/domain/model/template_tests.rs`: `render_replaces_narrative_perspective`
- `src/domain/model/trigger_tests.rs`: `test_currently_meeting_tracks_encounters`
- `src/domain/model/utils/game_rules_tests.rs`: `test_a_room_scoped_trigger_matches_in_its_room`
- `src/domain/model/utils/xml_tests.rs`: `test_wrap_xml_preserves_single_empty_content_line`
- `src/error_tests.rs`: `test_engine_error_display_variants`, `test_raw_response_body_is_present_for_the_body_carrying_kinds`

</details>

