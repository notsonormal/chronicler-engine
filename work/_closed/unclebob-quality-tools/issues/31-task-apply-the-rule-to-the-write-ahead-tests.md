# Task: apply the spec-first test rule to the tests the write-ahead branch added

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Which of the unit and storage tests that the write-ahead branch added does rule 2 of `tests/STRATEGY.md` keep? Delete the others.

## Context

- [Ticket 29](./29-task-apply-the-spec-first-test-rule.md) applied rule 2 at `2c629fe0`. The write-ahead branch (ticket 21 of the [long-term memory map](../../long-term-memory-and-state/map.md)) added these tests later, and merge `0750c3e8` (2026-12-05) kept them unchecked:
  - `src/domain/model/memory_entry_tests.rs`: the four hold-back tests of `MemoryEntries::shown_before`.
  - `src/domain/model/generation_tests.rs`: the four next-call tests (`the_next_call_after_…`, `each_next_call_has_the_order_of_its_request`, `only_the_narration_of_a_new_input_takes_a_stand_in_input`).
  - `tests/storage/story_storage.rs`: `the_memory_entries_appended_to_a_saved_swipe_read_back_after_its_own`.
  - `src/application/prompting/assembler_tests.rs`: the two story memory tests the branch added. `PromptAssembler::reserve_cut` is on the exception list, so check first whether these tests reach it.
- The spec tests of the feature are `tests/http/story_memory/write_ahead.rs` (scenarios 46.17–46.25 of `docs/specs/story_memory.md`).
- Mutation run `20261205-180020-changed` (2026-12-05, snapshot of `e5efce4a`, base `b1659211`) caught every viable mutant of the 51 changed functions with all these tests present. It does not show whether the spec tests alone catch them.
- The proof method of ticket 29: delete the tests, then run `python build.py mutants start --all --file <production files>`. A new survivor means a deleted test was the only catcher, and that test stays.

## Done when

- A report lists each test with its verdict (kept by which case of rule 2, or deleted) and the run that proves it.
- Deletions land with `python build.py --no-browser` passing.

## Answer

2026-12-06: 3 kept, 8 deleted. Run `20261205-210944-all` (222 mutants, ten tests deleted) left three new survivors, so two tests stay as their only catchers: `only_the_narration_of_a_new_input_takes_a_stand_in_input` (`NextCall::takes_a_new_input`, `NextCall::preset_type`) and `test_an_entry_whose_messages_are_all_kept_is_held_back` (the `<` boundary of `MemoryEntries::shown_before`). Run `20261206-003955-all` caught all 12 mutants of those functions with the two restored. `test_the_history_space_keeps_room_for_the_story_memory_once_the_history_passes_it` stays because it tests `reserve_cut`, an exception function. Same gate result as [ticket 30](./30-task-check-the-flagged-spec-tests.md), combined in one change. Report: [asset 31](../assets/31-write-ahead-tests.md).
