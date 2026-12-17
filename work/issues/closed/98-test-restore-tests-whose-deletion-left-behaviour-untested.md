# Restore the tests whose deletion left a behaviour with no test

Source: the 14-day code review of 2026-12-17 (`tmp/reports/14day-code-change-report/test-police-integration-unit.md` TP-1 to TP-3, `spec-turn-flow-and-prompts.md`). The reports are scratch files in the main checkout. Each fact below was checked again against `d2813c07`.

## Problem

Two deliberate prunes deleted tests that were the only check of a behaviour. The code still has the behaviour, and today nothing fails if it breaks.

| Behaviour | Where | Deleted by | Left today |
|---|---|---|---|
| `parse_chat_response` reads errors in HTTP-200 bodies, a missing `choices` or `message`, a reasoning-only answer with null content, malformed JSON, and `stopped_at_limit = true` | `src/adapters/driven/llm/transport/utils/response.rs` | `d259b339` (2026-12-05, unclebob ticket 29, the spec-first rule) | 4 tests in `response_tests.rs`, against 24 before. `ScriptedModel` does not go through the parser, so no spec test reaches it. |
| `sanitize_llm_output` removes a leading `<channel\|>`, `<\|channel>thought…<channel\|>` blocks and turn markers, and trims each line | `src/application/prompting/sanitize.rs:33` | `d259b339` (the tests were in `narrator_tests.rs`) | Only the `<br>` tests in `sanitize_tests.rs`, and one `<thought>` block in a fixture. |
| A deleted Game takes its Messages, Swipes and other child rows with it (`ON DELETE CASCADE`, and `PRAGMA foreign_keys = ON` in `src/adapters/driven/storage/db.rs:33`) | storage | `d259b339` (`test_db_cascade_delete_game` in `db_tests.rs`) | `tests/http/games_delete.rs` checks only that the Game leaves the panel. No test reads the child rows. |
| The "Saved" line clears when the next save starts (turn-flow 04 item 7) | `flagSaved` in `assets/dashboard-saves.js` | `c3d0e7a9` (2026-12-16, test-suite-lean ticket 14) deleted Scenario 40.6 and `check_the_saved_line_clears_when_the_next_save_starts` | Scenarios 40.4 and 40.8 check only that the "Saved" line appears. |

- **Known:** test-suite-lean ticket 15 ran a targeted mutation check. It covers only the HTTP handlers and services of tickets 06 and 09 (12 files). It did not cover `response.rs`, `sanitize.rs` or the storage cascade. The browser binary never catches a mutant, so it cannot cover Scenario 40.6.
- **Known:** `tests/STRATEGY.md` "Unit-test exceptions" keeps edge tests for the agent parsers and `failure_body_head`, but not for `parse_chat_response` or `sanitize_llm_output`. Under the spec-first rule as written, their edge tests have no home.
- **Known:** the owner chose to delete Scenario 40.6 in test-suite-lean ticket 11 ("repeats 40.4 + 40.8"). That reason is false: 40.4 and 40.8 do not check that the line clears.
- **Inferred:** `parse_chat_response` and `sanitize_llm_output` meet the reason the exception table gives for the agent parsers: "A real model answers in untidy shapes. `ScriptedModel` in the spec tests sends only clean answers."

## Plan review corrections (2026-12-17)

- **Known:** `sanitize_llm_output` is reachable from tier 1. `LlmRecorder::complete` (`src/application/llm_recorder.rs:136`) runs it on every answer, and the recorder wraps `ScriptedModel` (see `narrator_tests.rs:363`). A Narration that shows a model's thought block or a turn marker is a behaviour a player sees. So rule 1 of `tests/STRATEGY.md` asks for a spec scenario, not an exception.
- **Known:** the leading `<channel|>` comes from the engine itself. For Gemma 4, `chat_completions.rs:122-127` ends the prompt with `<|turn>model\n<|channel>thought\n<channel|>`.
- **Known:** `parse_chat_response` is not reachable from tier 1, but it is not untested. `chat_completions_tests.rs` drives it through `ChatCompletionsMock::answering` for a clean answer and for an empty answer. The gaps are an error in an HTTP-200 body, a missing `choices` or `message`, malformed JSON, and `stopped_at_limit = true`.
- **Known:** rule 2 of `tests/STRATEGY.md` already allows a unit test for "a mutant that no spec test catches". No spec test reaches `parse_chat_response`, so its tests need no new exception when each one kills a mutant.
- **Known:** Scenario 33.7 (`tests/http/llm_messages.rs:442`) claims that a delete of a Game removes its attempts. Its test reads the panel with the default filter, which selects the active Game. So it passes even when the cascade fails. With `llm_game=all` it would check the cascade, and the `foreign_keys` pragma with it.
- **Known:** the deleted Scenario 40.6 test was already a stub-browser test (`tests/browser/stub/settings.rs`, deleted by `c3d0e7a9`). Its helper `hold_requests_ending_with` still exists in `tests/browser/stub/support.rs:274`. Scenario 27.28 checks that a refused save clears a "Saved" line. That is `settleSave`, not the clear at the start of a save.

## Decisions (owner, 2026-12-17)

1. The output cleaner: one tier-1 scenario that loops over the edge inputs (option A).
2. `parse_chat_response`: one adapter test for each surviving mutant, with no new exception (option A).
   - **Changed (owner, 2026-12-17):** the mutation run found no surviving mutant before any test was written, because cargo-mutants makes only coarse mutants and never changes a JSON shape. So `parse_chat_response` joins the unit-test exception table in `tests/STRATEGY.md`, with the agent parsers' reason, and its adapter tests stay.
3. The cascade: fix the Scenario 33.7 test to read `llm_game=all`, and add one storage test that counts the rows left in each child table.
4. The "Saved" line: a new step in Scenario 40.4. Scenario 40.6 stays deleted.
5. `implementer` builds this issue, in parallel with issue 97.

## Clashes with the uncomplect map (checked 2026-12-17)

- **Ticket 06 (open, blocked by 01 and 05):** an answer that is empty after the markers are removed must fail before its record is saved. Keep each scenario input non-empty after cleaning, so that the cleaner scenario does not depend on how ticket 06 judges an empty answer.
- **Ticket 05 (open):** reshapes `LlmRecorder`, where the cleaner is called. The tier-1 scenario does not name the call site, so it survives that change.
- **Ticket 15 (claimed):** removes the storage `Backend` enum in `core.rs`. `test_row_count` reads through the `#[cfg(feature = "testing")]` `Storage::with_connection` accessor in `core.rs`, which matches `Backend::Sqlite`; ticket 15 must rewrite that accessor. The storage test uses only `Storage::new_in_memory`, which stays.

## Questions for the owner (answered above)

1. **How should the sanitizer be tested?**
   - (A) One tier-1 scenario: "A Narration shows none of the model's thought blocks, channel markers or turn markers". One test loops over the edge inputs. *Recommended:* it is a behaviour a player sees, so rule 1 places it, and no exception is needed.
   - (B) Add `sanitize_llm_output` to the exception table and restore the unit tests from `d259b339^:src/application/narration/narrator_tests.rs`.
2. **How should `parse_chat_response` be tested?**
   - (A) Under rule 2: one adapter test in `chat_completions_tests.rs` for each surviving mutant, through `ChatCompletionsMock::answering`. *Recommended:* no new exception, and the test goes through the adapter's public interface.
   - (B) Add it to the exception table, with the reason the agent parsers have, and restore the edge tests from `d259b339^:.../response_tests.rs`.
3. **How should the delete cascade be tested?** *Recommended: both parts.*
   - Fix the Scenario 33.7 test to read `llm_game=all`. Then a spec test catches a cascade failure.
   - Add one storage test in `tests/storage/` that deletes a Game and counts the rows left in `messages`, `message_swipes`, `rewrite_rows`, `game_docks` and `llm_messages`. No spec test sees those rows.
4. **The "Saved" line that clears when the next save starts:**
   - (A) Restore Scenario 40.6 and its stub-browser test from `c3d0e7a9^`.
   - (B) Add the step to Scenario 40.4: "When the next save request is held, Then #text-check-status shows no text". *Recommended:* one page load fewer, and the granularity rule allows it. Ticket 11 wanted fewer scenarios, and its only mistake was the reason.

## Steps

1. Check that no mutation run is live (`python build.py mutants status`).
2. Run `python build.py mutants start --file src/adapters/driven/llm/transport/utils/response.rs --file src/application/prompting/sanitize.rs` to list the gaps before any test is written.
3. Write the tests that the answers to questions 1 to 4 choose.
4. Run the same mutation run again.

## Not in scope

- Other tests that `d259b339` and `c3d0e7a9` deleted. This issue covers only the four behaviours that the review found with no test.
- Issue 94's stale references.

## What already exists

- `ChatCompletionsMock::answering` (`src/test_support/chat_completions_mock.rs`) serves any raw body to the real adapter.
- `hold_requests_ending_with` and `window.heldRequestsSeen` (`tests/browser/stub/support.rs:274`) hold a save in flight.
- `two_game_app`, `seed` and `attempt_of` in `tests/http/llm_messages.rs` seed attempts for Scenario 33.7.
- The deleted tests in `d259b339^` and `c3d0e7a9^`, to copy from.

## Failure modes

- **A test passes for the wrong reason,** as the Scenario 33.7 test does today. The outside check below catches it.
- **A storage test without the pragma.** `DbPool::new` sets the pragma, and `Storage::new_in_memory` goes through it. A test that opens SQLite another way has no cascade. Use `Storage::new_in_memory`.
- **The mutation run competes for the machine.** Step 1 checks it.

## Outside check

Break each behaviour once and see its new test fail, then undo:

- Turn the `foreign_keys` pragma off in `db.rs:33`.
- Remove one regex in `sanitize_llm_output`.
- Return `stopped_at_limit: false` in `parse_chat_response`.
- Remove the `flagSaved(element, false)` call in the `htmx:beforeRequest` handler of `assets/dashboard-saves.js`.

## Done when

- Each behaviour in the table has a test that fails when the behaviour breaks.
- `tests/STRATEGY.md` lists any new exception with its reason. With the recommended answers, there is none.
- Each check in the outside check fails its test.
- A mutation run on `response.rs` and `sanitize.rs` has no missed mutant in the restored behaviours.

## Related

- Issue 94 (`work/issues/pending/94-bug-rewrite-delete-other-game-browser-check-flakes-under-load.md`) still cites Scenario 48.33 and `tests/browser/rewrite.rs:1357-1390`, which `c3d0e7a9` deleted. That is a separate problem: issue 94 needs its references brought up to date.

## Answer

Built on branch `issue-98/restore-untested-behaviour`. Each restored behaviour has a test that fails when the behaviour breaks.

- **Output cleaner:** Scenario 8.28 (no thought blocks, channel markers or turn markers in a shown Narration) and Scenario 8.29 (a paragraph that starts with spaces shows as story text, not a code block). Removing the turn-marker regex fails 8.28. Removing the line `trim_start` fails 8.29 with a `<pre><code>` entry.
- **`parse_chat_response`:** adapter tests in `chat_completions_tests.rs` for an error in a 200 body, missing choices or message, malformed JSON, a reasoning-only answer and `stopped_at_limit`. The mutation run on `response.rs` and `sanitize.rs` had 0 missed mutants before and after, so the owner moved the function into the unit-test exception table (Decision 2).
- **Delete cascade:** the Scenario 33.7 test reads `llm_game=all`, and a storage test counts the child rows of a deleted Game. Setting `foreign_keys` to false fails both. Commenting out the pragma does not: bundled SQLite turns foreign keys on by default.
- **Saved line:** Scenario 40.4 now also checks that the line clears when the next save starts. Removing `flagSaved(…, false)` on `htmx:beforeRequest` fails it.
