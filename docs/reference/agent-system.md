# Agent System

## Overview

An Agent is an LLM helper that runs at a fixed Hook and produces one kind of result without reading or writing storage directly. Four Agents exist:

- **Quantifier** (`internal/application/quantifier`): extracts Characters present, and movement destination (with description, Region, joined Room and direction for a new place). It is asked nothing about Objectives.
- **Objective check** (`internal/application/objectivecheck`): says which Objectives the story shows as done, each with a quote.
- **Options Agent** (`internal/application/options`): produces pickable next Actions for the Options dock.
- **Story memory writer** (`internal/application/memory`): produces immutable Memory entries and Card changes for Messages leaving the history window. Its calls run with reasoning off, on its own copy of the Narration Connection.

The Quantifier, Objective check and Options Agents check their enabled flag in `settings.Settings.Agents` (`quantifier`, `objective_check` and `options`). When disabled, the Quantifier and the Objective check make no call; the Options Agent skips with `jobspec.ErrNoOptionsAgent`. The Story memory writer is wired directly outside `settings.Agents` and is always active when `jobspec.StoryMemory` is attached to `jobs.Engine`.

## Hooks

Each Agent runs at a fixed point in a Job, orchestrated by `jobs.Engine` calling the stateless `jobsteps.Steps` adapter:

- **Before-narration Hook**: the Story memory writer runs here inside `memoryBefore`. It runs before a Narration, an Impersonate, a Retry of either and a Draft call, and not before an event Narration. For a Narration, an Impersonate and a Retry, successful chunks stay staged on the Job (`j.stagedMem`) and commit atomically with the new Swipe in `SaveText` or `AddSwipe`. For Draft calls, successful chunks commit immediately onto the target Message's active Swipe. **Write ahead** also runs the writer at the end of a Job after text is saved with no failure line, committing each chunk onto the saved Swipe.
- **After-narration Hook**: the Quantifier and, after a Narration or an event Narration, the Objective check run at the same time, after the text save and before `SaveQuantifierResult`. The Step ends when both calls have ended. The Objectives that the check found done go to the Game rules with the Quantifier's reading, also with its fallback reading. An Impersonate has no Objective check.

  The Quantifier reads the room, cast, recent history, and newest text ([What each Agent receives](#what-each-agent-receives)). Its result feeds pure Game rules (`rules.Apply`) inside the `Trigger` step (which makes no model call) and `SaveQuantifierResult`.

  A record that cannot be read before the call fails the Job with the line naming it, so there is no reading, no Trigger and no Objective done by the check; a disabled Quantifier reads the same records. After a Narration, the Options Step still runs when `OptionsAfterNarration` is on. A Quantifier that fails, is cut off, answers with unusable text or whose prompt leaves no room for an answer gives the fallback reading: the same Characters present and no movement. A disabled Quantifier makes no call and gives that same fallback reading. The Job still runs the Game rules with it, so a Trigger can still fire and a Narration still counts for each current Objective. A called Quantifier that fails marks the Role Degraded until a usable reading succeeds; a disabled Agent or a prompt with no room makes no call and leaves the Role health unchanged.

  The Objective check asks about each current Objective that has a `done_when` and no `done_by`, and about each such waiting one whose needs have all ended or are asked in the same question as current ones (`objectivecheck.Askable`). With nothing to ask it makes no call, reads no preset and no Connection that could fail it, and leaves the Role health unchanged. A check that fails marks nothing done, and the Job keeps the Quantifier's reading. Its answer is read by `objectivecheck.Read`: a JSON list, plain, in a `` ```json `` fence or inside other text; an item that is no object or has no text key refuses the whole answer; only the JSON value `true` marks done.
- **End-of-Job Hook**: the Options Agent runs in `stepOptions`, either after a Narration when `OptionsAlwaysOn` is enabled or on demand for `/options`. It writes an offered set (or Options failure) to the Game's dock record.

The Quantifier, the Objective check and the Story memory writer are **State writers**. When one fails, the Job keeps that part of the previous state and continues.

## What each Agent receives

Every Agent receives values assembled by `jobsteps.Steps` rather than a database handle, so no Agent writes storage directly. The [Prompt Blocks by Call](prompt-system.md#prompt-blocks-by-call) table lists each call's shared blocks.

| Agent | Prompt builder | Preset & Connection slot | Context included | Context omitted |
|---|---|---|---|---|
| **Story memory writer** | `prompt.BuildStoryMemoryWriterPrompt` | Built-in code instructions (no preset); uses `Narration` Connection slot | Cast names, all World Character cards (`<CharacterCards>`, unfiltered by Lorebook mode), Story frame and Writing style, changeable `<Cards>`, the previous Memory entry, leaving Messages, optional `<StartPremise>` (when `Leaving` includes Message 1) | Earlier history, Author's Note, Objective, Lore entries |
| **Quantifier** | `quantifier.Input.Prompt` | Game's `Quantifier` preset; `Quantifier` Connection slot | Preset fields, `<AvailableCharacterIds>`, `<AvailableRegions>`, `<AvailableRooms>`, `<CurrentRoom>`, `<PreviousCharactersPresent>` (with Card changes), optional `<StartPremise>` (when Message 1 is in `Recent` or is `Latest`), up to 4 `<RecentHistory>` Messages, `<LatestMessage>` | Full history, World lore, Story memory, Story frame and Writing style, Objectives, Author's Note |
| **Objective check** | `prompt.AssembleWithCut` via `ReserveCutWithin`, ending in the `<ObjectiveCheck>` block | Game's `Objective check` preset; `Objective check` slot (falls back to `Quantifier`) | The prompt of a new Narration after the newest one, with the state saved with that Narration, before the Quantifier's reading; each asked Objective's key and `done_when` | `<Objective>`, `<Nudge>`, Messages before the history cut. A stored Memory entry covers each of them, because `ReserveCutWithin` keeps every uncovered Message |
| **Options Agent** | `prompt.AssembleWithCut` via `ReserveCutWithin` | Game's `Options` preset (built-in fallback role if blank); `Options` slot (falls back to `Narration`) | Narrator-style prompt layers (including Writing style), `<AuthorsNote>`, optional `<Direction>`, closing lines | Story frame, `<Objective>`, `<Nudge>`, `<ObjectiveStarted>`, `<ObjectiveEnded>`, Messages before the history cut, as in the Objective check |

`quantifier.Input.Prompt` overlays stored Card changes onto Characters and the Persona before rendering `<PreviousCharactersPresent>`. `quantifier.Read` accepts raw JSON, a fenced `` ```json `` block, or the substring from the first `{` to the last `}`. It reads `characters_present` (or `npcs_in_room`), `movement.destination`, `movement.new_room_description`, `movement.new_room_region`, `movement.new_room_joins`, and `movement.new_room_direction` ([Rooms and Added Rooms](game-flow.md#rooms-and-added-rooms)). If JSON parsing fails, `quantifier.Read` falls back to scanning for known Character ids (medium confidence, keeping prior presence only when confidence is low); if no known Character id appears, it fails with `ports.ErrParse`. Answers cut off at the output limit fail with `ports.ErrTooLong`.

`memory.Read` rejects cut-off answers whole, validates scene `from` ids against the leaving Messages in ascending order, and lets the engine compute each scene's `to` id so entries cover the leaving range with no gap and no overlap. It also validates Card changes against `role`, `scenario`, `secrets`, and `relationship`, requiring the target to appear in that scene's `took_part` list (skipping changes for absent targets cleanly). On the final attempt (`FinalAttempt == true`), if scenes are valid and only card changes fail validation (and the Job is not canceled), `memory.Writer.RunAttempt` drops the refused card changes and returns the valid scene entries.

## Options

The offered Options set and any Options failure live in the Game's dock record, separate from the story. "Generate options after each narration" (`OptionsAlwaysOn`) is a Game setting copied from the World at Game creation and preserved on reset.

`options.Count` reads the preset's `OptionCount`, defaulting to `options.DefaultCount` (`3`). `options.Read` refuses cut-off answers (`ports.ErrTooLong`) before parsing, then tries three shapes in order without mixing formats: `<Option>` blocks (or `<Suggestion>`, for presets that still ask for them), numbered lines (`1. ...` / `1) ...`), or `Option N:` lines (or `Suggestion N:`). It caps kept items at `max(count, 1)`. An answer matching none of those shapes fails with `ports.ErrParse`.

## Retry behavior

Every model call through `calls.Recorder.Complete` retries transient failures (HTTP 429, HTTP 503, and empty answers including whitespace-only cleaned replies) up to three times before failing, waiting 2 seconds, 4 seconds, and 8 seconds by default or following `Retry-After` capped at 30 seconds. `CallTimeoutSecs` applies per attempt inside the loop, and timed-out attempts do not retry.

The Quantifier, Objective check and Options Agents call the model through `calls.CompleteAndRead`, which makes up to `calls.Tries` (`2`) outer attempts when an answer fails parsing or size checks. The Story memory writer uses a 2-attempt outer loop via `jobs.Engine.writeMemory`. Both outer loops stop immediately when the API key is missing (`ports.MissingKeyError` / `jobspec.CallMissingKey`), when the Job context is canceled, or when `calls.Recorder.Complete` already exhausted its inner transient retries (`calls.IsTransientFailure` / `jobspec.CallError.Transient`).

Each live `calls.Recorder.Complete` call produces one `llm_messages` row across its inner transient retries, written when `jobs.Engine` calls `e.called` under `e.mu` for a live Job. That row records the final outcome, total `DurationMS` including retry waits, and any parser refusal in `Error`, marking that Role Degraded if it remains the Role's newest row. Stopped, reset, or deleted Jobs cancel waits immediately and drop late call records before reaching storage.

## Related Documents

- [Agent System Design](../explanation/agent-system.md) — Why the hooks, slots, Story memory writer, and Quantifier are designed this way.
- [Prompt System Reference](prompt-system.md) — Shared `prompt.AssembleWithCut` layers, Lorebook rules, history cutting, and limits.
- [Narration System Reference](narration-system.md) — Connection slots, `calls.Recorder`, and the `llm.WithWorkarounds` wrapper.
- [Game Flow Reference](game-flow.md) — How Jobs invoke hooks, release Send, and apply Game rules.
