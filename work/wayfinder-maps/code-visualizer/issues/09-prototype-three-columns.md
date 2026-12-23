# Prototype: three columns

Type: prototype
Status: resolved
Blocked by: 03, 04

## Question

Is it faster to walk through the code with callers on the left, the selected code in the middle, and what it calls on the right?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Use the index of [ticket 01](01-task-build-the-code-index.md). The chat library of [ticket 03](03-prototype-first-working-version.md) is optional.
- Show the real source in the middle. Each name in it opens its element.
- It should work well with the keyboard alone, and show the trail of where the person came from.

## Done when

The prototype runs with one command, it is scored on the working set of ticket 04, and the Answer follows the map's Answer rules.

## Answer

Resolved 2026-12-23. Is "callers, code, calls" the best way to walk through code? **Yes. It is the calmest page for one function, but it has no good form for a whole branch.**

Commit `0bc2227` in `/workspace/code-map`. Start: `node prototypes/three-columns/start.mjs`, then http://localhost:19444/.

![three-columns: function](../assets/three-columns/1-function.png)

![three-columns: changes](../assets/three-columns/2-changes.png)

![three-columns: filter](../assets/three-columns/6-filter.png)

**Scores** after one round of fixes. Each cell has the share of right answers and, in brackets, the median number of actions of the right answers. The tester is a model that sees only screenshots. Scores are known [K]; the judgements below are mine.

| Questions | Task 1 | Task 2 | Task 3 | Task 4 | Total | Spread |
| --- | --- | --- | --- | --- | --- | --- |
| Working set | 100% (3) | 100% (3) | 100% (3) | 100% (3) | 100% (3) | 100–100 |
| Working set, plain diff page | 100% (12) | 100% (15) | 100% (17) | 100% (20) | 100% (16.5) | 100–100 |
| Hard set | 44% (13) | 100% (16) | 100% (17) | 100% (28) | 78% (19) | 73–87 |
| Hard set, plain diff page | 100% (21) | 67% (25) | 89% (33) | 100% (20) | 91% (21) | 87–93 |

Before the fixes, with the first wording of the test: 95 % (4).

**What works**

- Each called function stands beside its call line, joined by a thin line. Each caller shows the line that calls.
- Which requests come through a function stands at the top of the left column, so a person need not climb.
- 95 % of all runs on the working set were right within 5 actions, the highest value (live page: 93 %, change view: 89 %).

**What does not**

- Each diff is a view of its own. On the hard questions of task 1 the tester could not read all changes within 40 actions, and the score falls to 44 %.
- One function at a time: a person who wants the story of a request must click through it.

**Worth taking into another prototype:** The function page as a whole. In my view it is the calmest detail view of the eight. The scores do not prove that: on the hard questions of task 3, "matrix" and "request tree" need fewer actions.
