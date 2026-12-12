# Research: how SillyTavern rewrites a written Message, and what Chronicler already has for it

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

What does the SillyTavern rewrite extension do with a Message that is already written, and which parts of Chronicler Engine does a rewrite of a Message touch?

## Context

- The owner's idea 3 in [the idea list](../assets/ideas.md). He uses the extension to shorten or lengthen a Message, or to rewrite it from a typed instruction. His example: after he adds a new style or twist to the Author's Note, he rewrites the first Message to fit it. He says that this is not a complicated future state (owner, 2026-12-12).
- Find out, from the extension's source and docs, with the commit or date you read:
  - which operations it offers, and which prompt each sends;
  - whether it works on the player's Messages, on the model's Messages, or on both;
  - whether the rewrite replaces the text, adds a new swipe, or can be undone;
  - what the model sees: the Message alone, or the story around it;
  - other SillyTavern extensions or features that do the same job, and the same in Marinara Engine.
- In this repo, find what a rewrite would build on, with file paths: Guided Generation (`/guide`), Retry, Swipe and Swipe state, the edit of a Message if one exists, the Author's Note, and the story memory (a Memory entry belongs to the Swipe whose Job wrote it). Say what happens to the Swipe state and the story memory when the text of an earlier Message changes.
- Overlapping work: [issue 77](../../../issues/pending/77-task-an-agent-that-corrects-a-narration-after-it-is-written.md) (an agent that corrects a Narration after it is written). List it as "also in"; it does not decide this ticket.

## Output

`work/wayfinder-maps/future-states/assets/research-rewrite-a-message.md`. Mark each claim known, inferred or guessed. End with the open choices for ticket 02, each with a recommendation, labelled as a recommendation.

## Answer

The SillyTavern Rewrite extension rewrites a selected range inside one Message of any kind: the
whole normal prompt with the selection quoted, then the answer over that text in place, with no
new swipe and only an in-memory undo. `inSTead` is closer to the owner's idea, as its typed
instruction becomes a new Swipe that keeps the original. Chronicler has the text edit, Retry,
the Swipe state and the Author's Note, but no rule covers the state and the memory entries after
a rewrite of an earlier Message. [The research](../assets/research-rewrite-a-message.md).
