# Prototype the look of the Rewrite panel

Type: prototype (HITL)
Status: claimed
Blocked by: —

## Question

How should the Rewrite panel look, and how much of the width should it take beside the story log?

## Context

- The owner asked for a prototype, not a decision on paper (2026-12-12). Ticket 01 proposed half and half. He answered: "I think we'll need to /prototype how this will look anyway."
- Fixed by the map: the panel takes the place of the picture sidebar while it is open. The story log and the panel share the width. It is a small chat that opens with the Message's current text. Only the last Draft has Swipe arrows, and every Draft has a "Use this" button.
- Use `/prototype`, the UI branch, on the real Game tab. The prototype code lives on its own branch, `rewrite-04-panel-prototype`, and never merges. Only the answer and the screenshots stay, in `assets/prototype/`.
- The panel's states and class names are in [browser_rewrite.md](../assets/spec/browser_rewrite.md).

## Done when

- The owner has flipped through the variants and picked one, or named the parts he wants from each.
- The Answer records his pick and his reasons, with a screenshot of each variant in `assets/prototype/`.
- `assets/spec/browser_rewrite.md` follows the pick, if ticket 01 is resolved by then. Otherwise ticket 01 takes it in.
- The prototype branch and its worktree are removed.
