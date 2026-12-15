# Research the decision-model API

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

Which providers offer Jev's request shape (a `state` plus typed `questions`: Choice, Noul, score), and what must a Connection for decision models hold so that it is not tied to Jev or to one provider?

## Context

- **Known shape and traps.** [jev.md](../../../_closed/prompt-evals/assets/jev.md), "How to call it": the endpoint `…/inference/go/systemone/v1/systemone` on OpenCode Go, a 403 for Python's default user agent, the cost in `usage.opencode.list_cost`, 64 K tokens per request, no `refusal` field seen.
- **Today's Connections (known, code).** Every Connection speaks the chat completions API (`src/adapters/driven/llm/transport/utils/client.rs`).
- **To cover.** OpenCode Go, TypeSafe's own API, the OpenRouter route, and any other provider of a typed-decision API; how each reports errors, rate limits, timeouts and cost; the model names and versions; the SDKs, if any, and whether a Rust client must be written by hand.

## Done when

`../assets/decision-model-api.md` answers the question with a source and an epistemic label for each claim, and lists the fields a decision Connection needs.

## Answer

Resolved 2026-12-14. Report: [decision-model-api.md](../assets/decision-model-api.md). Ticket-01 live calls: $0.00001273 in `list_cost`. Raw files: `~/.local/share/chronicler-evidence/jev-quantifier/ticket-01/`.

- **There are three decision wire shapes, not one API (known).** System One uses a `state` and a `questions` map and is served by TypeSafe direct, OpenRouter and OpenCode. OpenAI Decisions uses an `input` and a `questions` array and is served by OpenAI, Azure OpenAI and OpenCode's alternate route. Gemini Decisions uses an `input` and a `questions` map and is served by the Gemini Developer API. The report gives the field differences, limits, costs and errors for each, with sources.
- **Jev is one model profile, not the protocol boundary (known).** OpenCode Go and Console serve `jev-1.14` beside `gemini-decision-1` and `gpt-6-luna-decision`; OpenRouter lists Jev beside other decision models. Model IDs, auth schemes, endpoints, media placement and refusal/confidence support differ by provider and model.
- **A decision Connection needs a provider profile, a wire shape, an explicit model profile, cost accounting, and timeout/retry policy (inferred proposal).** The report lists every field and why it is needed. Chat-only `LlmConnection` fields such as history limits, `max_tokens_ceiling` and `reasoning_effort` do not carry over. Connection UI, Role health and LLM message display belong to ticket 04; the Jev/LLM split belongs to ticket 05.
- **Cost reporting and failure handling differ.** TypeSafe and Gemini return tokens only (`known`); no per-call cost field was found for OpenAI (`unverified`). OpenRouter returns `usage.cost` (`known`); OpenCode Console returns USD `usage.cost` and `list_cost` (`known`); OpenCode Go reports `cost: 0` within its plan while `list_cost` and `allowance` carry the accounting (`known`). Errors include TypeSafe 429/529, OpenRouter transient 402 and 429/403, OpenCode 402/429, OpenAI/Azure refusal answer entries and Gemini 400 safety blocks and 429 (`known`).
- **An HTTP/JSON client is enough (inferred).** The cited SDKs are Python, TypeScript, JavaScript, Go, Java, .NET and Ruby. No Rust decision SDK is documented; the report proposes three small codecs and an implementation order as a proposal, not a decision.
- **Live ticket-01 checks (known, measured).** One paid OpenCode Go System One call returned a Noul answer, 303 input and 21 output tokens, and `list_cost` $0.00001273. Trap checks verified the 403 for Python's default User-Agent, 401 invalid credential, 400 for `jev-1.13` on Go and for a bogus question type, and the Go usage endpoint. Total live-call cost: $0.00001273 in `list_cost`.
- **Unverified claims are named in the report.** They include server timeouts, OpenRouter's credits-to-USD ratio, OpenAI/Azure HTTP error details, direct APIs of other decision-model makers, and the OpenAI model-page context limits applied to Decisions.
