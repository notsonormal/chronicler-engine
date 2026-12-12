# Spec-test checks of the 34 flagged tests (ticket 30)

Re-checked at `bd6bea54` against the flags of [20-run/spec_first_flags.tsv](20-run/spec_first_flags.tsv), which were computed at `2c629fe0`. All 34 tests still exist under the same names and tags. No test was renamed, merged or deleted since then.

The three checks (owner, 2026-12-04):

1. The test checks a result the player can see.
2. The test is not the same promise as another scenario with different values.
3. The test checks what the scenario claims, not only the status code.

A failed request shows its body to the player: `assets/dashboard-errors.js` renders the answer text in the form slot or the notice. So for a refusal, the body is the result the player sees, and a test that checks only the status fails check 1.

**Counts:** 26 pass, 8 fixed, 0 merge proposed, 0 gone since `2c629fe0`.

No twin is the same promise. Every twin pair is on two routes or is two different refusals of one route, and the complete-specs rule of `tests/STRATEGY.md` asks for each refusal of each route. Asset 29 calls three pairs merge candidates (games 17.2/17.3, settings 20.48/20.49, worlds 25.18/25.20) and notes the games 20.4–20.6 set. Each of these has a different route or a different refusal text, so this report proposes no merge.

## Results

| Test | Scenario | Flag | Re-check at `bd6bea54` | Verdict | Reason |
|---|---|---|---|---|---|
| `autoplay::run::test_a_budget_of_the_maximum_starts_a_run` | autoplay 41.9 | twin | same body, still the twin of 41.10 | pass | Two promises: 100 is the largest budget that is accepted (41.9), and no field means 10 (41.10). Both check the status label the player sees. |
| `autoplay::run::test_a_start_with_no_cycles_field_runs_with_a_budget_of_ten` | autoplay 41.10 | twin | same | pass | The default budget, a promise other than the upper bound of 41.9. |
| `dashboard::test_the_debug_state_answers_500_on_a_storage_failure` | dashboard 39.7 | status-only | the handler answers a bare `StatusCode` with an empty body | pass | The status is the whole answer. There is no body to check, and the scenario claims only the 500. |
| `games_config::test_mode_switch_failure_surfaces_500_error_span_http` | games 20.6 | twin | same | pass | `POST /games/{id}/mode` is another route than posture and presets. Each checks the error fragment that names the failure. |
| `games_config::test_posture_save_failure_surfaces_500_error_span_http` | games 20.4 | twin | same | pass | `POST /games/{id}/posture`: the error answer of its own route. |
| `games_config::test_presets_save_failure_surfaces_500_error_span_http` | games 20.5 | twin | same | pass | `POST /games/{id}/presets`: the error answer of its own route. |
| `games_create::test_create_game_handler_unknown_persona_key` | games 17.3 | twin | same | pass | Another refusal than 17.2: another lookup and another text ("Persona not found"). |
| `games_create::test_create_game_handler_unknown_world_key` | games 17.2 | twin | same | pass | Another refusal than 17.3, with the text "World not found". |
| `games_delete::test_delete_game_handler_unknown_id_is_idempotent` | games 19.3 | status-only | still checks only the 200 | fixed | The scenario says "idempotent". The test now also checks that the saved Game stays in the Games list and that the active Game does not change. |
| `prompt_presets::test_activate_missing_preset_returns_error` | prompt_presets 21.24 | twin | same, exact body | pass | Another route (activate) with its own text ("was not activated"). The spec sentence is out of date; see For the owner. |
| `prompt_presets::test_create_preset_case_and_space_variant_is_refused` | prompt_presets 21.30 | twin-other-spec | checked only "already exists" | fixed | Presets and Connections are other routes and other code, so it is not a twin. The scenario says "a system preset with that name", and the test now checks "A system preset named". |
| `prompt_presets::test_create_preset_invalid_type_returns_error` | prompt_presets 21.11 | twin | same, exact body | pass | Another refusal (invalid type on create) than the update refusals 21.15 and 21.17. The spec sentence is out of date. |
| `prompt_presets::test_create_preset_missing_type_returns_422` | prompt_presets 21.12 | status-only | still checks only the 422 | fixed | It now checks that the rejection body names `preset_type` (the text the player sees) and that the panel does not list the rejected preset. |
| `prompt_presets::test_delete_default_preset_returns_error` | prompt_presets 21.20 | twin | same, exact body | pass | Another refusal of the delete route than 21.19 (a default preset, not a missing one), with another text. The spec sentence is out of date. |
| `prompt_presets::test_delete_missing_preset_returns_error` | prompt_presets 21.19 | twin | same, exact body | pass | The missing-preset refusal of delete, not the same as the default-preset refusal. The spec sentence is out of date. |
| `prompt_presets::test_duplicate_missing_preset_returns_error` | prompt_presets 21.22 | twin | same, exact body | pass | Another route (duplicate) with its own text ("was not duplicated"). The spec sentence is out of date. |
| `prompt_presets::test_prompt_preset_add_form_of_an_unknown_type_is_refused` | prompt_presets 21.43 | twin | same, exact body | pass | The Add form route and the unknown-type cause. 21.6 is the Edit form and the default-preset cause. The spec sentence is out of date. |
| `prompt_presets::test_prompt_preset_edit_form_default_returns_error` | prompt_presets 21.6 | twin | same, exact body | pass | Another route and another cause than 21.43. The spec sentence is out of date. |
| `prompt_presets::test_prompt_preset_edit_form_missing_returns_error` | prompt_presets 21.5 | twin | same, exact body | pass | The 404 of the Edit form route. 21.8 is the 404 of the View form, another route. The spec sentence is out of date. |
| `prompt_presets::test_prompt_preset_view_form_missing_returns_error` | prompt_presets 21.8 | twin | same, exact body | pass | The 404 of the View form route. The spec sentence is out of date. |
| `prompt_presets::test_update_default_preset_returns_error` | prompt_presets 21.17 | twin | same, exact body | pass | Another refusal of update (a default preset) than 21.15 (a missing preset). |
| `prompt_presets::test_update_missing_preset_returns_error` | prompt_presets 21.15 | twin | same, exact body | pass | The missing-preset refusal of update. |
| `retrigger::test_retrigger_no_game_context_returns_400_http` | retrigger 14.6 | status-only, twin-other-spec | still checks only the 400 | fixed | It now checks the text "No active game", as reset 7.4 and dashboard 39.10 do. The twin swipe_new 11.2 is another route. |
| `retrigger::test_retrigger_that_names_a_message_that_is_not_the_last_is_refused_http` | retrigger 15.2 | twin-other-spec | same, through the shared helper | pass | Another route with its own first line ("the retrigger was not started"). The shared helper checks both lines and that the story is unchanged. |
| `settings::test_connection_add_case_and_space_variant_is_refused` | settings 20.10 | twin-other-spec | checked only "already exists" | fixed | Not a twin of presets 21.30. The scenario says "a connection with that name", and the test now checks "A connection named". |
| `settings::test_connection_add_with_an_invalid_form_names_the_typed_name` | settings 20.49 | twin | same | pass | `POST /connections/add` is another route than the edit route of 20.48. |
| `settings::test_connection_edit_with_an_invalid_form_names_the_typed_name` | settings 20.48 | twin | same | pass | `POST /connections/{id}/edit`: the refusal of its own route. |
| `story_log::test_a_delete_that_names_a_message_that_is_not_the_last_is_refused` | story_log 8.17 | twin-other-spec | same, through the shared helper | pass | Another route (`/history/delete`) with its own first line ("the Message was not deleted"). |
| `swipe_new::test_retry_no_game_context_returns_400_http` | swipe_new 11.2 | status-only, twin-other-spec | still checks only the 400 | fixed | It now checks the text "No active game". Retrigger 14.6 is another route. |
| `swipe_new::test_retry_that_names_a_message_that_is_not_the_last_is_refused_http` | swipe_new 12.2 | twin-other-spec | same, through the shared helper | pass | Another route with its own first line ("the Retry was not started"). |
| `worlds::test_world_create_with_scenarios_that_do_not_parse_names_the_typed_name_http` | worlds 25.20 | twin | same | pass | The create route, with the text "was not created". |
| `worlds::test_world_posture_storage_failure_returns_500_http` | worlds 25.5 | status-only | still checks only the 500 | fixed | It now checks that the error fragment names the storage failure, as games 20.4 does. |
| `worlds::test_world_posture_unknown_world_returns_bad_request_http` | worlds 25.5 | status-only | still checks only the 400 | fixed | It now checks that the refusal names the unknown key and says "not found". |
| `worlds::test_world_update_with_scenarios_that_do_not_parse_names_the_typed_name_http` | worlds 25.18 | twin | same | pass | The update route, with the text "was not saved". |

## For the owner

No scenario removal is proposed. Two kinds of spec-text change were proposed. The owner approved both on 2026-12-05, and the coordinator applied them, with the review fixes listed at the end.

### A. Then lines for what the fixed tests now check

The six fixed tests below now check a body or a state that their scenario does not state. The proposed line makes the spec say what the test checks. The settings 20.10 and prompt_presets 21.30 fixes need no spec change, because their spec already says it.

- `docs/specs/games.md`, Scenario 19.3. Current: `Then the response status is "200 OK"`. Proposed addition: `And a GET /screen?parts=games still lists every saved game` and `And the active game is unchanged` (a Given of one saved game is needed too).
- `docs/specs/prompt_presets.md`, Scenario 21.12. Current: `Then the response is 422 Unprocessable Entity (axum Form rejection)`. Proposed addition: `And the response body names the missing field preset_type` and `And a following GET /screen?parts=prompt-presets does not list the preset`.
- `docs/specs/retrigger.md`, Scenario 14.6. Current: `Then the response is 400 Bad Request`. Proposed addition: `And the response body mentions "No active game"`.
- `docs/specs/swipe_new.md`, Scenario 11.2. Current: `Then the response is 400 Bad Request`. Proposed addition: `And the response body mentions "No active game"`.
- `docs/specs/worlds.md`, Scenario 25.5. Current: `When the client POST /worlds/{key}/posture for an unknown key` / `Then the response is a 400`. Proposed: `Then the response is a 400 carrying an error fragment that names the key and says it was not found`.
- `docs/specs/worlds.md`, Scenario 25.5. Current: `When the storage rejects the world update` / `Then the response is a 500`. Proposed: `Then the response is a 500 carrying an error fragment that names the storage failure`.

### B. Body sentences that do not match the engine

These scenarios say "the response body is" an exact text. The engine answers a longer text, and the test checks the longer text exactly. So the spec does not describe the system as it is. The fix is the spec text, not the test.

| Spec, scenario | Current sentence | Body the engine answers (the test checks it) |
|---|---|---|
| `docs/specs/prompt_presets.md` 21.43 | ``And the response body is `<div class="error-message">Invalid preset type</div>` `` | `<div class="error-message">The form was not opened: Invalid preset type.</div>` |
| `docs/specs/prompt_presets.md` 21.5 | ``And the response body is `<div class="error-message">Preset not found</div>` `` | `<div class="error-message">The form was not opened: Preset not found.</div>` |
| `docs/specs/prompt_presets.md` 21.6 | ``And the response body is `<div class="error-message">Cannot edit default presets</div>` `` | `<div class="error-message">The form was not opened: Cannot edit default presets.</div>` |
| `docs/specs/prompt_presets.md` 21.8 | ``And the response body is `<div class="error-message">Preset not found</div>` `` | `<div class="error-message">The form was not opened: Preset not found.</div>` |
| `docs/specs/prompt_presets.md` 21.11 | ``And the response body is `<div class="error-message">Invalid preset type</div>` `` | `<div class="error-message">The preset was not saved: Invalid preset type.</div>` |
| `docs/specs/prompt_presets.md` 21.19 | ``And the response body is `<div class="error-message">Preset not found</div>` `` | `<div class="error-message">The preset was not deleted: Preset not found.</div>` |
| `docs/specs/prompt_presets.md` 21.20 | ``And the response body is `<div class="error-message">Cannot delete default presets</div>` `` | `<div class="error-message">The preset &quot;Default Test System&quot; was not deleted: Cannot delete default presets.</div>` |
| `docs/specs/prompt_presets.md` 21.22 | ``And the response body is `<div class="error-message">Preset not found</div>` `` | `<div class="error-message">The preset was not duplicated: Preset not found.</div>` |
| `docs/specs/prompt_presets.md` 21.24 | ``And the response body is `<div class="error-message">Preset not found</div>` `` | `<div class="error-message">The preset was not activated: Preset not found.</div>` |
| `docs/specs/prompt_presets.md` 21.40 | ``And the response body is `<div class="error-message">Cannot delete preset used by 1 game</div>` `` | `<div class="error-message">The preset &quot;Game Ref&quot; was not deleted: Cannot delete preset used by 1 game.</div>` |
| `docs/specs/prompt_presets.md` 21.40 | ``And the response body is `<div class="error-message">Cannot delete preset used by 2 games</div>` `` | `<div class="error-message">The preset &quot;Game Ref&quot; was not deleted: Cannot delete preset used by 2 games.</div>` |

### Applied with the review fixes (2026-12-05)

- Section A shows the first proposals. For 19.3 the applied text differs: "Given two created games, one of them active" and "still lists the game that is not active", because the Saved Games list leaves out the active Game (games 20.10). For 25.5 the applied text says "whose body names", because the tests check the body text, not the fragment.

- The two 21.40 rows above were found by the coordinator, not by the first pass.
- The doc review found three more points, fixed in the same change: the names in 21.20 and 21.40 are written `&quot;`, as the engine sends them; 21.12 names its preset ("Missing Type") and no longer names a library; the last line of 21.25 had the same out-of-date body, and its test `test_activate_refuses_preset_not_allowed_for_mode` carried the tag of 21.26, so the tag moved to 21.25.
