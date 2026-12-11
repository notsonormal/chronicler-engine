# Decide when the narrator may write the Persona, for each Narrator Mode

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

In each Narrator Mode, when may a Narration write the Persona's actions, speech and thoughts, and when must it leave them to the player?

## Context

- **Today (known).** The novel preset's `role` makes the model play "every character within it except the protagonist, who is played by the user". The interactive-fiction preset says "you elaborate those directions into the protagonist's actions, speech, and the world's response". Neither says when an exception applies.
- **Earlier decision (owner, 2026-11-02, Layout trials, [Try the history in the ME format](../../layout-trials/issues/15-history-in-me-format.md)).** A Narration that speaks for Julian can be right for the story. The faults were the label lines of the old history format, not who speaks.
- **The owner (2026-12-10).** Sometimes he wants the narrator to write the player's dialogue and actions, and sometimes not. Sometimes he wants the player's turn to set the Persona's actions and the narrator to narrate them, which is the interactive-fiction mode.
- **Marinara v13, rule 3a (known).** The narrator may write the players only with their explicit agreement, for involuntary reactions (touched, unconscious, asleep, affected by what happens), or in short transition summaries, in indirect speech.
- This rule decides what [Try a description of user turns and assistant turns](10-turn-description.md) tells the model about its own turns.

## Done when

The rule for each Mode is one or two sentences that a preset can carry and a script or judge can check. If the rule becomes a Game setting, that is a new ticket.
