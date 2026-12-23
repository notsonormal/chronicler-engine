# Build: fail the gate on product code that nothing calls

Type: build
Status: open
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
