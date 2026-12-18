# Each new or changed test is seen to fail once, and the failing output is kept

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 2 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Ids W-11, W-12, W-13 and the revert half of W-16 (Willison: "Use red/green TDD"; "It's important to confirm that the tests fail before implementing the code"; an automated test "should fail if you revert the implementation").

## The idea

For each new or changed test, the agent breaks the behaviour it tests, runs the test, sees it fail, restores the behaviour, and keeps the failing output with the change. A brief can ask for this with the words "red/green".

## Also in

These records cover nearby ground. They do not decide this ticket.

- [Make the mutation check unconditional for state-repair tests and fixtures](../../retro-issue-bucket/issues/23-unconditional-mutation-check.md): the owner deferred it on 2026-10-25. This decision adopts the idea anyway (owner, 2026-11-28).
- [Research: the process ideas](04-willison-process-ideas.md): the `tdd` skill was deleted on 2026-11-01 (`087f6a0`), and `CODING_STANDARDS.md` bars reviewers from running tests.
- [A weakened test passes review](../../retro-issue-bucket/issues/124-a-weakened-test-passes-review.md).

## Answer

Closed as not adopted (owner, 2026-12-18). A failing run for every new or changed test costs every test, and its target is rare: a test that cannot fail. Reviews found the known cases. In retro ticket 147, 8 of 9 assertions could not fail, and in retro ticket 124 a weakened test passed both reviews. Those two tickets stay open as the place to decide a targeted check, such as a mutation run on the changed tests only. Retro ticket 142, the same question for a bug fix's test on the old code, closed the same day with no rule.
