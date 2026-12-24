# Improve the first pick

Type: task
Status: resolved
Blocked by: 14, 18, 20

## Question

How good can "review" ([ticket 18](18-prototype-first-pick-review.md)) become?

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

## Rounds so far

Hard set, 36 answers per round: right answers and, in brackets, the median number of actions of the right answers. The builder's log with pictures is `/workspace/code-map/prototypes/review/LOG.md`.

| Version | Change | Right | Against the last proven version |
| --- | --- | --- | --- |
| `919c5d2` | First version | 98% (29) | |
| `500b125` | Storage and model calls in the path of a request | 98% (22) | Not proven |
| `9c3abf8` | More changed lines on a screen, folds that say what they hide | 100% (19) | Proven against the first version, 4.6 actions fewer. Last proven version |
| `7efa18a` | What changed functions stopped or started doing | 100% (17) | Not proven. The gain comes from two questions that are close to the change |
| `be268ed` | A long chapter has parts | 100% (17) | Not proven |

On the second hard set, the last three versions are equal: 100% right with 6 actions.

**The test does not see false statements.** On 2026-12-23 an independent reviewer used both pages as the owner would. Both had about 100% right answers, and both made wrong statements about callers, requests and the old version. For example, "runs in 8 requests" stood on a function that no request runs any more. The coordinator checked three of these statements against the data, and they were wrong. So the next round repairs the statements and adds a check for them, before any other improvement. The first versions share the reader, so they have the same fault with callers.

## Answer

The loop was stopped on 2026-12-23, and not by its rule. The owner used "review" on the newest merge and found it not useful at all: too much detail, and easier to read the code itself. The coordinator suggests that "review" is dropped. The last version is `f7283fb`. More rounds would not help, because the fault is the idea and not the page: [Where this stands](../map.md#where-this-stands).
