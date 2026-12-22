# Grilling: keep a loaded entry for the rest of the Game

Type: grilling
Status: open
Blocked by:

## Question

Should a World's author be able to mark a keyed entry to stay for the rest of the Game? Once it has loaded, it would stay in the prompt through every history cut. If so, where does the mark live, which entries can have it, and where does a kept entry go in the prompt?

## Context

- **Origin (owner, 2026-12-19, after the trials of [ticket 15](15-build-write-the-pk-girl-objectives.md)).** The owner asked whether lore that a Trigger loads should always come back into the context after a history cut. The coordinator agreed for facts that stay true once the story has shown them, such as who Katryn is. He disagreed for material that goes stale, such as the cellar after the rescue. So the author would choose for each entry. The owner accepted that this needs its own ticket.
- **What happens today (known, `new-worlds/integration@4fc051b5`).**
  - A keyed entry (a lore entry or a keyed Character) goes into the story at the Message where it loads, by a key word or a Trigger. It does not go before the history, so it does not break the provider cache.
  - The Swipe state records each loaded entry with its Message (`loaded_entries`). Nothing removes a key from it.
  - After a history cut, an entry that loaded before the cut comes back only if the opening names it, a shown story memory entry matches it, or a repeating Trigger holds it (`LorePlacer::post_cut_keys`, `src/application/prompting/builders/lore_placement.rs`). It comes back right after `<StoryMemory>`.
  - A repeating Trigger that names an Objective holds its entries only while that Objective is current ([ticket 16](16-grilling-what-changes-when-the-story-moves-on.md), decision B). The code is `held_by_repeating_triggers` in `src/domain/model/utils/game_rules.rs`.
  - [Prompt order for the provider cache](../../../../docs/diataxis/explanation/prompt_system_design.md) explains why later text never goes before the history.
- **The cache (inferred).** `<StoryMemory>` changes at each history cut. So an entry kept right after it changes nothing that the provider has cached before it.
- **What the trials show (known, [the trial report](../assets/pk-girl-objectives-trial-report.md), "History cuts").** Each blind run had one history cut near its end. Two runs loaded no keyed entry in 50 Cycles. So no trial has shown an entry lost at a cut yet. A long Game will.
- **[Ticket 19](19-build-the-pk-girl-material-and-trial-again.md)** added material entries that repeating Triggers held while their Objective was current. Since tickets 32 and 36, that text is on the Objective's `material` list. After a history cut the engine shows it again only while the Objective is current (known, `src/application/prompting/builders/objective_stream.rs` at `7480a1aa`). So this ticket is about the other keyed entries, and about whether material should stay after its Objective has ended.
- **Questions to settle.**
  - Is the choice made on the entry, or on the Trigger's load?
  - Can keyed Characters have it, or only lore entries?
  - Does it apply to an entry that a key word loaded, or only to one that a Trigger loaded?
  - Does a Scenario that starts later keep the entries of its fired Triggers? Today a Scenario's `fired_triggers` load nothing.
  - How do kept entries grow over a long Game, and is there a limit?
  - What do `scripts/validate_data.py` and the dashboard show?
- Use `/lplan`. Words are from `CONTEXT.md`.

## Output

The decision under `## Answer`, and the build ticket it asks for, if any.
