# Share the retry of the Agent calls and keep the cause of a refused answer

Type: task (AFK)
Status: resolved
Blocked by: 17

## Question

Build two fixes that [Build the scene entries](17-build-scene-entries.md) left open, test first:

1. **One retry frame.** The Agents that try a failed model call a second time share one frame. They stop each holding their own loop.
2. **The cause of a refused answer.** When the engine refuses a model answer it cannot read, the call record says why.
3. **Replay the measured answers.** A seam case reads every raw writer answer that the memory test recorded under `assets/scene-entries/` through the engine's reader, and each one reads. The retro of ticket 17 (session `e91f4262`) measured 2 of 26 answers with a key written twice, which the reader refused until the fix of 2026-11-22. This makes the map Note "A build replays the measured answers" a test.

Done when the full `python build.py` passes.

## Context

- **The retry (known, the uncommitted tree on `long-term-memory-2` after `4832b0fa`, 2026-11-22).** The standards review of ticket 17 (session `55ee2d8e`) found the writer's second try to be the third hand-written loop with two tries:
  - `src/application/agents/memory/agent.rs`: `StoryMemoryWriter`, through `LlmCallRecorder::complete_read`;
  - `src/application/agents/options/utils/orchestration.rs`: `MAX_OPTIONS_ATTEMPTS`;
  - `src/application/agents/quantifier/utils/orchestration.rs`: `max_attempts = 2`.

  The three differ a little in when they try again. Every try is recorded through `LlmCallRecorder`.
- **The cause (known, same tree).** The check trial of ticket 17 (session `39e53f54`) had two failed writer tries. The record said only "unexpected response format". The trial agent read the raw answers and guessed the cause, a key written twice, but could not confirm it from the record. `LlmFailure::ParseError` (`src/error.rs`) carries `expected_format: &'static str` and the raw response, not the reader's error. `memory/parser.rs` drops the `serde_json` error with `.ok()`. The Quantifier and Options parsers do the same (inferred, from a grep).
- **Why it blocks the memory view.** The memory view adds a reader of the writer's output. Its build must not copy the retry loop a fourth time, and a person must see why an entry is missing.

## Open

- Whether the differences between the three retry rules are intended, or drift. Keep the behaviour of each Agent unless a rule is plainly a slip, and report each difference.
- Where the frame lives: a method of `LlmCallRecorder`, or a small helper next to the Agents.
- Whether the reader's error goes into `ParseError` as an owned string, or only into the log line of the failed call. It must reach the stored call record.

## Answer

Built on `long-term-memory-2`, uncommitted on top of `400e7480` (2026-11-22). After a standards review, a spec review and one fix round, the full `python build.py` passed (`logs/build_20261123_000650_1361608.log`: 1,754 integration, 309 guardrail and 44 browser tests, 0 failed).

- **One frame.** `LlmCallRecorder::complete_read_tried_twice` runs an Agent call and gives it one more try with the same prompt when the call fails or its reader refuses the answer. Each try is recorded. The memory writer, the Options agent and the Quantifier use it; their own loops are gone, and `complete_read` is private. The name avoids "Retry", which is the glossary term for a new Swipe.
- **The three rules (the coordinator accepted the implementer's comparison).** All three had 2 tries and tried again on a failed call and on an answer they could not use, each with its own reader: intended. Two slips were fixed: the Options agent and the Quantifier recorded an unusable answer (no options, low confidence) as a good call, and the Options agent returned an error with no raw answer after two unusable answers. The Quantifier still keeps the Room and the Characters present after two failed tries, outside the frame.
- **The cause.** `LlmFailure::ParseError` has an owned `reason`: the reader's own error. `LlmCallResult::refused` builds it for all three readers, and the parsers keep the `serde_json` error instead of `.ok()`. The stored record reads, for example, `LLM Error: unexpected response format (expected memory entries): missing field `what_happened``. The Options dock Details text shows it too.
- **A change a person sees.** When both tries of the Quantifier or the Options agent are refused, the newest call of that role is now a failed call, so the role shows Degraded and the failure banner names it. Scenario 2.5 (`docs/specs/actions.md`) and Scenario 24.5 (`docs/specs/options.md`) got that step, with their HTTP tests.
- **The replay.** The seam case `memory-replay-measured-answers` (`src/application/agents/memory/agent_tests.rs`) reads the 25 complete writer answers recorded under `assets/scene-entries/` through `StoryMemoryWriter::run`, in place, and each gives the scenes that the measurement's reader gave. It counts the files, so a lost or moved file fails it. The one answer cut off at the length limit (`probes/large-call/cap-2000.json`) is left out: a cut-off answer has its own case.
- **Docs.** `agent_system.md` has a short section "The second try and the call record"; `prompt_system.md` says that the record of a refused answer holds the reader's error.

**Findings, not changed.**
- The Options agent and the Quantifier accept an answer cut off at the length limit if it still parses; the memory writer refuses it (map, Not yet specified).
- `read_room_report` parses the Quantifier answer again on the refusal path to get the JSON error. Removing the second parse would need `parse_with_movement` to return the JSON error.
- The replay case builds Message ids with no gaps, so the case cannot cover a scene start that names a missing id inside the range.
