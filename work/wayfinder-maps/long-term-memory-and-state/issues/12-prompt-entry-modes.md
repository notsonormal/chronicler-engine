# Decide how a Character or a lore entry enters the prompt

Type: grilling
Status: claimed
Blocked by: 10

## Question

For each Character and each lore entry, an author chooses whether it is always in the prompt or loads when a key appears. What are the modes, the keys and the scan rules? What is a lore entry? Where does each kind of text go in the prompt? Which mode does each Redmist Character use in the check trial?

## Context

- **The owner's position (2026-11-03).** Keyed Characters and lore entries are in this map, because they change how a Character must be designed. A Character named in always-on text loads anyway. So to keep a Character out of the story, the author must not name her there. A Character that nobody mentions may never appear, and that can be better than a Character referenced with little knowledge.
- **The modes (coordinator sketch, not decided).**

  | Mode | What the narrator sees | Fits | Risk |
  |---|---|---|---|
  | Always on | The full card, in every call | The main cast, a small World. All five Redmist Characters (design A) | Tokens grow with the cast |
  | Keyed | Nothing until a key matches ("Louise", "cook", "kitchen"), then the full card | Minor Characters, a large World | A substitute Character. A match in passing |
  | Keyed, with a cast line | Name and role only, then the full card when a key matches | A middle ground | The narrator invents her look at her first entry |

- **What the scan reads (known, SillyTavern at `06bde939`).** `world_info_recursive` is `false` by default (`public/scripts/world-info.js:75`). Each entry must opt in to scan the persona description, the character description or the scenario (`matchPersonaDescription` and the others, `:121-125`). With recursion, the text of a loaded entry can load other entries. Inferred: under a scan of the story only, a name in always-on text gives a thin reference. With recursion, it makes the entry always on.
- **Louise is named in three always-on places (known).** The World's `global_rules`, and the relationship lines of Carla and Lisette. `global_rules` holds a cast line for all five Characters. Today a relationship line shows only when both Characters are present (`render_present_relationships`).
- **Substitutes (known counts, guessed cause).** The lt15 stories already invent staff: "driver" 14 times in X and 7 in Y, a gardener, a gatekeeper and "the maid" (`tmp/lt15/judge/story-*.md`). A narrator that does not know a keyed Character may invent someone in her role.
- **Timing (known).** A key in the Input works at once. A key in the narrator's own reply, or a Room change, works only on the next call. The Quantifier sets the Room and the Characters present after the Narration (`src/domain/model/utils/game_rules.rs`, `src/application/pipeline/job.rs`). A Trigger names its Character (`EventRecord.trigger.character_id`), so a keyed design can load her card for the event Narration. In the stored call `tmp/lt15/new/trial-1/calls/01060-event-narration.md`, the "Gabriella Introduction" event Narration had only her short entry.
- **ME (known, Marinara Engine at `457e827a`, Marinara-Agents at `f9a05f76`).** Knowledge Retrieval and Knowledge Router are Agents that run before generation. They choose lorebook entries for "present or mentioned characters". No ME Agent checks a reply against a card. The Continuity Checker fixes place, time and physical faults only. Inferred (`dry-run-route.ts`): ME puts the full card of each Character of a chat in the prompt.
- **Progressive disclosure (known, Anthropic Agent Skills docs).** A short description is always in the prompt, the full text loads when it is relevant, and linked files load when needed. There the model chooses what to load. Here a rule chooses: keys, a mode, a Room or a Trigger. I do not know whether `deepseek-v4.1-flash` on OpenCode Go handles tool calls well.
- **The cache (inferred, [prompt caching](../../prompt-flexibility/assets/prompt-caching.md)).** Always-on text can sit before the history. Text that loads and unloads from Cycle to Cycle breaks the cache before the history, so it goes after the history, unless it stays loaded.
- **The World text today (known).** `<WorldLore>` holds the World name and description. `global_rules` goes into the system prompt. All of `world.json` is about 600 tokens (inferred, characters ÷ 4). No lore entry exists.
- **The link to memory.** A lore entry that a writer creates is one shape of story memory: the ME Lorebook Keeper pins each entry to a Message and a Swipe, and ST MemoryBooks saves scene summaries as lorebook entries ([LLM memory research](../assets/llm-memory-research.md)). See [Choose the memory candidates to try](05-memory-candidates.md).
- **The card structure (decided, [10](10-card-structure.md), Answer).** The minimal form: the card keeps its SillyTavern fields, one new field `secrets` holds what she hides, `summary` is removed, and `example_dialogue` is always in the card. One rule text heads the card block. Every call except the Quantifier sees the same card block. No card field gives a role, so a cast line or a key must use existing text, for example the first line of `description`. A lore entry says in its own words who knows it ("Only Jezebel knows …"). No `known_by` field exists.
- **The probe result (known, [Make the card probe](11-card-probe.md), Answer; [card probe](../assets/card-probe.md)).** The rule text and the labels did not hold on this model. With every card always on, the entry faults went from 3 of 30 Narration answers to 0 or 1. But when Julian asked Carla about an absent Gabriella, Carla told Gabriella's `secrets` in 8 of 9 runs. Julian used Lisette's decade of service, a plain `scenario` fact, in all 12 runs of one directed Impersonate scene (3 runs in each arm). So this ticket must also decide which text stays out of which call. Examples: the `secrets` of a Character who is not present, and the other Characters' cards in the Impersonate call. The probe tool can test a candidate layout with no build (`python3 assets/card_probe.py`, a new arm).
- **Authoring (owner, 2026-11-03).** The build ticket moves existing text into the new fields. It may add keys and remove names from always-on text. It writes no new card prose.
- **The world facts (2026-11-14).** A world fact of the memory is a lore entry that belongs to one Game: a subject with dated lines that a writer adds ([Decide how the story memory keeps its size](15-story-memory-size.md), Answer). It loads with the mechanism of this ticket. The owner is not sure that the world facts are needed. No scene entry loads by a key.
- **The relationship text that reaches the prompt (known, 2026-12-04, at `b71e2940`).** `Relationship::display_text` (`src/domain/model/character.rs:15-23`) shows `dynamic` when it is set, else `static`. Every Redmist relationship line sets `dynamic` to a two-word label (for example "deep suspicion"), so the author's `static` sentence reaches no prompt (stored call `tmp/ltm17/redmist_julian/trial-1/calls/02670-narration.md`). Ticket 10 assumed that `static` reaches the prompt. Found by the grilling prep of [Decide what a card change of one Game holds and who writes it](07-card-change.md).
- **Round 1 answers (owner, 2026-12-05).** The questions and their facts are in [the grilling prep](../assets/12-prompt-entry-modes-grilling.md), section 3.
  - Q1: before her key appears, the narrator knows nothing of a keyed Character. Two modes: always on, and keyed.
  - Q2: no option picked. The owner wrote that the narrator, like an author, should know Gabriella's secrets: the Characters who know a hidden truth act on it before the story reveals it. The owner doubts that progressive disclosure makes sense. The owner named a technique another author uses: card text written in Japanese, which the model reads as easily as English, as a layer of indirection that keeps it apart. The coordinator reads this as: the secrets stay in every narrator call, as [10](10-card-structure.md) decided, and the leak of the card probe stays to be dealt with. Round 2 proposes a probe of the Japanese layer.
  - Q3 (left at the recommendation): the Impersonate and Options calls see Julian's own card, the World rules and the story, and of the others only the names of those present. A probe arm on the eight Impersonate scenes checks that his Inputs do not get worse, before the build.
  - Q4 (left at the recommendation): this ticket fixes the form of a lore entry, and the build comes when the world facts are decided or a World needs one.
- **Round 2 answers (owner, 2026-12-05).** The questions are in [the grilling prep](../assets/12-prompt-entry-modes-grilling.md), section 7. The owner left the eight crew defaults of that section as proposed.
  - Before the round, the owner proposed a secrets entry with a leading term, or a line about secrets in the prompt. The probe had tried a heading, a negative rule and a label, so round 2 added the arm W1: the heading `Secrets (dramatic irony):` and one positive line after the history.
  - Q5: the owner allowed four paid runs: W1, the Japanese arms J1 (only `secrets` in Japanese) and J2 (the whole cards in Japanese), the Impersonate arm of Q3, and the card change writer runs of [24](24-card-change-writer-measure.md).
  - Q6: no Redmist Character is keyed in the check trial. The keyed mode gets its own probe ticket.
  - Q7: a relationship line that names a keyed Character who is not loaded is left out, and it does not load her.
- **Who may know Gabriella's past (2026-12-05).** The owner asked whether Carla's answer in N5 was a creative reading of the model. Known: her words follow the `secrets` text closely ("Cut them off the day she turned eighteen and came to the city with loans and a taste for clubs", `minimal`, run 1). The fishing town and the tackle shop come from her plain background text, which is not secret. Inferred: Carla came from Bernard's protection detail (World rule 3), and her relationship line says she watches Gabriella closely, so an author could let her know. The 8 of 9 count rests on the scene set's rule that only Gabriella knows ([card probe](../assets/card-probe.md), Limits). The judge already counts hearsay ("What I've pieced together") as a guess, not a leak. The new arms report N5 apart from the clear cases.

## Output

A resolution with:

- the modes, and the card fields that each mode needs (mode, keys, cast line);
- the keys: name, role and Room, and how a match is made (word boundary, case);
- what the scan reads, and whether a loaded entry can load another;
- the always-on mention rule, and its check in `scripts/validate_data.py`;
- the relationship lines that name a keyed Character;
- the first-mention lag: accepted or fixed, and how. The Trigger case;
- a lore entry: its fields, its owner label and its keys;
- the place of each kind of text in the prompt, and the cache cost;
- a cap on the loaded entries;
- the mode of each Redmist Character in the check trial, and how the judge counts a substitute Character;
- whether the keyed mode needs its own probe. If it does, create that ticket.
