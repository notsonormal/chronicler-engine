# Research: which tests catch no mutant that another test does not also catch

Type: research (AFK)
Status: open
Blocked by: 14, 15, 16, 17, 18

## Question

Run every test against every caught mutant (no `--fail-fast`) and compute the smallest test set that catches the same mutants. Which tests fall outside it, and for each, is it safe to delete?

## Context

Owner decision in [ticket 06](./06-grilling-mutation-testing-value.md) rounds 2 and 3: run it after the missing tests are written, so new tests do not make the list stale. About two days of machine time (guessed). Mutants model small local breaks only, and the browser, guardrails and architecture tiers are not in the run, so the result lists deletion candidates, not deletions.

## Done when

- An asset lists the tests outside the smallest set, each with a keep or delete verdict and a reason.
