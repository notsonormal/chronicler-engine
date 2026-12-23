# Build the first pick: review

Type: prototype
Status: claimed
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
