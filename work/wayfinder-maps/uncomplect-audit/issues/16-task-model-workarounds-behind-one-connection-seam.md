# Move the model workarounds behind one seam for each Connection

Type: task (AFK)
Status: resolved
Blocked by: 05

## Question

Put every model workaround behind one seam that belongs to a Connection, in the model adapter, and out of the application layer (U22, and R10 of weekly-retro ticket 05).

## Context

- **Owner decision, 2026-12-17:** option C of Q2 in [Confirm where each product fault goes](../../weekly-retro-2026-11-04/issues/05-grilling-product-fault-routes.md) (weekly-retro): all workarounds behind one per-Connection seam now. "No second model" still stands, so no trial with a second model.
- **The workarounds** (R10 in [the weekly-retro report](../../weekly-retro-2026-11-04/assets/README.md), and [the model call report](../assets/areas/llm.md) F6):
  - the Gemma 4 marker stripping in `sanitize_llm_output` (`src/application/prompting/sanitize.rs`), which runs on every answer of every model and is called by the recorder (`src/application/llm_recorder.rs`); issue 21 added `<br>` stripping to it (`0ded5f9a`);
  - the single-user-message merge `merge_single_user_message` (`src/application/prompting/prompt_merge.rs`), off for every shipped Connection;
  - the hand-tuned token constants (`CHARS_PER_TOKEN`, the margins);
  - the parsers that accept several answer shapes (judge whether each shape is a model workaround or the Agent's own format).
- **Fence:** `deny-scope-dep` from `application` to `driven-llm` for model-family knowledge, or a guardrail row; the application sees only clean text.
- Builds on [ticket 05](05-task-one-call-plan-for-each-model-call.md), which reshapes the call plan and the recorder on the same files.

## Stop and ask before

- a workaround stops running for a model it runs for today (for example the Gemma 4 stripping becomes opt-in per Connection): that changes answers the player sees;
- a new Connection setting the player sees;
- the general map rules (Notes).

## Answer

Resolved on 2026-12-18, merged into main as `f35ddd01` (owner approved in chat), after the after-plan review; the full gate passed on the newest main.

- **Seam:** `ModelWorkarounds` in `src/adapters/driven/llm/model_workarounds.rs` (`for_connection`, `shape_prompt`, `clean_answer`) and the decorator `ProviderWithWorkarounds`, which `bootstrap::provider_from_config` wraps around every transport, Mock included. The application reads clean text; `raw_response_json` keeps the wire body.
- **Moved:** the Gemma 4 marker and `<br>` stripping (out of the recorder), the Ollama + gemma-4 thinking-channel close (out of `ChatCompletionsBackend`), and the single-user-message merge (`prompt_merge.rs` deleted).
- **Stays, owner confirmed 2026-12-18:**
  - The token estimate (`CHARS_PER_TOKEN`, margins, reserves in `token_budget.rs`) is one estimate for every model. It only needs to be good enough; no calculator for each model. R10 measure a (estimate against real count) was skipped.
  - The parsers' answer forms belong to the presets and Agents, not to a model, since one model can serve several Roles. Making them one JSON format, and recording which parser path each call took (R10 measure b, approved), is [issue 102](../../../issues/pending/102-feature-one-answer-format-for-every-agent.md).
- **Visible:** none. Stored `parsed_response` stays clean text, `raw_response_json` stays raw. Only a Mock Connection with `single_user_message` on now gets the merged prompt; no shipped one has it on.
- **Breaking tests:** the guardrail `only the model adapter names a chat-template marker` (failed on `application/prompting/sanitize.rs`), and `wiring_tests::the_provider_of_a_connection_answers_with_clean_text_and_keeps_the_raw_body` (failed on the text assertion).
- **Fence:** that guardrail (all production code except `adapters/driven/llm/`), plus the existing `deny-scope-dep` application → driven-llm.
- **For ticket 20:** the decorator is the one place that sees `stopped_at_limit`, raw text and clean text. Its failure type `LlmCallFailure` carries only the request body, so ticket 20 must extend it to keep the raw answer in the log.
