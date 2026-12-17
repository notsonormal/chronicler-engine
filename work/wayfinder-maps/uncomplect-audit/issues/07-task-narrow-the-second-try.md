# Give a second try only to the failures that earn one

Type: task (AFK)
Status: resolved
Blocked by: 03, 05

## Question

Decide with one exhaustive `match` on `LlmFailure` which failures get a second try, and keep the record write out of that loop (U7), within the rule that ticket 03 confirms.

## Context

- Finding in full: [the model call report](../assets/areas/llm.md) F3.
- Today a failed record write after a good answer starts a second paid call, and so do configuration errors, HTTP 4xx answers and `AnswerTooLong`.
- If ticket 03 keeps the earlier rule as it is, close this ticket out of scope.
- Fence: the match has no wildcard, so a new variant forces a decision.

## Before any work

1. Read the finding again in the code, and record "holds" or "does not hold" under `## Answer`.
2. Read the finding's rows in [the overlap check](../assets/overlap.md). For each open ticket there, take the fix over (with a line in that ticket) or link it and stop. Stop and ask the owner when that ticket holds an open owner decision.
3. Follow the stop rule and the seven end items in the map's Notes.

## Answer

Resolved on 2026-12-16 without a change. The owner kept the earlier rule in [ticket 03](03-grilling-reopen-three-earlier-decisions.md) (question 2): any error of an Agent call gets one second try. U7 is accepted with that reason. Nothing to build.
