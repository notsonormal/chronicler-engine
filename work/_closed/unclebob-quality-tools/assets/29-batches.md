# Asset 29: the deletion batches of the spec-first test rule

Ticket: [29](../issues/29-task-apply-the-spec-first-test-rule.md), phase 2. Worktree: `/workspace/worktrees/chronicler-engine/spec-first-tests` (branch `spec-first-tests`, off `7644e899`, nothing committed). Data: the kill matrix of `2c629fe0` ([20-run/matrix.json.gz](20-run/matrix.json.gz)); `src/` and `tests/` at `7644e899` equal it.

## Status

- **All 107 batches are deleted in the worktree: 1,031 tests. 794 tests of the matrix are left** (1,825 before). The offline proof of every batch leaves zero uncaught mutants.
- The last `python build.py --no-browser` passed: 794 passed, 0 failed, 3 skipped (worktree log `logs/build_20261205_052619_1735643.log`). Earlier passes: after batch 1 (1,747 tests), after batch 63 (1,176 tests), after batch 107 (794 tests).
- Batch 1 also has a real mutation run, to show that the offline proof agrees with a run. See [Batch 1 mutation run](#batch-1-mutation-run).
- Not done: the 76 keep-format candidates wait for the reading that the owner kept for stored formats. The 168 keep-exception candidates stay under the rule. The browser tier was not run.

## Method

- The owner's option 2 (2026-12-04): a non-spec candidate goes unless it tests an exception function of `tests/STRATEGY.md` or a stored format. [20-run/spec_first.py](20-run/spec_first.py) gives the verdicts; under option 2 its `delete` and `read` verdicts both go, and `keep-exception` and `keep-format` stay.
- The sixth exception, the parsers of model answers, is in `tests/STRATEGY.md`. The script counts a test as a parser test when its file is the parser test file, or when it is a unit test under `src/application/agents/` that catches a mutant in one of the three parser files.
- Verdicts after the rerun, for the 1,275 candidates: **delete 506, read 525, keep-exception 168, keep-format 76.** So 1,031 go and 244 stay. Before the parser exception: delete 541, read 576, keep-exception 82, keep-format 76.
- Of the 86 delete verdicts of [asset 20](20-redundant-tests.md), the rule keeps 8 (6 keep-format, 2 keep-exception). The other 78 are batch 1.
- Batches go by production file: a unit test's batch is the module beside its `_tests.rs` file. A test under `tests/` has its test file as its batch, because every storage and HTTP test catches the migration mutants of `plumbing.rs`. [20-run/batches.py](20-run/batches.py) writes [20-run/batches.tsv](20-run/batches.tsv) (one row per test) and the table below.
- [20-run/deleted.txt](20-run/deleted.txt) is the cumulative list of deleted tests, one `# batch N` header per batch. [20-run/offline_proof.py](20-run/offline_proof.py) checks it against the matrix: every caught mutant keeps a failing test among the remaining tests. With `--worktree`, it also checks that each listed test is gone from its file and that every other matrix test is still there.
- [20-run/delete_tests.py](20-run/delete_tests.py) removes the functions, and deletes a test file left with no test and its `mod` line. [20-run/fix_unused.py](20-run/fix_unused.py) reads a clippy log and removes the imports and test helpers left unused. Two unused fixtures of `src/test_support/fixtures.rs` and two `#[cfg(test)]` helpers in `src/` (`Message::set_event_header`, `Storage::backend_layer_info`) went the same way; cargo-mutants makes no mutant in either place. No remaining test body was edited. No test of `tests/http/actions.rs` was a candidate (ticket 26).

## Batch 1 mutation run

- Command, from the worktree: `python build.py mutants start --all --commit 881ef0b6 --file <the 25 production files of batch 1>` (the list is in `tmp/b1-files.txt` of the worktree). Run id `20261205-014601-all`, results in `~/.local/state/chronicler-mutants/runs/20261205-014601-all`.
- `--all` tests a commit, not the working tree, and the changed form copies only `src/`. So the run tested `881ef0b6`, a `git stash create` snapshot of the worktree with batch 1 deleted. That commit is on no branch; no branch or ref moved.
- Result: 382 mutants: **caught 299, missed 11, unviable 72, timeout 0.**
- Comparison ([20-run/compare_run.py](20-run/compare_run.py) with [20-run/batch1.txt](20-run/batch1.txt)): the offline proof says 299 mutants of the run stay caught, and **the run caught all 299: zero disagreements.** The 11 missed mutants are all known survivors of the full matrix run (`matrix-20/full/.../missed.txt`). No mutant of the run is absent from the matrix.

## Batches

| Batch | Production file | Test files | Tests | Status | Offline proof (cumulative) |
|---|---|---|---|---|---|
| 1 asset 20 delete verdicts | mixed | 27 files | 78 | deleted | 78 deleted, 0 uncaught |
| 2 `src/domain/model/action.rs` | `src/domain/model/action.rs` | `src/domain/model/action_tests.rs` | 14 | deleted | 92 deleted, 0 uncaught |
| 3 `src/domain/model/agent.rs` | `src/domain/model/agent.rs` | `src/domain/model/agent_tests.rs` | 4 | deleted | 96 deleted, 0 uncaught |
| 4 `src/domain/model/character.rs` | `src/domain/model/character.rs` | `src/domain/model/character_tests.rs` | 9 | deleted | 105 deleted, 0 uncaught |
| 5 `src/domain/model/game.rs` | `src/domain/model/game.rs` | `src/domain/model/game_tests.rs` | 10 | deleted | 115 deleted, 0 uncaught |
| 6 `src/domain/model/generation.rs` | `src/domain/model/generation.rs` | `src/domain/model/generation_tests.rs` | 32 | deleted | 147 deleted, 0 uncaught |
| 7 `src/domain/model/llm_backend.rs` | `src/domain/model/llm_backend.rs` | `src/domain/model/llm_backend_tests.rs` | 12 | deleted | 159 deleted, 0 uncaught |
| 8 `src/domain/model/llm_message.rs` | `src/domain/model/llm_message.rs` | `src/domain/model/llm_message_tests.rs` | 5 | deleted | 164 deleted, 0 uncaught |
| 9 `src/domain/model/map.rs` | `src/domain/model/map.rs` | `src/domain/model/map_tests.rs` | 1 | deleted | 165 deleted, 0 uncaught |
| 10 `src/domain/model/memory_entry.rs` | `src/domain/model/memory_entry.rs` | `src/domain/model/memory_entry_tests.rs` | 8 | deleted | 173 deleted, 0 uncaught |
| 11 `src/domain/model/message.rs` | `src/domain/model/message.rs` | `src/domain/model/message_tests.rs` | 6 | deleted | 179 deleted, 0 uncaught |
| 12 `src/domain/model/prompt_preset.rs` | `src/domain/model/prompt_preset.rs` | `src/domain/model/prompt_preset_tests.rs` | 19 | deleted | 198 deleted, 0 uncaught |
| 13 `src/domain/model/quantifier.rs` | `src/domain/model/quantifier.rs` | `src/domain/model/quantifier_tests.rs` | 9 | deleted | 207 deleted, 0 uncaught |
| 14 `src/domain/model/saved_games_page.rs` | `src/domain/model/saved_games_page.rs` | `src/domain/model/saved_games_page_tests.rs` | 5 | deleted | 212 deleted, 0 uncaught |
| 15 `src/domain/model/scenario.rs` | `src/domain/model/scenario.rs` | `src/domain/model/scenario_tests.rs` | 1 | deleted | 213 deleted, 0 uncaught |
| 16 `src/domain/model/settings.rs` | `src/domain/model/settings.rs` | `src/domain/model/settings_tests.rs` | 47 | deleted | 260 deleted, 0 uncaught |
| 17 `src/domain/model/state/generation_status.rs` | `src/domain/model/state/generation_status.rs` | `src/domain/model/state/generation_status_tests.rs` | 13 | deleted | 273 deleted, 0 uncaught |
| 18 `src/domain/model/state/swipe_state.rs` | `src/domain/model/state/swipe_state.rs` | `src/domain/model/state/swipe_state_tests.rs` | 3 | deleted | 276 deleted, 0 uncaught |
| 19 `src/domain/model/story_window.rs` | `src/domain/model/story_window.rs` | `src/domain/model/story_window_tests.rs` | 4 | deleted | 280 deleted, 0 uncaught |
| 20 `src/domain/model/tail.rs` | `src/domain/model/tail.rs` | `src/domain/model/tail_tests.rs` | 13 | deleted | 293 deleted, 0 uncaught |
| 21 `src/domain/model/template.rs` | `src/domain/model/template.rs` | `src/domain/model/template_tests.rs` | 15 | deleted | 308 deleted, 0 uncaught |
| 22 `src/domain/model/trigger.rs` | `src/domain/model/trigger.rs` | `src/domain/model/trigger_tests.rs` | 2 | deleted | 310 deleted, 0 uncaught |
| 23 `src/domain/model/utils/xml.rs` | `src/domain/model/utils/xml.rs` | `src/domain/model/utils/xml_tests.rs` | 2 | deleted | 312 deleted, 0 uncaught |
| 24 `src/domain/model/world.rs` | `src/domain/model/world.rs` | `src/domain/model/world_tests.rs` | 1 | deleted | 313 deleted, 0 uncaught |
| 25 `src/application/agents/memory/agent.rs` | `src/application/agents/memory/agent.rs` | `src/application/agents/memory/agent_tests.rs` | 1 | deleted | 314 deleted, 0 uncaught |
| 26 `src/application/agents/options/agent.rs` | `src/application/agents/options/agent.rs` | `src/application/agents/options/agent_tests.rs` | 3 | deleted | 317 deleted, 0 uncaught |
| 27 `src/application/agents/options/prompt.rs` | `src/application/agents/options/prompt.rs` | `src/application/agents/options/prompt_tests.rs` | 3 | deleted | 320 deleted, 0 uncaught |
| 28 `src/application/agents/quantifier/agent.rs` | `src/application/agents/quantifier/agent.rs` | `src/application/agents/quantifier/agent_tests.rs` | 4 | deleted | 324 deleted, 0 uncaught |
| 29 `src/application/agents/quantifier/prompt.rs` | `src/application/agents/quantifier/prompt.rs` | `src/application/agents/quantifier/prompt_tests.rs` | 5 | deleted | 329 deleted, 0 uncaught |
| 30 `src/application/agents/quantifier/utils/orchestration.rs` | `src/application/agents/quantifier/utils/orchestration.rs` | `src/application/agents/quantifier/utils/orchestration_tests.rs` | 5 | deleted | 334 deleted, 0 uncaught |
| 31 `src/application/agents/runner.rs` | `src/application/agents/runner.rs` | `src/application/agents/runner_tests.rs` | 3 | deleted | 337 deleted, 0 uncaught |
| 32 `src/application/connection_test_service.rs` | `src/application/connection_test_service.rs` | `src/application/connection_test_service_tests.rs` | 5 | deleted | 342 deleted, 0 uncaught |
| 33 `src/application/games/catalogue.rs` | `src/application/games/catalogue.rs` | `src/application/games/catalogue_tests.rs` | 29 | deleted | 371 deleted, 0 uncaught |
| 34 `src/application/games/view_query.rs` | `src/application/games/view_query.rs` | `src/application/games/view_query_tests.rs` | 9 | deleted | 380 deleted, 0 uncaught |
| 35 `src/application/llm_recorder.rs` | `src/application/llm_recorder.rs` | `src/application/llm_recorder_tests.rs` | 12 | deleted | 392 deleted, 0 uncaught |
| 36 `src/application/narration/narrator.rs` | `src/application/narration/narrator.rs` | `src/application/narration/narrator_tests.rs` | 24 | deleted | 416 deleted, 0 uncaught |
| 37 `src/application/persona_catalogue.rs` | `src/application/persona_catalogue.rs` | `src/application/persona_catalogue_tests.rs` | 2 | deleted | 418 deleted, 0 uncaught |
| 38 `src/application/ports/llm_provider.rs` | `src/application/ports/llm_provider.rs` | `src/application/ports/llm_provider_tests.rs` | 2 | deleted | 420 deleted, 0 uncaught |
| 39 `src/application/ports/text_checker.rs` | `src/application/ports/text_checker.rs` | `src/application/ports/text_checker_tests.rs` | 1 | deleted | 421 deleted, 0 uncaught |
| 40 `src/application/prompt_preset_service.rs` | `src/application/prompt_preset_service.rs` | `src/application/prompt_preset_service_tests.rs` | 5 | deleted | 426 deleted, 0 uncaught |
| 41 `src/application/prompting/assembler.rs` | `src/application/prompting/assembler.rs` | `src/application/prompting/assembler_tests.rs` | 38 | deleted | 464 deleted, 0 uncaught |
| 42 `src/application/prompting/builders/sections.rs` | `src/application/prompting/builders/sections.rs` | `src/application/prompting/builders/sections_tests.rs` | 2 | deleted | 466 deleted, 0 uncaught |
| 43 `src/application/prompting/builders/story_memory.rs` | `src/application/prompting/builders/story_memory.rs` | `src/application/prompting/builders/story_memory_tests.rs` | 1 | deleted | 467 deleted, 0 uncaught |
| 44 `src/application/settings_service.rs` | `src/application/settings_service.rs` | `src/application/settings_service_tests.rs` | 4 | deleted | 471 deleted, 0 uncaught |
| 45 `src/application/text_check_service.rs` | `src/application/text_check_service.rs` | `src/application/text_check_service_tests.rs` | 4 | deleted | 475 deleted, 0 uncaught |
| 46 `src/application/world_catalogue.rs` | `src/application/world_catalogue.rs` | `src/application/world_catalogue_tests.rs` | 6 | deleted | 481 deleted, 0 uncaught |
| 47 `src/adapters/driven/llm/providers/chat_completions.rs` | `src/adapters/driven/llm/providers/chat_completions.rs` | `src/adapters/driven/llm/providers/chat_completions_tests.rs` | 21 | deleted | 502 deleted, 0 uncaught |
| 48 `src/adapters/driven/llm/providers/mock.rs` | `src/adapters/driven/llm/providers/mock.rs` | `src/adapters/driven/llm/providers/mock_tests.rs` | 13 | deleted | 515 deleted, 0 uncaught |
| 49 `src/adapters/driven/llm/transport/utils/request.rs` | `src/adapters/driven/llm/transport/utils/request.rs` | `src/adapters/driven/llm/transport/utils/request_tests.rs` | 6 | deleted | 521 deleted, 0 uncaught |
| 50 `src/adapters/driven/llm/transport/utils/response.rs` | `src/adapters/driven/llm/transport/utils/response.rs` | `src/adapters/driven/llm/transport/utils/response_tests.rs` | 19 | deleted | 540 deleted, 0 uncaught |
| 51 `src/adapters/driven/storage/characters.rs` | `src/adapters/driven/storage/characters.rs` | `src/adapters/driven/storage/characters_tests.rs` | 10 | deleted | 550 deleted, 0 uncaught |
| 52 `src/adapters/driven/storage/core.rs` | `src/adapters/driven/storage/core.rs` | `src/adapters/driven/storage/core_tests.rs` | 6 | deleted | 556 deleted, 0 uncaught |
| 53 `src/adapters/driven/storage/db.rs` | `src/adapters/driven/storage/db.rs` | `src/adapters/driven/storage/db_tests.rs` | 8 | deleted | 564 deleted, 0 uncaught |
| 54 `src/adapters/driven/storage/games.rs` | `src/adapters/driven/storage/games.rs` | `src/adapters/driven/storage/games_tests.rs` | 11 | deleted | 575 deleted, 0 uncaught |
| 55 `src/adapters/driven/storage/llm_messages.rs` | `src/adapters/driven/storage/llm_messages.rs` | `src/adapters/driven/storage/llm_messages_tests.rs` | 10 | deleted | 585 deleted, 0 uncaught |
| 56 `src/adapters/driven/storage/mappers/llm_message.rs` | `src/adapters/driven/storage/mappers/llm_message.rs` | `src/adapters/driven/storage/mappers/llm_message_tests.rs` | 2 | deleted | 587 deleted, 0 uncaught |
| 57 `src/adapters/driven/storage/personas.rs` | `src/adapters/driven/storage/personas.rs` | `src/adapters/driven/storage/personas_tests.rs` | 10 | deleted | 597 deleted, 0 uncaught |
| 58 `src/adapters/driven/storage/presets.rs` | `src/adapters/driven/storage/presets.rs` | `src/adapters/driven/storage/presets_tests.rs` | 9 | deleted | 606 deleted, 0 uncaught |
| 59 `src/adapters/driven/storage/settings.rs` | `src/adapters/driven/storage/settings.rs` | `src/adapters/driven/storage/settings_tests.rs` | 14 | deleted | 620 deleted, 0 uncaught |
| 60 `src/adapters/driven/storage/utils/plumbing.rs` | `src/adapters/driven/storage/utils/plumbing.rs` | `src/adapters/driven/storage/utils/plumbing_tests.rs` | 3 | deleted | 623 deleted, 0 uncaught |
| 61 `src/adapters/driven/storage/worlds.rs` | `src/adapters/driven/storage/worlds.rs` | `src/adapters/driven/storage/worlds_tests.rs` | 13 | deleted | 636 deleted, 0 uncaught |
| 62 `src/adapters/driven/text_check/harper_text_checker.rs` | `src/adapters/driven/text_check/harper_text_checker.rs` | `src/adapters/driven/text_check/harper_text_checker_tests.rs` | 7 | deleted | 643 deleted, 0 uncaught |
| 63 `src/adapters/driven/utils/harper.rs` | `src/adapters/driven/utils/harper.rs` | `src/adapters/driven/utils/harper_tests.rs` | 6 | deleted | 649 deleted, 0 uncaught |
| 64 `src/adapters/driving/http/action/handlers/actions.rs` | `src/adapters/driving/http/action/handlers/actions.rs` | `src/adapters/driving/http/action/handlers/actions_tests.rs` | 7 | deleted | 656 deleted, 0 uncaught |
| 65 `src/adapters/driving/http/app_state.rs` | `src/adapters/driving/http/app_state.rs` | `src/adapters/driving/http/app_state_tests.rs` | 4 | deleted | 660 deleted, 0 uncaught |
| 66 `src/adapters/driving/http/builders/presets.rs` | `src/adapters/driving/http/builders/presets.rs` | `src/adapters/driving/http/builders/presets_tests.rs` | 20 | deleted | 680 deleted, 0 uncaught |
| 67 `src/adapters/driving/http/chat_window/handlers/chat_window.rs` | `src/adapters/driving/http/chat_window/handlers/chat_window.rs` | `src/adapters/driving/http/chat_window/handlers/chat_window_tests.rs` | 1 | deleted | 681 deleted, 0 uncaught |
| 68 `src/adapters/driving/http/debug/handlers/debug.rs` | `src/adapters/driving/http/debug/handlers/debug.rs` | `src/adapters/driving/http/debug/handlers/debug_tests.rs` | 1 | deleted | 682 deleted, 0 uncaught |
| 69 `src/adapters/driving/http/error.rs` | `src/adapters/driving/http/error.rs` | `src/adapters/driving/http/error_tests.rs` | 5 | deleted | 687 deleted, 0 uncaught |
| 70 `src/adapters/driving/http/games/handlers/games.rs` | `src/adapters/driving/http/games/handlers/games.rs` | `src/adapters/driving/http/games/handlers/games_tests.rs` | 8 | deleted | 695 deleted, 0 uncaught |
| 71 `src/adapters/driving/http/history/handlers/history.rs` | `src/adapters/driving/http/history/handlers/history.rs` | `src/adapters/driving/http/history/handlers/history_tests.rs` | 1 | deleted | 696 deleted, 0 uncaught |
| 72 `src/adapters/driving/http/layout/handlers/endpoints.rs` | `src/adapters/driving/http/layout/handlers/endpoints.rs` | `src/adapters/driving/http/layout/handlers/endpoints_tests.rs` | 1 | deleted | 697 deleted, 0 uncaught |
| 73 `src/adapters/driving/http/mod.rs` | `src/adapters/driving/http/mod.rs` | `src/adapters/driving/http/mod_tests.rs` | 3 | deleted | 700 deleted, 0 uncaught |
| 74 `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs` | `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs` | `src/adapters/driving/http/prompt_presets/handlers/prompt_presets_tests.rs` | 20 | deleted | 720 deleted, 0 uncaught |
| 75 `src/adapters/driving/http/prompt_presets/templates/prompt_presets.rs` | `src/adapters/driving/http/prompt_presets/templates/prompt_presets.rs` | `src/adapters/driving/http/prompt_presets/templates/prompt_presets_tests.rs` | 5 | deleted | 725 deleted, 0 uncaught |
| 76 `src/adapters/driving/http/settings/handlers/settings.rs` | `src/adapters/driving/http/settings/handlers/settings.rs` | `src/adapters/driving/http/settings/handlers/settings_tests.rs` | 19 | deleted | 744 deleted, 0 uncaught |
| 77 `src/adapters/driving/http/settings/templates/settings.rs` | `src/adapters/driving/http/settings/templates/settings.rs` | `src/adapters/driving/http/settings/templates/settings_tests.rs` | 10 | deleted | 754 deleted, 0 uncaught |
| 78 `src/adapters/driving/http/templates.rs` | `src/adapters/driving/http/templates.rs` | `src/adapters/driving/http/templates_tests.rs` | 28 | deleted | 782 deleted, 0 uncaught |
| 79 `src/adapters/driving/http/utils/handler_helpers.rs` | `src/adapters/driving/http/utils/handler_helpers.rs` | `src/adapters/driving/http/utils/handler_helpers_tests.rs` | 1 | deleted | 783 deleted, 0 uncaught |
| 80 `src/adapters/driving/http/utils/response.rs` | `src/adapters/driving/http/utils/response.rs` | `src/adapters/driving/http/utils/response_tests.rs` | 8 | deleted | 791 deleted, 0 uncaught |
| 81 `src/adapters/driving/http/utils/template_helpers.rs` | `src/adapters/driving/http/utils/template_helpers.rs` | `src/adapters/driving/http/utils/template_helpers_tests.rs` | 3 | deleted | 794 deleted, 0 uncaught |
| 82 `src/adapters/driving/http/utils/view_mappers.rs` | `src/adapters/driving/http/utils/view_mappers.rs` | `src/adapters/driving/http/utils/view_mappers_tests.rs` | 2 | deleted | 796 deleted, 0 uncaught |
| 83 `src/adapters/driving/http/utils/view_models.rs` | `src/adapters/driving/http/utils/view_models.rs` | `src/adapters/driving/http/utils/view_models_tests.rs` | 3 | deleted | 799 deleted, 0 uncaught |
| 84 `src/adapters/driving/http/view_models.rs` | `src/adapters/driving/http/view_models.rs` | `src/adapters/driving/http/view_models_tests.rs` | 5 | deleted | 804 deleted, 0 uncaught |
| 85 `src/adapters/driving/http/worlds/handlers/worlds.rs` | `src/adapters/driving/http/worlds/handlers/worlds.rs` | `src/adapters/driving/http/worlds/handlers/worlds_tests.rs` | 4 | deleted | 808 deleted, 0 uncaught |
| 86 `src/bootstrap/load.rs` | `src/bootstrap/load.rs` | `src/bootstrap/load_tests.rs` | 8 | deleted | 816 deleted, 0 uncaught |
| 87 `src/bootstrap/run.rs` | `src/bootstrap/run.rs` | `src/bootstrap/run_tests.rs` | 12 | deleted | 828 deleted, 0 uncaught |
| 88 `src/bootstrap/wiring.rs` | `src/bootstrap/wiring.rs` | `src/bootstrap/wiring_tests.rs` | 5 | deleted | 833 deleted, 0 uncaught |
| 89 `src/error.rs` | `src/error.rs` | `src/error_tests.rs` | 8 | deleted | 841 deleted, 0 uncaught |
| 90 `src/utils/cli.rs` | `src/utils/cli.rs` | `src/utils/cli_tests.rs` | 2 | deleted | 843 deleted, 0 uncaught |
| 91 `tests/storage/changes.rs` | `src/adapters/driven/storage/changes.rs` | `tests/storage/changes.rs` | 11 | deleted | 854 deleted, 0 uncaught |
| 92 `tests/storage/games_pages_storage.rs` | `src/adapters/driven/storage/games.rs` | `tests/storage/games_pages_storage.rs` | 4 | deleted | 858 deleted, 0 uncaught |
| 93 `tests/storage/llm_message_storage.rs` | `src/adapters/driven/storage/llm_messages.rs` | `tests/storage/llm_message_storage.rs` | 7 | deleted | 865 deleted, 0 uncaught |
| 94 `tests/storage/preset_storage.rs` | `src/adapters/driven/storage/presets.rs` | `tests/storage/preset_storage.rs` | 31 | deleted | 896 deleted, 0 uncaught |
| 95 `tests/storage/story_storage.rs` | `src/adapters/driven/storage/transaction.rs` | `tests/storage/story_storage.rs` | 38 | deleted | 934 deleted, 0 uncaught |
| 96 `tests/storage/transaction_storage.rs` | `src/adapters/driven/storage/changes.rs` | `tests/storage/transaction_storage.rs` | 12 | deleted | 946 deleted, 0 uncaught |
| 97 `tests/storage/world_storage.rs` | `src/adapters/driven/storage/worlds.rs` | `tests/storage/world_storage.rs` | 22 | deleted | 968 deleted, 0 uncaught |
| 98 `tests/bootstrap/run_branches.rs` | mixed | `tests/bootstrap/run_branches.rs` | 2 | deleted | 970 deleted, 0 uncaught |
| 99 `tests/http/requires_migration/connections.rs` | mixed | `tests/http/requires_migration/connections.rs` | 13 | deleted | 983 deleted, 0 uncaught |
| 100 `tests/http/requires_migration/core.rs` | mixed | `tests/http/requires_migration/core.rs` | 1 | deleted | 984 deleted, 0 uncaught |
| 101 `tests/http/requires_migration/debug.rs` | mixed | `tests/http/requires_migration/debug.rs` | 4 | deleted | 988 deleted, 0 uncaught |
| 102 `tests/http/requires_migration/fragment.rs` | mixed | `tests/http/requires_migration/fragment.rs` | 21 | deleted | 1009 deleted, 0 uncaught |
| 103 `tests/http/requires_migration/games_fragment_handlers.rs` | mixed | `tests/http/requires_migration/games_fragment_handlers.rs` | 2 | deleted | 1011 deleted, 0 uncaught |
| 104 `tests/http/requires_migration/index_handler.rs` | mixed | `tests/http/requires_migration/index_handler.rs` | 1 | deleted | 1012 deleted, 0 uncaught |
| 105 `tests/http/requires_migration/server_impl_wiring.rs` | mixed | `tests/http/requires_migration/server_impl_wiring.rs` | 2 | deleted | 1014 deleted, 0 uncaught |
| 106 `tests/http/requires_migration/text_check.rs` | mixed | `tests/http/requires_migration/text_check.rs` | 6 | deleted | 1020 deleted, 0 uncaught |
| 107 `tests/http/requires_migration/worlds_fragment_handlers.rs` | mixed | `tests/http/requires_migration/worlds_fragment_handlers.rs` | 11 | deleted | 1031 deleted, 0 uncaught |

Total: 1031 tests in 107 batches; deleted 1031.

## Spec tests flagged for the owner

No spec test was deleted or merged. [20-run/spec_first_flags.tsv](20-run/spec_first_flags.tsv) flags 34 spec tests (36 flags) by a mechanical check: **status-only** (every assertion names a status code) or **twin** (another scenario's test has the same body and assertions with other values; *other spec* when the twin is in another spec file). A flag is a question, not a verdict.

Status-only (7):

| Test | Scenario | Reason |
|---|---|---|
| `dashboard::test_the_debug_state_answers_500_on_a_storage_failure` | dashboard 39.7 | The scenario promises only the 500; the test checks what it claims. Whether a debug-only status is a result the player sees is the question. |
| `games_delete::test_delete_game_handler_unknown_id_is_idempotent` | games 19.3 | The title says "idempotent", but the test checks only the 200, not that nothing else changed. |
| `prompt_presets::test_create_preset_missing_type_returns_422` | prompt_presets 21.12 | It checks the axum form rejection, a framework answer, not engine behaviour. |
| `retrigger::test_retrigger_no_game_context_returns_400_http` | retrigger 14.6 | Status only; also a twin of swipe_new 11.2 on another route. |
| `swipe_new::test_retry_no_game_context_returns_400_http` | swipe_new 11.2 | Status only; also a twin of retrigger 14.6 on another route. |
| `worlds::test_world_posture_storage_failure_returns_500_http` | worlds 25.5 | The scenario promises only "a 500" for this branch; the test checks what it claims. |
| `worlds::test_world_posture_unknown_world_returns_bad_request_http` | worlds 25.5 | The scenario promises only "a 400" for this branch; the other 400 branch of 25.5 carries an error fragment. |

Twins (22 tests in 10 groups, same spec file):

| Tests | Scenarios | Reason |
|---|---|---|
| `autoplay::run::test_a_budget_of_the_maximum_starts_a_run`, `test_a_start_with_no_cycles_field_runs_with_a_budget_of_ten` | autoplay 41.9, 41.10 | Same shape, but two promises: the upper bound and the default. Inferred: not a merge. |
| `games_config::test_{mode_switch,posture_save,presets_save}_failure_surfaces_500_error_span_http` | games 20.4–20.6 | The same save-failure promise on three routes. The complete-specs rule asks for each route's error answer, so a merge would need a scenario outline. |
| `games_create::test_create_game_handler_unknown_{world,persona}_key` | games 17.2, 17.3 | One route, one promise (an unknown key is refused), two fields. A merge candidate. |
| `prompt_presets::test_activate_missing_preset_returns_error`, `test_duplicate_missing_preset_returns_error` | prompt_presets 21.24, 21.22 | The same "missing preset" refusal on two routes. |
| `prompt_presets::test_create_preset_invalid_type_returns_error`, `test_update_default_preset_returns_error`, `test_update_missing_preset_returns_error` | prompt_presets 21.11, 21.17, 21.15 | Three refusals with three causes; the shape is shared, the promises differ. |
| `prompt_presets::test_delete_default_preset_returns_error`, `test_delete_missing_preset_returns_error` | prompt_presets 21.20, 21.19 | One route, two causes (default, missing). Inferred: two promises. |
| `prompt_presets::test_prompt_preset_add_form_of_an_unknown_type_is_refused`, `test_prompt_preset_edit_form_default_returns_error` | prompt_presets 21.43, 21.6 | Two forms, two causes; the shape is shared. |
| `prompt_presets::test_prompt_preset_edit_form_missing_returns_error`, `test_prompt_preset_view_form_missing_returns_error` | prompt_presets 21.5, 21.8 | The same "missing preset" refusal on the edit and view forms. |
| `settings::test_connection_{add,edit}_with_an_invalid_form_names_the_typed_name` | settings 20.49, 20.48 | The same promise on add and edit. A merge candidate. |
| `worlds::test_world_{create,update}_with_scenarios_that_do_not_parse_names_the_typed_name_http` | worlds 25.20, 25.18 | The same promise on create and update. A merge candidate. |

Twins in another spec file (7 flags): `prompt_presets` 21.30 and `settings` 20.10 (a case-and-space name variant is refused, for presets and for connections); retrigger 14.6 and swipe_new 11.2 (no Game, 400); retrigger 15.2, swipe_new 12.2 and story_log 8.17 (a control that names a Message that is not the last is refused). Each is the same rule on another route, so each spec keeps its own scenario under the complete-specs rule (inferred).
