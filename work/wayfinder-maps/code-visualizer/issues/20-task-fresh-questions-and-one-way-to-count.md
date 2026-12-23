# Write fresh questions, and count changes in one way

Type: task
Status: claimed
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
