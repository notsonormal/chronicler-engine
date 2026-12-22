# Improve the second pick

Type: task
Status: open
Blocked by: 14

## Question

How good can the second pick of [ticket 14](14-task-compare-the-prototypes-and-pick-two.md) become?

## Context

- Read the map's [Notes](../map.md#notes) first.
- One round: read the failed answers and the screenshots of the last run, name the one biggest problem, change one thing, and score again on the working set.
- Keep a change only when it gives more correct answers than the spread explains, or the same answers in clearly fewer actions, and no task gets worse. Otherwise revert it.
- Never tune to the question: no answer text, no question words and no branch names in the prototype.
- Every fifth round, look at the page with fresh eyes instead of the score: is it readable, fast and calm? Fix what is plainly bad, even if the score stays the same.
- Keep a log of the rounds: the idea, the score before and after, the verdict and a screenshot. The owner reads it.
- Stop after five rejected rounds in a row that tried different ideas.

## Done when

The loop has stopped by its rule. The Answer has the scores before and after, the round log, and proof that the prototype opens a branch it was never tested on: the newest merge of the Go repo.
