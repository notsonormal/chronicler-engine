# Build: cap story memory reasoning tokens to prevent length truncation

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Stop `story_memory` calls from hitting `finish_reason: length` because of runaway reasoning tokens, and ensure `story_memory` has a safe output and reasoning budget.

## Context

- **Origin (known, Round-2 playtest, 2026-12-21).** In [ticket 41](41-task-targeted-verification-across-chapters-1-to-7.md) ([Round-2 report](../assets/new-design-playtest-report-round-2.md)), `S1 Achiever` call 134 (`story_memory`) failed at Cycle 43 (`#91`) with `finish_reason: length`. The model spent `13,364` reasoning tokens out of `13,964` completion tokens and truncated the response before finishing the memory entry, halting the Game.
- **Standing rule.** A blind run stops on a failed engine call, and a player hits a failed Job whenever `story_memory` truncates on a history cut.

## What already exists (known, `new-worlds/integration@2f6517c9`)

- `Job::story_memory_call` (`src/application/pipeline/job.rs:914-926`) uses `PresetType::System`'s Connection (`Narration` slot), computes `TokenBudget::of(&connection)`, and builds `CallSettings::new(connection, budget.max_output_tokens)` (`src/domain/model/generation_parameters.rs:39`).
- `ChatCompletionsProvider` (`src/adapters/driven/llm/providers/chat_completions.rs:26, 49, 87`) reads `connection.reasoning_effort` once at provider construction and passes it to `build_request_body` (`src/adapters/driven/llm/transport/utils/request.rs:47-95`). `CallSettings` currently has no per-call `reasoning_effort` override.
- `data/settings.json` sets `"reasoning_effort": "low"` on `opencode-go-deepseek-v4.1-flash`, yet `deepseek-v4.1-flash` still spent `13,364` reasoning tokens on a single `story_memory` call.
- `StoryMemoryWriter` (`src/application/agents/memory/agent.rs`) runs via `BeforeNarrationAgent` and retries once on parse or truncation failures (`agent_tests.rs:473-474`).

## The build

1. **Inspect call 134 evidence** in `~/.local/share/chronicler-evidence/new-worlds/design-round-2/s1/achiever/trial-1/` (`calls.jsonl` and `llm_messages`) to verify the exact request payload (`max_tokens`, `reasoning_effort`), prompt size, and provider response.
2. **Audit `story_memory_call` and provider transport** (`job.rs:914-926`, `chat_completions.rs:49, 87`, `request.rs`, `generation_parameters.rs`):
   - Check why `story_memory` consumed `13,364` reasoning tokens despite `"reasoning_effort": "low"`.
   - Decide whether to add an optional per-call `reasoning_effort` override on `CallSettings` (for example, `ReasoningEffort::Off` for `story_memory`) or adjust `story_memory`'s `max_tokens` budget separately from Narration.
   - Verify whether OpenCode Go honours `"reasoning_effort": "none"` or requires another documented parameter.
3. **Implement the clean fix** in `src/application/pipeline/job.rs` and `src/adapters/driven/llm/` (plus `docs/diataxis/reference/` if behaviour changes), keeping the change minimal and shared across providers.
4. **Add unit and transport tests** proving `story_memory_call` sends the expected `reasoning_effort` and `max_tokens` payload, and verify existing `StoryMemoryWriter` cut-off tests still pass.

## Checks

- `python build.py clippy` and `python build.py integration`.
- **Outside check:** Replay the exact `S1 Achiever` call 134 prompt against `opencode-go-deepseek-v4.1-flash` (under `$0.02`, 3 repeats) and report completion tokens, reasoning tokens, and `finish_reason` before and after the fix.

## Not in scope

- Changing how `story_memory` summarises Messages or writes card changes.
- Redesigning Connection token settings in the Settings UI (tracked in one-off issue [111](../../../issues/pending/111-feature-simplify-connection-token-settings.md)).

## Failure modes

- **Provider ignores `reasoning_effort` on `story_memory`.** If OpenCode Go ignores `"none"` or `"low"` on this model, report the exact wire response and stop before adding a model-specific hack.
- **Too-small `max_tokens` cuts valid memory entries.** Verify the budget comfortably fits a full batch summary plus card changes.

## Answer

Built on branch `new-worlds/42-story-memory-cap`.

### Design

Added `CallSettings::reasoning_effort`, taken from the Connection by `CallSettings::new` and sent by the transport as the flat `reasoning_effort` field. `ChatCompletionRequest` no longer carries a second copy of it. `Job::story_memory_call` sets `ReasoningEffort::Off` for the story memory writer; every other call keeps its Connection's effort. The writer keeps the Connection's Max output tokens (or the room left in the window) as `max_tokens`, because the truncation came from reasoning spending that completion budget. No prompt context is removed.

Added transport/provider tests for the payload (`none` with the override and `low` without it), and Scenario 45 of `docs/specs/story_memory.md` covers the writer call's reasoning off, Max output tokens and the narrator's Connection effort.

### Outside check

Replayed the exact S1 Achiever call 134 prompt against `opencode-go-deepseek-v4.1-flash` 3 times with reasoning off (total list cost of the 3 after calls: `$0.00386269`).

| Run | finish_reason | completion_tokens | reasoning_tokens | cost |
|---|---|---:|---:|---:|
| Before, call 134 (failed) | `length` | 13964 | 13364 | `$0.02030033` |
| Before, call 135 retry (succeeded) | `stop` | 4060 | 3242 | `$0.00502865` |
| After repeat 1 | `stop` | 688 | 0 | `$0.00304635` |
| After repeat 2 | `stop` | 386 | 0 | `$0.00030617` |
| After repeat 3 | `stop` | 726 | 0 | `$0.00051017` |

Before rows come from the stored evidence. After rows are live replays of the call 134 payload with `reasoning_effort` set to `"none"`.

### Gate

`python build.py` (full gate, including browser): passed. Log `logs/build_20261221_125213_336426.log`: guardrails 296 passed, integration 1376 passed, browser 13 passed.
