# Fail when a fixed route path shadows a route with a key parameter

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Can a check fail when a route with a fixed segment (`POST /personas/copy`) sits at the same place as a `:param` segment of another route with the same method (`POST /personas/:key`), so the fixed path takes every request whose key equals that word?

## Context

Source: `/retro` 2026-12-17 of the character-and-persona-editor integration session (`01a284c7-a900-707f-8198-7f3984f4eb29`), branch `character-and-persona-editor/integration`.

- **known** Ticket 22 added `POST /personas/copy` beside ticket 19's `POST /personas/:key` in `src/adapters/driving/http/builders/router.rs`. axum's router (matchit 0.7) prefers the fixed segment, so the save of a Free Persona keyed `copy` reached the copy handler. Persona keys are author-written (`[a-z][a-z0-9_]{0,63}`), so `copy` is a valid key.
- **known** The slice review of ticket 22 missed it. The final Spec review (strong-reviewer, 2026-12-17) found it. The fix `fe496eda` moved the copy routes under the source path (`/personas/:key/copy`).
- **inferred** `scripts/extract_http_routes.py` already reads every route with its method, so the check can run on its output.

## Done when

1. A check (in `extract_http_routes.py` or a guardrail) lists each pair of same-method routes where one has a fixed segment and the other a `:param` at the same position under the same prefix, and fails the gate.
2. Pairs that are intended can be allowed by name, with a reason.
3. `python build.py` passes on `main`.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. Go has the check, with tests. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.

## Comments

- 2026-12-20 (go-port S2, Go `main` `a11c359`): Addressed in Go via `CheckRouteShadowing` in `internal/guardrails/routes.go` (checks same-method fixed-vs-`{param}` pairs across `server.Routes()` with explicit pair allowlist and reason). Left open here for the Rust repo until the switch.
