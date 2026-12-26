# Prototype: request tree

Type: prototype
Status: resolved
Blocked by: 03, 04

## Question

Does a tree that starts at a UI control or a request make its path to the database easy to follow?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Use the index of [ticket 01](01-task-build-the-code-index.md). The chat library of [ticket 03](03-prototype-first-working-version.md) is optional.
- Ticket 03 has a simple tree. This ticket finds out how good a tree can be.
- Problems to solve: a request that reaches 900 functions, a function that appears in many places, possible calls, and the shortest way to "show only the path to storage".

## Done when

The prototype runs with one command, it is scored on the working set of ticket 04, and the Answer follows the map's Answer rules.

## Answer

Resolved 2026-12-23. Does a tree that starts at a control or a request make its path to the database easy to follow? **Yes for a single request, no for a large branch.**

Commit `14c26b4` in `/workspace/code-map`. Start: `node prototypes/request-tree/start.mjs`, then http://localhost:19442/.

![request-tree: tree](../assets/request-tree/1-tree.png)

![request-tree: path](../assets/request-tree/2-path.png)

![request-tree: used](../assets/request-tree/3-used.png)

**Scores** after one round of fixes. Each cell has the share of right answers and, in brackets, the median number of actions of the right answers. The tester is a model that sees only screenshots. Scores are known [K]; the judgements below are mine.

| Questions | Task 1 | Task 2 | Task 3 | Task 4 | Total | Spread |
| --- | --- | --- | --- | --- | --- | --- |
| Working set | 100% (3) | 100% (5) | 100% (3) | 80% (3) | 96% (3) | 96–96 |
| Working set, plain diff page | 100% (12) | 100% (15) | 100% (17) | 100% (20) | 100% (16.5) | 100–100 |
| Hard set | 56% (31) | 100% (18) | 100% (13) | 67% (19) | 76% (21) | 67–80 |
| Hard set, plain diff page | 100% (21) | 67% (25) | 89% (33) | 100% (20) | 91% (21) | 87–93 |

Before the fixes, with the first wording of the test: 89 % (3).

**What works**

- Branches that end in no effect are folded, so `POST /action` opens as 40 rows and not as 696 functions.
- The "Ends in" bar names the tables that a request reads and writes, taken from the SQL text.
- "One path" shows one way to one effect, with the line of code of each call and a choice where there are others.

**What does not**

- On a large branch the top eight requests all carry the same 200 changes, so the tree does not show what is special about one of them.
- Task 4 has the lowest score of all prototypes. The page has the facts, but its lists of connections need knowledge of the terms.
- On the hard set it is worse than the plain diff page.

**Worth taking into another prototype:** The table names read from the SQL text ("matrix" and "unrolled request" use them already), and the fold of branches that lead to no effect.
