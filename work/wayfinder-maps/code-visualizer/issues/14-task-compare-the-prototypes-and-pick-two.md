# Compare the prototypes and pick two

Type: task
Status: resolved
Blocked by: 07, 08, 09, 10, 11, 12, 13

## Question

Which two prototypes are worth improving?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Score every prototype and the baseline with the same test, on the working set. Do not open the final set: ticket 17 needs it as an independent check.
- Do not pick on the score alone. A prototype that serves one task very well can become a part of another one. State what each one is good for.
- The two picks must differ in form, so that the owner has a real choice. A pick may combine two prototypes, for example a main view with the change view.
- Ask a `strong-reviewer` (Opus) to argue against the picks, with the screenshots and the numbers.
- Write a ticket for a combination that needs work of its own before it can be improved.

## Done when

The Answer has a table of all scores with their spread, the two picks with reasons, and what each dropped prototype gives to the picks. The first version of the results page exists.

## Answer

Resolved 2026-12-23. The two picks are both combinations, and each one gets a ticket of its own before the improvement starts:

1. **Review** ([ticket 18](18-prototype-first-pick-review.md)): the page of "change view" with the continuous change text of "unrolled request". It answers "what did this branch do to my app".
2. **Live story** ([ticket 19](19-prototype-second-pick-live-story.md)): click a control in the running dashboard and see the recorded story of that request, from the page down to the database. It answers "how does my app do this".

The first is for the review of a branch, the second for understanding. One is mostly text, the other mostly a picture, so the owner has a real choice.

### All scores

Each cell has the share of right answers and, in brackets, the median number of actions of the right answers. Task 1 counts double. All prototypes had one round of fixes [K].

| Prototype | Working set | right within 5 actions | Hard set | spread | Hard task 1 | Hard task 2 | Hard task 3 | Hard task 4 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Unrolled | 100% (3) | 84% | 100% (23.5) | 100–100 | 100% (28) | 100% (14) | 100% (18) | 100% (28) |
| Change view | 100% (3) | 89% | 100% (17.5) | 100–100 | 100% (36) | 100% (13) | 100% (15) | 100% (25) |
| Recorded run | 100% (3) | 81% | 89% (22.5) | 80–93 | 89% (38) | 100% (23) | 100% (16) | 67% (33) |
| Matrix | 100% (3) | 73% | 87% (17) | 78–96 | 78% (38) | 100% (19) | 100% (6) | 78% (21) |
| Three columns | 100% (3) | 95% | 78% (19) | 73–87 | 44% (13) | 100% (16) | 100% (17) | 100% (28) |
| Live page | 100% (3) | 93% | 78% (21) | 73–87 | 44% (21.5) | 100% (10) | 100% (18) | 100% (35) |
| Request tree | 96% (3) | 77% | 76% (21) | 67–80 | 56% (31) | 100% (18) | 100% (13) | 67% (19) |
| Zoomable map | 100% (3) | 68% | 71% (18.5) | 67–80 | 44% (30.5) | 100% (17) | 100% (14) | 67% (33) |
| *Plain diff page* | 100% (16.5) | 12% | 91% (21) | 87–93 | 100% (21) | 67% (25) | 89% (33) | 100% (20) |
| *Model with `git diff` and `grep`* | 100% (6) | 51% | – | – | – | – | – | – |
| First version | 85% (5) | 39% | – | – | – | – | – | – |
| First version, broken on purpose | 72% (16) | 4% | – | – | – | – | – | – |

**How to read it.** On the first 20 questions nearly every view is right, and the prototypes need 3 or 4 actions where the plain diff page needs 16.5. The 12 hard questions ask about meaning, order and conditions. There, only "unrolled request" and "change view" have every answer right. Their lead over the plain diff page (100 % against 91 %) is inside the spread, so it is not proven. Six of the eight prototypes score below the plain diff page on the hard set.

### Why these two

A `strong-reviewer` (Opus) argued against my first picks, which were "change view with three columns" and "unrolled request inside live page". I checked its numbers and changed both picks.

- **The hard questions of task 1 are won by reading everything.** "Change view" shows one diff at a time. It answered right, but in 36 actions, and most of its notes admit functions that were never opened. "Unrolled request" has one page with all changed functions in one scroll. It needed 28 actions, and its notes say "read the whole diff". Three columns has the same weakness as change view, so it would not have helped.
- **Two text pages are no choice.** "Unrolled request" beside the live dashboard would have been a second page of text, in half the width. The recorded story is a picture in the order of time.
- **Live page and recorded run repair each other.** Recorded run is held back because only 17 of 84 requests have a recording. Live page records the request that was just clicked. Live page is held back because it shows its code as a plain tree. Recorded run turns the 3,195 calls of `POST /action` into 28 steps.

The best other pair was "review" with a pure "unrolled request". It carries less risk, because "unrolled request" has 100 % on both sets already. It stays on the results page as the third candidate, as it is.

### What the others give

| Prototype | Goes into | What |
| --- | --- | --- |
| Unrolled request | Review | the page with all changed functions in one text, with folded error returns |
| Matrix | Review | requests that run exactly the same changes, joined into one row |
| Recorded run | Live story | steps by a fixed rule, layer lanes, the line "the answer is sent" |
| Three columns | none now | the page for one function is calm and clear; a candidate for the real tool |
| Zoomable map | none now | its value would come from months of use, and this test cannot measure that [I] |
| Request tree | both, already used | table names read from the SQL text |

### What the critic found that changes the next step

- **The improvement loop would have rejected everything.** On the working set all candidates already stand at 100 % in 3 actions. The loops now use the hard set and a new set on another branch ([ticket 20](20-task-fresh-questions-and-one-way-to-count.md)).
- **The prototypes count changes in different ways.** For the same comparison, `POST /action/check` has 204, 242 or 328 changes of its own. The two picks need one definition ([ticket 20](20-task-fresh-questions-and-one-way-to-count.md)).
- Some claims in the tickets of the prototypes were stronger than their numbers. They are corrected.
