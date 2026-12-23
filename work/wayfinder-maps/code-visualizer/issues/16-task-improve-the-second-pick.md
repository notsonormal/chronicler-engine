# Improve the second pick

Type: task
Status: claimed
Blocked by: 14, 19, 20

## Question

How good can "live story" ([ticket 19](19-prototype-second-pick-live-story.md)) become?

## Context

- Read the map's [Notes](../map.md#notes) first.
- One round: read the failed answers and the screenshots of the last run, name the one biggest problem, change one thing, and score again. Score on the hard set and on the set of [ticket 20](20-task-fresh-questions-and-one-way-to-count.md). The first working set is only a check that nothing broke, because it is at 100 % already.
- Keep a change only when it gives more correct answers than the spread explains, or the same answers in clearly fewer actions, and no task gets worse. Otherwise revert it. A right answer whose note admits unread code counts as a weakness to work on.
- Never tune to the question: no answer text, no question words and no branch names in the prototype.
- Every fifth round, look at the page with fresh eyes instead of the score: is it readable, fast and calm? Fix what is plainly bad, even if the score stays the same.
- Keep a log of the rounds: the idea, the score before and after, the verdict and a screenshot. The owner reads it.
- Stop after five rejected rounds in a row that tried different ideas.

## Done when

The loop has stopped by its rule. The Answer has the scores before and after, the round log, and proof that the prototype opens a branch it was never tested on: the newest merge of the Go repo.

## A change to the rule for keeping a round

The coordinator made this change on 2026-12-23, after the scores of the first rounds were known, and without the owner. One round is often too small for the test: with 36 answers it proves only a gain of about four actions per question. So the rule above would revert almost every useful round.

- A round that makes no task worse beyond the spread stays **for now**, also when its gain is not proven.
- After each round, `node test/compare.mjs` compares the page with its **last proven version**. When the total gain is proven, the new version becomes the last proven version.
- When three rounds in a row bring no proven total gain, the page goes back to the last proven version. These three count as rejected rounds.
- The results page says which gains are proven and which are not. The hidden questions of [Choose the direction](17-grilling-choose-the-direction.md) are the check on this rule, because no round uses them.
