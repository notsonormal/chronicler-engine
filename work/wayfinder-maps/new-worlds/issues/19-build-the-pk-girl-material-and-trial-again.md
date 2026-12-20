# Build: give each part of The PK Girl its material, and trial it again

Type: build (AFK)
Status: resolved
Blocked by: 15 (resolved)

## Question

Give each part of The PK Girl's story the material that the narrator needs to play it as the source does. The material is the places, the people, what they know, and what makes each encounter hard. Add example dialogue from the source to the important Characters. Extend the always-on `rosa` entry with R.O.S.A.'s people in Rittersburg. Rewrite each "done when" sentence as a story point that any route can reach. Then run the five trial runs of ticket 15 again and review each story.

## Context

- **Why (known, [the trial report](../assets/pk-girl-objectives-trial-report.md)).** In every run of ticket 15, the narrator replaced The PK Girl's plot with its own villains and places from about the 20th Message. Two earlier runs with the full plot outline kept the World's cast and route much better. Inferred cause: each part of the story has a goal (the Objective's direction) but no material. For example, the direction of Objective 3 says only that there is a grey office building with one window that is not guarded. No entry describes the bar regulars, the guards, the security check, the cellar or the three kidnappers. Also, almost nothing resisted the player, and the "done when" sentences of Objectives 3 and 5 named one route.
- **The owner's decisions (2026-12-19).** The report's section "Decisions" lists them. In short:
  - Conflict goes into the World data as concrete facts: what makes an opponent hard to deal with, and how the encounter goes in the source. A general line such as "Characters resist" is too vague to help.
  - Example dialogue goes on the important Characters. The engine already sends it.
  - Octal's card stays keyed.
  - A long talk is not a fault in itself, because the player decides how long it lasts. A talk that reveals nothing is the fault. The source's answer is an event that interrupts it.
- **Ticket 16 still holds.** Always-on cards and lore hold only what is true from the first Message. Later text enters the story at a Message, through a Trigger or a key word. A direction that points at a secret tends to make the narrator reveal it.
- **The paid runs are approved** (owner, 2026-12-19): the same five runs as ticket 15, about $0.50 in total.
- **Where the work goes.** A slice worktree from `new-worlds/integration`, as for ticket 15. Merging to `main` waits for the owner's approval of the whole integration branch.
- Words are from `CONTEXT.md`.

## What already exists (known, `new-worlds/integration@4fc051b5`)

- **The World.** `data/worlds/the_pk_girl/`: `world.json` (3 Scenarios), `map.json` (10 Regions, 39 Rooms), `triggers.json` (18 Triggers), `lorebook.json` (10 lore entries and the Character modes) and `objectives.json` (18 Objectives). `data/characters/the_pk_girl/` holds 12 cards. Laurie, Cassie and Monika are always on, and the other 9 are keyed. [The World note](../assets/pk-girl-world-note.md) says what each part holds, where each moved fact went, and the weak points of each Trigger.
- **The source.** [The dossier](../assets/pk-girl-dossier.md) tells the story by chapter (section 1), the cast (section 2) and the places (section 4), with line numbers into the decoded game text. The decoded text and its extracts (`chapters.md`, `characters.md`, `conversations.md`, `events.md`, `rooms.md`) are on the `wsl` machine in `~/.local/share/chronicler-evidence/new-worlds/` (`pk-girl-decoded.txt`, `pk-girl-extracts/`). [The Objectives sketch](../assets/pk-girl-objectives-sketch.md), section 7, maps the 27 source steps A1 to A27.
- **A Trigger that holds lore for one part of the story.** A Trigger may name only an Objective and what it loads, with no Character, Room or narration. `laurie_at_ethans_den`, `monika_cooks` and `umbrella_seller_answers` do this, with `repeat: false`. A Trigger that names an Objective matches only while that Objective is current (`matches_objective`, `src/domain/model/utils/game_rules.rs`). Ticket 16, decision B: if the Trigger repeats, it holds its entries while its Objective is current (`held_by_repeating_triggers`). The entry goes into the story at the Message where it loads, not before the history, so it does not break the provider cache. After a history cut, a held entry comes back right after `<StoryMemory>` (`LorePlacer::post_cut_keys`).
- **A keyed lore entry with key words** also loads when a key word is a whole word in the Input, a Guide, the recent Messages, the opening or the story memory. An entry with no key words loads only by a Trigger (`monikas_guests`).
- **Example dialogue.** Every card has an `example_dialogue` string, one line for each example. The narrator sees it under "Example dialogue (an example of her voice, not an event of the story)" (`render_character_card` in `src/application/prompting/builders/sections.rs`). Laurie's card holds two lines (147 characters), Monika's three (304), Cassie's 606 characters.
- **`rosa` today** (always on, 413 characters): what R.O.S.A. stands for, its harmless face, that it kidnaps people with signs of ability and holds them at a hidden base, that all kidnappings in Rittersburg are linked to it, that its officers all have a power, and that people do not speak of it.
- **`cassie_taken`** names the Region `majesty_mall`, the Objective `an_evening_at_the_mall` and `after: 6`. Its narration has a version for the parlor, the rest of the mall and the front. In the Autoplay run the player had left the mall with the three women, so it never fired.
- **The checks.** `python build.py validate-data` (it runs `scripts/validate_data.py`), `python build.py test-pattern "seed" --test-target lib`, and `python build.py py-tests scripts.tests.test_trial`.
- **The runs.** `scripts/trial_setups/pk_girl_objectives.json`, `scripts/blind_playtest.py` and `scripts/trial.py`, as in `docs/diataxis/reference/trials.md`. Ticket 15 ran them with `tmp/run-trials.sh` in the integration worktree: blind runs two at a time on ports 3003 and 3004, each with its own fresh database, then the Autoplay run.

## Decisions

1. **Material for each part of the story.** For each Objective where the source has places, people or events that the World lacks, write keyed lore entries from the source. A repeating Trigger loads them: it names only the Objective and `loads.lore`, with `repeat: true` and no narration. Name it `<objective_key>_material`. Make the three existing lore-only Triggers repeat too, if their entry is material for that part.
2. **What an entry holds.** Facts that the narrator needs to play this part as the source does:
   - the places and how they connect (Room names from `map.json`)
   - the people present, with their names, look and manner
   - what each of them knows and does not know
   - what makes each encounter hard, and how it goes in the source
   
   Take the source's text where it fits, as ticket 07 asks. Each entry holds only what is true at its part of the story and names no later event. Write no key words, unless a key word cannot appear before this part of the story.
3. **Conflict as facts, not as rules for the narrator.** Write what the opponents can do, what they want, and what happens when the player fails. Do not write general lines such as "plans can fail". Examples from the source:
   - The kidnappers carry a syringe and go for Cassie.
   - The officer at the security check raises the alarm and shots follow.
   - Laurie breaks down when the alarm rings.
   - The two drunks beat the player if he punches them.
4. **Example dialogue from the source.** Write 4 to 8 lines for Laurie, Cassie, Monika, Saffy, Katryn, Ethan, Dustin and Octal. Keep the good lines that exist.
   - A line shows the voice: word choice, rhythm and what she cares about. Laurie speaks formally, with no contractions. Monika's lines must sound unlike Laurie's.
   - A line on an always-on card names no event after the first Message.
   - A line on a keyed card names no event after the earliest point where the card can load, by a key word or a Trigger.
   - Jerrick and Josie wait for [ticket 13](13-grilling-jerrick-and-josie.md).
5. **`rosa` gains R.O.S.A.'s people in Rittersburg,** as the source has them at the first Message. The narrator needs this to play chapters 1 and 2 without inventing the organisation's people:
   - who carries out the kidnappings, and how
   - how a captive is moved
   - where captives are held in the city before the base
   
   It names no Character who is keyed, gives no base location, and names nothing that the source reveals later. It stays under 1,200 characters.
6. **Octal stays keyed.** His card loads when he is named. In the source, a cutscene first names him at the warehouse (Objective 12). Dustin and Saffy can name him earlier when the player asks them (known, [the dossier](../assets/pk-girl-dossier.md), section 2). List in the World note each text that can load before Objective 12 and names him.
7. **"Done when" as story points.** Check all 14 sentences:
   - A sentence names an outcome, never a Room or one route.
   - Any route that reaches this point of the story makes it true.
   - If the story can pass the point by another way, the sentence adds "or" and the later outcome. For example, Objective 3 becomes "{{user}} and Laurie have got into the grey building, or Cassie is already free". Objective 5 becomes "Cassie is free".
8. **The kidnapping fires anywhere.** `cassie_taken` loses its Region and keeps its Objective and `after: 6`. Its narration gains a version for a place outside the mall: the men and the helicopter come to where Cassie is, and Laurie finds {{user}} and begs him to follow. It keeps "Do not move {{user}}". It has no meeting condition. The owner accepted "once the player has met Laurie", but the trial report, finding 7, shows that the Quantifier marked Laurie as met only at the kidnapping or later in three of the four blind runs. The owner confirmed this on 2026-12-19: no meeting condition.
9. **`compare.md` names each run.** `compare_packs` in `scripts/trial.py` names each pack by `path.name`, so every blind pack shows as `trial-1`, in the table head and in the story section. It names a pack by its path under the folder that all the packs share (for example `achiever/trial-1`).
10. **The story review is written down.** `docs/diataxis/reference/trials.md` gains a section "Story review": why it exists (the judges score one answer at a time, and the players' notes say "fun" to everything), the rubric of the trial report, and that a `reviewer` sub-agent reads one pack and writes `story-review.md` next to it.

## Wiring

- The new entries go in `lorebook.json` and the new Triggers in `triggers.json`, in story order. A material Trigger matches on the same Message as an event Trigger of its Objective, and it has no narration, so it never takes the event's place.
- `scripts/validate_data.py` already checks that a loaded entry exists, that a Trigger's Objective exists and the key rules. Add no new check unless one of the rules above can break unseen.

## Tests (`tests/STRATEGY.md`)

- `scripts/tests/test_trial.py`: a test that `compare` gives two packs in `achiever/trial-1` and `explorer/trial-1` two different names, in the table head and in the story section.
- The data checks of "What already exists".

## Failure modes

| Path | What happens when it fails | Handled by the plan? |
|---|---|---|
| A material entry names a later event | The narrator reveals it early. | Yes. Rule 2, and the World note lists each entry with the point at which it loads. |
| A material entry has a key word that appears earlier | The entry loads in the wrong part of the story. | Yes. Rule 2: no key words. |
| The entries are long | Each Narration's prompt grows, and the narrator may follow the entry like a script. | Partly. Each entry stays under 2,000 characters. The rerun shows whether the narrator follows it. |
| A repeating Trigger holds an entry after its part is done | It cannot: the Trigger stops matching when its Objective is no longer current. The entry stays in the history until a history cut. | Yes. |
| A rewritten "done when" is too loose | The Quantifier says "done" too early, and an Objective is skipped. | Partly. The rerun records it. A Retry undoes a wrong "yes". |
| The kidnapping fires where the source never has it | The narration must work in any place. | Yes. Rule 8 adds a version for outside the mall. |
| `rosa` names a keyed Character | That card loads at the first Message by its key word. | Yes. Rule 5. |
| A run stops on an empty narrator answer | The run ends early, as the first Killer run did in ticket 15. | Yes. Move the run aside and run that style once more. The report counts it. |
| A Scenario starts after the parts whose material it needs | Its `fired_triggers` load nothing, so it lacks that material. | Yes. As in ticket 15, a fact that a later Scenario needs goes in its opening text, or in the material of its starting Objective. |
| A seeded probe database holds the old World | The run plays the old World. | Yes. Each run uses a fresh database. |

## Order of work

1. Work in a slice worktree from `new-worlds/integration`. Read the trial report, the World note and the dossier first.
2. Write the material entries and their Triggers, starting with Objectives 2 to 7. The rerun reaches those parts. Then do the later Objectives.
3. Write `rosa`, the example dialogue and the "done when" sentences. Change `cassie_taken`.
4. Change `trial.py compare` and its test. Add the section "Story review" to `trials.md`.
5. Update the World note: a table of the material entries (the Objective, the Trigger, the source lines and the size of each entry), the sources of the example dialogue, the texts that name Octal before Objective 12, and the changed "done when" sentences.
6. Run the checks. On a probe server with a fresh DB and no model call, open each Scenario and read `GET /debug/state`.
7. The coordinator reviews the slice and merges it into `new-worlds/integration`. The coordinator then runs the five runs and the five story reviews. The setup gets a new `out` folder, `pk-girl-objectives-trials-2`.
8. Write the report as a linked asset, and compare it with ticket 15's report.

## Not in scope

- Engine code. Example dialogue already reaches the prompt.
- The Quantifier's guesses of who is present (the trial report, finding 7). This is engine work for a later ticket.
- The label "an example of her voice" on male Characters. This is engine work for a later ticket.
- Keeping a loaded entry for the rest of the Game ([ticket 20](20-grilling-keep-a-loaded-entry-for-the-rest-of-the-game.md)), and author notes ([ticket 18](18-grilling-a-card-change-from-a-trigger.md)).
- Jerrick and Josie ([ticket 13](13-grilling-jerrick-and-josie.md)).
- A new Objective, or a change of the source's story, the Rooms or the Characters' roles.

## Done when

- Each Objective from 2 to 7 has its material: a repeating Trigger that names it and loads at least one entry, or a line in the World note that says why it needs none. The later Objectives have their material, or a line in the World note.
- Every entry, every example line and `rosa` follow rules 2 to 6. The World note lists them as step 5 says.
- All 14 "done when" sentences follow rule 7. `cassie_taken` follows rule 8.
- `python build.py validate-data`, `python build.py test-pattern "seed" --test-target lib` and `python build.py py-tests scripts.tests.test_trial` pass, with the new `compare` test.
- `trials.md` has the section "Story review", and `python build.py clippy` passes its Vale check.
- On a probe server with a fresh DB, each Scenario opens with its starting Objective.
- The five runs ran, and each has a story review. In each pack, `story.json` shows that the material entries loaded while their Objective was current, for each Objective that the run reached.
- A short report, a linked asset, compares the runs with ticket 15's. It gives the scores, how far each run got in the source's steps, how much plot was invented and when it started, and the longest stretch with no Objective done. It says that one run of each style cannot tell a small change from chance.
- The owner picks the longest acceptable stretch with no Objective done (carried over from ticket 15).

## Output

The data and the script change on a branch merged into `new-worlds/integration`, the five story reviews, and the report as a linked asset.

## Trial report (2026-12-19)

The five runs and their story reviews are done. [The trial report](../assets/pk-girl-material-trial-report.md) compares them with ticket 15's runs and lists seven proposals. The owner then picked the longest acceptable stretch with no Objective done. The Answer below closes the ticket.

## Answer

Resolved on 2026-12-19. The data, the `compare` fix and the "Story review" section are on the branch `new-worlds/integration` (`72a3c7c8`, then `9258ea56`). They reach `main` when the owner approves the merge of that branch. Merged to `main` on 2026-12-20 as `7108bba1`.

**Results.** The material moved every run further along the source's story. Each run finished 5 or 6 Objectives, against 0 to 4 for ticket 15. The runs reached source steps 7 to 10, against 2 to 10. The average World fidelity score rose from about 2.2 to 3.0. No run reached the second day. [The trial report](../assets/pk-girl-material-trial-report.md) has the tables and eight findings.

**Owner decisions (2026-12-19).**
- **The longest acceptable stretch.** In a World with Objectives, more than 30 Messages (15 Cycles) with no Objective done is a flag for the story review, not a failed run. `trials.md` says so.
- **A failed engine call stops a blind run.** The first Killer run lost its kidnapping to an HTTP 429 answer, and its Objective still ended. `scripts/blind_playtest.py` now stops a run as `failed` when an engine call fails in a played Cycle, with a test (`9258ea56`).
- **No more fix-and-trial rounds.** The report's data fixes do not go ahead. Each round of fixes found a new way for the same causes to break, and the causes are in how the engine records progress in a story. The owner wants a design from the top down first: when a story moves to its next part, and what the narrator gets for that part. So there are no more loops of quick data fixes and trials. A data change or a trial runs when a decided design or a build needs it (owner, 2026-12-19, reworded 2026-12-20). The skip question went to that design.
