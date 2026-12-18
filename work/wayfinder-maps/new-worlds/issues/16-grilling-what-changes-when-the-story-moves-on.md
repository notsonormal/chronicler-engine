# Grilling: what changes when the story moves on

Type: grilling
Status: claimed
Blocked by: 12 (resolved)

## Question

When a story reaches a later point, what the narrator knows and who the Characters are must change with it. How does a World's author write those changes, and how does the engine apply them? Objectives give the story a position. Decide what other World data can hang off that position, so that an Objective holds only the current push.

## Context

- **Origin (owner, 2026-12-18).** After accepting the plan review of tickets 14 and 15, the owner said that Objectives try to solve every problem at once. He named four different needs: secrets, plot the narrator must not know yet, Characters whose wants change as the story goes on, and direction. In his words, a story at "phase three" has more information about its plot points and its Characters. When Laurie is taken, the wants of every woman change. Before that, Laurie no longer fears for Cassie, because Cassie is free.
- **The proposal to grill (not decided).** An Objective is the story's position plus its current push. Other World data says "from Objective X on":
  - a lore entry becomes available from an Objective,
  - an author-written card change replaces part of a Character's card when an Objective becomes current.
- **What exists (known, `chronicler-engine@0643fbac`).**
  - **Secrets** are a card field. The narrator reads it as "Secrets (dramatic irony)" (`src/application/prompting/builders/sections.rs:226-229`). `CONTEXT.md` defines it.
  - **Card changes** are per-Game edits of `role`, `scenario`, `secrets` or one relationship line (`src/domain/model/card_change.rs`). The memory writer or the person writes them (`CardChangeOrigin::Writer`, `Person`). No author writes one.
  - **Loading** adds a keyed lore entry or a keyed Character by key word or by Trigger. Nothing replaces or removes text by story position.
  - **Objectives** ([ticket 12](12-grilling-objectives-that-steer-a-story.md), built in [ticket 14](14-build-objectives.md)): a Trigger can name an Objective, so a load-only Trigger can already load a chapter's lore.
- **The first case.** The PK Girl's always-on cards (Laurie, Cassie, Monika and the Persona) tell chapters 1 to 6 in their `story:` text. Ticket 15, decision 1, moves that text out of the cards. This ticket decides where it goes. [Ticket 15](15-build-write-the-pk-girl-objectives.md) waits for this one.
- **Questions to settle.** Whether staged lore needs anything beyond a load-only Trigger. Whether an author-written card change is a third origin of the existing card change, or a new thing. Which card fields can change. What happens on a Retry, on a Scenario that starts later, and when a model-written card change and an author-written one touch the same field. How the narrator knows "what she knows" against "what the story has revealed".
- **Family research.** What SillyTavern, Marinara and others do for staged lore and Characters that change by story stage. Use `/research` if the family is not yet covered in the evidence store.
- Use `/lplan`. Words are from `CONTEXT.md`.

## Output

The decision under `## Answer`, and the build ticket or tickets it asks for.
