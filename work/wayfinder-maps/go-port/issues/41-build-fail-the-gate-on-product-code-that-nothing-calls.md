# Build: fail the gate on product code that nothing calls

Type: build
Status: resolved
Blocked by: 40

## Question

Does the Go gate fail when a product function is reached only by tests?

## Context

- **Why.** [Ticket 40](40-build-start-a-game-with-the-lore-its-opening-names.md) is a fault that hid behind a tested function that the product never calls. A check for such functions would have named it.
- **What exists [K].** The `deadcode` tool of `golang.org/x/tools` lists 37 product functions of Go `main` (`c997178`) that the program does not reach. The list is in `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/data/deadcode-go.txt`; its other lines are guardrails and test helpers. Six are the opening and go with ticket 40.
- **What the others are [I, from reading about ten].** Wrappers that only tests use, and second copies of a small rule. An example is `story.ClampSavedGamesPage`: tests check it, and the stores compute the page themselves.
- The Rust form of the question is [retro ticket 180](../../retro-issue-bucket/issues/180-unused-pub-fn-in-src-passes-clippy.md).

## Plan

1. For each function on the list, compare it with what the product does. When the two differ, that is a fault: fix it or file it. Then delete the function, and point its tests at the code that the product runs.
2. Add the check to `scripts/gate.sh` for the packages of the product, with no list of exceptions if that is possible. Pin the tool in `mise.toml` or `go.mod`. Measure its time and say it in the Answer.

## Not in scope

- `internal/guardrails` and `internal/testkit`, which only tests reach by design.

## Done when

The list is empty for the product packages, a planted unused function fails the gate, and the Answer names each difference found in step 1.

## Comments

- **2026-12-23, built on Go branch `no-unused-product-code` (`97f7df9`), not merged yet.** The gate passed in 415 s and 520 s on a busy machine, and an independent review found no blocker. All of its findings are fixed.
  - **The 31 functions are gone.** The tests now call what the product runs. Two of the pairs differed:
    - **A lost Mode default.** The product set a default preset under another lock than every other change of the Settings, so a Connection saved at the same moment could undo it. Fixed, with a test that fails 20 of 20 times without the lock.
    - **Old LLM messages were never deleted.** The code existed, but only tests turned it on, and the test of `failure_display.md` Scenario 23 deleted the rows itself. A Game now keeps its newest 1,000, and the newest of each Role. Rust keeps 1,000 over all Games; the limit per Game is what storage spec S31 says.
  - **The gate step.** `deadcode` 0.54.0, pinned in `mise.toml`, takes about 10 s on a quiet machine. A planted function and a planted new package both fail it. It has no list of exceptions.
  - **What it cannot see.** It counts an exported method as used when reflection could reach it. The second fault above hid there. [Ticket 43](43-build-remove-the-methods-that-only-tests-call.md) holds the methods that are left.
  - **`dupl` is on** in `golangci-lint` for product code at 100 tokens (about 15 lines). It found six pairs, which are now shared code. The owner chose it over `jscpd` on 2026-12-23. It compares files of one package only.
  - Evidence: `~/.local/share/chronicler-evidence/go-port/unused-code/`.

## Answer

Merged to Go `main` as `022fb62` on 2026-12-23, after the owner approved it. The merge equals the commit `97f7df9` that passed the full gate with 219 browser tests. The gate refuses unused product functions, and the 31 old ones are gone. Two faults were found and fixed: old LLM messages were never deleted, and a Mode default could be lost. The comment above has the details. Methods that only tests call are left to [ticket 43](43-build-remove-the-methods-that-only-tests-call.md).
