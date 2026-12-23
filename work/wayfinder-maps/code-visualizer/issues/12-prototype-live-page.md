# Prototype: live page

Type: prototype
Status: resolved
Blocked by: 03, 04, 05

## Question

Is the running dashboard itself the best place to start: click a control and see the code behind it?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Run a clone of the app with the mock model, and show the dashboard beside the code view. Do not change the app: add what is needed from outside, such as a proxy or an injected script.
- In inspect mode, a click on a control opens its request and its code path and does not send the request. In normal mode, the click works, and the view shows the path that the request took.
- Some controls are plain JavaScript and send nothing through HTMX. Show them as unknown instead of guessing.

## Done when

The prototype runs with one command, it is scored on the working set of ticket 04, and the Answer follows the map's Answer rules.

## Answer

Resolved 2026-12-23. Does it help to start from the running app? **For "where does this button go" nothing is more direct. For the rest it is a weaker copy of the other views.**

Commit `26b6981` in `/workspace/code-map`. Start: `node prototypes/live-page/start.mjs`, then http://localhost:19447/.

![live-page: branch outlines](../assets/live-page/1-branch-outlines.png)

![live-page: inspect control](../assets/live-page/2-inspect-control.png)

![live-page: use recorded request](../assets/live-page/3-use-recorded-request.png)

**Scores** after one round of fixes. Each cell has the share of right answers and, in brackets, the median number of actions of the right answers. The tester is a model that sees only screenshots. Scores are known [K]; the judgements below are mine.

| Questions | Task 1 | Task 2 | Task 3 | Task 4 | Total | Spread |
| --- | --- | --- | --- | --- | --- | --- |
| Working set | 100% (4) | 100% (3) | 100% (4) | 100% (3) | 100% (3) | 100–100 |
| Working set, plain diff page | 100% (12) | 100% (15) | 100% (17) | 100% (20) | 100% (16.5) | 100–100 |
| Hard set | 44% (21.5) | 100% (10) | 100% (18) | 100% (35) | 78% (21) | 73–87 |
| Hard set, plain diff page | 100% (21) | 67% (25) | 89% (33) | 100% (20) | 91% (21) | 87–93 |

Before the fixes, with the first wording of the test: 91 % (8).

**What works**

- The real dashboard runs on the left, from a build of the chosen commit, with a mock model and its own data. A click on a button shows its template line, its request and its code.
- A branch draws numbered outlines on the page, so the owner sees which buttons it touches.
- In "Use" mode the page shows the path that the click really took. 736 of 736 elements were matched correctly.
- Best score of all on the hard questions of task 2: 100 % in 10 actions (plain diff page: 67 %). It rests on three questions only.

**What does not**

- Hard questions of task 1 fall to 44 %: the tester could not open every changed function within 40 actions.
- The first build of a commit takes about 3 minutes.
- A table of places in the tool must be kept by hand when the dashboard gets a new dialog.

**Worth taking into another prototype:** The click in the real app as an entrance to another view, and the outlines of a branch.
