# Prototype the look of the Rewrite panel

Type: prototype (HITL)
Status: resolved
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

## Answer

Resolved on 2026-12-12. The owner picked look A ("Chat") at half the width, with plain text by default and a "Show changes" toggle on each Draft. The toggle marks cut and added words against the Draft it revised, or against the current text for the first request.

Screenshots of all three looks are in [assets/prototype/](../assets/prototype/): [variant-a-chat.png](../assets/prototype/variant-a-chat.png), [variant-a-writing.png](../assets/prototype/variant-a-writing.png), [variant-a-refused.png](../assets/prototype/variant-a-refused.png), [variant-b-compare.png](../assets/prototype/variant-b-compare.png) and [variant-c-working-copy.png](../assets/prototype/variant-c-working-copy.png).

The owner asked whether change marks are useful on real LLM rewrites. A probe of 126 real calls ([real-rewrites.md](../assets/prototype/real-rewrites.md), [real-rewrites.html](../assets/prototype/real-rewrites.html)) tested this. Small edits and follow-up comments change few words. Tone and style rewrites change most of the text. That probe also caught a bug in the earlier closing block (S1) and tested a middle-ground wording (S3: 96% median kept on small edits, 58% on large rewrites).

[browser_rewrite.md](../assets/spec/browser_rewrite.md) (Scenarios 48.3 and 48.16) and [rewrite.md](../assets/spec/rewrite.md) (the closing block) now match these picks. The throwaway branch `rewrite-04-panel-prototype` and its worktree are removed.
