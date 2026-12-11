# Try a description of user turns and assistant turns

Type: task (HITL)
Status: open
Blocked by: 02, 07, 08

## Question

Do the Narrations and Impersonate Inputs hold the right person and role better when the prompt says what a user turn holds and what the model's own turn holds?

## Context

- **What the model sees (known).** Each call sends a system message, then each Narration as an `assistant` message and each Input as a `user` message (Layout trials, [Try the history in the ME format](../../layout-trials/issues/15-history-in-me-format.md)). The DeepSeek Connection sends real roles (`single_user_message: false`). Each call sends the story again: the history that fits, with Story memory before it. The cache does not change what the model reads.
- **What the prompt says (known).** The novel preset says the protagonist "is played by the user", and nothing about what a user turn contains or its person. The interactive-fiction preset says "The player's input is a terse command". Impersonate Inputs follow the Game's perspective, so in a second-person Game both kinds of turn say "you".
- **The owner's idea (2026-12-10).** State clearly what user turns look like and what assistant turns look like, so the model knows how to write.
- What the model's turn may contain follows [Decide when the narrator may write the Persona](02-when-the-narrator-writes-the-persona.md).
- Scoring by script: the person of the output, label lines, and who speaks. The owner reads a sample.
- **Count the base first.** Measure how often the base prompt makes these faults on DeepSeek V4.1 Flash. If it rarely does, report that and stop: a trial cannot show a gain on a fault that does not happen.

## Done when

The owner keeps or drops the description, with the scores, and a kept description is in the presets.
