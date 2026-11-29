# Release Send when the Narration is saved

Source: the ambition audit of 2026-11-28, track 01 ([report](../assets/ambition-audit-2026-11-28/01-faster/report.md), "What 100× would take" for the request path, item 3)

## The idea

The Narration shows on the screen when it is saved. The Job then runs the Quantifier and the Options, and the Game stays busy until both end. So Send stays disabled for about 0.6 to 1.2 s more on a normal turn (the Quantifier alone), after the text is already on screen (known, measured on real turns: Narration visible after 2.8 to 3.6 s, Send usable after 3.4 to 4.7 s).

## Why it is not simple

The Game rules need the Quantifier result before the next Narration: who is present, movement and the Triggers. So a Send during the Quantifier must wait for it, or the next Job must run the Quantifier of the previous turn first. Either way the busy rule changes, and the TLA+ model of the gate (`/verify-gate`) must cover it. The Options also belong to the turn that is on screen.

[Long-term memory ticket 21](../../wayfinder-maps/long-term-memory-and-state/issues/21-write-the-story-memory-after-the-response.md) adds the story memory writer to the same span after the Narration. Decide the two together.

## Done when

- A decision of the owner: keep the Game busy until the Quantifier and the Options end (today), or let the player send earlier, and what happens to the Options then.
