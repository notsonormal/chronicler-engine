# Ticket 31: the spec-first test rule applied to the write-ahead tests

Date: 2026-12-05/06. Worktree `write-ahead-test-rule` off `bd6bea54`. Ticket: [31](../issues/31-task-apply-the-rule-to-the-write-ahead-tests.md).

## Method

The implementer read the eleven tests and deleted ten of them. It kept `test_the_history_space_keeps_room_for_the_story_memory_once_the_history_passes_it`, because it tests the history space of `PromptAssembler::reserve_cut`, which is on the exception list of `tests/STRATEGY.md`. The storage test checks an append order, which a mutant of `stories.rs` or `transaction.rs` can change, so it is not a mutant-invisible fact. The implementer then ran mutation testing on the production files those tests exercise, and stopped before it read the result. The coordinator restored the tests that the run showed were the only catchers, and proved them with a second run.

## Runs

| Run | Scope | Result |
|---|---|---|
| `20261205-210944-all` | 10 tests deleted; `memory_entry.rs`, `generation.rs`, `stories.rs`, `transaction.rs`, `assembler.rs` | 222 mutants: 164 caught, 4 missed, 54 unviable. 1 miss is accepted (`MemoryEntries::none`). 3 are new survivors. |
| `20261206-003955-all` | 2 tests restored; the 3 functions of the survivors | 12 mutants: 12 caught, 0 missed. |

The three new survivors of the first run:

- `generation.rs:194` `NextCall::takes_a_new_input` → `true`
- `generation.rs:198` `NextCall::preset_type` → `Default::default()`
- `memory_entry.rs:60` `MemoryEntries::shown_before`: `<` → `<=`

## Verdicts

| File | Test | Verdict | Evidence |
|---|---|---|---|
| `memory_entry_tests.rs` | `test_an_entry_whose_messages_are_all_kept_is_held_back` | kept: the only catcher of a mutant | the `<` → `<=` survivor; the test puts an entry's first Message exactly on the first kept Message |
| `memory_entry_tests.rs` | `test_an_entry_whose_first_message_left_shows_while_its_last_is_kept` | deleted | no new survivor |
| `memory_entry_tests.rs` | `test_with_no_kept_message_every_entry_shows` | deleted | no new survivor |
| `memory_entry_tests.rs` | `test_the_shown_entries_keep_their_order` | deleted | no new survivor |
| `generation_tests.rs` | `the_next_call_after_an_unanswered_input_is_a_continue` | deleted | no new survivor |
| `generation_tests.rs` | `the_next_call_after_a_narration_is_a_new_input_or_an_impersonate` | deleted | no new survivor |
| `generation_tests.rs` | `each_next_call_has_the_order_of_its_request` | deleted | no new survivor |
| `generation_tests.rs` | `only_the_narration_of_a_new_input_takes_a_stand_in_input` | kept: the only catcher of two mutants | the `takes_a_new_input` and `preset_type` survivors |
| `tests/storage/story_storage.rs` | `the_memory_entries_appended_to_a_saved_swipe_read_back_after_its_own` | deleted | no new survivor |
| `assembler_tests.rs` | `test_the_history_space_keeps_room_for_the_story_memory_once_the_history_passes_it` | kept: tests `reserve_cut`, an exception function | not deleted, so neither run tested its loss |
| `assembler_tests.rs` | `test_the_story_memory_holds_back_an_entry_whose_first_message_is_kept` | deleted | it calls `reserve_cut` only to find the first kept Message, and asserts the hold-back of the story memory, not the edge inputs of `reserve_cut`; no new survivor in `assembler.rs` |

Result: 3 kept, 8 deleted. `python build.py --no-browser` passed with the two restored: `logs/build_20261206_004002_1026735.log` in the worktree (268 guardrail, 916 integration, 3 skipped).

## What the survivors say (inferred)

No spec test tells the Narration of a new Input from an Impersonate by the stand-in Input or by the preset the write ahead plans with. A change there would alter which history cut the write ahead plans for, which the spec scenarios do not observe.
