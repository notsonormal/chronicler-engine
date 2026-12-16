# Build the card structure and the view of each call

Type: task (AFK)
Status: claimed
Blocked by: —

## Question

Build the minimal card form of [Decide the structure of a Character card and who knows each part](../../../_closed/long-term-memory-and-state/issues/10-card-structure.md) with the view of each call and the secrets wording of [Decide how a Character or a lore entry enters the prompt](../../../_closed/long-term-memory-and-state/issues/12-prompt-entry-modes.md), every Character always on.

## Context

- **Moved (owner, 2026-12-06).** This ticket was ticket 26 of [Long-term memory and state](../../../_closed/long-term-memory-and-state/map.md), which is closed. It was blocked by [Decide how a Character or a lore entry enters the prompt](../../../_closed/long-term-memory-and-state/issues/12-prompt-entry-modes.md) and [Write the story memory after the response, while the player reads](../../../_closed/long-term-memory-and-state/issues/21-write-the-story-memory-after-the-response.md). Both are resolved, so the ticket has no blocker. The owner's hold under Comments still applies.
- **The card** ([Decide the structure of a Character card and who knows each part](../../../_closed/long-term-memory-and-state/issues/10-card-structure.md), Answer). The Character card and the Persona card keep `description`, `personality`, `scenario` and `example_dialogue`. One new field, `secrets`. `summary` is removed. The build moves Gabriella's four passages and half of one sentence of Jezebel's from `scenario` to `secrets`, drops Carla's line "Carla will never speak for {{user}} under any circumstances.", and writes no new prose.
- **The card block** ([Decide how a Character or a lore entry enters the prompt](../../../_closed/long-term-memory-and-state/issues/12-prompt-entry-modes.md), Answer). Every always-on card whole in one block before the history, in place of `<KnownCharacters>`. `example_dialogue` sits under a header that says it is an example of her voice, not an event of the story. Her secrets sit under `Secrets (dramatic irony):`. No rule text heads the block. One line ends the request, after the history and the output format: "Each Character speaks only from what she has seen or been told in the story. Secrets work as dramatic irony: they shape how their owner acts, as subtext, until the story reveals them." After the history, `<CharactersPresent>` gives only the names.
- **Which call sees what** ([Decide how a Character or a lore entry enters the prompt](../../../_closed/long-term-memory-and-state/issues/12-prompt-entry-modes.md), Answer). The Narration, the event Narration and the memory and card writers see the card block. The Impersonate and Options calls see Julian's own card, the World rules, the story and the names of those present. The Quantifier keeps the `description` of each Character.
- **The measured layouts.** The probe arms `irony` (Narration) and `own_card` (Impersonate) of [the card probe](../../../_closed/long-term-memory-and-state/assets/card-probe.md) are the layouts to build. `python3 work/_closed/long-term-memory-and-state/assets/card_probe.py show <scene> irony` prints one request. A build compares its prompts with those requests, as the Notes of [Long-term memory and state](../../../_closed/long-term-memory-and-state/map.md) ask for a build that replays a measured design.
- **The relationship text.** The card block shows the author's `static` sentence. Today `Relationship::display_text` shows the two-word `dynamic` label when it is set, and every Redmist line sets it. The build settles what becomes of `dynamic`, beside the card changes of [Decide what a card change of one Game holds and who writes it](../../../_closed/long-term-memory-and-state/issues/07-card-change.md).
- **The order.** It starts after [Write the story memory after the response, while the player reads](../../../_closed/long-term-memory-and-state/issues/21-write-the-story-memory-after-the-response.md) is merged, because both change the prompt assembly. A change of the prompt seams needs their seam cases, and a change of `job.rs` or `gate.rs` runs `/verify-gate`.
- **The check.** A 100-Cycle trial of `redmist_julian` against a reference on the same base, judged for the entry faults and the who-knows-what faults of the baseline. The trial uses the OpenCode Go key, so it needs the owner's yes.
- **The editor of Characters and Personas.** [Characters and Personas in the dashboard](../map.md) builds its editor on today's card fields. If the editor exists when this ticket runs, this ticket adds `secrets` and removes `summary` in the editor too.
- **Work that touches the same code (2026-12-16, known from the files at `9ec0520b`).** [Build the stored shape and the Trigger ids](03-task-build-the-stored-shape-and-trigger-ids.md) (ticket 03, claimed) changes where the prompt takes the card text of the Characters present, moves `triggers` out of the stored Character row (`src/adapters/driven/storage/models/character.rs`, which also holds `summary`) and out of `gabriella.json`, and adds a step to `MIGRATION_STEPS`. [Build World Personas](13-build-world-personas.md) (ticket 13, claimed) changes the stored Persona, which holds `summary` (`src/adapters/driven/storage/personas.rs`). This ticket changes all of these too. The order agreed on 2026-12-16 is ticket 03 first, then this ticket. A run that starts before ticket 03 is merged works in its own worktree and rebases on it.
- **The lorebook design does not change this ticket** ([the new-worlds map, ticket 08](../../new-worlds/issues/08-grilling-how-lore-characters-and-rooms-enter-the-prompt.md), open on 2026-12-16). Every Character stays always on here. Keyed Characters, lore entries and where a loaded entry goes are the later lorebook build.
- **Docs.** The prompt system docs, the data schema of the cards and `CONTEXT.md` (the term "secrets" when its code lands).

## Output

The change, with its seam cases and data check, and the trial's reading pack. The answer says what changed in the faults of the trial against the reference.

## Comments

**Held (owner, 2026-12-05).** The owner is holding this ticket for later. It stays open; do not work on it until the owner lifts the hold.

**Hold lifted (owner, 2026-12-16).** In [the new-worlds map, ticket 08](../../new-worlds/issues/08-grilling-how-lore-characters-and-rooms-enter-the-prompt.md), round 2, proposal 16: build the card block before the lorebook. Later the same day, the owner added `OPENCODE_GO_API_KEY` on `wsl` and approved work on this ticket (and its check trial) and ticket 09.
