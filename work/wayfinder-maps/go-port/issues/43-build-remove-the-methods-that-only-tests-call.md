# Build: remove the methods that only tests call

Type: build
Status: claimed
Blocked by: 41

## Question

Does every method of the Go product have a caller in the product, and does the gate refuse one that has none?

## Context

- **Why.** [Ticket 41](41-build-fail-the-gate-on-product-code-that-nothing-calls.md) made the gate refuse unused functions with `deadcode`. That tool counts an exported method as used when reflection could reach it, so it misses methods. One such method hid a real fault: old LLM messages were never deleted.
- **What is left [K].** 24 names, in `~/.local/share/chronicler-evidence/go-port/unused-code/methods-left.txt`. `unused.go` beside it is the throwaway checker that found them, by types and with the standard library only. It took about 6 s.
- **The part that matters most.** `jobs.Engine` has its own `ChangeRoom`, `SaveGameSettings`, `Reset`, `Dock` and `TakeGivenBack`. The product does not call them: for a Room and for the Game settings it runs `games.Service`, under the lock of the engine. So the contract tests of the engine (`internal/testkit/jobsuite`) check a second version of these two rules. The two versions have not been compared in full.
- **Test hooks.** `AutoplayPause` and `revision.Ledger.SetObserver` exist for tests. They can become an interface that the test packages implement.
- **Setup of tests.** The stores save a Lorebook, Objectives and a manual Card change only for tests, because the product has no editor for them. Decide whether they stay as part of the store contract.
- **Beside it.** `games.Service.ChangeRoom` finds the lock of the engine with a runtime type check, and runs without it when the check fails (`internal/application/games/room.go`). `CODING_STANDARDS.md` forbids that.

## Plan

1. Compare each method with what the product does. A difference is a fault: fix it or file it. Then delete the method, and point its tests at the code that the product runs.
2. Decide whether the checker becomes a guardrail in `internal/guardrails`. It could then replace `deadcode`, because it also finds unused functions. Compare the time and the lines to maintain.

## Done when

The list is empty or each name left has a reason, and a planted method that only a test calls fails the gate, or the Answer says why no check was added.
