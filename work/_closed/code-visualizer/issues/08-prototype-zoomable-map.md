# Prototype: zoomable map

Type: prototype
Status: resolved
Blocked by: 03, 04

## Question

Does one map of the whole app, with packages that open into types and functions, help the owner to keep his picture of the code?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Use the index of [ticket 01](01-task-build-the-code-index.md). The chat library of [ticket 03](03-prototype-first-working-version.md) is optional.
- Packages contain types, and types contain functions. Lines are the real calls, joined together when a box is closed.
- The layout must stay the same between visits and between commits. The owner can only learn a map that does not move.
- Problems to solve: too many lines, and text that is readable at each zoom level.

## Done when

The prototype runs with one command, it is scored on the working set of ticket 04, and the Answer follows the map's Answer rules.

## Answer

Resolved 2026-12-23. Does one map with a fixed place for every function help? **As an overview yes, as a tool to answer questions no.**

Commit `9f4e16d` in `/workspace/code-map`. Start: `node prototypes/zoomable-map/start.mjs`, then http://localhost:19443/.

![zoomable-map: overview](../assets/zoomable-map/1-overview.png)

![zoomable-map: way](../assets/zoomable-map/2-way.png)

![zoomable-map: function](../assets/zoomable-map/3-function.png)

**Scores** after one round of fixes. Each cell has the share of right answers and, in brackets, the median number of actions of the right answers. The tester is a model that sees only screenshots. Scores are known [K]; the judgements below are mine.

| Questions | Task 1 | Task 2 | Task 3 | Task 4 | Total | Spread |
| --- | --- | --- | --- | --- | --- | --- |
| Working set | 100% (3) | 100% (4) | 100% (3) | 100% (3) | 100% (3) | 100–100 |
| Working set, plain diff page | 100% (12) | 100% (15) | 100% (17) | 100% (20) | 100% (16.5) | 100–100 |
| Hard set | 44% (30.5) | 100% (17) | 100% (14) | 67% (33) | 71% (18.5) | 67–80 |
| Hard set, plain diff page | 100% (21) | 67% (25) | 89% (33) | 100% (20) | 91% (21) | 87–93 |

Before the fixes, with the first wording of the test: 93 % (4).

**What works**

- Every package, type and function keeps its place over all indexed commits. A committed file holds the places, and a check proves it.
- The change of a branch is visible at one glance: in which layers, how much, and what stayed as it was.
- Lines show only for a selection, so it never becomes a ball of wool.

**What does not**

- At the whole-map zoom a function is 1 to 3 pixels high. The list at the side does the real work, and the map becomes a background.
- It has the lowest score on the hard set (71 %), below the plain diff page (91 %).

**Worth taking into another prototype:** The fixed places. If the owner learns the places over months, the map could pay off in a way that a test with a newcomer cannot measure [I].
