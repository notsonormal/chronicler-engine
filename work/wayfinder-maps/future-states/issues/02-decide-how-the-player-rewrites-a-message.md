# Decide how the player rewrites a written Message

Type: grilling (HITL)
Status: resolved
Blocked by: 01

## Question

Which rewrite of a Message does the owner want first, and how does it work in the Game tab?

## Context

- The owner's idea 3 in [the idea list](../assets/ideas.md), and the research of ticket 01.
- The choices are likely to include: which Messages can be rewritten (Narrations, Inputs, the opening Narration); whether the result is a new Swipe or replaces the text; what happens to later Messages, their Swipe state and the story memory; and which instructions are offered (shorter, longer, free text).
- If the owner wants it built, the answer ends in a one-off feature issue in `work/issues/pending/` that names the design. A build does not happen on this ticket.

## Answer

Decided with the owner in one planning session on 2026-12-12. The design needs several steps, so it has [a map of its own](../../rewrite/map.md), not a one-off issue. That map holds the full list of decisions and three build tickets: the spec, the engine, the panel.

- A Rewrite starts from the current text of the last Message, and keeps what happens in it. It works on Narrations and Inputs, and covers the owner's case: the opening Narration before the first Action.
- The player talks about the Message in a Rewrite panel. The panel takes the place of the picture sidebar. The model answers each request or comment with a Draft. Only a Draft he uses becomes a new Swipe, so the original stays.
- Using a Draft runs the Quantifier and the Game rules, as a Retry does.
- The chat has its own table, linked to the Message.
- The panel is a first step towards a discussion of the whole story (idea 4). That discussion is not built in the rewrite map.
