# Build: add the logs a developer needs to find a failure quickly

Type: build
Status: claimed
Blocked by: 22

## Question

What should the Go server and Job engine log so a developer can find the cause of a problem quickly, and how do we add exactly those logs and no more?

## Context

- **Owner request (2026-12-21):** "I assume we have to add a sufficient number of logs for what we need... We don't necessarily need excessive logging because we can figure that out from tests and gaps and stuff like that, but that is something we should probably be aware of here."
- **Repos and baseline [K]:** Go repo at `/workspace/chronicler-engine-go` at `dfdd654`, and after ticket 22 merges (the wiring and Job seam change there; start from that Go `main`); Rust archive/tracker at `/workspace/chronicler-engine`. Go toolchain is at `~/.local/go/bin`. Work in a linked Go worktree and merge to Go `main` + push when done.
- **Public-repo hygiene rule [K]:** Every Go branch name, commit message, code comment, doc, and test name must pass `./scripts/public_check.sh` (0 findings). Never write Rust ticket numbers, `ticket`, `issue <n>`, `wayfinder`, `language-port`, `work/`, `/workspace`, or `/home/` in the Go repo.
- **What exists today [K, measured at `dfdd654`]:**
  - Production Go code has 19 `log/slog` calls in 9 files: `cmd/chronicler/main.go`, `internal/bootstrap/bootstrap.go`, `internal/application/jobbridge/store.go`, `internal/application/calls/calls.go`, `internal/application/memory/agent.go`, `internal/application/quantifier/quantifier.go`, `internal/application/textcheck/service.go`, `internal/adapters/textcheck/harper/checker.go`, and `internal/testkit/harness/harness.go` (test support).
  - The HTTP server and the Job engine (`internal/adapters/http/server`, `internal/application/jobs`) log nothing.
  - Rust has 148 `tracing` log macros in `src/` (counted 2026-12-21), for comparison only.
  - Other diagnostics exist: the LLM Messages panel records every model call (prompt, answer, timing, error), `GET /debug/state` shows the engine state and Job steps, and failed requests show a failure line to the player.
  - `docs/design.md` has no logging section and `CODING_STANDARDS.md` has no logging rule.

## Plan

1. **Work out what a developer must see.** List the failure paths a developer meets in real use: server start and config load (missing data, bad `.env`, port in use), storage open and migration, a failing provider call (401/403, timeout, bad answer), a Job failure (which step failed, which error line, what the engine did next), a text-check helper crash or restart, a refused request (400/409/500) and an unexpected 500. For each, decide whether the existing diagnostics (failure line, LLM Messages panel, `/debug/state`, a test) already show it, and only log what they do not.
2. **Write the proposed log list in this ticket's Answer and stop once for owner approval if any proposal adds a level or a flag.** Defaults: one logger (`log/slog`), text output for a terminal, level from a flag or environment variable (name it per the repo's existing conventions and list it in `docs/logging.md`), no new dependency.
3. **Fix the rules before writing the calls:**
   - Stable lowercase message with plain `CONTEXT.md` words; key-value pairs, not formatted sentences.
   - Never log API keys, secrets, the player's prompt text or story text at any level (point to the LLM Messages panel and `/debug/state` instead). Log ids, kinds, counts, durations and error lines.
   - One log per event at the place that knows the event (the Job engine logs the Job's transitions and failure; the server logs a 500 with its route, not every 404).
   - Tests stay quiet: logs go to stderr and tests do not assert log text unless one focused test proves a failure path logs its cause.
   - Write the rules in a short `docs/logging.md` and add a pointer from `docs/testing.md` (ticket 23) or `docs/design.md` (ticket 24) where it fits.
4. **Add the logs and one focused test** (for example a failing provider call logs the provider, the game, the job and the error line; a refused secret is absent in every captured log line).
5. **Verify with the full gate** (`./scripts/gate.sh`) and `./scripts/public_check.sh` (0 findings). Merge to Go `main` and push.

## Not in scope

- Do not add a logging library, a log viewer, request logging for every success, or a metrics endpoint.
- Do not change player-visible behaviour, failure lines or prompt bytes.
- Do not edit the 6 Rust-owned shared files (`data/`, `docs/specs/`, `CONTEXT.md`, `VISION.md`, `PRODUCT.md`, `assets/`).
- Do not rewrite `docs/design.md`, `docs/testing.md` or `AGENTS.md` beyond the one pointer sentence this ticket needs (tickets 24 and 26 own those files).

## Failure modes

- **Leaking secrets or story text into logs:** a captured log with an API key, a prompt or a player's text is a defect in this ticket. Prove the redaction with a test.
- **Logging on a hot path:** a log per streamed token or per rendered view part floods the output and slows the engine. Log events, not loops.
- **Noisy test output:** guardrails or tests that capture stderr may fail; check the gate logs stay readable.
- **Logging before the design is settled:** ticket 22 moves the Job seam and the wiring; start after it merges or write against its result.

## Done when

1. The Answer lists each failure path, what a developer sees today, the log added (if any), and the owner's approval of the list.
2. The logging rules are written in the Go repo, the agreed logs are in the code, and a test proves a failure path logs its cause without secrets or story text.
3. The full gate passes (`843 / 843` scenarios, all TLA+ traces, all rapid suites, 219/219 Playwright) and `./scripts/public_check.sh` has 0 findings.
4. Changes are merged to Go `main` and pushed, and the Answer records the commit SHA and gate result.
