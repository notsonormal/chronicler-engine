# Build the test that scores a prototype

Type: task
Status: claimed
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
