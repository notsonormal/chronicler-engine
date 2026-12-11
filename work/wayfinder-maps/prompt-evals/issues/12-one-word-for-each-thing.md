# Try one word for each thing in the prompts

Type: task (HITL)
Status: open
Blocked by: 09, 10

## Question

Does the output change when every prompt names the player, the player's character and the turns with one word each, with or without a short glossary block?

## Context

- **Today (known).** The presets name the same people "the user", "the player", "the protagonist", "the player character" and `{{user}}`.
- **The owner's idea (2026-12-10).** A glossary in the system prompt: Player, Persona, Narrator, user turn, assistant turn.
- **The lead's view (inferred).** The model needs four facts: who the player is, which character the player controls, what a user turn holds, and what its own turn holds. Engine names such as "Chronicler Engine" add nothing for the model. One word used everywhere may work better than a glossary that the model must map onto mixed words. Both are worth a try.
- It builds on the turn description of [Try a description of user turns and assistant turns](10-turn-description.md).

## Done when

The owner keeps or drops each form, with the scores, and a kept form is in the presets.
