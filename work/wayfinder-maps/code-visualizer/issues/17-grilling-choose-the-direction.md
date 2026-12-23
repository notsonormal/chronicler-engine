# Choose the direction

Type: grilling
Status: open
Blocked by: 15, 16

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
