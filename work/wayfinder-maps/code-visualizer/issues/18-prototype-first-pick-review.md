# Build the first pick: review

Type: prototype
Status: resolved
Blocked by: 14, 20

## Question

Does "change view" become better when the changes of a request read as one continuous text?

## Context

- Read the map's [Notes](../map.md#notes) and the Answer of [ticket 14](14-task-compare-the-prototypes-and-pick-two.md) first. The common brief is `/workspace/code-map/prototypes/BRIEF.md`.
- New folder `prototypes/review/`, a copy of what it needs from `change-view` and `unrolled`. Both old prototypes stay as they are, because the owner compares them. It uses port 19446, the port of `change-view`; only one of the two runs at a time.
- **Keep from change view:** the header numbers, the shared changes in one block, the list of requests with changes of their own, and the path that is cut down to the changes.
- **Take from unrolled request:** all changed functions as one text to scroll, in the order in which the request runs them, unchanged lines folded, error returns folded, removed functions at their place. The text replaces the panel that shows one diff at a time. Selecting a row of the path scrolls the text, and scrolling the text moves the selection.
- **Take from matrix:** requests that run exactly the same changes are one row with a count, open on a click. In `f4670ce`, eight requests share about 190 changes and look like eight different problems now.
- **Show what was read.** The text knows which changed functions were on the screen. A quiet "read 31 of 54" lets a person know that nothing was missed. It is stored in the browser per comparison.
- **For code that did not change**, a name opens its source with its callers and the requests that run it. No third column.
- **Do not take over:** the three-column layout, the side strip, the picture of packages as the first page, more numbers in the header (it has about 17 already, and fewer are better).
- The cheap first test: only the three hard questions of task 1. It passes with at most 21 actions (the plain diff page) and without a note that admits unread functions.

## Done when

`node prototypes/review/start.mjs` runs it. It is scored on the hard set and on the new set of ticket 20, beside `change-view`, `unrolled` and the plain diff page. The Answer follows the map's Answer rules.

## Answer

Resolved 2026-12-23. **Partly. The continuous text makes the reading of a whole change faster than "change view" and safer, but the first version lost the quick way to where a request ends.** [Ticket 15](15-task-improve-the-first-pick.md) goes on from here.

Commit `1987b83` in `/workspace/code-map`. Start: `node prototypes/review/start.mjs`, then http://localhost:19446/. Stop "change view" first, because it uses the same port.

![review: the start page](../assets/review/1-start.png)

![review: the text of one request](../assets/review/2-request.png)

**Scores on the hard set**, first version. Each cell has the share of right answers and, in brackets, the median number of actions of the right answers.

| | Task 1 | Task 2 | Task 3 | Task 4 | Total |
| --- | --- | --- | --- | --- | --- |
| Review | 100% (29) | 100% (32) | 100% (17) | 89% (32.5) | 98% (29) |
| Change view | 100% (36) | 100% (13) | 100% (15) | 100% (25) | 100% (17.5) |
| Unrolled request | 100% (28) | 100% (14) | 100% (18) | 100% (28) | 100% (23.5) |
| Plain diff page | 100% (21) | 67% (25) | 89% (33) | 100% (20) | 91% (21) |

- **What it is:** one text holds every change once, under the first request that runs it, in the order in which the request runs it. A list at the left shows the path to each change and follows the scrolling. A counter says how many of the changes were on the screen.
- **The cheap test failed:** the hard questions of task 1 took 29 actions, and the limit was 21.
- **What works:** a small header with 3 numbers instead of 17. Requests with nearly the same changes are one row. The chat works with a real model.
- **What does not:** the largest chapter of `f4670ce` holds 264 of its 421 changes. A change of a template, a script or data belongs to no request.
- **Choice made without the owner:** requests share a row when 9 of 10 of their changes are the same, and not only when all are.
