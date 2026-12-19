# Task: write the port plan

Type: task
Status: resolved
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
- **The open work of this repo.** About 150 open tickets in the open maps of `work/wayfinder-maps/` and 18 issues in `work/issues/pending/` wait while the port runs (ticket 04, decision 2). The [new-worlds](../../../wayfinder-maps/new-worlds/map.md) map continues in Rust.

## Done when

The plan is `assets/port-plan.md` of this map. (It moved to the [go-port map](../../../wayfinder-maps/go-port/assets/port-plan.md) when the owner approved it.) It holds:

1. **The parity list:** each part of the product that the owner uses, named by its spec files and tabs, for the owner to approve. Each part is marked "before the switch" or "after the switch".
2. **The slices in order.** Each slice has its specs, the Rust areas it replaces, its done-when, and its expected production lines. The order puts first what the owner can play soonest, after the designs it depends on.
3. **The clean-room designs** of the Job and busy state (the TLA+ model in spec words plus the spec scenarios, ticket 07 decisions 5, 11 and 12) and of storage. The plan says where each design runs in the order, which models write the blind designs, and how the judge runs trace validation.
4. **The checkpoints** at about 25 %, 50 % and 75 %, with the size of 100 % and the stop numbers of ticket 04.
5. **The sort of the open work:** each open map and pending issue goes to one of three groups: an input to a slice, a Go feature after the switch, or closed with the port. No ticket moves into the Go repo: a Go feature ticket stays in the private tracker and is rewritten for Go when its work starts (owner, 2026-12-19).
6. **The repo setup:** the copy of the shared files and its check, the full gate (`go test`, `golangci-lint`, trace validation with TLC, browser tests under the browser slot), the `harper-ls` helper on Linux and Windows, and the short `AGENTS.md`. The Go repo holds no work records and no workflow skills. A skill it needs is named, with a reason, as a candidate for a shared skill.
7. **The risks:** for each risk, how it shows and what the port does then.

The coordinator reviews the plan with `/improve-ai-plan` and `/sharpen` before it goes to the owner.

## Answer

The plan is [the port plan](../../../wayfinder-maps/go-port/assets/port-plan.md), now in the go-port map. The owner approved it on 2026-12-19 with one change.

- **Parity:** all 813 spec scenarios work in Go before the switch, plus start-up, the Windows `.exe` and the trial and eval tools. The editors stay before the switch.
- **The order:** setup; the clean-room designs of the Job and busy state, then of storage; the rework of the first slice to both designs; screen sync; Retry and Swipes, Settings, the Games tab and Options; the browser tests of the dashboard shell; story memory, Triggers and Rooms, Prompt Presets, Rewrite, Autoplay, the editors and the text check; the trial tools; the parity close.
- **The trial and eval tools** read a Game through a read-only `chronicler export` command, not through the database tables. The same command is the one-time export of saves (ticket 07, decision 3).
- **The blind designers:** `opencode-go/glm-5.3-flash`, `opencode-go/deepseek-v4.1-flash` and `anthropic/claude-opus-5-5`. The owner refused `kimi-k3.1-pro` because it costs too much, and asked for a model of a `judge-*` role.
- **The checkpoints:** the first-slice measurement counts as the 25 % and 50 % points. One measurement follows the rework, and the 75 % measurement follows the Settings slice. The stop numbers of ticket 04 stay.
- **Windows:** the parity close runs the `.exe` with `harper-ls.exe` and the mock model. A full Windows session comes after the switch.
- **The last test:** every scenario is covered or skipped with an approved reason, the full gate is green, the coordinator records a real-model session, and the owner plays about 30 minutes on Go.
- **Going public:** a scan checks the tracked files and the history. If the history holds a private string, the public repo starts from one clean first commit.
- **The open work:** of 169 open tickets and issues, 28 are inputs to a slice, 49 are Go features after the switch, and 92 close with the port.
