# Map: Find and build Worlds worth playing

Labels: wayfinder:map
Status: open

## Destination

A written way to choose and build Worlds that are fun to play in Chronicler. It says what makes a World work, where a good source story comes from, how to pick one, and how to distil it into a World. At least one new World is built that way and played, as the check that the way works. (Owner confirmed, 2026-12-15.)

## Notes

- **Origin (owner, 2026-12-15).** Chronicler has two Worlds, Death Flag and Redmist Estate, and the owner finds neither very interesting to play. The work so far went into the engine, not into Worlds, Characters and stories. Redmist Estate comes from separate single-Character cards on chub.ai by one creator. They share a setting, but no one designed them as one World, so it has no central theme or story. The owner chose it because it is small and has Rooms. The owner is not a writer and does not yet know what makes a story good for this kind of game.
- **What the two Worlds hold (known, `data/worlds/` at `ef560ce4`).** Redmist Estate: 11 Rooms in one house, five Characters who all serve the Persona, no goal, no opponent and no clock. Death Flag: a stronger premise (a family of villains, a coup, doom foretold by two games), but 3 Rooms and one Scenario whose opening is about 5,800 characters of backstory.
- **Known stories over generated ones (owner, 2026-12-15).** The owner does not trust text that a model writes, and does not want to generate Worlds. Players will more likely want a story they know, or one that someone polished for a reason. Adapting existing fiction is what the community does already: most of it is fan fiction.
- **Distil because of size, not as a rule (owner, 2026-12-15, corrected).** A source has thousands of words, and a World holds only Character definitions, Room definitions, story definitions and Scenarios. So most of a source gets distilled into its premise, Characters, Scenarios, the events that become Triggers and its high-level ideas. Taking some of its text is allowed. The first version of this note made "do not lift" a rule; the owner meant a general principle. No puzzles.
- **Many Rooms is not the goal (owner, 2026-12-15).** A classic text adventure has hundreds of Rooms that the player walks through one by one. In LLM play the Persona moves much more freely, so corridors and single small rooms add little. How fine a World's Rooms should be is open.
- **Hierarchy of places (known, `src/domain/model/map.rs` at `ef560ce4`).** A map is an Overworld with Regions, and each Region has Rooms. The engine flattens the Regions (`MapDef::rooms`), so a Region has no behaviour. The owner started a deeper hierarchy of places once and gave it up.
- **Mapless Worlds (known).** Planned in two old documents but never built. [Rethink Messages and rooms](../../_closed/rust-rebuild-build/issues/25-messages-rooms-and-mapless-worlds.md) recorded that the owner did not follow them up. The Quantifier already adds Rooms when the Persona goes to a new place.
- **Cast size (owner, 2026-12-15).** Five Characters in one scene is messy, one is too few, and two or three is normal for a story. It depends on the story, and trials must show what works in Chronicler: it is a story engine, not a chat engine like SillyTavern. A World can still have a large cast if a Character joins the scene only when they come up, as lorebook entries do in SillyTavern.
- **How Characters reach the prompt (known, `src/application/prompting/assembler.rs` at `d2c71358`).** Every Character of the World gets its name and a summary line (`<KnownCharacters>`). Only the Characters present get their full sheet (`<CharactersPresent>`). So the full text of a Character already enters only with the scene.
- **Several Scenarios per World (owner, 2026-12-15).** Popular cards often have many starting scenarios: a first meeting, a later point in a relationship, a good or a bad standing with a Character, the introduction of Characters A and B in one and of C and D in another. The weak point of cards is that the whole past of each scenario lives in its opening text. In Chronicler, each Scenario could set up its own state: different Triggers, and different effects on the Characters.
- **What a Scenario holds today (known, `data/schemas/world.schema.json` at `d2c71358`).** An id, a name, a description, a starting Room, the opening text and the Characters present at the start. Nothing else: no encounters, no fired Triggers, no Triggers of its own, no change to a Character.
- **Objectives (owner, 2026-12-15).** Goals for the story and for each Character push the story along without saying it outright. SillyTavern has an extension for this. Known: SillyTavern's Objective extension splits one objective into tasks, and checks at set intervals whether each task is done (`https://docs.sillytavern.app/extensions/objective/`, read 2026-12-15).
- **The owner's taste (owner, 2026-12-15).** Games: Disco Elysium (but not its puzzles), CONSORTIUM (a murder mystery aboard one airship with a cast of over 20, `https://store.steampowered.com/app/264240/`), Divinity: Original Sin, Baldur's Gate, Dragon Age and other BioWare games. Interactive fiction: Heroes of Myth (a fake hero whose false prophecy starts to come true, `https://store.steampowered.com/app/1110030/Heroes_of_Myth/`). Fiction: A Game of Thrones and The Wheel of Time. The owner's Goodreads export (361 books, not complete) is evidence at `~/.local/share/chronicler-evidence/new-worlds/goodreads_library_export.csv`. Most read: Terry Pratchett (48 books), then epic fantasy (Modesitt, Card, Eddings, Feist, Jordan). Rated 5 stars: Sanderson, Rothfuss, Jordan, Eddings, Gemmell, Feist, Dune, Shōgun and Discworld's Moist von Lipwig books, among others.
- **First candidate source: The PK Girl.** A text adventure by Robert Goodwin (ADRIFT 4, 2002, freely released; not an adult game, owner). Its web player is at `/workspace/pk-girl`. The decoded game text is evidence at `~/.local/share/chronicler-evidence/new-worlds/pk-girl-decoded.txt`. It is a candidate, not the subject of this map.
- **Links from the owner (2026-12-15).** `https://chub.ai/`, `https://rentry.co/LLMAdventurersGuide`, `https://chatbots.neocities.org/`, `https://rentry.org/Sukino-Guides#demystifying-the-context-or-common-botmaking-misconceptions`, `https://rentry.org/Sukino-Findings`, `https://rentry.org/lunarFrogs`.
- **World first (owner, 2026-12-16).** Characters and Personas are organised by World. A World ships its own Characters and its own World Personas, and a free Persona can play in any World. [Characters and Personas in the dashboard](../character-and-persona-editor/map.md) holds the decisions (Notes, "World first") and builds them in [Build World Personas](../character-and-persona-editor/issues/13-build-world-personas.md). A World built on this map seeds its Personas under `data/personas/<world>/` once that build lands.
- **Related map.** [Rooms and Scene Transitions](../rooms-and-transitions/map.md) designs Scene Transitions and Time Skips, which change how freely a Persona moves between places.
- **Evidence rules.** Mark each claim known, inferred or guessed. A known claim cites a path at a recorded commit, or a URL with the date it was read.
- **Skills.** `/research` for research tickets; `/grilling` and `/domain-modeling` for decisions.

## Decisions so far

<!-- the index — one line per closed ticket: enough to judge relevance, then zoom the link for the detail the ticket holds -->

- [Research: what makes a story or World work for LLM play](issues/01-research-what-makes-a-world-work.md) — the guides agree on a live situation, a pressure, secrets, a small cast with wants of their own, and short positive text; places are keyword facts, not maps, so Room size is Chronicler's own question; a draft checklist of 13 criteria; both current Worlds fail on pressure and Triggers.
- [Research: several starting scenarios and objectives in the family](issues/03-research-scenarios-and-objectives-in-the-family.md) — cards share one definition across greetings and carry each situation in the greeting text, with fragile variables; most objective tools keep one model-judged list for the whole chat, but Marinara and Smart-Memory also keep goals per Character; rule-based completion is rare and matches how Triggers fire; Chronicler's Swipe state holds fired Triggers, but a Scenario cannot set it.

## Not yet specified

- **Where sources come from and how to pick one.** Ticket 04 makes a long list from the owner's taste. Still open: how to pick from it. Novels, text adventures, visual novels, games, sets of cards. What makes one source easier to adapt than another (a contained place and period, a small cast, an open situation rather than a fixed plot).
- **How to distil a source into a World.** A repeatable process, and a template for the World, its Scenarios, Characters and Triggers.
- **A World's set of Scenarios.** Progression, routes and standings with Characters across Scenarios, and what state a Scenario sets up beyond its opening text: Characters already met, Triggers already fired or its own Triggers, changes to Characters. Ticket 03 records how the family does it.
- **Objectives.** Goals for the story and the Characters, where they live (World, Scenario, Character) and how they push the story. Ticket 03 records how the family does it.
- **How many Characters one scene can hold in Chronicler.** Trials, not guides, decide it.
- **How fine Rooms should be.** How many Rooms a World needs, whether Regions should mean something (a mall, a house, a city), and whether a mapless World is needed after all.
- **How to tell that a World is fun.** Playing by hand, Autoplay, or both, and what to look for.
- **Better Scenarios for the two current Worlds.** For example, a Death Flag Scenario that starts in the action. A cheap test, because Scenarios need no engine change.

## Out of scope

- **Generating Worlds with a model.** The owner does not trust generated text (owner, 2026-12-15).
- **Puzzles and item-gated play** from classic text adventures.
- **An importer for text-adventure files.** The owner does not want a Room-by-Room import.
