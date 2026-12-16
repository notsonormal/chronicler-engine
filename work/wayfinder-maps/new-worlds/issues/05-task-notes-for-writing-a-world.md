# Notes for writing a World: how Chronicler uses each part, and why a World can play badly

Type: task (AFK)
Status: resolved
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

## Answer

Wrote [notes-for-writing-a-world.md](../assets/notes-for-writing-a-world.md) on 2026-12-16. Every factual claim was verified against the Rust code, JSON schemas, and `docs/diataxis/reference/narrative/prompt_system.md` at commit `7b24ee88` (`7b24ee881e4a0d3aba16471d961f9d8b0eb90951`).

### Key authoring facts (Part 1, `known` at `7b24ee88`)

- **Five LLM call paths, same prompt assembly in both Narrator Modes**: Narrator (`Narration`, `Impersonate`, `Draft`), Event Narration (`Role::Trigger`, same `PromptAssembler` stack), Quantifier, Options, and Story memory writer. `NarratorMode` (`novel` vs `interactive_fiction`) selects default presets only, not prompt assembly. Trigger evaluation runs deterministically in Rust.
- **Fields never sent to any prompt or game rule**: `Scenario.name`, `Scenario.description`, `Character.example_dialogue`, `Character.inventory`, `Overworld.{id,name}`, `Region.{id,name}`, `Room.exits`, and `Room.items`.
- **Non-obvious visibility rules**:
  - `World.global_rules` enters Narrator calls only (Layer 0). Quantifier, Options, and Story memory writer never see it.
  - `Room.navigation_description` is seen only by Quantifier and Options, never by the Narrator.
  - `Character.relationships` renders only when both Characters are in `characters_present`, and never for relationships targeting the Persona. A non-empty `dynamic` value hides `static` completely.
  - `Scenario.text` (Message 0) is rendered once with `{{user}}` only. It stays whole in `<StoryMemory><Opening>` for the entire Game, even if it crowds out `<MemoryEntries>`. It is also included in the first cut batch sent to Story memory writer.
  - Triggers check `times_met` (`Eq`, `Lt`, `Gte`) and optional `room_id` across every World Character in `id` order, without requiring the Character to be present. They check before incrementing `times_met`, fire at most once per Job, and skip `Kind::Event` and `UsedDraft` of `TypedInput`. Their `narration_prompt` goes through `<PlayerInput>`, which runs `sanitize_for_prompt` and clears `<Guide>`.
- **Six doc-vs-code and schema-vs-code mismatches recorded** (not fixed, per scope):
  1. `world.schema.json` claims `global_rules` applies to all LLM requests, but only Narrator calls receive it.
  2. `prompt_system.md` overstates template-variable coverage (`AgentRoomContext` skips Room descriptions, opening/UI/Triggers use `TemplateVars::new`, and Narrator leaves `option_count` at `"3"`).
  3. `prompt_system.md` claims `<CharactersPresent>` renders full cards, but it omits `example_dialogue`, `inventory`, `summary`, and `triggers`.
  4. `prompt_system.md` omits that `<StoryMemory>` is absent before the first cut, `<Opening>` stays whole regardless of `MemorySpace`, and Message 0 enters the first cut batch.
  5. `world.schema.json` describes standalone-line image stripping, but `without_images` strips matching Markdown images inline too.
  6. Several schema-documented fields (`Scenario.{name,description}`, `Character.{example_dialogue,inventory}`, `Overworld`, `Region`, `Room.{exits,items}`) never reach prompts or game rules.

### Post-play troubleshooting list (Part 2)

- Covers eight concrete play symptoms: Character mix-ups or voice loss, passive scenes, early or missed secrets, drift back to source canon, out-of-character or ignored relationships, repetitive prose or speaking for the Persona, crowded scenes or Room movement confusion, and context crowding or dropped early facts.
- Every guide-sourced cause cites its section in [research-what-makes-a-world-work.md](../assets/research-what-makes-a-world-work.md) or [research-scenarios-and-objectives-in-the-family.md](../assets/research-scenarios-and-objectives-in-the-family.md) and is marked `untested in Chronicler`. Each symptom pairs those causes with Part 1 Chronicler facts on where to look.
- Framed strictly for use after play, never as a pre-writing rule or checklist, with an open **Observed in Chronicler play** section for future playtests.
