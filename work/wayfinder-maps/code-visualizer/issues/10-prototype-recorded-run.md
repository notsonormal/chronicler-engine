# Prototype: recorded run

Type: prototype
Status: resolved
Blocked by: 03, 04, 05

## Question

Does the exact path that one real request took explain more than everything it could call?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Use the recordings of [ticket 05](05-task-record-real-requests.md).
- Show the order, the layer of each step, and the work that continues after the answer. Let the person fold the parts that do not matter.
- Compare the recorded path with the possible calls of the same request, and make the difference visible.

## Done when

The prototype runs with one command, it is scored on the working set of ticket 04, and the Answer follows the map's Answer rules.

## Answer

Resolved 2026-12-23. Does a real run explain a request better than the possible calls? **Yes for the story of one request, but only 17 of 84 requests have a recording.**

Commit `e7b49b8` in `/workspace/code-map`. Start: `node prototypes/recorded-run/start.mjs`, then http://localhost:19445/.

![recorded-run: what changed](../assets/recorded-run/1-what-changed.png)

![recorded-run: story](../assets/recorded-run/2-story.jpg)

![recorded-run: not run](../assets/recorded-run/3-not-run.jpg)

**Scores** after one round of fixes. Each cell has the share of right answers and, in brackets, the median number of actions of the right answers. The tester is a model that sees only screenshots. Scores are known [K]; the judgements below are mine.

| Questions | Task 1 | Task 2 | Task 3 | Task 4 | Total | Spread |
| --- | --- | --- | --- | --- | --- | --- |
| Working set | 100% (3) | 100% (3) | 100% (3) | 100% (2) | 100% (3) | 100–100 |
| Working set, plain diff page | 100% (12) | 100% (15) | 100% (17) | 100% (20) | 100% (16.5) | 100–100 |
| Hard set | 89% (38) | 100% (23) | 100% (16) | 67% (33) | 89% (22.5) | 80–93 |
| Hard set, plain diff page | 100% (21) | 67% (25) | 89% (33) | 100% (20) | 91% (21) | 87–93 |

Before the fixes, with the first wording of the test: 97 % (3).

**What works**

- The 3,195 calls of `POST /action` become 28 steps, by a fixed rule and without a model. The line "the answer is sent" shows that 95 % of the work comes after it.
- It shows what did not run, with the condition that decided it.
- It compares the runs of two commits: which step is new and which is gone.

**What does not**

- 67 of 84 requests have no recording and fall back to the index.
- The page is dense, and with the chat open the start page breaks its layout.
- A run shows one case. Another input takes another way.

**Worth taking into another prototype:** The mark "after the answer" and the order of the steps. No other prototype can show time.
