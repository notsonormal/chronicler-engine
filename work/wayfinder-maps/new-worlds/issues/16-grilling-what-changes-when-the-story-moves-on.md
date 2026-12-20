# Grilling: what changes when the story moves on

Type: grilling
Status: resolved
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

## Answer

Decided with the owner on 2026-12-18. The research is in [research-what-changes-when-the-story-moves-on.md](../assets/research-what-changes-when-the-story-moves-on.md). The first proposal, rejected, gave lore entries a `from` and an `until` Objective and put text for each story stage inside the cards. The owner rejected it for two reasons. Text that changes in the part of the prompt before the history ends the provider cache. And the story itself carries what changed, while the Character memory carries it on after a history cut.

What the engine already does (known, `chronicler-engine@20e92982`). A keyed entry loads in the story at the Message that brought it in (`docs/diataxis/explanation/prompt_system_design.md`, "Prompt order for the provider cache"). At a history cut, the engine works out again which loaded entries come back (`LorePlacer::post_cut_keys`). An entry comes back if the opening names it, a shown story memory entry names it, or an active repeating Trigger holds it. A writer's card change waits until its Message leaves the history, then joins the card (`CardChanges::shown_before`). A Game does not copy a card. It applies its own card changes over the author's card for each prompt.

1. **Text that comes later in the story never goes before the history.** The always-on cards and lore entries hold only what is true from the first Message. Everything later enters the story at a Message.
2. **Lore needs no engine change.** A reason to add an entry is a trigger point, not a time period. "This event has happened" is a Trigger that loads the entry. "We are in this part of the story" is a Trigger that names the Objective. It fires when that Objective becomes current, and if it repeats it holds its entries while the Objective is current. "We are past this point" relies on the story memory: after a cut an entry comes back only if the memory mentions it. The playtests show whether an entry that matters drops off.
3. **A secret in a direction is a known risk, not a rule.** A direction or a Trigger narration that points at a secret tends to make the narrator reveal it, and "do not reveal it" does not reliably stop this (Story Arc ADR-0006 in the research). An author who wants a secret kept leaves it out of the directions. An author who wants it to come out, or to show in hints, points at it. This goes into [the notes for writing a World](../assets/notes-for-writing-a-world.md).
4. **The Persona gets no story text added later.** Its text reaches Impersonate and Autoplay, and the model that plays the player must not learn the plot.
5. **The memory writer's card changes stay as they are.**
6. **Author notes are their own ticket.** A Trigger could add a sentence to a Character's card for this Game when it fires: a new feeling, a want, or a secret under the existing "Secrets (dramatic irony)" label. The owner agrees with the idea, and it is a large feature, so it is [ticket 18](18-grilling-a-card-change-from-a-trigger.md). [Ticket 15](15-build-write-the-pk-girl-objectives.md) does not wait for it.

**For The PK Girl (ticket 15).** Cut the late story text from the always-on cards and the Persona. Text that the narrator needs later moves into keyed entries that a Trigger loads. A Character fact that the story itself shows is dropped. A fact the story may not show is listed in the World note as a candidate for an author note.
