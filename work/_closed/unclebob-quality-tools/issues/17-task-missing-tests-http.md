# Task: write the missing tests for the HTTP forms, picker lists and headers

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Write the missing tests that [asset 11](../assets/11-full-mutation-run.md) lists for these files (21 survivors classed missing-test): `http/view_models.rs` (7), `worlds/handlers/worlds.rs` (6), `builders/headers.rs` (2), `utils/fragment.rs` (2), `prompt_presets/handlers` and `templates` (2), `settings/handlers/settings.rs` (1), `utils/answer_words.rs` (1). Each row of the asset says what the test must check and whether it is an example or a property test.

## Context

Owner decision in [ticket 06](./06-grilling-mutation-testing-value.md), round 3 (2026-11-29): write all 92 missing tests, as task tickets grouped by area. Includes the Connection and preset picker lists, the Connection `max_tokens_ceiling` kept on edit, World rules and room images on the World form, and a one-mode preset create.

## Done when

- Every missing-test row of these files has a test that kills its mutant, or a one-line reason in this ticket why the row was wrong.
- New tests follow `tests/STRATEGY.md`: no new test in a file on the legacy list of `tests/infrastructure/guardrails/unit_test_allowlist.rs`.
- Proof: the mutation command of [ticket 19](./19-task-build-mutation-command.md), run on these files, shows the rows caught. The tests can be written before ticket 19 lands (owner, 2026-11-29); the ticket resolves only after this proof.
- `python build.py --no-browser` passes.

## Work (2026-12-02)

The code is at commit `5d97af0d` on branch `missing-tests-http` (working commit, not landed). No production code changed. Rows were found at `0c0a83d1`; every mutated line still exists at `45504342`, so no row is dropped. Line numbers of the asset are the same at HEAD, except that `update_world_handler` and `from_presets` lines moved by a few lines.

Each behaviour that a player sees through HTTP has a tier-1 test with a new scenario in `docs/specs/`. The one decision of a module that no route shows has a unit test beside the module:

- `F`: `src/adapters/driving/http/utils/fragment_tests.rs` (new file, registered in `utils/mod.rs`).

| Asset row (mutant) | Test | What kills it |
|---|---|---|
| view_models.rs:52 `providers` → `vec![]` | `tests/http/settings_connection_form.rs` `test_connection_forms_list_the_providers_and_mark_the_stored_one` (scenario 20.59) | The select has no options, so `added.len() == 3` fails. |
| view_models.rs:57 `==`→`!=` in `providers` | same | The add form selects two providers, not only OpenRouter, and the edit form does not select Ollama. |
| view_models.rs:95:44 `\|\|`→`&&` in `presets` | `tests/http/games_fragment.rs` `test_the_preset_pickers_list_the_presets_of_the_mode_and_keep_the_selected_one_http` (scenario 20.61) | A preset that allows the mode but is not selected drops out of the picker, so the Novel-only preset is not listed. |
| view_models.rs:95:52 `==`→`!=` in `presets` | same | A preset that the mode disallows is listed, and a selected one that the mode disallows drops out and shows as `(missing) id`. |
| view_models.rs:115:12 delete `!` in `from_presets` | same | Adds a `(missing)` entry when the selected preset is present, and omits it when the selected id names no preset. |
| view_models.rs:115:44 `==`→`!=` in `from_presets` | same | Same: the `(missing)` entry depends on the `any` test. |
| view_models.rs:190 `from_check_result` → `vec![]` | `tests/http/actions.rs` `test_text_check_preview_lists_each_issue_with_its_kind_http` (scenario 1.19) | The preview has no `issue-tag spell` span, so the check on the issue list fails. It uses the real Harper checker, as scenario 1.12 does. |
| headers.rs:77 `is_failed` → `true` | `tests/http/failure_display.rs` `test_failure_banner_marks_only_the_failed_role_as_degraded` (scenario 38.20) | All five rows read as degraded, so the count of one fails. |
| headers.rs:77 `is_failed` → `false` | same | No row is degraded, so the count of one fails. |
| answer_words.rs:13:44 `*`→`+` | `tests/http/answer_words.rs` `test_a_long_rejection_reaches_the_second_line_whole` (scenario 45.25) | The read limit is 1088 bytes. The 2000-letter rejection of `/history/{id}` reads as empty, so the second line is missing. |
| fragment.rs:19 `render_failure_response` → empty responses | F `test_a_template_that_fails_to_render_answers_500_with_the_template_error` | The answer is an empty 200, so the status check fails. |
| prompt_presets handler:173 `\|\|`→`&&` in `save_preset_handler` | `tests/http/prompt_presets.rs` `test_create_with_one_mode_checked_saves_the_preset_for_that_mode_only` (scenario 21.46) | A post with one flag stores both modes. The test runs the four flag cases. |
| prompt_presets templates:83 `impersonate_cards` → `vec![]` | `tests/http/prompt_presets.rs` `test_each_list_of_the_panel_shows_the_presets_of_its_own_type` (scenario 21.47) | The Impersonate section lacks its preset name. |
| settings handler:273 delete field `max_tokens_ceiling` | `tests/http/settings_connection_form.rs` `test_editing_a_connection_keeps_its_ceiling` (scenario 20.60) | The stored ceiling is `None`, not `Some(8000)`. |
| worlds.rs:59 `global_rules_list` → `vec![]`, `vec![String::new()]`, `vec!["xyzzy"]` | `tests/http/worlds.rs` `test_world_rules_field_saves_one_rule_per_non_blank_line_http` (scenario 25.21) | The stored rules are not `["a", "b"]`, on update and on create. |
| worlds.rs:61 delete `!` in `global_rules_list` | same | It keeps only the blank lines, so the rules are not `["a", "b"]`. The asset names a property test. An example with a blank line and a padded line kills it too, so I wrote no property test. |
| worlds.rs:80:68 delete `!` in `into_world_card` | `tests/http/worlds.rs` `test_world_default_room_image_field_saves_a_path_and_drops_an_empty_value_http` (scenario 25.22) | A create with `/x.png` stores `None`, and one with an empty value stores `Some("")`. |
| worlds.rs:198:72 delete `!` in `update_world_handler` | same | The same on update. |

Dropped rows: none.

Two points of the tests that differ from the asset text:

- The add form of a Connection starts with OpenRouter selected. The asset says "the stored one is selected". Scenario 20.59 says it as it is.
- The rejection of a path that is no number answers 400, not 422. The 422 of scenario 45.23 is for a form field. Scenario 45.25 says 400.

Scenario numbers: ticket 16 took 21.45 first, so the two `prompt_presets.md` scenarios of this ticket are 21.46 and 21.47 after the merge (2026-12-02).

Checks: `python build.py --no-browser` passed (log `logs/build_20261202_031049_2596310.log`: 1777 tests passed, 239 guardrail tests passed).

## Review follow-up (2026-12-02)

- The property test of the preset picker is gone. It copied the production filter, so it checked the code against itself. The picker feeds the System, Quantifier and Impersonate selects of the Game posture form, which the player sees, so scenario 20.61 in `docs/specs/games.md` now states it, and `tests/http/games_fragment.rs` `test_the_preset_pickers_list_the_presets_of_the_mode_and_keep_the_selected_one_http` covers it.
- Scenarios 25.21, 25.22 and 20.60 say "200 with an empty body", and their tests now check it with `assert_answers_nothing`. Scenario 25.22 now says it too.
- `fragment_tests.rs` lost `test_a_template_that_renders_answers_200_with_its_html`: no mutant depends on it alone.

## Proof (2026-12-02)

The tests change no production function, so I used the full form limited to the functions of the rows.

- Run `20261202-040637-all` (commit `5d97af0d`): 44 tested, 31 caught, 0 missed, 13 unviable, 0 timeouts. Survivors: none. Every row above is in its list.
- Run `20261202-043250-all` (commit `5d97af0d`): the whole of `utils/answer_words.rs`, because the row at line 13 is a `const` that has no function name. 34 tested, 26 caught, 0 missed, 8 unviable, 0 timeouts. Survivors: none, so no mutant outside the rows survived. Both mutants of line 13:44 are caught.
- Run `20261202-051247-all` (commit `432ad5c4`, after the review follow-up): the full form limited to `SelectOptionView::presets`, `SelectOptionView::from_presets` and `Narrator::narrate` in `view_models.rs` and `narrator.rs`. 11 tested, 8 caught, 0 missed, 3 unviable, 0 timeouts. Survivors: none. The four `view_models.rs` rows of the picker (95:44, 95:52, 115:12, 115:44) and `narrate`'s `delete field max_tokens` (152:21) are caught.
