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

## Questions for the owner

1. **Add `parse_chat_response` and `sanitize_llm_output` to the unit-test exception table, and restore their edge tests?** *Recommended: yes.* Both read raw model output, which is the case the table already gives for the agent parsers.
2. **Restore the Game-delete cascade test as a storage test in `tests/storage/`?** *Recommended: yes.* It is a storage fact that no spec test checks, which `tests/STRATEGY.md` already gives as a reason for a storage test. It needs no new exception.
3. **Restore Scenario 40.6?** *Recommended: yes, as a stub-browser (tier 2) test.* It checks only client JavaScript, so it does not need a full-stack browser test. Ticket 11's reason for the delete was based on a mistake.
4. **Run a mutation check on `response.rs` and `sanitize.rs` before writing the tests, to list the exact gaps?** *Recommended: yes, `--file` on those two files only.* First check that no other machine is running a mutation run.

## Done when

- Each behaviour in the table has a test that fails when the behaviour breaks.
- `tests/STRATEGY.md` lists any new exception with its reason.
- A mutation run on `response.rs` and `sanitize.rs` has no missed mutant in the restored behaviours.

## Related

- Issue 94 (`work/issues/pending/94-bug-rewrite-delete-other-game-browser-check-flakes-under-load.md`) still cites Scenario 48.33 and `tests/browser/rewrite.rs:1357-1390`, which `c3d0e7a9` deleted. That is a separate problem: issue 94 needs its references brought up to date.
