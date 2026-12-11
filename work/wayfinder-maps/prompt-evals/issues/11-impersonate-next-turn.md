# Try the Impersonate wording that says the answer becomes the player's next turn

Type: task (HITL)
Status: open
Blocked by: 07, 08

## Question

Do Impersonate Inputs stay in the Persona's role better when the prompt says that the answer becomes the player's next turn?

## Context

- **The inversion (known).** In an Impersonate call, the history shows the Narrations as the model's own `assistant` turns. The model then writes the next `user` turn from the assistant side. The preset says "You are writing the next message as the player character, {{user}}. You are not the narrator." It never says that the answer becomes the player's next turn.
- **The owner's idea (2026-12-10).** Not only "write as {{user}}", but "write as {{user}}, to be given to the player as the user turn", or similar.
- **Known faults ([issue 65](../../../issues/closed/65-question-what-each-prompt-should-say-for-each-voice.md)).** Impersonate wrote other Characters' lines in 8 of 10 Inputs (GLM 5.3 Flash). Naming the person in the closing `output_format` line fixed perspective drift in 10 of 10 samples (commit `0e484b5f`), so the place of the new sentence matters (inferred).
- Scoring by script: Inputs that write other Characters' speech or outcomes, the person, the length.
- **Count the base first.** The 8 of 10 count was on GLM 5.3 Flash; nobody counted DeepSeek V4.1 Flash. If the base prompt rarely makes the fault on DeepSeek, report that and stop.

## Done when

The owner keeps or drops the wording, with the scores, and a kept wording is in `data/prompt_presets/impersonate/default.json`.
