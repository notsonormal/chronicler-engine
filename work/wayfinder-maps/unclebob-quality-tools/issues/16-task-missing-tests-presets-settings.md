# Task: write the missing tests for presets, setting defaults and seeding

Type: task (AFK)
Status: claimed
Blocked by: —

## Question

Write the missing tests that [asset 11](../assets/11-full-mutation-run.md) lists for these files (15 survivors classed missing-test): `domain/model/utils/settings_defaults.rs` (7), `world_defaults.rs` (1), `settings.rs` (1), `prompt_preset.rs` (1), `bootstrap/run.rs` (2), `bootstrap/load.rs` (2), `application/games/catalogue.rs` (1). Each row of the asset says what the test must check and whether it is an example or a property test.

## Context

Owner decision in [ticket 06](./06-grilling-mutation-testing-value.md), round 3 (2026-11-29): write all 92 missing tests, as task tickets grouped by area. Includes: a preset used by the quantifier or impersonate slot cannot be deleted; boot seeding keeps a preset that has only `writing_style` or `output_format`; Character files next to a World are seeded.

## Done when

- Every missing-test row of these files has a test that kills its mutant, or a one-line reason in this ticket why the row was wrong.
- New tests follow `tests/STRATEGY.md`: no new test in a file on the legacy list of `tests/infrastructure/guardrails/unit_test_allowlist.rs`.
- Proof: the mutation command of [ticket 19](./19-task-build-mutation-command.md), run on these files, shows the rows caught. The tests can be written before ticket 19 lands (owner, 2026-11-29); the ticket resolves only after this proof.
- `python build.py --no-browser` passes.

## Work (2026-12-02)

Status stays claimed until the owner and coordinator accept the proof. Line numbers are at `45504342`, the base of this branch. All 15 rows still exist at HEAD, so no row is dropped. The three `equivalent` rows of `world_defaults.rs` and the one of `settings_defaults.rs` are not missing-test rows and have no test.

Each test sits beside the module whose decision it checks, at its public interface, with no visibility widened and no production code changed. A decision that a player sees through HTTP has a tier-1 test as well.

| Asset row (mutant) | Test | What kills it |
|---|---|---|
| `settings_defaults.rs:5` `default_enable_auto_check` → false | `src/domain/model/settings_tests.rs`: `a_stored_text_check_without_the_auto_check_flag_reads_it_as_on`, `a_new_install_text_check_has_auto_check_on` | The row `{"mode":"Spell"}` and `TextCheckSettings::default()` both assert `enable_auto_check` (and `effective_enable_auto_check`) are true. |
| `settings_defaults.rs:15` `default_active_system_prompt_preset_id` → `String::new()` and → `"xyzzy"` | `settings_tests.rs`: `a_stored_bundle_without_its_slots_reads_the_default_preset_ids` | The bundle row `{"mode":"novel"}` asserts `system_prompt_preset_id == "system_default"`. |
| `settings_defaults.rs:19` `default_active_quantifier_prompt_preset_id` → both | same test | Asserts `quantifier_prompt_preset_id == "quantifier_default"`. |
| `settings_defaults.rs:23` `default_active_impersonate_prompt_preset_id` → both | same test | Asserts `impersonate_prompt_preset_id == "impersonate_default"`. |
| `world_defaults.rs:23` `default_options_always_on` → true | `src/domain/model/world_tests.rs`: `a_manifest_without_its_posture_keys_reads_the_novel_defaults`, `a_world_card_without_options_always_on_reads_it_as_off` | A manifest and a World card without the key assert `options_always_on == false`. The first test also asserts Novel, Third and Past. |
| `settings.rs:217` (now 216 and 217) `ModePresetRegistry::references` `\|\|` → `&&` | `settings_tests.rs`: `the_registry_refuses_to_lose_a_preset_that_any_one_slot_names`; tier 1: `tests/http/prompt_presets.rs::test_delete_refuses_a_preset_named_only_by_the_quantifier_or_impersonate_slot` (scenario 21.37) | One bundle per slot names the preset in that slot only. `references` must be true for each slot, and the delete must answer 400 "Preset is a mode default". |
| `prompt_preset.rs:137` `allows_interactive_fiction` → true | `src/domain/model/prompt_preset_tests.rs`: `a_preset_allows_only_the_modes_it_lists`; tier 1: `tests/http/prompt_presets.rs::test_edit_form_checks_only_the_modes_the_preset_allows` (new scenario 21.45) | A Novel-only preset must answer false, and its edit form must render `allowed_mode_if` without `checked`. |
| `run.rs:263` and `run.rs:264` (now 273, 274, 275) `process_preset_file` `\|\|` → `&&` | `src/bootstrap/run_tests.rs`: `test_ensure_presets_keeps_an_existing_preset_that_has_only_one_text_field` | A table of four rows: an existing preset with only `role`, only `instructions`, only `writing_style`, or only `output_format` set. After `ensure_presets` with a seed file that has all four, the stored preset is equal to the author's preset. |
| `load.rs:144` `!=` → `==` in `process_world_dir` (the `.json` filter) | `src/bootstrap/load_tests.rs`: `test_seed_game_data_seeds_the_character_files_next_to_a_world` | A World with two Character files and a `notes.txt`. `list_characters` returns exactly the two. |
| `load.rs:149` delete `!` in `process_world_dir` | same test, and `test_seed_game_data_seeds_a_new_character_file_once_on_a_later_boot` | The first seeding must add the Characters. After a third file appears, two more boots give exactly the two files' Characters, with no duplicate. |
| `catalogue.rs:249` `==` → `!=` in `GameCatalogue::reset` | `src/application/games/catalogue_tests.rs`: `test_reset_names_the_fresh_game_after_the_sibling_games_of_its_world` | Two Games of one World are named `_1` and `_2`. After reset of the first, the fresh name ends in `_3` and differs from the sibling name. With the mutant the siblings are not counted. |

One spec change: `docs/specs/prompt_presets.md` scenario 21.37 now says that each of the three slots protects its preset, and the new scenario 21.45 states the edit-form flags. Both are cited by the tier-1 tests above.

### Survivors outside the rows

None.

### Findings

None. No test showed wrong production code.

### Checks and the proof run

- `python build.py clippy`: passed (`logs/build_20261202_020002_2343554.log`).
- `python build.py --no-browser`: 239 guardrail tests and 1778 integration tests passed, 3 skipped (`logs/build_20261202_021305_2383299.log`).
- Proof run `20261202-021613-all` (full form limited to the files and functions of the rows, commit `619c5dff`, 32 mutants listed first): 32 of 32 tested, 32 caught, 0 missed, 0 unviable, 0 timeout. The 15 mutants of the rows are in the list, and all are caught. The other 17 mutants of the same functions are caught too.
