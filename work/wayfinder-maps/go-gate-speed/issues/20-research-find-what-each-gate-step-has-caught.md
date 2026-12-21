# Research: find what each gate step has caught

Type: research
Status: claimed

## Question

Which failures has each step of the Go gate caught since the Go repo started, and which steps have never caught a failure that another step would have missed?

## Context

- Read the map's [Notes](../map.md#notes) first. A step that never catches anything costs its full time in every gate. Removing it, or running it less often, may save more than making it faster (second opinion, via negativa and jobs to be done, 2026-12-21). Removing a step is a **coverage trade** for the owner.
- Sources: the agent sessions that worked in the Go repo (use the `session_search` and `session_read` tools; sessions of the `wsl` machine are under `~/.pi/agent/sessions-remote/wsl/`), the Go repo's `git log` (fix commits after a gate failure), and the Answers of the go-port tickets in `work/wayfinder-maps/go-port/issues/`.
- The steps are in `scripts/gate.sh` of the Go repo: the drift check, the public check, `gofmt` and `go vet`, `golangci-lint`, `go test -race`, the rapid suites, the diagram check, trace validation and the browser tests.

## Steps

1. For each gate failure you can find, record: the date, the step, the cause, whether a cheaper step or a later step would also have caught it, and whether it was a flake.
2. Per step, sum: real failures caught, failures only that step caught, flakes, and its time from [ticket 01](01-task-build-the-benchmark-and-measure-the-baseline.md).
3. For each step with few unique catches, propose where it could run instead (a fast tier, before a merge only, or a nightly run), and what the trade loses.

Mark each claim known, inferred or guessed.

## Done when

The table is in `../assets/gate-step-catches.md`, and the Answer gives the per-step sums and the proposals.
