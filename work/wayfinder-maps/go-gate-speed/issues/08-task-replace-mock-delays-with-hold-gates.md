# Task: replace the mock reply delays with hold gates

Type: task
Status: open
Blocked by: 01

## Question

Does it cut the browser step, and remove timing flakes, to hold a mock reply until the test releases it, instead of letting the mock wait a fixed `delay_ms`?

## Context

- Read the map's [Notes](../map.md#notes) first.
- The plan is go-port [ticket 37](../../go-port/issues/37-build-replace-browser-mock-delays-with-gates.md). Follow its design (a `"hold"` field in the mock script, `mock.Model`'s existing gate, a loopback control listener that `bootstrap` starts only when a mock script is set, no route on the main HTTP server), its failure modes and its unit tests. Use this map's branch and Answer rules instead of its merge step.
- The waits are about 25 s of test time [K, ticket 37 context]: two `rewrite.spec.ts` tests alone wait 11.8 s.
- This ticket changes Go code in `internal/adapters/llm/mock/` and `internal/bootstrap/`, so `scripts/gate.sh` runs trace validation. It must pass.
- Label: same coverage. The busy-state checks stay.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the times of the two `rewrite.spec.ts` tests before and after.
