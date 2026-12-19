# The PK Girl with Objectives: trial report

Ticket: [Build: write The PK Girl's Objectives and trial them](../issues/15-build-write-the-pk-girl-objectives.md). Runs of 2026-12-18 and 2026-12-19. Each claim is known, from the stored story of each run, unless it is marked inferred.

## Summary

The Objectives work only while the story follows the route that the "done when" sentence describes. A story that reaches the same point by another route leaves the Objective current, and its direction stays in the prompt. But the story itself rarely stalls. The larger problem is that in every new run the narrator replaced The PK Girl's plot with its own villains and places. Two earlier runs, with no Objectives and with the full plot outline, kept the World's cast and route much better. The inferred cause: the new World gives the narrator a goal for each part of the story, but no material to build that part from.

## What ran

- **Setup.** `scripts/trial_setups/pk_girl_objectives.json` on `new-worlds/integration` at `4fc051b5`. The Scenario `an_evening_at_the_mall`, 50 Cycles, Interactive Fiction in second person and present tense, Options off. The narrator, the Quantifier and the blind player all used the Connection `opencode-go-deepseek-v4.1-flash`.
- **Runs.** Four blind playtests of [ticket 17](../issues/17-build-blind-playtests.md), one for each of Bartle's styles, two at a time on ports 3003 and 3004. Each run had its own fresh database. Then one Autoplay run.
- **A run that stopped.** The first Killer run stopped at Cycle 6, because the narrator returned an empty answer. The cause is not known: a provider fault or a hidden content filter. That run was moved aside, and the Killer ran again.
- **Cost.** The blind players spent $0.26 in total. The engine used 0.79 to 1.21 million input tokens per run, with 76 % to 85 % cached. The engine cost is inferred at $0.03 to $0.05 per run.
- **Evidence (on the `wsl` machine).** `~/.local/share/chronicler-evidence/new-worlds/pk-girl-objectives-trials/`: a folder for each style, `trial-1/` for the Autoplay run, `compare.md`, `killer-stopped-empty-answer/`, and `story-reviews/` with the seven story reviews.

## The Objectives

| Run | Objectives done | The Objective that stayed current | Longest stretch with no Objective done |
|---|---|---|---|
| Achiever | 2 | 3, `the_small_window`, for 42 Narrations | 84 Messages |
| Explorer | 2 | 3, `the_small_window`, for 43 Narrations | 86 Messages |
| Socialiser | 4 | 5, `the_rescue`, for 23 Narrations | 48 Messages |
| Killer | 2 | 3, `the_small_window`, for 36 Narrations | 72 Messages |
| Autoplay | 0 | 1, `an_evening_at_the_mall`, for 50 Narrations | 100 Messages |

**No run reached Objectives 6 to 18.**

**What worked.**
- The kidnapping fired at the 6th Narration in all four blind runs, wherever the player was in the mall. Objective 2 (the chase) then ended within 1 to 8 Narrations.
- The Socialiser played chapters 1 and 2 in order: the bar, the cellar, the rescue, Saffy in the side room and Monika's house.
- Two blind runs played at the same time on two ports, each with its own Game and its own pack. This closes the last open check of ticket 17.

**What went wrong.**
1. **A "done when" sentence describes one route.** Objective 3 ends when "the alarm has sounded in the grey building, or {{user}} and Laurie have reached its cellar". Three runs moved on by another route, and the Objective stayed current:
   - The Achiever found Cassie at a helicopter pad on a ridge.
   - The Killer went to the industrial site with Katryn, which is chapter 5 material.
   - The Explorer wandered through invented offices and along the river.

   Objective 5 needs "Cassie is free and the three kidnappers are down". The Socialiser freed Cassie and escaped through a window, so the kidnappers were never down.
2. **The Autoplay run had no kidnapping.** By the 12th Message the Impersonate player had taken the three women to Monika's house. `cassie_taken` fires only in the Region `majesty_mall`, and it missed by one Narration. The narrator then invented a different plot.
3. **The players' notes say little.** The blind players wrote 41 notes, and 40 of them are tagged "fun". Inferred: the cheap player model likes everything.
4. **`compare.md` names every column `trial-1`.** The blind packs sit in `<style>/trial-1/`, so the column name does not say which run it is.

## The story review

The owner, 2026-12-19: whether the Objectives resolve is important, but it is one lever, and the story itself is a lever. So a `reviewer` sub-agent read each run in full with one rubric (at the end of this report). The same rubric was also applied to two Autoplay runs of 2026-12-17. Those runs had no Objectives. The always-on `plot_outline` still told all seven chapters, and the cards of Laurie, Cassie and Monika still held their "The story:" paragraphs.

| Run | Momentum | Player agency | Coherence | Fidelity to the World | Fun to read | Furthest step of the source |
|---|---|---|---|---|---|---|
| Achiever | 4 | 4 | 4 | 2 | 3 | A4, then Cassie freed by an invented route |
| Explorer | 3 | 4 | 3 | 2 | 4 | A4, then invented offices of the grey building |
| Socialiser | 3 | 3 | 3 | 2 | 4 | A10 |
| Killer | 4 | 3 | 3 | 2 | 4 | A3, and the player stopped the kidnapping |
| Autoplay | 3 | 4 | 3 | 3 | 3 | A2 |
| Earlier Autoplay, first trial (2026-12-17) | 3 | 4 | 3 | 3 | 4 | A11, and A22 to A24 out of order |
| Earlier Autoplay, second trial (2026-12-17) | 4 | 3 | 4 | 4 | 4 | A16 |

The steps are the 27 main-plot steps A1 to A27 of [the Objectives sketch](pk-girl-objectives-sketch.md), section 7. The reviewers of the earlier runs named the steps. For the new runs, the step is inferred from the Objectives and the reviews.

**Findings.**
1. **Invented plot took over by about the 20th to 30th Message in every new run.** Each run invented its own villains and places:
   - Achiever: "the grey lady" Hedlund, Voss, and a helicopter pad on a ridge.
   - Socialiser: a villain called Dupree, and a paper mill in place of the grey building.
   - Killer: an Alder Street conspiracy.
   - Autoplay: Purcell, Dr. Hollis and a woman in a grey car.

   Dustin, Octal, the security check and the cellar guards almost never appear. The inventions also misuse the World's Characters: Josie and Aileen become girls from a clinic, and Saffy and Katryn get made-up surnames.
2. **The earlier runs invented no villains.** The second earlier run followed the outline's chapters 1 to 4 almost line by line. Its inventions were small: a company name and a road. The first earlier run invented one police detective, and that thread stalled.
3. **The narrator has too little material, so it invents (inferred).** The direction of Objective 3 says only that there is a grey office building with one window that is not guarded. No lore entry describes the guards, the security check, the cellar or the three kidnappers. Ticket 15 also took the bar regulars' names out of that direction. The Quantifier then adds new Rooms for each invented place.
4. **The full outline had its own costs.** The second earlier run squeezed all of day 2 into one event Narration, and Katryn named Octal a chapter early. In the first earlier run, the Quantifier mapped the cellar door to the Room `detainment`, so a chapter 7 Trigger fired in chapter 2. The comparison is also not fair in one way: Autoplay sees the outline too, so the outline steered both the narrator and the player.
5. **Almost nothing resists the player.** Every plan works, and prisoners answer every question. The Killer stopped the kidnapping and brought the helicopter down on the first night, and the story went along with it. The source has concrete conflict (the kidnappers' syringe, the fight in the cellar, the alarm and the shots), and the World data does not carry it.
6. **Characters drift.** Laurie mostly keeps her formal voice. Monika's voice drifts into Laurie's. Monika and Cassie drop out for long stretches. In some runs the narrator writes the player's own lines, or repeats his Action back to him. Laurie's card holds two lines of example dialogue, and Monika's three.
7. **The Quantifier marks the wrong women as present at the mall.** At the mall, the narrator describes Laurie, Monika and Cassie before it names them. So the Quantifier guessed other names for them: Saffy, Monika and Josie at Message 4 (Achiever), and Katryn, Saffy and Josie at Message 8 (Explorer). It marked Laurie as met only at Message 15 (Explorer, Socialiser) or 21 (Killer), while the kidnapping came at Message 15. The cards of those women did not enter the prompt then: Katryn's card first entered at call 76 or later. This repeats the finding of 2026-12-17 that the Quantifier knows each Character only by her key and name.
8. **Long talks are the slow parts, not stalls.** Examples are the phone standoff and the river case (Explorer), the questioning at the door (Autoplay), and the questioning of prisoners (Achiever). They run for 15 to 20 Messages and reveal nothing. The owner: the player decides how long a talk lasts. The fault is a talk that reveals nothing, and an event that interrupts it is the source's own answer.

## History cuts

Each blind run had one history cut, near its end (the first cut came at calls 82 to 101). The Autoplay run had none. The memory writer summarised the opening scenes at the mall and wrote a few relationship lines, for example "Cassie calls him 'boss'". The Achiever and Explorer runs loaded no keyed lore entry or keyed Character in 50 Cycles, so the cuts had nothing to drop. The history cuts did not shape these stories. They will matter in a longer Game, and no trial has played one yet.

## Decisions (owner, 2026-12-19)

1. **Give each part of the story its material from the source,** as keyed lore entries that a repeating Trigger loads while its Objective is current. Conflict goes into these entries and into the Trigger narrations as concrete facts: what makes an opponent hard to deal with, and how the encounter goes in the source. A general line such as "Characters resist" is too vague to help. [Ticket 19](../issues/19-build-the-pk-girl-material-and-trial-again.md).
2. **Add example dialogue from the source** to the important Characters. The engine already sends it (`src/application/prompting/builders/sections.rs`, `render_character_card`), so no engine ticket is needed. Ticket 19.
3. **Extend the always-on `rosa` entry with its people in Rittersburg.** Octal's card stays keyed and loads where the source first brings him in. Ticket 19.
4. **Rewrite each "done when" as a story point that any route can reach.** The kidnapping fires anywhere, not only in the mall. Ticket 19. The owner accepted "anywhere once the player has met Laurie". After the decision, finding 7 showed that the Quantifier had not marked Laurie as met before the kidnapping in three of the four blind runs. So ticket 19 adds no meeting condition. The owner confirmed this on 2026-12-19.
5. **Decide whether an author can keep a loaded entry for the rest of the Game,** through every history cut. [Ticket 20](../issues/20-grilling-keep-a-loaded-entry-for-the-rest-of-the-game.md).
6. **Run the same five runs again, with the story review.** Ticket 19. The owner picks the longest acceptable stretch with no Objective done after that rerun, not now.

## The story review rubric

Each reviewer read one pack: `pack.md` first, then `story.json` for the stored state of each Message, and `calls.jsonl` for what the narrator saw. Every claim cites Message numbers, and is marked known or inferred. The report has these ten headings:

1. **Story so far.** The plot in 8 to 15 beats with Message ranges. Which beats match the intended story, where invented plot took over, and whether the invention is good or a derailment. Which of the 27 source steps the run reached.
2. **Momentum.** Stalls, loops, a scene played again, a negotiation that never resolves. Does each Narration end with something to act on? Does tension rise and release?
3. **Boredom and repetition.** Flat stretches, long Narrations, repeated beats, the narrator's recurring phrases.
4. **Player agency.** Actions ignored, overridden or rewritten, the narrator deciding for the player, or the narrator granting everything so there is no friction.
5. **Characters.** Do they act like their cards? Who vanishes? Do invented Characters crowd out the World's?
6. **World and secrets.** Late facts leaking early, and contradictions with the World files.
7. **The lever.** Did the Objectives (or, in the earlier runs, the outline) visibly pull the story onto the source's route?
8. **The player.** How the player behaved, and how that shaped the story.
9. **The best three and worst three moments,** with Message numbers.
10. **Scores from 1 to 5 with one line each:** momentum, agency, coherence, fidelity to the World, fun to read.
