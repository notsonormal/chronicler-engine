# Build: remove the methods that only tests call

Type: build
Status: resolved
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

## Answer

Done on 2026-12-24: merged into Go `main` at `ad4735d`. The comment below holds what was compared, deleted and fixed. Four names stay, each with a reason in `KeptForTests`, and a planted method that only a test calls fails the gate.

One change came after that comment. The owner wants older Go databases to keep working, so migration 6 now marks the author's opening Swipes of each saved Game. Without it, their openings would have lost their images. A migration can now convert stored data in Go (`internal/adapters/storage/sqlite/convert.go`). The full gate passed in 201 s with 219 browser tests.

## Comments

- **2026-12-23, built on Go branch `no-test-only-methods` (`6d76fd3`).** The full gate passed in 191 s with 219 browser tests and trace validation. An independent review found no blocker. Its findings are fixed, except one harmless old pattern: a stored change moves the revision by two.
  - **Compared with the product.** Three differences were faults:
    - **A model's text could count as the author's.** Go guessed which Swipes of the opening the World's author wrote from the number of Scenarios that the World has now. After a World gained a Scenario, a Retry of the opening could load images from another site, and the next Retry started from its state. Rust stores this on each Swipe, and now Go does too (`Authored`, migration 6). A comparison of the two database schemas found no other lost field.
    - **A failed write hid its cause.** A reset, an edit, a delete and a Swipe switch named no cause in the answer or in the log. `screen.md` Scenario 21 asks for it.
    - **A Room change checked the active Game before it took the lock.** A Game switch in between let it change the Game that was no longer active.
  - **One path for each write.** The Room change and the Save of the Game settings now run in the Job engine, as in Rust. The contract tests of the engine check what the product runs.
  - **Deleted because nothing read them:** the engine's own dock, Role health, revision and given-back Action; four store methods; the message types of a store that no longer exists.
  - **The gate check.** `internal/guardrails/unused.go` follows the code from `main` by its types and refuses what only tests reach, methods included. It takes about one second and replaces the `deadcode` step and its pinned tool. It is about 420 lines of our own code.
  - **Four names stay, with a reason each** (`KeptForTests`): three methods of the mock model, and the store method for a Card change that the player writes. The editor for that one is parked.
