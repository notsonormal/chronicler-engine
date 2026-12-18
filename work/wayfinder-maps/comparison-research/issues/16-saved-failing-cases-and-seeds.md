# Save each failing generated case and replay it first; fixed seeds

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 1 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Ids V-12 and V-13 (VibeStack: shrink each disagreement, save it, replay it first on every later run; fixed seeds and budgets in one profile, and a failure prints its seed and a replay command).

## The idea

When a property test or a generated run fails, its shrunk case is saved and replayed first on every later run, as a regression. Seeds and case counts are fixed in one place, and a failure prints how to replay it.

## Also in

These records cover nearby ground. They do not decide this ticket.

- [Property tests for HistoryCut](17-history-cut-property-tests.md): the first property tests this would serve.
- `proptest` already saves failing cases in `proptest-regressions/` files by default; whether this repo keeps them is not checked.

## Answer

Closed with nothing built (owner, 2026-12-18, audit of the open comparison-research tickets). `.gitignore` ignores `*.proptest-regressions` on purpose. Every proptest failure found in sessions came while the test was written, and the run printed the case; no case was lost after a fix.
