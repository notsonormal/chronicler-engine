# Build: replace browser mock delay_ms sleeps with deterministic hold gates

Type: build
Status: resolved
Blocked by: 35

## Question

Can we remove the ~`25+ s` of real wall-clock `delay_ms` sleeps in `tests/browser/*.spec.ts` by exposing `mock.Model`'s existing hold/release gate on a test-only control channel when `-mock-script` is active, making the browser suite both faster and free of timer-window flakes?

## Context

- **Measured waste [K, [browser-speed-research.md](../assets/browser-speed-research.md) and `tests/browser/` grep]:**
  - `internal/adapters/llm/mock/mock.go:126` sleeps on real `time.After(reply.Delay)`.
  - `rewrite.spec.ts:117` sleeps on three `2,500 ms` replies (`8.87 s` poll wait, `10.49 s` total — the #1 slowest test in the entire suite); `rewrite.spec.ts:501` sleeps on a `2,000 ms` quantifier reply (`2.96 s` poll wait, `4.20 s` total). Those two tests alone waste `11.8 s` of measured poll waiting.
  - Other finite `delay_ms` waits sit in `story_log.spec.ts` (`800 ms`, `2,000 ms`, `2,000 ms`), `dashboard_part1.spec.ts:23` (`2,000 ms`), `dashboard_part2.spec.ts` (`1,500`, `1,500`, `800`, `500`, `1,500 ms`), `dashboard.spec.ts:107` (`1,500 ms`), and `screen_more.spec.ts:267` (`1,500 ms`) — over `25 s` of pure idle wall-clock sleeping across the suite.
  - Tests that use `HOLD_MS = 60_000` only to assert locked UI and then exit do **not** wait on wall time because `terminate()` sends `SIGKILL`; only tests that assert busy state *and then* wait for the call to finish pay the sleep.
- **Repos & hygiene [K]:** Go repo `/workspace/chronicler-engine-go`. Work in a linked Go worktree under `/workspace/worktrees/chronicler-engine-go/<public-safe-name>/`. Pass `./scripts/public_check.sh` with `0` findings (no Rust ticket numbers, `ticket`, `issue <n>`, `wayfinder`, `work/`, `/workspace`, or `/home/` in Go).

## What already exists

- `internal/adapters/llm/mock/mock.go`: `Reply.Gate <-chan struct{}` (line 26) and `Model.Started() <-chan struct{}` (line 59) are already implemented and tested for in-process Go tests. Only `FromFile` (used by `bootstrap.Build` when `Config.MockScript != ""`) lacks `"hold": true` gate wiring.
- `internal/bootstrap/bootstrap.go`: creates the scripted `*mock.Model` when `cfg.MockScript != ""`.
- `tests/browser/support/engine.ts`: spawns `chronicler` with `CHRONICLER_MOCK_SCRIPT` and parses startup log lines (`msg=serving addr=...`).

## Plan

1. **Add named/indexed hold support to `mock.FromFile` (`internal/adapters/llm/mock/`):**
   - Extend the script reply JSON with an optional `"hold": true` (or `"hold": "<label>"`) field. When set, `FromFile` attaches a `chan struct{}` `Gate` to that `Reply` and registers a `Release(labelOrNext)` / `WaitStarted(ctx, labelOrNext)` helper on `*mock.Model`.
   - Keep `delay_ms` working for backwards compatibility in tests that genuinely want a timed delay (e.g. `HOLD_MS`).

2. **Expose a strictly test-only mock control listener (`internal/bootstrap/` — do NOT add routes to `internal/adapters/http/server`):**
   - When `cfg.MockScript != ""` (and optionally a dedicated flag/env such as `CHRONICLER_MOCK_CONTROL=1`), start a tiny loopback-only `127.0.0.1:0` HTTP control server inside `bootstrap` (closed in `App.Close()`), logging its address (e.g. `msg=mock_control addr=...`).
   - Support minimal endpoints on that control server: `POST /wait?label=...` (or wait for next held call to start) and `POST /release?label=...` (closes the gate channel).
   - Keeping it on a separate control listener active only when `MockScript != ""` means **zero** changes to `internal/adapters/http/server`, zero changes to `server.Routes()` or route-contract guardrails, and zero risk of exposing a test endpoint on the main application HTTP port.
   - Add Go unit tests in `internal/adapters/llm/mock` and `internal/bootstrap` proving: (a) held replies block until released and finish immediately on release, (b) `App.Close()` cleanly unblocks/stops without leaking goroutines, and (c) no control listener starts when `MockScript == ""`.

3. **Convert finite `delay_ms` browser tests to deterministic hold/release (`tests/browser/`):**
   - Expose `engine.waitForHeld(label?)` and `engine.release(label?)` in `tests/browser/support/engine.ts` (parsing `msg=mock_control addr=...`).
   - Replace finite `delay_ms` sleeps in `rewrite.spec.ts` (`117`, `501`), `story_log.spec.ts` (`718`, `735`, `1020`), `dashboard_part1.spec.ts` (`23`), `dashboard_part2.spec.ts` (`914`, `971`, `1038`, `1613`, `1615`), `dashboard.spec.ts` (`107`), and `screen_more.spec.ts` (`267`) with `"hold": true` + assert busy state + `engine.release()`.
   - Keep every scenario assertion intact; do not weaken busy-state checks.

4. **Verify and merge:**
   - Note: touching `internal/adapters/llm/mock/` triggers conditional `traces()` in `./scripts/gate.sh`; verify all TLA+ traces pass.
   - Run two consecutive clean `python3 tests/browser/run.py` runs (`219/219`, `0` retries), full `./scripts/gate.sh`, and `./scripts/public_check.sh` (`0` findings).
   - Merge to Go `main` and push.

## Not in scope

- Do not add test-only routes to `internal/adapters/http/server/server.go`.
- Do not change Chromium image loading, worker count, or `BrowserContext` lifecycle (covered in [ticket 36](36-build-cut-browser-chromium-and-harness-overhead.md)).
- Do not edit Rust code or shared files (`data/`, `docs/specs/`, `assets/`).

## Failure modes

- **Deadlock if a test fails before calling `release()`:** Every test runs its own ephemeral `chronicler` process that `launch` tears down with `SIGKILL`, and `mock.Model.Complete` selects on `ctx.Done()` alongside `<-reply.Gate`. Ensure `waitForHeld` also respects a bounded timeout so a broken test fails fast rather than hanging until the 30 s Playwright timeout.
- **Race between `release()` and the reply reaching `<-reply.Gate`:** `release()` must work whether called before or after the LLM goroutine reaches `<-reply.Gate` (closing a pre-allocated channel stored on the reply at script load handles both orders cleanly without lost wakeups).
- **Accidental production exposure:** Unit test asserts `MockScript == ""` never opens a control listener.

## Done when

1. `mock.FromFile` supports `"hold"` gates and `bootstrap` exposes the loopback control listener strictly when `MockScript != ""`, with Go unit tests covering both hold/release and disabled-in-production behavior.
2. All finite `delay_ms` sleeps listed in Context are converted to deterministic hold/release in `tests/browser/*.spec.ts` with all busy-state assertions intact.
3. Two consecutive `python3 tests/browser/run.py` runs pass `219/219` with `0` retries, full `./scripts/gate.sh` (including triggered TLA+ traces) passes green, and `./scripts/public_check.sh` reports `0` findings.
4. Merged to Go `main` and pushed, with before/after timings (including `rewrite.spec.ts:117` and `501` and full browser wall time) recorded in the Answer.

## Answer

Moved out of this map on 2026-12-21. The owner asked for a map of its own for gate speed, [Make the Go gate fast](../../../_closed/go-gate-speed/map.md): it became ticket [08](../../../_closed/go-gate-speed/issues/08-task-replace-mock-delays-with-hold-gates.md), which follows this plan. This plan stays as the context those tickets cite.
