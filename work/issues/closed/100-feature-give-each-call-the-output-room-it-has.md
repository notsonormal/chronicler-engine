# Give each call the output room it has, and make the call timeout a setting

Source: owner, 2026-12-17 (chat), while deciding [the spent-budget line](../../wayfinder-maps/uncomplect-audit/issues/20-task-name-a-budget-spent-on-reasoning.md) of the uncomplect audit. First filed as "Edit the token limit of a Connection on the dashboard". On 2026-12-18 the owner rejected that narrow version and accepted the rebuild below.

Research: [token-limits-research.md](../assets/100-output-room/token-limits-research.md) (providers, SillyTavern, Marinara Engine, other roleplay apps, flat-rate providers, long-prompt quality).

## Problem

A player whose model spends its whole output on reasoning has no setting on the dashboard that gives it more room.

- **known** A call asks for a fixed output budget, sent as `max_tokens`. Reasoning and the answer share it.
  - Narration and Impersonate ask for the preset's `max_tokens`, or `DEFAULT_MAX_TOKENS` (6,144) when the preset sets none. They never ask for more than a quarter of the context window (`LlmConnection::default_max_tokens_for`, `DEFAULT_RESPONSE_WINDOW_PART`).
  - Quantifier and Options ask for the preset's `max_tokens`, or `DEFAULT_AGENT_MAX_TOKENS` (6,144).
  - The story memory writer asks for `MEMORY_WRITER_MAX_TOKENS` (15,360), or less when the window has less free space.
- **known** No shipped preset sets `max_tokens`, and no dashboard form edits it.
- **known** The Connection's `max_tokens_ceiling` only lowers a request (`LlmConnection::max_tokens_for`). The Connection form does not show it. A new Connection gets none, and an edit copies the stored value over unchanged.
- **known** The budgets come from one measurement plus a margin, and the narration budget not even from that:
  - [Issue 78](../closed/78-bug-story-memory-fails-at-reasoning-low.md) measured one model at reasoning effort low. Each budget was set to the largest reply plus 25 %, rounded up to a multiple of 1,024. The largest narration reply was 876 tokens in 528 replies, so narration kept 2,048.
  - A day later, one narration call in `db/eval08_if.db` spent all 2,048 tokens on reasoning.
  - [Simplify ticket 12](../../_closed/simplify/issues/12-task-fix-narrator-max-tokens-and-boot-bugs.md) then raised narration to 6,144 by copying the Agent value, with no new measurement.
- **inferred** A rule of "largest measured reply plus a margin" breaks on the next unusual reply, on a new model, or at a higher effort. The player cannot see which hidden number caused the failure.

## What the limits are for

- **known** A model writes reasoning and answer inside one call. Prompt plus output must fit in the model's real context window.
- **known** Chronicler keeps only `choices[0].message.content` (`transport/utils/response.rs`). Reasoning is thrown away after the call, so it never grows a later prompt.
- **known** A reply that reaches the output limit is lost: `finish_reason: length` with no answer is `LlmFailure::TokenBudgetSpent`. So the output limit is a guard against a runaway reply, not a way to size the answer. Response Length sizes the answer.
- **known** Each call ends after 180 s (`transport/utils/client.rs`).
- **known** Narration reserves its output limit in the window before it fills the story history (`TokenBudget::input_limit`), so a larger reserve leaves less history.
- **known** (research) Providers expect large output limits for reasoning. DeepSeek's own default in thinking mode is 64K. OpenAI advises at least 25,000 tokens for reasoning and answer. Anthropic warns that thinking above 32K can hit timeouts.
- **known** (research) Quality drops as the prompt grows, well before the window is full. The owner wants the prompt in the 16K–32K range for cost, speed and quality.

## Decisions (owner, 2026-12-18)

1. **Each Connection setting has one job.**
   - **History (tokens)** keeps the prompt in the owner's range. It is the lever for cost, speed and quality.
   - **Context window** is the model's real size. It is only a check that prompt plus output fit.
   - **Max output tokens** is a generous guard against a runaway reply.
   - **Reasoning effort** stays on the Connection.

   Unlike SillyTavern and Marinara, the reply is not reserved inside a single context size that the player picks. On a large API model, reasoning then costs time and output tokens, never story history.
2. **Every Connection has a Max output tokens setting, default 32,768.** Each call asks for the smaller of Max output and the room the window leaves after its prompt and the safety margin. The three budget constants and the preset's `max_tokens` go.
3. **Narration keeps the smaller of Max output and a quarter of the window free when it fills the story history.** On a small window this is today's rule. On a large window, History limits the prompt first.
4. **The default History drops from 65,536, so that the whole prompt lands near 32K.** First measure the rest of the prompt (instructions, World, story memory) in saved databases. Then set History to 32,768 minus that part, rounded to a multiple of 1,024. The guess is about 24,576.
5. **The providers were tested before any code** (results below). No provider refused a large limit, so the default stays one fixed number. It is not read from each provider's model list.
6. **The Ollama window is its own issue:** [issue 101](../pending/101-bug-ollama-cuts-the-prompt-to-its-own-window.md).
7. **Ticket 20 keeps the wording of the spent-budget line.**
8. **The call timeout becomes a Connection setting, and a timeout gets its own failure** (owner, 2026-12-18, added after the plan was accepted).
   - **known** Every call ends after 180 s, fixed in `src/adapters/driven/llm/transport/utils/client.rs`. No setting changes it.
   - **known** A timeout reaches the player as `LlmFailure::Network`, so the dashboard shows the Unreachable line. `LlmFailure::Timeout` exists but no code creates it.
   - **known** (logs) Chronicler does not stream, so a reply arrives only when the model has finished. The slowest calls that succeeded took 94–143 s. One Quantifier call failed at about 180 s (2026-11-11).
   - **inferred** With Max output at 32,768, the timeout, not the token limit, is what usually stops a long reasoning run. A slow local model needs a longer timeout than DeepSeek.

## Provider test (known, 2026-12-18)

`tmp/provider_limit_test.py` sent one short prompt ("Write one short sentence about a lighthouse.") with several `max_tokens` values. All replies stopped with `finish_reason: stop`.

| Provider and model | `max_tokens` sent | Result |
| --- | --- | --- |
| OpenRouter `openai/gpt-4o-mini` (own limit 16,384) | 32,768 and 200,000 | accepted |
| OpenRouter `mistralai/mistral-nemo` (own limit 16,384) | 32,768 | accepted |
| OpenRouter `deepseek/deepseek-v4-flash`, effort low | 32,768 and 1,000,000 | accepted |
| OpenCode Go `deepseek-v4.1-flash`, effort low | 32,768, 1,000,000 and none | accepted |
| Ollama | — | not tested: no Ollama server runs on this machine |

- OpenRouter's model list gives `top_provider.max_completion_tokens`: 16,384 for gpt-4o-mini and mistral-nemo, 393,216 for deepseek-v4-flash. `sao10k/l3.3-euryale-70b` and `sao10k/l3.1-70b-hanami-x1` were not in the list. Two shipped Connections may name models that OpenRouter no longer serves (inferred).
- The account had enough credit, so the test does not show OpenRouter's HTTP 402 for a limit the credit cannot cover. At 32,768 tokens the reserve is a few cents on these models (inferred from the prices).
- OpenCode Go refuses a request with no `x-opencode-session` header, and Cloudflare blocks Python's default user agent. The engine sends both, so this does not affect it.

## Scope

- **Domain.** Remove `DEFAULT_MAX_TOKENS`, `DEFAULT_AGENT_MAX_TOKENS`, `PresetType::default_max_tokens`, `default_max_tokens_for` and the preset's `max_tokens` (`GenerationParameters::max_tokens`). `CallSettings::max_tokens` stays: it is the value sent. Rename `max_tokens_ceiling` to `max_output_tokens`, with a default of 32,768. Old settings files keep loading through a serde alias. Update `data/settings.json` and `data/schemas/settings.schema.json`.
- **Prompting.** Remove `MEMORY_WRITER_MAX_TOKENS`. `TokenBudget` reserves min(Max output, window / 4) for narration. Every call, including Quantifier and Options, asks for min(Max output, window − its prompt − safety margin).
- **Connection form.** Show "Max output tokens", placeholder "32,768". Empty uses the default. A value must be a positive whole number; anything else answers 400. The value flows into the connection test of unsaved values. An edit saves the typed value.
- **History default.** Measure the fixed part of the prompt, then lower `DEFAULT_MAX_HISTORY_TOKENS` as in decision 4. Update the placeholder of the History field.
- **Preset files.** Check whether a stored preset that sets `max_tokens` still loads. The engine must ignore it or refuse it with a clear message; it must not fail at boot. `max_tokens` stays in `ENGINE_KEYS` (`generation_parameters.rs`), so a `custom` sampler key with that name is still refused.
- **Specs and tests.** Replace the scenarios that pin the old budgets:
  - `docs/specs/settings.md` Scenario 20, "Editing a Connection keeps its ceiling", becomes a scenario that saves a typed Max output. Add scenarios for an empty value and for a refused value.
  - `docs/specs/prompt_presets.md` Scenario 34, "The preset parameters and the Connection ceilings set the calls", and Scenario 37, "A call whose preset sets no output token limit asks for the default of its preset type".
  - `docs/specs/story_memory.md` Scenarios 4 and 5 (the writer's ceiling and its whole output token limit).
  - The unit tests in `settings_tests.rs`, `prompt_preset_tests.rs`, `token_budget_tests.rs`, `assembler_tests.rs` and `job_tests.rs`.
- **Call timeout.** The Connection gets a timeout in seconds, default 180, shown on the Connection form next to Max output tokens. Empty uses the default. A value must be a positive whole number; anything else answers 400. The transport reads it from the Connection, not from a constant. Spec scenarios in `docs/specs/settings.md` for a saved value, an empty value and a refused value.
- **Timeout failure.** A reqwest timeout (`reqwest::Error::is_timeout`), whether it happens while the engine waits for the headers or while it reads the body (`handle_response` in `transport/utils/response.rs`), becomes `LlmFailure::Timeout`. A new `GenerationFailureKind` gives it its own clamped line, with the timeout and the elapsed time in the disclosure. Add a scenario next to Scenario 7 of `docs/specs/failure_display.md`. The line reads "The language model took too long to answer." (owner, 2026-12-18).
- **Docs.** `docs/diataxis/reference/narrative/prompt_system.md` (the output limit paragraphs) and `docs/diataxis/reference/narrative/narration_system.md` (the timeout). Add "Max output tokens" and the call timeout to `CONTEXT.md`. `scripts/trial.py` prints `max_tokens_ceiling` in its pack header.

## Open points for the build

- **Output speed against the 180 s timeout.** Issue 78 saw 11,759 tokens in about 1–1.5 minutes (inferred: 130–200 tokens per second). Check the speed in the logs. The logs do not record the time and the token count of a call together, so log both on each call first. If 32,768 tokens cannot finish in 180 s on the shipped DeepSeek Connection, propose a different default timeout to the owner.
- **Agent prompt size.** Quantifier and Options calls do not count their prompt against the window today. Count it, or ask for min(Max output, window − safety margin) and let the provider refuse an overflow.

## Done when

- No call asks for a fixed budget. Each call asks for min(Max output, the room its window leaves), with tests for narration, the Agents and the story memory writer.
- The Connection form edits Max output tokens, with spec scenarios for a saved value, an empty value and a refused value.
- The History default is set from a measurement written in the issue's answer.
- The Connection form edits the call timeout, and a call that runs past it shows its own failure line, with spec scenarios and tests.
- Scenario 7 of `docs/specs/failure_display.md`, "A spent token budget clamps to its own line with the counts in the disclosure", and its test still hold: the spent-budget line names no setting.

## Answer

Built on branch `issue-100/output-room`.

- **History default (known, measured).** `DEFAULT_MAX_HISTORY_TOKENS` is now 24,576. The part of a narration prompt that is not history (instructions, World and Characters, story memory, game state) was measured over the 602 newest narration calls in `~/.local/share/chronicler-evidence/` (the 10 newest `calls.jsonl` files with narration, trials of 2026-12-16 and 2026-12-17, all `deepseek-v4.1-flash`). Median 5,465 tokens, p90 7,520, largest 13,318. The split is by characters, scaled to the provider's `prompt_tokens` (inferred). 32,768 less 8,192 (the p90 rounded up to a multiple of 1,024) is 24,576. Story memory sits outside the history block, so it counts against the non-history part; with story memory the p90 is 11,471, so such prompts can reach about 36,000 tokens.
- **Output speed against the call timeout (inferred).** Over 242 calls of `deepseek-v4.1-flash` with at least 1,000 completion tokens (`calls.jsonl`, duration = record time less the provider's `created` stamp, so it includes queueing and prompt reading), the speed was median 88, p10 65, slowest 52 tokens per second. At 180 s that is about 15,800 tokens at the median and 11,700 at p10. So on this Connection the call timeout, not Max output tokens (32,768), stops a long reasoning run. The largest completion that finished in issue 78 (11,759 tokens) needs 226 s at the slowest measured speed. The owner kept 180 s (2026-12-18): a timeout and a Retry are better than a five-minute wait, and a player who wants longer sets Timeout (seconds) on the Connection form.
- **Logs.** Each successful call now logs its elapsed time with its completion and reasoning tokens, so later speed checks need no estimate. A failed call logs no usage, except a spent token budget.
- **Agent calls.** Quantifier, Options and the story memory writer size their output from their own prompt (`call_for_prompt`). A prompt that leaves no room for an answer is `ContextOverflow`, not a call with a limit of one token. The Quantifier logs such a prompt and keeps the Room and the Characters present, while Options and the writer fail with `ContextOverflow`. The connection test's fixed 8-token probe (`TEST_MAX_TOKENS`) is a reachability check, not a game call, so it stays.
