# Task: run only the browser tests a change can reach

Type: task
Status: claimed
Blocked by: 01

## Question

How much gate time does a change-aware browser step save over a typical week of changes, and how often would it skip a test that the change could break?

## Context

- Read the map's [Notes](../map.md#notes) first. This is a **coverage trade** that the owner asked to try (2026-12-21).
- `scripts/gate.sh` already skips trace validation when no traced file changed (`should_run_traces`). Two levels to try:
  1. Skip the whole browser step when no file that it depends on changed. [Ticket 17](17-task-reuse-a-pass-for-unchanged-inputs.md) builds this, because it is the browser step's reuse key. A first replay with today's package list: about 13 of the 48 merges into Go `main` up to `346d68d` changed only docs, Go tests or guardrails [I, coordinator, 2026-12-21]. **Measured by ticket 17 on 2026-12-22:** level 1 skips the browser step on 6 of the 43 landings that had one, about 19 s per gate [I]. The 13 does not hold: with the engine's exact package list it is 8 of 48 [K].
  2. Run only the tests that reach a changed file. One way: build the engine with `go build -cover`, record which Go files each browser test runs (`GOCOVERDIR` per test), and record which `assets/` scripts it loads; then select the tests whose files changed. The map must be refreshed when tests change.
- Replay the Go repo's history: for each commit on `main`, which tests would have run, and how long the step would have taken. Count the commits where a skipped test would have failed, if any can be found.
- A related Rust idea: one-off issue [37](../../../issues/pending/37-feature-run-only-the-tests-a-change-can-reach.md).

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the replay table and what the trade loses.
