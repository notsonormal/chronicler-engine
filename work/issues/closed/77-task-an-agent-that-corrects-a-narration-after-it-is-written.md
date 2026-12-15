# An agent that corrects a Narration after it is written

Source: the owner, 2026-12-12, while answering the questions of issue 75. He mentioned "a separate idea of having agents that 'correct' the story after it is written".

## Why

- The checks on the story text in [the options report](../assets/75-quantifier-and-fast-decisions/options.md) (group C) only count a fault, mark the Message, tell the narrator in the next prompt, or redo the whole text as a new Swipe. None of them edits the written text.
- A corrector would fix one fault, such as a slip of person or tense, or a Character who should not be present, and keep the rest of the Narration.
- [Prompt evals](../../_closed/prompt-evals/map.md) counts these faults (its ticket 01) and measures who can detect them (its ticket 02).

## Open

Not yet triaged. It was left out of [the game-rules map](../../wayfinder-maps/game-rules/map.md) because it is about story quality, not rules.

## Comments

- 2026-12-15 (owner decision): closed. Merged into [the idea list of the future-states map](../../wayfinder-maps/future-states/assets/ideas.md) as idea 8. The audit of 2026-12-15 found that nothing in `src/` corrects a written Narration, and the issue has no Goal and no Done-when.
