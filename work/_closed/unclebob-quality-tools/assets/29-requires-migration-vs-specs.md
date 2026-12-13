# The `requires_migration/` tests against the spec tests (kill matrix, commit `2c629fe0`)

Input for [the quarantine drain plan](../../../issues/pending/20-drain-requires-migration-quarantine.md). Ticket 29 of this map leaves these tests alone (owner, 2026-12-05): whether each one gets a spec or goes is the drain plan's decision.

Summary: 67 tests; 3 catch a mutant that no spec-tagged test catches; 64 catch none beyond the spec tests.

Columns: the mutants the test catches; of those, how many no spec-tagged test catches; the verdict of `20-run/spec_first.py` (what ticket 29's rule would say, for information only). A 0 in the second column means the test pins nothing the spec tests miss, as far as mutants can show. Mutants cannot see HTML text, templates or string literals, so a 0 is evidence for removal, not proof.

| Test | Caught | Not caught by a spec test | Sort verdict |
|---|---|---|---|
| `connections::test_add_connection_openrouter` | 92 | 0 | read |
| `connections::test_set_narrator` | 93 | 0 | delete |
| `connections::test_set_quantifier` | 93 | 0 | delete |
| `connections::test_set_narrator_not_found` | 89 | 0 | delete |
| `connections::test_delete_connection` | 90 | 0 | read |
| `connections::test_delete_connection_not_found` | 90 | 0 | delete |
| `connections::test_edit_connection` | 93 | 0 | delete |
| `connections::test_edit_connection_not_found` | 89 | 0 | delete |
| `connections::test_edit_connection_form` | 78 | 0 | delete |
| `connections::test_edit_connection_form_not_found` | 87 | 0 | delete |
| `connections::test_add_connection_with_single_user_message` | 92 | 0 | read |
| `connections::test_edit_connection_preserves_single_user_message` | 93 | 0 | delete |
| `connections::test_edit_connection_form_has_single_user_message_checkbox` | 77 | 0 | read |
| `core::test_reset_handler_failure_returns_internal_server_error` | 89 | 0 | delete |
| `debug::test_debug_state_endpoint_returns_json` | 91 | 0 | read |
| `debug::test_debug_state_endpoint_includes_all_documented_fields` | 91 | 0 | delete |
| `debug::test_debug_is_busy_returns_false_by_default` | 83 | 0 | delete |
| `debug::test_debug_backend_returns_json` | 72 | 0 | read |
| `fragment::test_basic_fragments_return_html` | 143 | 0 | delete |
| `fragment::test_visual_sidebar_renders_room_image` | 134 | 0 | keep-format |
| `fragment::test_story_log_fragment_renders_action_buttons_after_actions` | 241 | 0 | read |
| `fragment::test_header_fragment_displays_game_title` | 82 | 0 | read |
| `fragment::test_action_handler_accepts_command` | 223 | 0 | delete |
| `fragment::test_action_handler_empty_command` | 223 | 0 | delete |
| `fragment::test_reset_busy_handler` | 88 | 0 | delete |
| `fragment::test_edit_history_handler_success` | 89 | 0 | delete |
| `fragment::test_edit_history_handler_not_found` | 83 | 0 | delete |
| `fragment::test_delete_history_handler_success` | 254 | 0 | delete |
| `fragment::test_delete_history_handler_empty` | 117 | 0 | delete |
| `fragment::test_action_async_inventory` | 221 | 0 | delete |
| `fragment::test_list_games_fragment_populated` | 123 | 0 | read |
| `fragment::test_list_games_fragment_escapes_html` | 95 | 0 | read |
| `fragment::test_list_games_fragment_storage_error` | 89 | 0 | delete |
| `fragment::test_list_games_fragment_shows_world_badge` | 91 | 0 | read |
| `fragment::test_create_game_with_world_key` | 107 | 0 | read |
| `fragment::test_create_game_with_invalid_world_key` | 82 | 0 | delete |
| `fragment::test_switch_swipe_handler_success` | 255 | 0 | read |
| `fragment::test_reset_handler_success` | 113 | 0 | read |
| `fragment::test_switch_swipe_handler_concurrent` | 245 | 0 | delete |
| `fragment::test_header_fragment_has_no_hardcoded_connection_status` | 75 | 0 | read |
| `games_fragment_handlers::test_list_games_fragment_returns_html` | 85 | 0 | delete |
| `games_fragment_handlers::test_list_games_fragment_shows_active_game` | 85 | 0 | delete |
| `games_fragment_handlers::test_list_games_fragment_empty_list` | 85 | 0 | delete |
| `index_handler::test_index_handler_returns_dashboard` | 73 | 0 | read |
| `server_impl_wiring::run_server_binds_and_accepts_connections` | 36 | 0 | delete |
| `server_impl_wiring::run_server_propagates_bind_error_for_occupied_port` | 36 | 0 | delete |
| `text_check::test_action_check_disabled_forwards_to_action` | 112 | 0 | delete |
| `text_check::test_action_check_empty_command` | 111 | 0 | delete |
| `text_check::test_async_action_saves_input_to_story_log_with_sqlite` | 161 | 0 | delete |
| `text_check::test_action_check_auto_check_disabled` | 112 | 0 | delete |
| `text_check::test_action_check_finds_issues` | 102 | 0 | delete |
| `text_check::test_action_check_no_issues` | 113 | 0 | delete |
| `worlds_fragment_handlers::test_list_worlds_fragment_returns_html` | 84 | 0 | delete |
| `worlds_fragment_handlers::test_list_worlds_fragment_shows_world_count` | 89 | 0 | read |
| `worlds_fragment_handlers::test_new_world_form_handler_returns_form` | 81 | 2 | adds a catch |
| `worlds_fragment_handlers::test_new_world_form_handler_has_no_persona_dropdown` | 69 | 0 | read |
| `worlds_fragment_handlers::test_create_world_handler_valid_data` | 85 | 0 | keep-format |
| `worlds_fragment_handlers::test_create_world_handler_invalid_map_json` | 83 | 0 | delete |
| `worlds_fragment_handlers::test_create_world_handler_invalid_scenarios_json` | 83 | 0 | delete |
| `worlds_fragment_handlers::test_create_world_handler_missing_key` | 72 | 0 | delete |
| `worlds_fragment_handlers::test_edit_world_form_handler_not_found` | 71 | 0 | delete |
| `worlds_fragment_handlers::test_update_world_handler_not_found` | 87 | 0 | delete |
| `worlds_fragment_handlers::test_update_world_handler_valid_data` | 101 | 0 | keep-format |
| `worlds_fragment_handlers::test_update_world_handler_invalid_json` | 87 | 0 | delete |
| `worlds_fragment_handlers::test_update_world_preserves_default_scenario_id` | 85 | 2 | adds a catch |
| `worlds_fragment_handlers::test_update_world_clears_default_scenario_id_when_scenario_removed` | 87 | 1 | delete |
| `worlds_fragment_handlers::test_update_world_partial_posture_preserves_unsent_fields` | 102 | 0 | delete |
