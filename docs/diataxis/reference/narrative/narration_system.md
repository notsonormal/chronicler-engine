---
diataxis: reference
title: Narration System
---

## Model Configuration

LLM connections are stored as a list on the `settings` singleton row.

Four Connection slots name the Connection of each kind of call. The Narration slot (`narration_connection_id`) serves a Narration, an event Narration, a Draft of a Narration and the story memory writer. The Impersonate slot (`impersonate_connection_id`) serves an Impersonate, the Retry of an Impersonate Input and a Draft of an Input. The Quantifier slot (`quantifier_connection_id`) serves the Quantifier. The Options slot (`options_connection_id`) serves the Options agent.

A Connection holds two limits of a call. Max output tokens (`max_output_tokens`) is the most tokens a call may ask the model to write, reasoning included (see Prompt Presets). The call timeout (`call_timeout_secs`, default `DEFAULT_CALL_TIMEOUT_SECS`, 180) is the time the transport waits for a call, from the request to the last byte of the body. A call that runs past it ends as `LlmFailure::Timeout`. This holds while the call waits for the headers and while it reads the body. The failure carries the timeout and the elapsed seconds. 

The failure shows the line "The language model took too long to answer." (`GenerationFailureKind::TimedOut`), and the disclosure holds the times. A call that succeeds logs its elapsed time and its token usage on one `info` line. The usage holds the completion tokens and the reasoning tokens. The line lets you read the speed of a model from the logs.

The Impersonate and Options slots are optional. An empty slot uses the Narration Connection. Two slots may name the same Connection.

A call to OpenRouter sends a `session_id`. All OpenRouter calls of one Game send the same `session_id`. A call to OpenCode Go sends the header `x-opencode-session`. Each Game sends one value for each Role. An Impersonate sends the value of the Narrator Role.

The wiring builds one `LlmCallRecorder`. Each Step of a Job that calls the model reads the settings once and builds its call plans from them. The call settings of the plan carry the Connection that sized the prompt, and the recorder sends the call to that Connection. A Connection switch takes effect from the next Step, with no restart. One call never sizes its prompt for one Connection and goes to another. The health of an Impersonate shows under the Narrator Role, because Impersonate has no Role.

## The Model Port

`LlmProvider::complete` takes a `CallPurpose` (a Role, or the connection test), a list of prompt parts and the call settings. A prompt part is a role (`system`, `user` or `assistant`) and a text. The Quantifier, the Options agent, the story memory writer and the connection test send two parts: a system part and a user part. The narrator sends one part for each message of its prompt (see Prompt System).

The LLM message of a call shows the call as the model got it, also when the call fails.

An answer with no text is a failed call (`LlmFailure::EmptyResponse`). That holds when it is empty on the wire, and when it is empty only once the chat-template markers are taken out. `LlmCallRecorder` judges it before it saves the LLM message, so the message stores the failure and the Role reads Degraded. A Job that such an answer fails shows the one empty-answer line. A parser receives an `LlmAnswer`, whose text always holds more than white space.

After a Narration or event Narration completes, `Narrator` scans the sanitized reply text with the Lorebook whole-word matcher. It collects any keyed entries absent from that call's assembled prompt. `LlmCallRecorder` stores those unprompted entries on the LLM message and emits a structured `tracing` event. Only completed Narration and event Narration calls record unprompted entries. Failed calls and other call kinds record none. Unprompted entries leave the error state and Role health untouched.

## Game Master Role

The narrator is an LLM acting as a Game Master for a text adventure.

The narrator writes the text of every generation: a Narration, an event Narration or an Impersonate Input. State mutation is the engine's job, run by the Job through the game rules after the LLM has spoken.

## Narrator Mode

A Game plays in one of two narrator modes:

| Mode | Who writes the Persona | Player input shape |
|---|---|---|
| Novel | The player writes the protagonist in prose. The narrator world-builds around it | Rich prose |
| Interactive Fiction | The player directs with terse commands. The narrator elaborates them | Terse commands ("take vase", "go north") |

Each Game owns its Narrator Mode, its Perspective, its Tense and its presets. A create takes them from the World and the mode preset registry. A reset takes them from the Game it replaces. A Game can switch mode later. One Save of the Game settings writes the Display name and every Game setting together.

The system preset of each mode has its own role, instructions and output format. So does the Impersonate preset: in Interactive Fiction it writes the Impersonate Input as one short Action. Steering and Options are the same in both modes.

## Preset Selection

Two mechanisms decide which prompt presets a mode uses:

| Mechanism | Question it answers | Where it lives |
|---|---|---|
| Mode preset registry | Which preset is the **Mode default** for a mode. A create without Game settings and the New Game and Game settings forms read it. | Settings (one JSON list of per-mode bundles) |
| Allowed modes | Which modes may *select* a preset at all | Each preset carries its own `allowed_modes` list |

A create or a Save refuses a preset that the Mode does not allow. The narrate path uses the preset ids a Game already stores as they are.

## Steering

Two slash commands steer one generation. `/guide` (a Guided Generation) requires a non-empty direction to steer what the narrator writes, and the result is a Narration. `/impersonate` steers who speaks with an optional direction, and the result is an Impersonate Input. A steering lives for one generation and never becomes a history entry. A generation takes one steering source at a time. An Impersonate generation uses the impersonate preset in place of the system preset.

A third slash command, `/options`, runs the Options agent on demand, with an optional one-time direction that steers that single call.

## Prompt Rules of a Generation

The narrator owns the prompt rules of each kind of generation. The Job loads the values of one narration and gives them to the narrator with the generation. The narrator then makes the `<PlayerInput>` text, sets the guide and the Impersonate flag, and names the role whose health the call feeds. That role is the Trigger for an event Narration and the narrator for every other kind.
