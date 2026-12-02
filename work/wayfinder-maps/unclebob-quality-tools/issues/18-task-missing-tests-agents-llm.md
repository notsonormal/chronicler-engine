# Task: write the missing tests for the Agents, the Narrator, the LLM transport and the failure texts

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Write the missing tests that [asset 11](../assets/11-full-mutation-run.md) lists for these files (19 survivors classed missing-test): `agents/quantifier/utils/parser.rs` (4), `agents/quantifier/prompt.rs` (1), `narration/narrator.rs` (4), `pipeline/job.rs` (1), `connection_test_service.rs` (1), `games/view_query.rs` (1), `llm/transport/utils/response.rs` (2), `error.rs` (3), `utils/harper.rs` (2). Each row of the asset says what the test must check and whether it is an example or a property test.

## Context

Owner decision in [ticket 06](./06-grilling-mutation-testing-value.md), round 3 (2026-11-29): write all 92 missing tests, as task tickets grouped by area. The `response.rs` byte-slice crash is fixed separately in [ticket 13](./13-task-fix-error-body-slice.md); its two rows here are the snippet-length tests.

## Done when

- Every missing-test row of these files has a test that kills its mutant, or a one-line reason in this ticket why the row was wrong.
- New tests follow `tests/STRATEGY.md`: no new test in a file on the legacy list of `tests/infrastructure/guardrails/unit_test_allowlist.rs`.
- Proof: the mutation command of [ticket 19](./19-task-build-mutation-command.md), run on these files, shows the rows caught. The tests can be written before ticket 19 lands (owner, 2026-11-29); the ticket resolves only after this proof.
- `python build.py --no-browser` passes.

## Work

Rows checked at `45504342` (the rows were found at `0c0a83d1`). Every kept row has a test that kills its mutant; the proof run is below.

| Row (asset 11) | Test (file, name) | What kills the mutant |
|---|---|---|
| `quantifier/prompt.rs` `delete !` in `build_system_prompt` | `src/application/agents/quantifier/prompt_tests.rs`: `test_the_override_text_and_the_character_list_are_one_blank_line_apart`, `test_a_prompt_without_an_override_starts_with_the_character_list` | Exact whole-prompt text: one blank line between the override and the list; no leading newlines without an override. |
| `narrator.rs` `delete field max_tokens` in `narrate` | `src/application/narration/narrator_tests.rs`: `test_the_response_length_is_clamped_to_the_room_the_prompt_leaves` | A 2048-token window with `max_tokens` 2000: the call must carry the length that `TokenBudget::response_tokens` gives for the prompt that was sent, and that length is below the budget's 2000. |
| `narrator.rs` `user_message` guard `!text.is_empty()` → `true`; `previous_input` → `None` / `Some("")` | `narrator_tests.rs`: `test_a_continue_whose_input_left_the_history_still_sends_that_input` | History space 0 keeps no entry; the Continue must still send the Input that ended the window as `<PlayerInput>`. |
| `job.rs` `delete field game` in `story_memory_call` | `tests/http/story_memory.rs`: `test_the_writer_call_asks_for_no_more_than_the_connection_ceiling_and_names_the_game` (scenario 46.11, one line added to the scenario in `docs/specs/story_memory.md`) | The memory writer call must carry `game == Some(the Game)`. |
| `connection_test_service.rs` `delete field max_tokens` in `test_connection` | `connection_test_service_tests.rs`: `test_the_probe_asks_the_provider_for_eight_tokens` | A recording provider (the LLM port fake; `ScriptedModel` cannot take the `connection_test` agent name) must receive `max_tokens == 8`. |
| `view_query.rs` `==` → `!=` in `get_character_headshots` | `view_query_tests.rs`: `test_get_character_headshots_gives_the_image_and_name_of_the_present_character_only` | Three Characters with images, one present: exactly that Character's `(image, name)`. |
| `response.rs` `>` → `==` / `>=` in `handle_response` (2 rows) | `response_tests.rs`: `test_a_failed_answer_of_exactly_500_bytes_stays_whole`, `test_a_failed_answer_of_501_bytes_is_cut`, and property `prop_a_failed_answer_keeps_a_head_of_its_body_whatever_the_characters` | The check now lives in `failure_body_head` (ticket 13). The tests go through `handle_response` with a 500 answer: 500 bytes stay whole, 501 bytes get 500 bytes plus "...", and for any mix of 1–4-byte characters the head is a prefix, at most 500 bytes, and the longest that fits. |
| `error.rs` `delete match arm AnswerTooLong` in `llm_error_string` | `src/error_tests.rs`: a new row in `test_llm_error_string_maps_user_facing_messages`, and `test_answer_too_long_display_names_the_size_limit` | Exact text of the arm and of the `Display`. |
| `harper.rs` `>` → `==` / `>=` in `apply_suggestions` (2 rows) | `harper_tests.rs`: `apply_suggestions_applies_an_empty_span_lint_as_an_insertion`, `apply_suggestions_skips_an_inverted_span_and_applies_the_rest` | A `3..3` lint inserts; an inverted `4..2` lint is skipped and the next lint still applies. |

### Dropped rows

- `quantifier/utils/parser.rs` `extract_json_from_code_fence` (4 rows: three body replacements, `+` → `*`): no new test. `test_a_brace_outside_the_code_fence_does_not_stop_the_fence_from_reading` in `parser_tests.rs` came in with commit `c542536a`, after the rows were found. It has prose with braces before the fence, so only the fence reader parses it, and `+` → `*` slices past the end. The proof run catches all four rows and the `+` → `-` mutant.
- `error.rs` `LlmFailure::stopped_at_limit_suffix` (2 rows): the function is gone. `AnswerTooLong` no longer has a `stopped_at_limit` flag; it always means the answer stopped at the limit.
- Not in scope: the two `low-value` rows (`Narrator` `Debug::fmt`, `Job::record_on_span`).

### Finding

None. No test showed a fault in production code, and no production code changed.

### Review follow-up (2026-12-02)

- `test_a_failed_answer_of_600_bytes_keeps_its_first_500_and_a_cut_mark` is gone: the 501-byte test and the property cover it.
- The recording provider of `connection_test_service_tests.rs` stays. `ScriptedModel` takes a call only for one of the five `Role` values, and `connection_test` is no Role of the story. A new `Role` would reach the Connection slots and the agent list, and a mapping to `Narrator` would report the probe as a narration call.

### Proof run

Run `20261202-030139-all` at `d4c2474b`, the full form limited to the 12 functions of the rows (it also covers `handle_response`, `with_provider_factory` and `Job::narrate`, which the function names matched): 58 mutants tested, 55 caught, 0 missed, 3 unviable, 0 timeout. Survivors: none, so none outside the rows.

Run `20261202-051247-all` (commit `432ad5c4`, after the review follow-up changed the clamp test): the full form limited to `Narrator::narrate` and the picker functions of ticket 17. 11 tested, 8 caught, 0 missed, 3 unviable, 0 timeouts. Survivors: none. `delete field max_tokens` (`narrator.rs:152:21`) is caught.
