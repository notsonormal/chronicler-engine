# Decide what the player can do on an older entry

Type: grilling
Status: open
Blocked by: 02

## Question

When an older Message is loaded above the newest ones, can the player only read it, or also edit it and switch its Swipes? And must a loaded older entry stay fresh after a change to it?

## Context

- These are Q2 and Q3 of [Plan: How the player reads earlier Messages of a long story](../../../issues/pending/23-story-log-earlier-messages-investigation-plan.md).
- **Today (known).** Every entry in the story log has Edit (`POST /history/:id`) and the Swipe switch. Delete, Retry, Retrigger and Rewrite sit on the last entry only. `GameWriter::edit` can change the active Swipe text of any Message.
- An entry outside the range that each screen load renders can go stale after an edit or a Swipe switch, unless its own answer renders it again.
- [Find how SillyTavern and Marinara Engine show a long chat](02-research-how-reference-apps-show-a-long-chat.md) says what the reference apps allow.

Done when the owner has picked the controls of an older entry and the freshness rule. The answer lists the spec scenarios to add or change.
