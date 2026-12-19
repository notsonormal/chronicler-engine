# Task: write the port plan

Type: task
Status: claimed
Blocked by: —

## Question

What is the plan that ports all of Chronicler to Go, so that each slice can be started without a decision left open?

## Context

- **The decisions it follows:** [ticket 04](04-grilling-decide-whether-to-port-to-go.md) (port, one switch at full parity, the shared files, the stop rule, `harper-ls`) and [ticket 07](07-grilling-decide-the-go-native-design-and-test-strategy.md) (the inside redesigned, what the player sees fixed, the clean-room designs, the test strategy, the TLA+ models with trace validation, the tools, the small Go repo).
- **The inputs:**
  - the first slice and its [results](../assets/first-slice-results.md) and [fit report](../assets/first-slice-fit-report.md), which hold the size guess, the six ways to cut the test time and the list of what the slice did not prove;
  - the [friction summary](../assets/friction/summary.md);
  - the [Go tooling results](../assets/go-tooling-results.md);
  - [the Harper spike](../assets/harper-spike/results.md);
  - the 42 spec files in `docs/specs/` (813 scenarios);
  - the Go repo at `/workspace/chronicler-engine-go`, its `docs/design.md` and its `docs/fit-notes.md`.
- **The open work of this repo.** About 150 open tickets in the open maps of `work/wayfinder-maps/` and 18 issues in `work/issues/pending/` wait while the port runs (ticket 04, decision 2). The [new-worlds](../../new-worlds/map.md) map continues in Rust.

## Done when

The plan is `assets/port-plan.md`. It holds:

1. **The parity list:** each part of the product that the owner uses, named by its spec files and tabs, for the owner to approve. Each part is marked "before the switch" or "after the switch".
2. **The slices in order.** Each slice has its specs, the Rust areas it replaces, its done-when, and its expected production lines. The order puts first what the owner can play soonest, after the designs it depends on.
3. **The clean-room designs** of the Job and busy state (the TLA+ model in spec words plus the spec scenarios, ticket 07 decisions 5, 11 and 12) and of storage. The plan says where each design runs in the order, which models write the blind designs, and how the judge runs trace validation.
4. **The checkpoints** at about 25 %, 50 % and 75 %, with the size of 100 % and the stop numbers of ticket 04.
5. **The sort of the open work:** each open map and pending issue goes to one of three groups: an input to a slice, a Go feature after the switch, or closed with the port. No ticket moves into the Go repo: a Go feature ticket stays in the private tracker and is rewritten for Go when its work starts (owner, 2026-12-19).
6. **The repo setup:** the copy of the shared files and its check, the full gate (`go test`, `golangci-lint`, trace validation with TLC, browser tests under the browser slot), the `harper-ls` helper on Linux and Windows, and the short `AGENTS.md`. The Go repo holds no work records and no workflow skills. A skill it needs is named, with a reason, as a candidate for a shared skill.
7. **The risks:** for each risk, how it shows and what the port does then.

The coordinator reviews the plan with `/improve-ai-plan` and `/sharpen` before it goes to the owner.
