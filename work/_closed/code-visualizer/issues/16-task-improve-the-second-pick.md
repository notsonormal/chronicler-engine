# Improve the second pick

Type: task
Status: resolved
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

## Rounds so far

Hard set, 36 answers per round: right answers and, in brackets, the median number of actions of the right answers. The builder's log with pictures is `/workspace/code-map/prototypes/live-story/LOG.md`.

| Version | Change | Right | Against the last proven version |
| --- | --- | --- | --- |
| `919c5d2` | First version | 69% (26) | |
| `ba1e017` | Each step names its storage calls | 67% (22) | Not proven |
| `90599ba` | The changes of a request as one text, and one line per step | 96% (19.5) | Proven against the first version. Last proven version |
| `be268ed` | All database calls of a request in one list | 96% (18.5) | Not proven |

On the second hard set, `be268ed` has 100% right with 9 actions.

The independent reviewer could say in his own words what an Action does, from this page alone. But the comparison with the old app gave false alarms. [Ticket 15](15-task-improve-the-first-pick.md) says more about the check of the statements.

## Answer

The loop was stopped on 2026-12-23, and not by its rule. The owner used "live story" on the newest merge and found it a bit interesting. It still shows too much of the call stack. After his comments, commit `d028682` made it open on the app alone and connected its chat to the page. More rounds would not help, because the fault is the idea and not the page: [Where this stands](../map.md#where-this-stands).
