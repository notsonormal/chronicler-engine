# Task: replace the mock reply delays with hold gates

Type: task
Status: claimed
Blocked by: 01

## Question

Does it cut the browser step, and remove timing flakes, to hold a mock reply until the test releases it, instead of letting the mock wait a fixed `delay_ms`?

## Context

- Read the map's [Notes](../map.md#notes) first.
- The plan is go-port [ticket 37](../../go-port/issues/37-build-replace-browser-mock-delays-with-gates.md). Follow its design (a `"hold"` field in the mock script, `mock.Model`'s existing gate, a loopback control listener that `bootstrap` starts only when a mock script is set, no route on the main HTTP server), its failure modes and its unit tests. Use this map's branch and Answer rules instead of its merge step.
- The waits are about 25 s of test time [K, ticket 37 context]: two `rewrite.spec.ts` tests alone wait 11.8 s.
- This ticket changes Go code in `internal/adapters/llm/mock/` and `internal/bootstrap/`, so `scripts/gate.sh` runs trace validation. It must pass.
- Three tests still depend on a fixed delay window, so they can fail on a slow machine: `dashboard_part2` "a switch to another game keeps the unsaved action..." (800 ms) and "a /options action is given back..." (500 ms), and `screen_more` "the action input clears..." (1.5 s) [K, [ticket 24](24-task-fix-the-browser-tests-that-fail-at-random.md)]. Give them a hold first.
- If it is cheap, let the control listener also delay the engine's HTTP answers by path. Ticket 24 had to patch `server.go` by hand to make tests fail on demand. With such a switch, one browser run with slow answers finds timing mistakes that 20 normal runs can miss. Its fault scripts are in `~/.local/share/chronicler-evidence/go-gate-speed/flakes/`.
- Label: same coverage. The busy-state checks stay.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the times of the two `rewrite.spec.ts` tests before and after.
