# Research the decision-model API

Type: research (AFK)
Status: claimed
Blocked by: —

## Question

Which providers offer Jev's request shape (a `state` plus typed `questions`: Choice, Noul, score), and what must a Connection for decision models hold so that it is not tied to Jev or to one provider?

## Context

- **Known shape and traps.** [jev.md](../../prompt-evals/assets/jev.md), "How to call it": the endpoint `…/inference/go/systemone/v1/systemone` on OpenCode Go, a 403 for Python's default user agent, the cost in `usage.opencode.list_cost`, 64 K tokens per request, no `refusal` field seen.
- **Today's Connections (known, code).** Every Connection speaks the chat completions API (`src/adapters/driven/llm/transport/utils/client.rs`).
- **To cover.** OpenCode Go, TypeSafe's own API, the OpenRouter route, and any other provider of a typed-decision API; how each reports errors, rate limits, timeouts and cost; the model names and versions; the SDKs, if any, and whether a Rust client must be written by hand.

## Done when

`../assets/decision-model-api.md` answers the question with a source and an epistemic label for each claim, and lists the fields a decision Connection needs.
