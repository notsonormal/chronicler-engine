# Grilling: the shape of The PK Girl World

Type: grilling
Status: resolved
Blocked by: 06

## Question

What does The PK Girl World hold, and how does it use the source? Decide with the owner, from the facts in the dossier.

## Context

- Read [the map](../map.md), [the dossier](../assets/pk-girl-dossier.md) (ticket 06; its open questions are for this ticket) and the Answer in [Agree the checklist for a World that works](02-grilling-agree-the-world-checklist.md): there are no rules about what a good story is, so each question is the owner's choice, not a test. If [ticket 05](05-task-notes-for-writing-a-world.md) is resolved, use its note on how Chronicler uses each part of a World.
- The World uses the lorebook that [ticket 08](08-grilling-how-lore-characters-and-rooms-enter-the-prompt.md) designed (owner, 2026-12-16; its Answer). Name the areas (Regions), which Characters and lore entries are always on and which are keyed, and which Triggers load which entries, for example on arrival in an area. What else the engine cannot do goes to the map that owns it (map Notes, "Engine work").
- **Facts per area, Character and turning point:** [areas, cast and turning points](../assets/pk-girl-areas-cast-and-turning-points.md) (2026-12-16), from the dossier.
- **Decisions to reach** (the order may change with the owner's answers):
  - Whole story, or a part (one chapter or one area).
  - How closely play follows the source's plot.
  - Who the Persona is.
  - Which Characters the World holds.
  - Which places become Rooms, and whether the areas (mall, bridge area, house) mean anything.
  - Which Scenarios, and what each starts from.
  - How the eight relationship routes show up: in text, or with the relationship meters of [the optional game rules map](../../game-rules/map.md).
  - What Triggers carry.
  - How much of the source's own text the World uses.
  - Whether the game's portraits become Character images.

## Grilling notes

**Round 1 (owner, 2026-12-16, five questions).**
- **1. The whole story:** all seven chapters and the epilogue. Several Scenarios can start at later chapters.
- **2. A few turning points are Triggers.** They fire on a place and a meeting count, and play between them is free. The narrator knows the plot outline from a lore entry, as an author does. The order of the turning points is likely, not certain: no Trigger condition tests time, a deed of the Persona or another fired Trigger.
- **3. One World Persona:** the young man with the motorcycle, written from the source. Free Personas can still play. The World build proposes his name.
- **4. Cassie, Josie and Aileen become adults (18 or older), and their romance routes stay.** The recommendation was to keep their ages with no romance. Their new ages are a question of round 2.
- **5. No jokes about the game itself.** The film, the director, the IF Competition, ADRIFT and a sequel are left out.

**Round 2 (owner, 2026-12-16, five questions).**
- **6. The age gaps stay, and every Character is an adult.** Cassie 18, Laurie 21, Ethan 21, Monika 22, Josie 18, Aileen 18. Saffy (18), Bengte (22) and Katryn (25 to 30) keep their ages.
- **7. Twelve Characters: the twelve with a portrait.** The eight women, Ethan, Octal, Dustin and Jerrick. Chadwick and the umbrella seller become lore entries: they have no portrait, and an entry with less text does the same job as a thin card (owner). The other minor people are lore too.
- **8. Ten Regions and about 38 Rooms,** one Room for each place where a scene happens. Corridors and empty shops are dropped, and the cellar joins the grey building. The list is in round 2's question; the World build may adjust it.
- **9. The relationship routes are text now.** Each woman's card says what she values and what wins or loses her, from the author's in-game hints. No score and no ending. The PK Girl is recorded as a test case for the relationship meters and endings of [the optional game rules map](../../game-rules/map.md).
- **10. The 12 portraits become Character images.** The terms for reusing them are not known; check them before the World is published.

**Round 3 (owner, 2026-12-16, five questions).**
- **11. Laurie, Cassie and Monika are always on.** The other nine Characters are keyed.
- **12. Six lore entries; minor people go in Room descriptions.** The plot outline and R.O.S.A. are always on. PK powers, the R.O.S.A. complex, Chadwick and the umbrella seller are keyed. A Trigger loads the complex and Chadwick when the Persona reaches the valley road, and the umbrella seller in the plaza district.
- **13. Three Scenarios:** the game start at the mall (chapter 1), the morning of day 2 at Monika's (chapter 3), and Laurie gone with Ethan hurt (chapter 6).
- **14. Twelve Triggers:** the ten main-plot turning points of round 3's question, plus two of Saffy's scenes, because a Trigger may fire or not anyway (owner). Her introduction, tied up in the side room of the grey building, or a variation of it. Saffy and the drunks on the bridge street. The other route scenes are left to the narrator and the cards.
  The ten main-plot turning points (from the round 3 question, owner chose Option A, 2026-12-16):
  1. The kidnapping in the ice cream parlor.
  2. The alarm and the shots in the grey building.
  3. The kidnappers go for Cassie in the cellar.
  4. Katryn's card in the plaza.
  5. The knock at the door during dinner (at Monika's, day 2 evening).
  6. Octal's trap in the warehouse.
  7. Laurie gone and Ethan hurt (the empty chair in Ethan's den).
  8. Katryn on the monitor at the entrance of the complex.
  9. Laurie behind the forcefield in the detainment room.
  10. Octal on the roof of the silo.
- **15. As much source text as fits.** Keep the source's Room descriptions. Conversation lines can go into Trigger directions. Each card's voice examples come from the source's dialogue. The owner thought that `example_dialogue` does not reach the model; it does (known, `src/application/prompting/builders/sections.rs` at `ae65cd92`: the card block shows it under "Example dialogue (an example of her voice, not an event of the story)").

## Output

The decisions, written under `## Answer`, detailed enough to write the World files from.

## Answer

Owner, 2026-12-16, three rounds of five questions; the owner confirmed the whole shape. The numbers are the questions of the Grilling notes, which hold the detail. [Write The PK Girl World](11-build-write-the-pk-girl-world.md) builds it.

| Part | Decision |
|---|---|
| Story (1) | All seven chapters and the epilogue |
| Plot (2) | Play is free between the Triggers. The narrator knows the plot outline from an always-on lore entry. The order of the turning points is likely, not certain |
| Persona (3) | One World Persona: the young man with the motorcycle. The build proposes three names, and the owner picks one |
| Ages (6) | All adults. Cassie 18, Laurie 21, Ethan 21, Monika 22, Josie 18, Aileen 18; Saffy 18, Bengte 22, Katryn 25 to 30 |
| Romance (4) | The eight routes stay, Cassie's, Josie's and Aileen's included |
| Characters (7, 11) | The 12 with a portrait: Laurie, Cassie and Monika always on; Saffy, Aileen, Katryn, Bengte, Josie, Ethan, Octal, Dustin and Jerrick keyed |
| Lore entries (7, 12) | The plot outline and R.O.S.A. always on; PK powers, the R.O.S.A. complex, Chadwick and the umbrella seller keyed. Minor people go in Room descriptions |
| Places (8) | 10 Regions and about 38 Rooms, one for each place where a scene happens |
| Scenarios (13) | The mall (chapter 1), the morning of day 2 at Monika's (chapter 3), Laurie gone with Ethan hurt (chapter 6) |
| Triggers (14) | The 10 main-plot turning points, Saffy's introduction (or a variation) and Saffy with the drunks. Triggers load the complex and Chadwick on the valley road, and the umbrella seller in the plaza district |
| Relationships (9) | Text in each woman's card, from the author's hints. No score, no ending. A test case for [the optional game rules map](../../game-rules/map.md) |
| Source text (15) | As much as fits: the Room descriptions, voice examples from the dialogue, conversation lines in Trigger directions, cutscene text in Scenario openings |
| Left out (5) | The jokes about the game itself |
| Images (10) | The 12 portraits. Check the terms for reuse before the World is published |

