# Task: write the missing tests for Swipe state, Character and World storage

Type: task (AFK)
Status: claimed
Blocked by: —

## Question

Write the missing tests that [asset 11](../assets/11-full-mutation-run.md) lists for these files (11 survivors classed missing-test): `storage/stories.rs` (1), `models/character.rs` (5), `worlds.rs` (2), `utils/plumbing.rs` (2), `changes.rs` (1). Each row of the asset says what the test must check and whether it is an example or a property test.

## Context

Owner decision in [ticket 06](./06-grilling-mutation-testing-value.md), round 3 (2026-11-29): write all 92 missing tests, as task tickets grouped by area. The first row: a Message whose active Swipe is not Swipe 0 must give the next generation that Swipe's state. The two migration rows need a database fixture at an older version.

## Done when

- Every missing-test row of these files has a test that kills its mutant, or a one-line reason in this ticket why the row was wrong.
- New tests follow `tests/STRATEGY.md`: no new test in a file on the legacy list of `tests/infrastructure/guardrails/unit_test_allowlist.rs`.
- Proof: the mutation command of [ticket 19](./19-task-build-mutation-command.md), run on these files, shows the rows caught. The tests can be written before ticket 19 lands (owner, 2026-11-29); the ticket resolves only after this proof.
- `python build.py --no-browser` passes.

## Work

Rows were found at commit `0c0a83d1`. At HEAD (`45504342`) every row's line is still there, at a shifted line number (for example `worlds.rs:211` is now `:207`). No row was dropped for a changed meaning.

| Row (asset 11) | Test | What kills the mutant |
|---|---|---|
| `stories.rs` `active_swipe_index` with `Ok(0)` | `tests/storage/story_storage.rs` `tail_answers_the_state_of_the_active_swipe_of_the_message_before_the_last` | The first Message gets a Swipe 1 with another Room and becomes the active Swipe. A second Message follows. The tail must carry `SwipeAt { swipe: 1 }` and the Room of Swipe 1. `Ok(0)` gives Swipe 0. |
| `models/character.rs` `from_row` `+`→`*` at 28, 29, 32 | `characters_tests.rs` `prop_a_stored_character_sheet_reads_back_whole` (property) | Eight words, each with its own tag in front, make a sheet. The sheet is seeded as a Character. `get_character` and `list_characters` must give the same sheet. A column read from the wrong place gives another text. |
| `models/character.rs` `to_sheet` `delete !` at 46, 47 | the same property, and `characters_tests.rs` `test_a_stored_empty_summary_or_image_reads_as_none` | The property stores non-empty summary and image, so the mutant reads them as none. The example sets the three columns to `''` with SQL and reads none; `seed_character` itself stores empty text as NULL, so the example needs the SQL update. The row at line 48 (`headshot_image`) is killed by the same two tests. |
| Persona side of the sheet round trip | `personas_tests.rs` `test_a_stored_persona_sheet_reads_back_whole` | An example round trip of a Persona sheet. The asset says only the Character round trip kills the `from_row` mutants (the Persona column index is the same under `+` and `*`). This test pins the Persona read. It kills no mutant of its own. |
| `worlds.rs` `is_unique_violation` `true` (guard at `:207` and the function at `:229`) | `tests/storage/world_storage.rs` `test_create_world_failing_for_another_reason_is_a_database_error_not_a_duplicate` | A `RAISE(ABORT)` trigger on `worlds` makes the insert fail without a UNIQUE violation. The test expects `EngineError::Database` with context `Failed to write the world row`. The mutant answers `WorldAlreadyExists`. |
| `plumbing.rs` `backfill_game_world_key` (step 12) | `plumbing_tests.rs` `test_v12_adds_the_world_key_to_an_old_games_table_and_backfills_it_from_the_world_name` | A hand-built `games` table without `world_key`, migrated to version 11. A game with a known world name and a game with an unknown one. After step 12 the first has the world's key and the second has `redmist_estate`. `Ok(())` leaves the column missing. `delete !` skips the `ALTER`. |
| `plumbing.rs` `drop_world_starting_room` (step 14) | `plumbing_tests.rs` `test_v14_drops_the_starting_room_column_of_an_old_worlds_table_and_keeps_the_rows` | A `worlds` table that has `starting_room_id`, migrated from 13 to 14. The column must be gone and the row kept. |
| `changes.rs` `forget_game` | `changes_tests.rs` (new file, registered in `storage/mod.rs`) `a_forgotten_game_reads_as_zeros_and_another_game_keeps_its_numbers` | Raises all kinds for one Game, forgets it, and reads zeros. A second Game keeps its numbers. The test calls `ChangeCounters` directly, not through the gate: the mutant is in `forget_game`, and the storage tier cannot reach the gate. The two gate call sites are not covered by this test. |

Rows not turned into a test, with the reason:

- `models/character.rs:78` `DbCharacter::from_row` `+`→`-` (class DC): `updated_at` is read and never used. The fix is to remove the field, which is a production change, so it stays out of this ticket.
- `changes.rs:115` (`log`, two rows) and `plumbing.rs` rows of class LV, EQ and DC: these were never missing-test rows (asset 11 gives them no test).

No finding from step 4: no test showed a fault in the production code.

### Proof run

Run `20261202-034604-all`, commit `ca27b7f3`, `--all` limited to eight functions in five files. Mutants listed: 33 (every row above is among them, and the `delete !` at `plumbing.rs:385:8` is new). Tested 33, caught 32, missed 0, unviable 1 (`DbCharacterSheet::from_row` with `Ok(Default::default())`), timeout 0. Survivors: none, so none outside the rows.

Checks: `python build.py clippy` passed, `python build.py --no-browser` passed (guardrails 239 passed, integration 1773 passed, 3 skipped).
