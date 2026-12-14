# No guardrail stops tier-1 HTTP tests from reading `Storage` directly

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Should a guardrail — or a test-harness split that hides `Storage` read methods from `tests/http/` — enforce the `tests/STRATEGY.md` rule that tier-1 HTTP tests observe through HTTP instead of reading `Storage` directly, while keeping seed and wait helpers allowed?

## Context

- **Source:** Retro of `rooms-and-transitions` (`97ce2db3`, 2026-12-14) and its subagent sessions (`73cb484e`, `8771228f`, `da063362`, `0af5d0b7`).
- `tests/STRATEGY.md` (lines 93–95) states that a tier-1 test reads the HTTP response or a read the application offers and never reads storage directly, while allowing seed and wait calls through `Storage`.
- `tests/infrastructure/guardrails/` enforces storage boundaries on `src/adapters/driving/http/` (`layers.rs:202`) and `src/application/` (`core_boundaries.rs:183`), but has no check on `tests/http/`, where 28 files currently reference `.storage`.
- Commit `901f93cf` added `current_state_of` and `latest_state_json` in `tests/http/room.rs` reading `state.storage.get_messages()` directly; the full `python build.py` gate passed, and only the Standards Code Reviewer (`8771228f`) caught the breach and required rewriting those assertions to use `GET /debug/state`, `GET /screen`, and `GET /fragment/message/:id/room` (`2150a741`).
