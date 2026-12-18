# Extend an existing journey test before adding a new test

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 3 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Id V-6 (VibeStack: before adding a test or a file, search the citations and extend an existing journey test; "A bug worth keeping fixed becomes a step of the journey it broke.").

## The idea

A rule in `tests/STRATEGY.md`: before an agent adds a test, it looks for the journey test that already walks the same flow and adds a step there. A regression test for a fixed bug becomes a step of the journey it broke. Ticket 10 of the comparison-research map counted test overlap raised in 26 of 67 reviewer reports.

## Also in

These records cover nearby ground. They do not decide this ticket.

- [New tests land in legacy-list files](../../retro-issue-bucket/map.md#wont-do).
- [The overlap with session problems](../assets/overlap-session-problems.md), group 9.

## Answer

Closed with nothing built (owner, 2026-12-18, audit of the tickets of the verification-articles review). Mostly in place: `tests/STRATEGY.md` already says that another input of the same rule extends the existing test or gets no end-to-end test.
