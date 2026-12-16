# Notes for writing a World: how Chronicler uses each part, and why a World can play badly

Type: task (AFK)
Status: claimed
Blocked by: —

## Question

What does someone who writes a World need to know about how Chronicler uses each part of it? And when a World plays badly, which known causes should they look at first?

## Context

- Read [the map](../map.md) and the Answer in [Agree the checklist for a World that works](02-grilling-agree-the-world-checklist.md). There is no checklist. This note replaces it with facts, not with rules about what a good story is. Words are from `CONTEXT.md`.
- **Part 1: how Chronicler uses each part of a World.** Facts only, each `known` with a code or schema path at a recorded commit (`git rev-parse HEAD`). Cover each part a World author writes: the World description and global rules, each Scenario (opening text, starting Room, Characters present), each Character file field (summary, description, personality, the card's scenario field, example dialogue, relationships, inventory), Triggers, Rooms and Regions. For each part, say:
  - which model calls see it (Narrator, Quantifier, Options, Trigger, Story memory), and in which Narrator Mode;
  - whether it enters every prompt, only while a Character is present, or only once;
  - how long it stays (for example, the opening stays in Story memory for the whole Game);
  - what it cannot do today (for example, a Trigger fires only on the number of times the Persona has met one Character, sometimes in one Room).

  Start from `src/application/prompting/`, `src/domain/model/`, `data/schemas/` and `docs/diataxis/reference/narrative/prompt_system.md`. Where the docs and the code disagree, the code wins; record the difference.
- **Part 2: when a World plays badly.** A short list of symptoms, each with its possible causes and where to look. It is used only after play, never as a rule before writing. Take the causes from the research packs: [what makes a World work](../assets/research-what-makes-a-world-work.md) and [several scenarios and objectives](../assets/research-scenarios-and-objectives-in-the-family.md). Mark each cause with its source and as untested in Chronicler, because the guides were written for chat engines. Examples of symptoms: the model mixes up Characters; nothing happens unless the player pushes; a secret comes out too early; the story drifts back to the book's canon. Leave room for causes that play adds later.
- **Scope limits.** No change to code, data or the existing docs. No recommendation on what a story should contain. Record a mismatch between docs and code as a finding; do not fix it.

## Output

`assets/notes-for-writing-a-world.md`, with the two parts above and the commit it was read at.
