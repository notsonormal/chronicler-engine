# Map: Find and build Worlds worth playing

Labels: wayfinder:map
Status: open

## Destination

A written way to choose and build Worlds that are fun to play in Chronicler. It says what makes a World work, where a good source story comes from, how to pick one, and how to distil it into a World. At least one new World is built that way and played, as the check that the way works. (Owner confirmed, 2026-12-15.)

## Notes

- **Origin (owner, 2026-12-15).** Chronicler has two Worlds, Death Flag and Redmist Estate, and the owner finds neither very interesting to play. The work so far went into the engine, not into Worlds, Characters and stories. Redmist Estate comes from separate single-Character cards on chub.ai by one creator. They share a setting, but no one designed them as one World, so it has no central theme or story. The owner chose it because it is small and has Rooms. The owner is not a writer and does not yet know what makes a story good for this kind of game.
- **What the two Worlds hold (known, `data/worlds/` at `ef560ce4`).** Redmist Estate: 11 Rooms in one house, five Characters who all serve the Persona, no goal, no opponent and no clock. Death Flag: a stronger premise (a family of villains, a coup, doom foretold by two games), but 3 Rooms and one Scenario whose opening is about 5,800 characters of backstory.
- **Known stories over generated ones (owner, 2026-12-15).** The owner does not trust text that a model writes, and does not want to generate Worlds. Players will more likely want a story they know, or one that someone polished for a reason. Adapting existing fiction is what the community does already: most of it is fan fiction.
- **Distil, do not lift (owner, 2026-12-15).** In an LLM game the model writes most of the text, so the text of a source is of little use. A source gives the premise, the Characters, the Scenarios, the events that become Triggers and the high-level ideas. No puzzles.
- **Many Rooms is not the goal (owner, 2026-12-15).** A classic text adventure has hundreds of Rooms that the player walks through one by one. In LLM play the Persona moves much more freely, so corridors and single small rooms add little. How fine a World's Rooms should be is open.
- **Hierarchy of places (known, `src/domain/model/map.rs` at `ef560ce4`).** A map is an Overworld with Regions, and each Region has Rooms. The engine flattens the Regions (`MapDef::rooms`), so a Region has no behaviour. The owner started a deeper hierarchy of places once and gave it up.
- **Mapless Worlds (known).** Planned in two old documents but never built. [Rethink Messages and rooms](../../_closed/rust-rebuild-build/issues/25-messages-rooms-and-mapless-worlds.md) recorded that the owner did not follow them up. The Quantifier already adds Rooms when the Persona goes to a new place.
- **Large casts (owner, 2026-12-15).** A novel brings many Characters, and the engine does not handle many well today.
- **First candidate source: The PK Girl.** A text adventure by Robert Goodwin (ADRIFT 4, 2002, freely released; not an adult game, owner). Its web player is at `/workspace/pk-girl`. The decoded game text is evidence at `~/.local/share/chronicler-evidence/new-worlds/pk-girl-decoded.txt`. It is a candidate, not the subject of this map.
- **Links from the owner (2026-12-15).** `https://chub.ai/`, `https://rentry.co/LLMAdventurersGuide`, `https://chatbots.neocities.org/`, `https://rentry.org/Sukino-Guides#demystifying-the-context-or-common-botmaking-misconceptions`, `https://rentry.org/Sukino-Findings`, `https://rentry.org/lunarFrogs`.
- **Related map.** [Rooms and Scene Transitions](../rooms-and-transitions/map.md) designs Scene Transitions and Time Skips, which change how freely a Persona moves between places.
- **Evidence rules.** Mark each claim known, inferred or guessed. A known claim cites a path at a recorded commit, or a URL with the date it was read.
- **Skills.** `/research` for research tickets; `/grilling` and `/domain-modeling` for decisions.

## Decisions so far

<!-- the index — one line per closed ticket: enough to judge relevance, then zoom the link for the detail the ticket holds -->

- [Research: what makes a story or World work for LLM play](issues/01-research-what-makes-a-world-work.md) — the guides agree on a live situation, a pressure, secrets, a small cast with wants of their own, and short positive text; places are keyword facts, not maps, so Room size is Chronicler's own question; a draft checklist of 13 criteria; both current Worlds fail on pressure and Triggers.

## Not yet specified

- **Where sources come from and how to pick one.** It waits for the checklist and the owner's taste in stories. Novels, text adventures, visual novels, games, sets of cards. What makes one source easier to adapt than another (a contained place and period, a small cast, an open situation rather than a fixed plot).
- **How to distil a source into a World.** A repeatable process, and a template for the World, its Scenarios, Characters and Triggers.
- **How fine Rooms should be.** How many Rooms a World needs, whether Regions should mean something (a mall, a house, a city), and whether a mapless World is needed after all.
- **How to tell that a World is fun.** Playing by hand, Autoplay, or both, and what to look for.
- **Better Scenarios for the two current Worlds.** For example, a Death Flag Scenario that starts in the action. A cheap test, because Scenarios need no engine change.

## Out of scope

- **Generating Worlds with a model.** The owner does not trust generated text (owner, 2026-12-15).
- **Copying the text of a source.** A source gives ideas, not text.
- **Puzzles and item-gated play** from classic text adventures.
- **An importer for text-adventure files.** The owner does not want a Room-by-Room import.
