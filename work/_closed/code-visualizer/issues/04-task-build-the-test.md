# Build the test that scores a prototype

Type: task
Status: resolved
Blocked by: 02

## Question

Can a test say, without the taste of an agent, which prototype answers the four tasks better?

## Context

- Read the map's [Notes](../map.md#notes) first.
- A tester is a fresh agent that sees only screenshots and can only click, type, scroll and go back. It cannot read files, the index or the page source. Enforce this with its tools, not with its prompt: for example a Pi session without built-in tools and with one extension that drives the browser. Every run uses the same model and effort.
- Write about 5 questions for each of the four tasks, each with one checkable answer, such as a set of function names or routes. Use real branches. Count task 1 double.
- **The answers must not come from the index**, or the test would only check the index against itself. Take them from `git diff`, `gopls`, the app's own tests, or a recorded request.
- Split the questions by branch. The working set uses `5e63213` and `f4670ce`. The final set uses `8c91fa9` and `dfdd654`, and nobody who improves a prototype may see it. Only [ticket 17](17-grilling-choose-the-direction.md) uses it, once, so that it stays an independent check. Keep it in the evidence folder, outside `/workspace/code-map`.
- Score: correct answers first, then the number of actions. Run each question several times and report the spread.
- Baseline: the same tester answers the same questions with `git diff`, `grep` and the source files.
- Second baseline (coordinator, 2026-12-22): the same screenshot-only tester answers with a plain page that shows the diff, the files and a text search. A model with `grep` reads text far faster than a person, so this baseline is the fairer comparison.
- Check the test itself: a deliberately broken prototype (wrong lines, or no change marks) must score clearly lower.
- Known limit: the tester does not know the code and the owner does. The score shows that a view is clear and correct, not that he will like it.

## Done when

One command scores a prototype by its URL. The Answer has the baseline scores, the spread, the result of the broken prototype, and the cost of one full run in usage.

## Answer

Resolved 2026-12-22 at `/workspace/code-map` commit `76f3c74`. Yes. The test separates good views from bad ones, but mostly by the number of actions and less by the number of correct answers.

```bash
cd /workspace/code-map
node test/run.mjs <prototype|text|plain> [--pin <commit>] [--set <path>]   # test/README.md
node test/show-failures.mjs <run>
node test/compare.mjs <run A> <run B>
```

**The tester** is a Pi session with Sonnet 5.6 at low effort. It sees screenshots and can click, type, scroll and go back. It cannot read files or the page source. Haiku was cheaper but its results varied too much. The test has 20 questions, 5 for each task, and runs each one 3 times. Task 1 counts double.

**The answers** come from `git diff`, `gopls`, the source and the app's tests, never from the index. A second agent solved 24 questions without the answers. It found one wrong answer and three unclear questions, and all four were fixed.

**Scores** [K]. Each cell has the share of correct answers and, in brackets, the median number of actions.

| Target | Task 1 | Task 2 | Task 3 | Task 4 | Total | Spread |
| --- | --- | --- | --- | --- | --- | --- |
| Baseline: `git diff`, `grep` and files | 100 % (5) | 100 % (6) | 100 % (7) | 100 % (4) | 100 % (5.5) | 100–100 |
| Baseline: plain page with diff, files and search | 100 % (12) | 100 % (15) | 100 % (17) | 93 % (23) | 99 % (17) | 96–100 |
| First version | 87 % (9) | 100 % (5) | 100 % (5) | 47 % (8) | 84 % (5) | 80–89 |
| First version, broken on purpose | 73 % (18) | 100 % (12) | 73 % (34) | 40 % (13) | 72 % (16) | 65–79 |

**What this means.** The tester is patient, so it finds nearly every answer even on the plain page. A good view shows itself by needing 3 to 5 actions where the plain page needs 17. The first version loses points because it shows one commit only.

**The test of the test passes.** The broken copy needs three times as many actions and gets fewer answers right.

**What it can detect** [K]: about 4 of the 20 questions, or about 2 actions per question.

**Cost of one full run:** 3 to 10 US dollars at list price, and 5 to 22 minutes without the wait for the browser slot.

**Known limits.** The tester is a model that reads fast. It does not get tired by a dense page, and it does not know the code. The questions cover two merges of one app. A larger and harder set would let correct answers separate good prototypes again.

### Changes after the first round of scores (2026-12-22)

Every change applies to every target in the same way, and `test/README.md` in `/workspace/code-map` lists each one with its effect.

- **A hard set of 12 questions was added**, because good prototypes reached 100 % on the first 20.
- **Eight questions were reworded.** They said "since last week", but both commits are from one day. Pages that show the dates made the tester answer "cannot answer", which was honest.
- **A package given by its path now counts** as its name, for example `application/screenobs` for `screenobs`.
- The stored answers were scored again, and the reworded questions were asked again. The table above keeps the first numbers. The current ones are in the tickets of the prototypes.
