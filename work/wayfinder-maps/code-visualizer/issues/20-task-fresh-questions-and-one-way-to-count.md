# Write fresh questions, and count changes in one way

Type: task
Status: resolved
Blocked by: 14

## Question

Can the test still show an improvement of the two picks, and do both picks count the same changes?

## Context

- Read the map's [Notes](../map.md#notes), and the Answers of [ticket 04](04-task-build-the-test.md) and [ticket 14](14-task-compare-the-prototypes-and-pick-two.md) first.
- **Fresh questions.** On the working set all good prototypes stand at 100 % in 3 actions, so it cannot show an improvement. The hard set has 12 questions on two branches, and three questions for task 1 are easy to overfit. Write a second hard set on a branch that no prototype was built on: the merge `134b89b` ("S9: Triggers, Rooms, Retrigger, and Objectives") against its first parent, about 1,400 new lines in 41 files. It is outside the range of the final set.
  - 12 questions, with the rules of `test/questions/README.md`: keys from outside the index, one independent solver, no trick questions.
  - Half of them for task 1, which counts most.
  - Make the index, the comparison, the recordings and the build of both commits, so that every prototype can open them.
- **One way to count.** For the same comparison, `POST /action/check` has 204 changes of its own in one prototype, 242 in another and 328 in a third. Define "a change" and "a change of its own" once in `lib/` (which kinds count, what happens with a function that only moved, with types, variables and closures), write the rule in `lib/README.md`, and check the numbers by hand for two requests with `git diff`. The two picks use it. The eight old prototypes stay as they are, and the results page says that they count differently.

## Done when

The new set validates, the model with `git diff` answers it, and the plain diff page, `change-view`, `unrolled`, `live-page` and `recorded-run` have a score on it. The rule for counting is in `lib/` with a test.

## Answer

Resolved 2026-12-23. **Yes for the counting, and only partly for the test.** The second hard set separates the views by the number of actions and not by right answers.

**Fresh questions** (commits `11406bd`, `a49cd5e` and `ba1e017` in `/workspace/code-map`). 12 questions on the merge `134b89b`, six of them for task 1. The independent solver agreed with all 12 answers. Run it with `--set hard2`. The scores, 3 runs per question:

| Target | Right | within 5 actions | within 10 | Median actions | Right, but admits unread code |
| --- | --- | --- | --- | --- | --- |
| Model with `git diff` and `grep` | 100% | 48% | 89% | 5.5 | 0% |
| Unrolled request | 100% | 48% | 72% | 6 | 8% |
| Change view | 100% | 28% | 76% | 7 | 17% |
| Recorded run | 100% | 28% | 65% | 8.5 | 19% |
| Live page | 100% | 11% | 50% | 9 | 17% |
| Plain diff page | 100% | 13% | 28% | 12 | 3% |

- The set is easier than the first hard set. It stays the check against tuning: nobody who improves a pick reads its runs.
- The last column is new. A fixed rule finds notes that say "not everything read".
- An old commit was no problem for the prototypes. The recorder now leaves out requests whose route the commit does not have.

**One way to count** (commits `7c9e797`, `2f259de` and `538b4b9`, rule in `lib/README.md`):

- A change is one declaration of production code that is new, removed, or changed in its signature, body or value. A move, a rename or a comment alone is no change.
- A change belongs to a request when the request can run it. It is shared when more than half of all requests can run it, and otherwise it is a change of its own.
- By this rule `5e63213` has 72 changes and `f4670ce` has 421. Two requests were checked by hand with `git diff`.
- "Review" and "live story" use it. The eight first prototypes keep their own counts.
