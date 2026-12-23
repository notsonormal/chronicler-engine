# A model workaround cites a recorded answer

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Can `CODING_STANDARDS.md` hold the owner's rule that a model workaround, or a change to one, cites a recorded answer that shows the problem, so a reviewer refuses handling built for an untested case?

## Context

Source: `/retro` 2026-12-18 of the uncomplect-audit session (main checkout, session `01a28368…`), tickets 20 and 21 of [uncomplect-audit](../../uncomplect-audit/map.md).

- **known** Ticket 20 was briefed to detect an answer cut at the output limit with only inline thinking (`<thought>`, `<|channel>thought`). The implementer built it, then an extension for an unclosed block, and a reviewer passed both. No saved database held a model call with those markers; nobody checked before the brief. The owner stopped it (2026-12-18, chat): "we're wasting time trying to solve a hypothetical problem without actually testing the actual problem". Ticket 20 was cut back to its line, and ticket 21 removed the Gemma thinking handling and the shipped Gemma Connections.
- **known** The handling had been right when the owner used Gemma 4; it became untested when he stopped. The `<br>` removal stays because issue 21 recorded a real answer.
- **inferred** `CODING_STANDARDS.md` has no rule on evidence for model workarounds, so the review stage had nothing to refuse the ticket 20 extension with. This is a judgement call, not a mechanical check, so it belongs in the standards file, not a guardrail.
- Evidence of answers lives in the `llm_messages` table (`raw_response_json`) of the saved databases in `db/`.

## Done when

1. `CODING_STANDARDS.md` has one rule: a new or extended model workaround (`src/adapters/driven/llm/model_workarounds.rs`) names the recorded answer it handles (a saved `llm_messages` row, a log, or an issue with the raw text); a workaround whose model no shipped Connection uses is a candidate for removal.
2. `/document-review` passes on the edit.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. The rule is in the Go standards. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.

## Comments

- 2026-12-20 (go-port S4, Go `main` `a252fda`): Addressed in Go via `CODING_STANDARDS.md` (document-reviewed by `reviewer`), recorded-answer citations in `internal/adapters/llm/workarounds.go`, and removal of the stale Gemma inline-thinking markers. Left open here for the Rust repo until the switch.
