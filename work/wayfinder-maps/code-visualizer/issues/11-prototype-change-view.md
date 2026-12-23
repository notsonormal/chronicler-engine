# Prototype: change view

Type: prototype
Status: resolved
Blocked by: 02, 03, 04

## Question

Can the owner see what a branch did to the types, functions and connections faster than from the diff?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Use the comparison of [ticket 02](02-task-compare-two-indexes.md). This view serves task 1, which counts most.
- Try at least two structurally different forms, and keep both in the prototype.
- It must work for the small `5e63213` (23 files) and for the large `f4670ce` (90 files). Both are in the working set.
- Start from the affected requests as well as from the changed code. Give the source diff of each changed function.
- Let the agent walk through the change with highlights and notes. Its explanation stays visibly separate from the facts.

## Done when

The prototype runs with one command, it is scored on the working set of ticket 04, and the Answer follows the map's Answer rules.

## Answer

Resolved 2026-12-23. Can one page show what a branch changed and what it affects? **Yes. It is one of two prototypes that answered every question right on both sets. It needs far fewer actions than the plain diff page on the working set. Its lead on the hard set (100 % against 91 %) is inside the spread, so it is not proven.**

Commit `9990089` in `/workspace/code-map`. Start: `node prototypes/change-view/start.mjs`, then http://localhost:19446/.

![change-view: requests](../assets/change-view/1-requests.png)

![change-view: picture large](../assets/change-view/3-picture-large.png)

![change-view: between packages](../assets/change-view/6-between-packages.png)

**Scores** after one round of fixes. Each cell has the share of right answers and, in brackets, the median number of actions of the right answers. The tester is a model that sees only screenshots. Scores are known [K]; the judgements below are mine.

| Questions | Task 1 | Task 2 | Task 3 | Task 4 | Total | Spread |
| --- | --- | --- | --- | --- | --- | --- |
| Working set | 100% (3) | 100% (4) | 100% (3) | 100% (3) | 100% (3) | 100–100 |
| Working set, plain diff page | 100% (12) | 100% (15) | 100% (17) | 100% (20) | 100% (16.5) | 100–100 |
| Hard set | 100% (36) | 100% (13) | 100% (15) | 100% (25) | 100% (17.5) | 100–100 |
| Hard set, plain diff page | 100% (21) | 67% (25) | 89% (33) | 100% (20) | 91% (21) | 87–93 |

Before the fixes, with the first wording of the test: 100 % (4).

**What works**

- The path of a request is cut down to the parts that lead to a change, with the diff beside it.
- Changes in shared code stand once at the top, so 49 requests with changes of their own remain visible among 84.
- The header numbers agree with `git diff --stat`, and each number opens its list.
- It got every question right in every run of both sets.

**What does not**

- The picture of the changed code is only readable while the packages are closed.
- For code that did not change it offers little: it is a review tool and not a map.
- The hard questions of task 1 take 36 actions, and the plain diff page needs 21. A question about the meaning of a change is answered by reading the diff, and the page gives no quick way to read all of it.
- Names are cut in the request list, and the header holds many numbers.

**Worth taking into another prototype:** It is the frame for a combination: "what changed" first, then a better detail view behind each item.
