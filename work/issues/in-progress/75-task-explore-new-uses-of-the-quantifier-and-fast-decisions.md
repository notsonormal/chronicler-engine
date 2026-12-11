# Explore new uses of the Quantifier and of fast decision calls

Source: the owner, 2026-12-10. He asked for a large exploration of what the Quantifier could do for the game. He said "think big", and wants many options, even ones that may seem fantastical. He has not decided how far he wants to push it.

## Why

- **The game and the Quantifier limit each other (owner).** The game design is limited by how the Quantifier is used, and the Quantifier is limited by what the game can do with its answer.
- **Today (known, `CONTEXT.md`, `src/application/agents/quantifier/types.rs`).** After each Narration, the Quantifier answers two things: which Characters are present, and the Persona's destination. The engine keeps the state of each Game: where the player is, which Characters are present, and which Triggers fired (`VISION.md`). A Trigger fires on a condition of that state.
- **Checks are becoming fast and cheap (known, [Prompt evals map](../../wayfinder-maps/prompt-evals/map.md), ticket 02).** Jev, a decision model, answered the Quantifier's questions in a median of 0.24 s, while the DeepSeek Quantifier needed 1.51 s. Jev costs $0.042 per million input tokens, and its answers are free. It gives typed answers (yes/no with a probability, a choice from a list, a place on a scale) and no text. Many checks that would need a slow LLM call each turn may now be affordable.

## Steps

1. An exploration (agent role `special-agent`) writes `../assets/75-quantifier-and-fast-decisions/options.md`. It lists many options, from small to fantastical. For each option it gives: what the player would see, what decisions it needs on each turn, which kind of check fits (a script, a decision model, or an LLM), the cost and time per turn, what it would change in the engine and in World data, the risks, and how it fits `VISION.md`.
2. The owner reads it and chooses which options to take further. Each chosen option becomes its own issue or map.

## Related

- [Measure a Quantifier that asks Jev first](../../wayfinder-maps/prompt-evals/issues/12-measure-a-quantifier-that-asks-jev-first.md) (prompt-evals ticket 12) measures one design now.
- [Survey how people use Jev and other decision models](../closed/76-task-survey-how-people-use-decision-models.md) (issue 76) runs at the same time.

## Comments

**2026-12-10, coordinator: step 1 done.** [options.md](../assets/75-quantifier-and-fast-decisions/options.md) lists 110 options in 11 groups, 8 building blocks that they share, and 12 questions for the owner. I checked two of its claims about the engine in the code. A Trigger's requirement is a comparison with a number of visits of one Character (`src/domain/model/trigger.rs`). No production code reads `Room.exits`, and only `src/test_support/fixtures.rs` writes it. Step 2, the owner's choice, is open.

