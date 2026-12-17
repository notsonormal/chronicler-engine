# Judge an empty answer once, before the record

Type: task (AFK)
Status: resolved
Blocked by: 01, 05

## Question

Make an answer that is empty after the markers are removed fail before the LLM message is saved, for every call (U6).

Today the Agents judge before the save (`complete_judged` in `application/llm_recorder.rs`). The narrator judges after the save (`application/narration/narrator.rs:153`), so an empty Narration is recorded as a success and the Narrator Role reads healthy while the Job fails. Use the words that ticket 01 chose.

## Context

- Finding in full: [the model call report](../assets/areas/llm.md) F2.
- Overlap: question 11 of state-machines-next ticket 06 ("is an empty Narration a healthy call?").
- Deletes: the narrator's empty-text branch, the empty branch of `MemoryEntriesAnswer::read`, `complete_checked`, and `GenerationFailureKind::EmptyText` if ticket 01 merges the words.
- Fence: a reader gets a text type that cannot be empty.

## Before any work

1. Read the finding again in the code, and record "holds" or "does not hold" under `## Answer`.
2. Read the finding's rows in [the overlap check](../assets/overlap.md). For each open ticket there, take the fix over (with a line in that ticket) or link it and stop. Stop and ask the owner when that ticket holds an open owner decision.
3. Follow the stop rule and the seven end items in the map's Notes.

## Comments

- 2026-12-12 (coordinator, charting [the turn-flow map](../../turn-flow/map.md)): whether an empty Narration counts as a Healthy call is question 7 of [Decide the boundary between Role health and failure feedback](../../turn-flow/issues/03-grilling-role-health-and-failure-feedback-boundary.md). This ticket keeps the code change (judge before the record). Coordinate the Role health outcome with that ticket.
- 2026-12-13 (coordinator, [turn-flow ticket 03](../../turn-flow/issues/03-grilling-role-health-and-failure-feedback-boundary.md) resolved): the owner decided that an empty Narration is not a Healthy call. It is judged before the record through `LlmCallRecorder::complete_judged` and saved as a failed `llm_messages` row, so the Narrator reads Degraded. [Turn-flow ticket 09](../../turn-flow/issues/09-task-dismissible-banner-settings-role-rows-and-health-guards.md) builds the narrator part (and the Quantifier's unusable answer). This ticket keeps the rest: every other call, the empty branch of `MemoryEntriesAnswer::read`, `complete_checked`, and the merge of `GenerationFailureKind::EmptyText` with the words of ticket 01. Build it on top of turn-flow ticket 09 if that lands first. Status unchanged.
- 2026-12-14 ([turn-flow ticket 09](../../turn-flow/issues/09-task-dismissible-banner-settings-role-rows-and-health-guards.md)): made `LlmCallRecorder::complete_judged` `pub` and updated `Narrator::narrate` to judge empty post-sanitized output before saving `llm_messages` (`NarrationFailure::Generation { stage: "narration", reason: "empty_text" }` mapped back to `GenerationFailureKind::EmptyText` for Scenario 38.9 while recording the failed `llm_messages` row so Narrator reads Degraded). `MemoryEntriesAnswer::read`, `complete_checked`, and merging `EmptyResponse`/`EmptyText` remain here.
- 2026-12-16 (coordinator, [ticket 01](01-grilling-three-product-choices.md) resolved): the owner chose one line for both empty cases: "The language model gave an empty answer." (`EmptyText`). An `LlmFailure::EmptyResponse` must therefore map to `EmptyText`, not `UnreadableAnswer`. Scenario 38.9 already uses these words.

## Answer

Resolved on 2026-12-17, merged into main as `dd4aa597` (owner approved in chat), after the after-plan review; the full gate passed on the merged result.

- **Holds** in part: the narrator already judged sanitised-empty text (`0d038a66`), but `MemoryEntriesAnswer::read` kept an empty branch and `EmptyResponse` read as `UnreadableAnswer`.
- **Fix:** `LlmCallResult::into_answer` gives an `LlmAnswer` whose text is `NonEmptyText`; the recorder runs it after sanitising and before any reader, so a reader never sees empty text. `EmptyResponse` maps to `EmptyText` (ticket 01's ruling). The narrator's judge closure and the memory parser's empty branch are gone.
- **Breaking tests** (all three failed on the old `src/`): `a_blank_answer_fails_before_its_reader_and_is_recorded_as_failed`, `test_an_answer_empty_on_the_wire_gives_the_empty_answer_line`, `test_empty_narration_records_failed_call_and_returns_empty_text`.
- **Fence:** the type `NonEmptyText`.
- **Visible:** the empty-answer line for both empty cases; the raw Details text of empty Narrator, Options and Quantifier answers reads "LLM returned an empty response". Role health unchanged. The second try (U7) still applies.
- Follow-up: [ticket 20](20-task-name-a-budget-spent-on-reasoning.md) (an answer cut at the limit with only reasoning removed). Possible cleanups not filed: `NarrationFailure::Generation` now comes only from test doubles; `LlmCallRecorder::complete` is called only from tests.
