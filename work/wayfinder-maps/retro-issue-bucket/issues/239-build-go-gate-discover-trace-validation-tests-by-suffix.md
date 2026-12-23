# Build: discover live TLC trace-validation tests by name suffix in Go `scripts/gate.sh`

Type: build
Status: resolved
Blocked by: none

## Question

Why did `TestAutoplayTraceValid` get omitted from live TLC trace validation in `scripts/gate.sh` until code review caught it, and how do we prevent future `Test*TraceValid` functions from silently skipping the gate?

## Context

- Source: Batch C retro (2026-12-21) after Go port tickets 14, 15, 16, and 17.
- Known (`chronicler-engine-go` at `9cc7b76`): `scripts/gate.sh` runs live `CHRONICLER_TLC=1` trace validation using an explicit `-run` alternation naming individual functions (`TestOptionsTailAndConcurrentActionsTraceValid|TestAutoplayTraceValid|...`), and similarly lists `rapid` suites by explicit package/function. When S12.1 added `TestAutoplayTraceValid` in `internal/application/jobs/jobs_autoplay_test.go`, the static `.ndjson` snapshot ran in the `models/*/logs/*.ndjson` loop, but live trace generation was silently omitted from `scripts/gate.sh` until S12's pre-merge review caught it.
- Matching on a clear naming convention such as `-run 'TraceValid$'` across `./internal/...` (while keeping `models/*/logs/*.ndjson` checks) makes adding a new live trace-validation test automatically opt into the gate without touching `scripts/gate.sh`.

## Done when

- `scripts/gate.sh` discovers live `CHRONICLER_TLC=1` trace-validation tests by suffix (`TraceValid$`) rather than a manual per-test allowlist, and verifies that at least one test ran per expected model.
- `./scripts/gate.sh` passes green on Go `main`.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. The gate finds them from the source, and fails when it finds none. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
