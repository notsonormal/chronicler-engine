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

**2026-12-12, coordinator: decisions made elsewhere that touch this issue.** On 2026-12-11 the Quantifier moved to reasoning "low" (`7e3de527`): Characters present went from 85.4 % to 99.2 % right on the clear cases, and the median time from 1.38 s to 2.66 s ([jev-quantifier.md](../../wayfinder-maps/prompt-evals/assets/jev-quantifier.md)). On the same day the owner chose Jev for the Quantifier in the long term, with one LLM call at "low" only to name a new place (prompt-evals ticket 04). That is option I1, and it needs building block 1.

**2026-12-12, owner: first answers to the three sorting questions (section 5).**

1. *How much of a game?* Not sure. He did not see Redmist Estate as a murder mystery, and most stories will not be one. "An LLM is an LLM", so he does not know how far this can go. But he wanted exactly this kind of idea from the issue. Rules and endings to work towards could make a story much more interesting, for example a dating system or good and bad endings. Redmist still has a single Trigger. The rules could be written into the World, or made when the Game starts (for example, the engine picks the murderer).
2. *Text or state?* No view yet, because the Game state is still small. He added a separate idea: agents that correct the story after it is written.
3. *May a decision change the story?* "Maybe". It depends on which Triggers and endings are possible and useful.

Two of his ideas are not in the report: a hidden setup chosen when a Game starts, and a corrector that rewrites a written Narration (group C only counts, marks, tells or redoes). The nearest options to his examples are A4 (relationship meters), B2 (a Trigger that asks a question), A6 (clues) and K2 (endings).

**2026-12-12, coordinator: step 2 moved to a map, and this issue closes.** The owner asked for a wayfinder map, because the choice grew beyond one ticket. [The game-rules map](../../wayfinder-maps/game-rules/map.md) aims at an approved design for optional game rules, and a recorded outcome for every promising idea in the report. Its first ticket walks the owner through the eight promising options. The corrector idea is [issue 77](../pending/77-task-an-agent-that-corrects-a-narration-after-it-is-written.md).

