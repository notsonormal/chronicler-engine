# Narration System

## Model Configuration

Connections and Connection slots live in `settings.Settings` (`internal/domain/settings`). Five Connection slots map call kinds to saved Connections:

- **`Narration`** (required): serves Narration, event Narration, Draft of a Narration, and the Story memory writer.
- **`Quantifier`** (required): serves the Quantifier.
- **`Objective check`** (optional): serves the Objective check. Falls back to `Quantifier` when empty.
- **`Impersonate`** (optional): serves Impersonate, Retry of an Impersonate Input, and Draft of an Input. Falls back to `Narration` when empty.
- **`Options`** (optional): serves the Options Agent. Falls back to `Narration` when empty.

Two slots may name the same Connection. Each Connection holds `Provider` (`OpenRouter`, `OpenCodeGo`, `NanoGPT`, `Ollama`, `Custom`, or test-only `Mock`), `Model`, optional `BaseURL` (required for `Custom`), optional `APIKey`, `SingleUserMessage`, `MaxContextTokens`, `MaxHistoryTokens` (default `24_576`), `MaxOutputTokens` (default `32_768`), `CallTimeoutSecs` (default `180`), `ReasoningEffort`, `ProviderOrder`, `PinProviderOrder`, and `StructuredAnswers`. Provider default context windows are `32_768` (OpenRouter, OpenCode Go, NanoGPT, Custom), `8_192` (Ollama), and `4_096` (Mock).

API keys resolve from `Connection.APIKey` first, then from the provider's environment variable (`OPENROUTER_API_KEY`, `OPENCODE_GO_API_KEY` or `NANOGPT_API_KEY`) **only** when `BaseURL` matches the provider's default address (`Connection.APIKeyEnvVarAtDefaultAddress`). `Custom` has no variable and sends an `Authorization` header only when the Connection holds a key. `Ollama` never gets one.

`internal/adapters/llm` adds provider-specific session tracking for prompt caching:

- **OpenRouter**: sends `session_id` in the JSON request body as a deterministic UUIDv5 derived from `GameID` (plus `X-Title: Chronicler Engine`, `HTTP-Referer`, and optional `provider` routing order).
- **OpenCode Go**: sends the `x-opencode-session` HTTP header set to `<owner>:<purpose>`, where `<owner>` is the Game UUIDv5 (or Connection id / `unsaved-connection` for tests) and `<purpose>` is the Role label.

A call can carry an `AnswerSchema`; today the Quantifier's does. `llm.Client` sends it as a strict `response_format` JSON schema only when the Connection has `StructuredAnswers` on, because support depends on the provider and the model. On OpenRouter it also sets `provider.require_parameters`, so that only hosts that hold the schema answer. A schema fixes the shape of an answer and not its truth, and `quantifier.Read` checks each answer either way.

`jobsteps.Steps` reads settings and builds the prompt and `calls.Call` from the same `Connection`, so a single call never sizes its prompt for one Connection and sends it to another. Switching a Connection takes effect on the next Step with no restart. Impersonate has no separate Role; its calls record health under `failure.Narrator`.

## The Model Port and Workarounds

`llm.Client.Complete` posts one non-streaming `/chat/completions` request with `Accept-Encoding: gzip, deflate`, a 20-second dial timeout, no client-wide timeout (so `CallTimeoutSecs` on the call context governs each attempt), and a 16 MiB decoded response cap. `llm.Parse` reads only string `choices[0].message.content`; reasoning channels are ignored. If `content` is blank and `finish_reason` is `"length"`, it returns `ports.ErrBudgetSpent`; otherwise blank content returns `ports.ErrEmpty`. Non-2xx responses also parse `Retry-After` (delta-seconds or HTTP-date) into `ports.ModelError.RetryAfter`.

`llm.WithWorkarounds` wraps the `ports.Model` transport:

1. Before sending, `Workarounds.ShapePrompt` merges messages into one `user` message if `Connection.SingleUserMessage` is enabled.
2. After receiving a response, `CleanAnswer` replaces HTML line-break tags (`<br>`, `</br>`, `<br/>`) with spaces and trims leading Unicode whitespace on each line (preventing indented paragraphs from rendering as Markdown code blocks). `RawResponse` stays untouched as received on the wire.

`calls.Recorder.Complete` strips Markdown images (`prompt.RemoveImages`), applies `CallTimeoutSecs` per attempt, retries transient failures (HTTP 429, HTTP 503, and empty cleaned answers) up to three times with 2 s, 4 s, and 8 s waits (or `Retry-After` capped at 30 s), invokes any answer parser, and records one `llm_messages` row per call with total `DurationMS` including retry waits. Per-Game retention defaults to `calls.DefaultRetentionPerGame` (`1_000`) rows, always preserving each Role's newest row for Role health.

After a completed Narration or event Narration call (never Impersonate, Options, Quantifier, Objective check, Story memory, Rewrite, or failed calls), `jobsteps` scans the clean reply text with `Lorebook.UnpromptedEntries` against the prompt's `PromptedEntries`. Matches are stored on `LLMMessage.UnpromptedEntries` without changing error status or Role health.

## Narrator Role and Narrator Modes

The Narrator writes all story prose: Narration, event Narration, Impersonate Input, and Rewrite Drafts. Story state mutation always happens afterward in pure Go code (`rules.Apply`).

| Narrator Mode | Who writes the Persona | Typical player Input |
|---|---|---|
| `novel` (Novel) | The player writes the protagonist in prose; the Narrator builds the world around it | Rich prose |
| `interactive_fiction` (Interactive Fiction) | The player sends terse commands; the Narrator elaborates them | Short commands ("take vase", "go north") |

Each Game owns its `NarratorMode`, `Perspective`, `Tense`, `OptionsAlwaysOn`, `AllowRoomChange`, `AuthorsNote`, and five preset ids. `AllowRoomChange` starts off and is not a World setting. Game creation copies defaults from the World and `settings.ModeDefaults` (or validates explicit form selections). Reset preserves the replaced Game's Display name and Game settings.

Each preset has a type and `AllowedModes`; Game creation and Game settings Saves reject a preset of another type than its place, and one not allowed for the chosen `NarratorMode` (`presets.Unusable`). A form that names no Objective check preset gives a new Game `objective_check_default`, and leaves a saved Game its own.

## Steering Commands

`internal/domain/action.Parse` recognizes three slash commands (unknown slash commands parse as typed Input):

- **`/guide <text>`** (Guided Generation): requires non-blank text; steers one Narration without adding a history Input entry.
- **`/impersonate [text]`** (Impersonate): optional direction; switches to the `Impersonate` preset and writes an `impersonate_input` Message.
- **`/options [text]`** (Options): optional one-time direction; runs the Options Agent on demand and replaces the offered Options set.

Blank input parses as **Continue** (adds a Narration with no Input).

## Objectives Across Generation Kinds

The table shows which Agents run for each generation kind, whether it adds to the Narration count, and whether it evaluates Triggers; [Game Flow Reference](game-flow.md#order-of-rulesapply), [Agent System Reference](agent-system.md#hooks), and [Triggers](../specs/triggers.md) state the rules.

| Generation kind | Quantifier runs | Objective check runs | Adds to the Narration count | Evaluates Triggers |
|---|---|---|---|---|
| Action, Continue, Guide | Yes | Yes | Yes | Yes |
| Retry, Draft then Use (on Narration) | Yes, from start state | Yes | Yes (from start state) | Yes |
| Event Narration, Retrigger | Yes | Yes | No | No |
| Impersonate Input | Yes | No | No | Yes (event Triggers only; no nudges) |
| Draft call (Rewrite) | No | No | No | No |
| Options (`/options`) | No | No | No | No |

An Autoplay Cycle runs one Impersonate (when the Game has no offered set) or first offered Option, then one Continue if the last Message is an Input, so each Cycle adds one Narration count. The opening Narration adds none.

## Call-Kind Role Mapping

Every model call maps to one of six Roles (`internal/domain/failure`) for health reporting:

- `failure.Narrator` (`narrator`): Narration, Impersonate, Rewrite Draft
- `failure.Trigger` (`trigger`): event Narration and Retrigger calls (save errors and pure rule errors do not move Trigger health)
- `failure.Quantifier` (`quantifier`): Quantifier calls
- `failure.ObjectiveCheck` (`objective_check`): Objective check calls
- `failure.Options` (`options`): Options Agent calls
- `failure.StoryMemory` (`memory`): Story memory writer calls

## Related Documents

- [Prompt System Reference](prompt-system.md) — Exact prompt layers, per-call blocks, Lorebook matching, history cutting, and preset validation.
- [Agent System Reference](agent-system.md) — Quantifier, Objective check, Options, and Story memory writer details.
- [Game Flow Reference](game-flow.md) — Job execution, Trigger rules, and state commits.
