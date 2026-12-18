# Never weaken a test or a check to make it pass; propose a deletion, never make one

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 2 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Id V-7 (VibeStack: never weaken a test to pass; the agent may propose deleting a test and lists it in its report, but never deletes one itself).

## The idea

A rule in `CODING_STANDARDS.md`: an agent does not loosen an assert, a bound or an input to make a failing test pass. It may propose deleting a test, and lists it in its report, but the owner deletes it. No rule file says this at `aa715e6`; only `.agents/skills/verify-gate/SKILL.md:57` forbids weakening a model rule.

## Widened in batch 4 (owner, 2026-11-28)

Id V-54 joins this issue (VibeStack: "Satisfy a check; never get past it"). The rule covers every check, not only tests: no skip or allow markers added to get past a check, no edits to the check tools to make a change pass, and no weakened or deleted rule without telling the owner which one and why.

## Also in

These records cover nearby ground. They do not decide this ticket.

- A weakened test passes review (retro ticket 124, closed 2026-12-18): a bound was lowered from `repeat(600)` to `repeat(250)` and passed both reviews.
- `.agents/skills/test-police/SKILL.md`: disabled tests are fixed or reported.

## Answer

Closed with nothing built (owner, 2026-12-18, audit of the tickets of the verification-articles review). One case in three months (retro ticket 124, 2026-11-22), with no repeat. `CODING_STANDARDS.md` already says a test must be able to fail when the behaviour breaks, and reviewers caught each loosened check they saw.
