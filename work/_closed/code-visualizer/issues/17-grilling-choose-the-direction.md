# Choose the direction

Type: grilling
Status: resolved
Blocked by: 22

## Question

Which prototype, or which parts, does the owner want to keep?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Before the owner comes: score both picks and the baseline once on the final set, and finish the results page in `/workspace/code-map/results/`. It works as a file and is also served on a prototype port.
- The page starts with the recommendation. Then it shows each prototype with a screenshot, what it is good and bad at, its scores against the baseline, and its link. It says plainly when a prototype did not beat the plain diff.
- One command starts everything that the page links to.
- Then ask the owner to use the two picks on a branch he knows, and ask what he would keep. His view decides, not the score.
- **One leak to report:** the builders of "matrix" and "live page" opened the branch `8c91fa9`, which the final set uses. They saw the code and not the questions. The people who improve the picks stay away from it.

## Done when

The owner has chosen, and the choice is in the Answer. The real tool then gets its own map or tickets, or the idea is dropped.

## For the talk with the owner

- The reviewer thinks that the owner needs one page and not two: live story as the front door, with the text of review as its view of a branch. This is the owner's decision.
- Right answers in the test are no proof that a page tells the truth. An independent reviewer found wrong statements on pages with 100% right answers. The results page must say this.

## The owner's first answer

He used both picks on 2026-12-23. He wants neither as it is, and the reason holds for all prototypes. Nothing is chosen. Start from [Where this stands](../map.md#where-this-stands) and not from the scores or the question of one page or two.

## The hidden final check

The check ran once, on 2026-12-23, with code-map commit `c5498c9`. 20 questions, 3 runs each. Each cell has the share of right answers and the median number of actions of the right answers.

| | Task 1 | Task 2 | Task 3 | Task 4 | Total |
| --- | --- | --- | --- | --- | --- |
| Model with `git diff` and `grep` | 100% (3) | 100% (10) | 100% (3) | 100% (4) | 100% (4) |
| Plain diff page | 100% (3) | 100% (21) | 100% (16) | 100% (4) | 100% (9.5) |
| Live story | 60% (3) | 100% (5) | 100% (3) | 87% (6) | 81% (4) |
| Review | 60% (4) | 93% (5) | 100% (4) | 80% (4) | 79% (4) |

- **Both picks were faster and less often right than a plain diff.** For "review" the loss of right answers is proven (21 points, interval 3 to 41). For "live story" it is at the edge (19 points, interval 0 to 37).
- **Two defects cause 17 of the 18 failed answers.** The pages did not show changed test code, and "review" even said "No function changed" on a branch with test changes only. And there was no complete list of the changes in one package.
- Both defects are being repaired after this check. So this set is used up. A second hidden set on other merges will check the repair. Its result stands beside this one and does not replace it.

## Answer (2026-12-24)

The owner chose **Option 2 — a small multi-view local app** rather than trying to force everything into one screen or continuing the retired automated benchmark:

1. **Three deterministic views under one switcher on one port**, sharing a commit selector and the open Claude chat sidebar:
   - **Structure (`package-map`):** Hexagonal Go package/import/binding map + symbol-level edge inspector ([ticket 21](21-prototype-package-map.md), `/workspace/code-map@bc25c3b`).
   - **Live Boundary Trace (`live-trace`):** Live running mock-LLM dashboard with UI Trigger -> HTTP (`X-Revision`, `GET /screen`) -> read-only SQLite row/JSON diffs & live DB browser -> updated UI part highlights, zero call stacks ([ticket 22](22-prototype-live-trace.md), `/workspace/code-map@b142427`).
   - **State Models:** The existing TLC-verified TLA+ diagrams from `chronicler-engine-go/docs/diagrams/`.
2. **Retire** the 10 rejected call-stack prototypes (`first-version`, `request-tree`, `zoomable-map`, `three-columns`, `recorded-run`, `change-view`, `live-page`, `unrolled`, `matrix`, `review`, `live-story`), the `results/` scoreboard, and the `test/` screenshot-quiz benchmark in `/workspace/code-map`.
3. **Next:** [Build the unified multi-view app](23-build-multi-view-app.md), then use it in real work on `chronicler-engine-go` to see what (if anything) to add next.

