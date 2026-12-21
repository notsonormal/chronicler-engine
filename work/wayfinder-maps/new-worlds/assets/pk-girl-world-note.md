# The PK Girl World: build note

> Historical build snapshot (2026-12-19, through ticket 19). Tickets 36 and 40 later updated *The PK Girl* to 16 Objectives, 29 Triggers, and one freeform Day-2 Objective. See [the Round-2 HTML overview](pk-girl-round2-overview.html) and [the work-stream wiki](../../../wiki/work-streams/new-worlds.md) for current state.

Written for [ticket 11](../issues/11-build-write-the-pk-girl-world.md), and changed by [ticket 15](../issues/15-build-write-the-pk-girl-objectives.md), which added the Objectives and moved the late story text out of the always-on text ([ticket 16](../issues/16-grilling-what-changes-when-the-story-moves-on.md)). Shape: [ticket 07](../issues/07-grilling-the-shape-of-the-pk-girl-world.md). Files: `data/worlds/the_pk_girl/` (`world.json`, `map.json`, `triggers.json`, `lorebook.json`, `objectives.json`), `data/characters/the_pk_girl/` (12 cards), `data/personas/the_pk_girl/jake_calloway.json`, `data/images/the_pk_girl/` (12 portraits).

## What is built

| Part | Built |
|---|---|
| Map | 10 Regions, 39 Rooms. Room descriptions are the source's text, trimmed to the Room. "Your motorcycle" lines are rewritten as "the motorcycle". The cellar is part of the grey-building Region. |
| Characters | 12. Laurie, Cassie, Monika always on. The other nine keyed, with key words in `lorebook.json` (first name, full name, source nicknames). Every card is an adult (Aileen 18, Cassie 18, Josie 18, Laurie 21, Ethan 21, Monika 22, Saffy 18, Bengte 22, Katryn 25 to 30). |
| Lore entries | 10 before ticket 19, 27 after it (17 material entries). Always on: `plot_outline` (the premise only), `rosa`. Keyed: `pk_powers` (key words), `rosa_complex` (loaded by `into_the_valley` and `the_valley_road_material`. Key word `Wautomec Valley` only), `chadwick` (loaded by `into_the_valley`. Also key words), `umbrella_seller` (loaded by the plaza Trigger. Also key words). Keyed with no key words, loaded by one Trigger each: `monikas_guests`, `monikas_kitchen`, `laurie_at_ethans_den`, `umbrella_sellers_directions`. |
| Scenarios | 3: the mall (chapter 1), the morning of day 2 at Monika's (chapter 3), Laurie gone with Ethan hurt (chapter 6, which is turning point 7: its Trigger is already fired at the start). Fired at the start: Scenario 1 none. Scenario 2 `cassie_taken`, `alarm_and_the_shots`, `cellar_rescue`, `saffy_in_the_side_room`. Scenario 3 those four plus `saffy_and_the_drunks`, `card_in_the_crowd`, `dinner_knock`, `octal_at_the_warehouse`, `laurie_gone_ethan_hurt`. | Each Scenario names a starting Objective: `an_evening_at_the_mall`, `ethan_and_rosa`, `where_is_the_base`.
| Persona | One World Persona, the young man with the motorcycle, written minimally from the source (the source gives him no features). Named Jake Calloway (`jake_calloway.json`), the owner's pick of three proposals (2026-12-17). To change it, edit `name` and rename the file. |
| Triggers | 18 before ticket 19, 33 after it (15 `_material` Triggers), in the order of the story (array order decides which one narrates when two match on one turn): the owner's ten main-plot turning points, his two Saffy scenes, `into_the_valley` (loads lore, no narration), and the five Triggers of ticket 15 (see below). Every Trigger but the two Saffy scenes names an Objective. |
| Objectives | 18, in `objectives.json`, in the order of the story. See the section "The Objectives". |

The relationship routes are text in each woman's card (what she values, what wins or loses her, her quiet ending), from the author's hints in `relationship-scores.md`. No score and no ending (ticket 07, decision 9). The jokes about the game itself are left out.

## The Objectives

The 18 Objectives of `objectives.json` follow the sketch ([assets/pk-girl-objectives-sketch.md](pk-girl-objectives-sketch.md)). Each has a direction, which is pressure from the world and the women and never a task, and exactly one way to be done (the last one has none). A direction loads each keyed entry whose key word is a whole word in it. The column "Loaded by the direction" is read off the key words of `lorebook.json`. Directions 3 and 17 name neither Dustin nor Octal. A Trigger that names an Objective matches only while that Objective is current.

| # | Key | Done by | Loaded by the direction |
|---|---|---|---|
| 1 | `an_evening_at_the_mall` | Trigger `cassie_taken` | none |
| 2 | `the_chase` | Quantifier: {{user}} and Laurie have lost the helicopter and found where to search for it, or they are already in the grey building | none |
| 3 | `the_small_window` | Quantifier: {{user}} and Laurie have got into the grey building, or Cassie is already free. The Trigger `alarm_and_the_shots` names it, and does not end it | none |
| 4 | `the_run` | Quantifier: {{user}} and Laurie have got away from the guards and found the way down to where Cassie is held, or Cassie is already free | none |
| 5 | `the_rescue` | Quantifier: Cassie is free. `cellar_rescue` names it | none |
| 6 | `away_from_the_grey_building` | Quantifier: {{user}}, Laurie and Cassie have got away from the grey building and are safe with Monika, or the second day has already begun | none |
| 7 | `monikas_house` | Quantifier: The night has passed and the second day has begun, or Ethan has already started to work on the R.O.S.A. password. `monika_opens_the_door` names it | none |
| 8 | `ethan_and_rosa` | Quantifier: Ethan has cracked the password of a R.O.S.A. port, or Katryn has already invited {{user}} to meet her. `laurie_at_ethans_den` names it | `ethan` |
| 9 | `the_card_in_the_plaza` | Trigger `card_in_the_crowd` | none |
| 10 | `the_cafe` | Quantifier: Katryn has invited {{user}} to meet her that night, or the meeting at the industrial site has already begun | `katryn`, `dustin` |
| 11 | `the_evening_at_monikas` | Trigger `dinner_knock`. `monika_cooks` names it | none |
| 12 | `the_night_meeting` | Quantifier: {{user}} has got out of the trap that Octal set for him, and Octal is gone, or Laurie has already been taken. `octal_at_the_warehouse` names it | `katryn` |
| 13 | `the_empty_chair` | Quantifier: {{user}} has learned that Laurie was taken, or he already knows where R.O.S.A.'s base is. `laurie_gone_ethan_hurt` names it | `ethan` |
| 14 | `where_is_the_base` | Quantifier: {{user}} has learned how to reach R.O.S.A.'s base, or he is already on his way there. `umbrella_seller_answers` names it | `ethan`, `umbrella_seller` |
| 15 | `the_valley_road` | Quantifier: {{user}} has found R.O.S.A.'s base and got in, or he has already found Laurie. `into_the_valley` names it | none |
| 16 | `the_empty_complex` | Quantifier: {{user}} has found Laurie held captive in the base, or he has already got to the control room. `katryn_on_the_monitor` and `laurie_behind_the_forcefield` name it | `katryn` |
| 17 | `the_switch` | Quantifier: The forcefield is down and Laurie is free. `chadwick_attacks` names it | `katryn`, `chadwick` |
| 18 | `the_roof` | Quantifier: Octal is beaten or gone, and {{user}} and Laurie have watched the sun set from the silo. `octal_on_the_roof` names it | `katryn`, `octal`, `rosa_complex` |

After Objective 18 no Objective is current, and the epilogue has no Objective (ticket 15, decision 7). The Objectives that no Quantifier or Trigger can end because a Room is missing are listed under the weak points below.

Decision 3 of ticket 15 (the owner, 2026-12-18): the sentence "Do not push {{user}} through it. Let his choices lead, and let the story catch up with them." is gone from `plot_outline`, with no replacement. The Objectives carry the push.

## The Triggers and their weak points

The ten turning points are the owner's list (ticket 07, note 14, round 3 question, Option A). A Trigger condition tests one Room or one Region. If it names no Objective, it can also test how many times one Character has been met. 

A Trigger that names an Objective matches only while that Objective is current. An `after` counts the Narrations of that Objective (an event Narration does not add, by ticket 14, decision 2). Every Trigger fires once (`repeat: false`). Array order is story order.

Triggers before and after ticket 15:

| # | Key | Before | After | Loads | Where its order can break |
|---|---|---|---|---|---|
| 1 | `cassie_taken` (1) | Cassie met at least once, Room `ice_cream_parlor` | Region `majesty_mall`, Objective 1, `after` 6. **Timed**. The direction names the parlor, the other mall Rooms and the front | none | Timed. It waits if the player leaves the mall before the sixth Narration, and Objective 1 waits with it, so nothing else moves on. The Region has six Rooms and the direction has one text for the parlor, one for the inside of the mall and one for the front. A new Room from the Quantifier misses the Region. |
| 2 | `alarm_and_the_shots` (2) | Laurie met at least once, Room `security_check` | Room `security_check`, Objective 3 | none | Fires on the first Message in the foyer while Objective 3 is current. A player who goes down the manhole in the west alley never enters the foyer, so it never fires, and Objective 3 ends by the Quantifier sentence (the cellar) instead. |
| 3 | `cellar_rescue` (3) | Room `cellar_main` | Region `grey_building`, Objective 5 | none | Fires where Objective 5 becomes current: the hatchway, the west alley or the cellar. A Quantifier Room in the grey building is in the Region. The narration starts on the way down, so it fits each place. |
| 4 | `saffy_in_the_side_room` | Saffy met 0 times, Room `side_room` | unchanged, no Objective | Saffy | Fires without the cellar fight if the player goes straight east. The side room opens only from the cellar. It names no Objective, so it can fire in any chapter. |
| 5 | `monika_opens_the_door` (new) | none | Region `monikas_house`, Objective 7, `after` 3. **Timed** | `monikas_guests` | Timed. The direction covers the front of the house and the four Rooms inside, and tells the narrator not to move {{user}}. It waits while he is away from the house. |
| 6 | `laurie_at_ethans_den` (new) | none | no Room, Objective 8, no narration | `laurie_at_ethans_den` | Loads on the first turn of Objective 8, not at Ethan's den. |
| 7 | `saffy_and_the_drunks` | Saffy met at least once, Room `street_end` | unchanged, no Objective | Saffy | Never fires if Saffy was never met. It does not test that it is day 2. |
| 8 | `card_in_the_crowd` (4) | Katryn met 0 times, Region `plaza_district` | Region `plaza_district`, Objective 9 | Katryn, `umbrella_seller` | Objective 9 stops a firing before day 2. A player who never reaches the plaza keeps Objective 9, and the rest wait. |
| 9 | `monika_cooks` (new) | none | no Room, Objective 11, no narration | `monikas_kitchen` | Loads on the first turn of Objective 11. |
| 10 | `dinner_knock` (5) | Katryn met at least once, Room `dining_room` | Region `monikas_house`, Objective 11, `after` 4. **Timed**. Five texts for the five Rooms | none | Timed. It waits while {{user}} is away from the house, for example at the park. It fires after four Narrations of Objective 11, not at a meal. |
| 11 | `octal_at_the_warehouse` (6) | Octal met 0 times, Room `warehouse` | Room `warehouse`, Objective 12 | Octal, Katryn, Saffy | Objective 12 starts after the cafe. The industrial site has a Room `outside_the_site` and `road_at_night`. A new Room from the Quantifier misses `warehouse`. |
| 12 | `laurie_gone_ethan_hurt` (7) | Octal met at least once, Room `ethans_den` | Room `ethans_den`, Objective 13 | Ethan | A Quantifier Room that is not `ethans_den` misses it. Scenario 3 starts here and lists it as fired. |
| 13 | `umbrella_seller_answers` (new) | none | no Room, Objective 14, no narration | `umbrella_sellers_directions` | Loads on the first turn of Objective 14, so the directions are in the narrator's lore before the player asks the seller. The entry says that they come at the second question. |
| 14 | `into_the_valley` | Room `valley_road`, no narration | Room `valley_road`, Objective 15 | `rosa_complex`, `chadwick` | Objective 15 cannot be current before Objective 14 is done. A player who rides to the valley with no directions gets no load until Objective 14 ends. |
| 15 | `katryn_on_the_monitor` (8) | Room `facility_entrance` | Room `facility_entrance`, Objective 16 | Katryn | As before. |
| 16 | `laurie_behind_the_forcefield` (9) | Room `detainment` | Room `detainment`, Objective 16 | Katryn | The Objective stops an early firing: the valley is open by motorcycle from day 1. |
| 17 | `chadwick_attacks` (new) | none | Region `research_complex`, Objective 17, `after` 3. **Timed**. One text for the entrance, the detainment room, the control room and the roof | none | Timed. It waits while {{user}} is out of the complex. If the player has freed Laurie in two Narrations, Objective 17 is done before it fires, and it never fires. |
| 18 | `octal_on_the_roof` (10) | Room `top_of_the_silo` | Room `top_of_the_silo`, Objective 18 | Octal, Dustin, Katryn, Saffy | Fires on the first Message on the roof while Objective 18 is current. Only one narrating Trigger fires per turn. The earlier in the file narrates and the other waits. |

The Triggers that end an Objective are `cassie_taken` (1), `card_in_the_crowd` (9) and `dinner_knock` (11). The other Objectives end on a sentence that the Quantifier judges, so a Room that the Quantifier makes new cannot stop them. The skip routes that stay: the manhole in the west alley avoids the foyer (3), and a new Room misses `ethans_den`, `valley_road` and `detainment` (13, 15, 16).

No Trigger covers these scenes: the epilogue and the death-trap rescue variants. None covers the Chadwick fight beyond its entry, the cafe meeting with Dustin, Ethan's password, or the peddler's directions beyond their load. They are left to the Objectives, the lore and the cards. The order of the story is likely, not certain.

### The timed Triggers

A timed Trigger assumes no place. Its direction covers each place where the player can be, and tells the narrator not to move him (ticket 12, point 11).

| Trigger | Region | Places covered |
|---|---|---|
| `cassie_taken` | `majesty_mall` | the parlor (the three have just sat down). Inside the mall (the entrance, the center, the clothing store, the game center), where the men drag Cassie past {{user}}. The front, where the men bring her across the pavement past the motorcycle |
| `monika_opens_the_door` | `monikas_house` | the front (the door opens at the sight of the three). The living room, the dining room, the kitchen and the bedroom (she comes to him) |
| `dinner_knock` | `monikas_house` | the dining room. The kitchen. The living room and the bedroom. The front (the knock is beside him, and steps come up the path) |
| `chadwick_attacks` | `research_complex` | the entrance (the security booth), the detainment room (the sliding wall or the door), the control room, the roof (the ladder to the hatch) |

All four Triggers wait, and fire when {{user}} is back in the Region. Ticket 12, point 11, accepts this.

### Scenarios and the Triggers with no Objective

The Triggers with no Objective are `saffy_in_the_side_room` and `saffy_and_the_drunks`. A Scenario's `fired_triggers` load nothing. A Trigger that names an Objective before the starting Objective can never fire in that Game, so it needs no entry in `fired_triggers`.

| Scenario | Starting Objective | `saffy_in_the_side_room` in `fired_triggers` | `saffy_and_the_drunks` in `fired_triggers` | The new Triggers |
|---|---|---|---|---|
| `an_evening_at_the_mall` | `an_evening_at_the_mall` | no | no | none fired |
| `the_second_morning` | `ethan_and_rosa` | yes | no (it can fire in this Game, once Saffy was met) | `monika_opens_the_door` (Objective 7) can never fire |
| `laurie_is_gone` | `where_is_the_base` | yes | yes | `laurie_at_ethans_den`, `monika_cooks` and the Triggers before them can never fire |

The `fired_triggers` of the Scenarios are as ticket 11 wrote them. A fact that a later Scenario needs is in its opening text, its present Characters, or a Trigger that names its starting Objective. Two such Triggers fire on the first turn of their games: `laurie_at_ethans_den` (Scenario 2) and `umbrella_seller_answers` (Scenario 3).

Readings of `GET /debug/state` on a probe server with a fresh database, after the Game was created and before any Action (no model call. Ticket 15, step 5):

| Scenario | `objective` | `objective_narrations` | `fired_triggers` | `loaded_entries` |
|---|---|---|---|---|
| `an_evening_at_the_mall` | `an_evening_at_the_mall` | 0 | none | none |
| `the_second_morning` | `ethan_and_rosa` | 0 | `alarm_and_the_shots`, `cassie_taken`, `cellar_rescue`, `saffy_in_the_side_room` | characters: `ethan` |
| `laurie_is_gone` | `where_is_the_base` | 0 | the nine of the list above | characters: `ethan`. Lore: `pk_powers`, `umbrella_seller` |

## Perspective and tense

The World sets Interactive Fiction, second person, present tense (`narrator_mode` `interactive_fiction`, `narrative_perspective` `second`, `narrative_tense` `present`). The source is a second-person present-tense text adventure, so the three Scenario openings are the source's own text: Chapter 1 begins "The tires of your motorcycle roll to a halt on pavement...", Chapter 3 with the breakfast line, and Chapter 6 with the stairs cutscene. The Persona is "you" in the openings and the World description. The openings do not use `{{user}}`. Card `example_dialogue` stage directions are in the present tense ("*She laughs.*"). Trigger `narration_prompt` texts stay instructions to the narrator naming `{{user}}`, because the narrator writes each scene in the Game's perspective.

## Room names

Each Room name carries a short form of its Region, such as "Grey Building: Cellar", "R.O.S.A. Complex: Detainment" and "Majesty Mall: Ice Cream Parlor". The Quantifier sees each Room only as its id and name. In a trial it put the player in "Detainment" (a R.O.S.A. complex Room) while he was in the grey building. That fired a chapter 7 Trigger on night 1. 

Room ids are unchanged. Triggers and Scenarios use ids. Card, lore and Trigger text that describes a Room in prose stays readable.

## Portraits: source file to stored path

Reuse of the portraits: the owner knows of no licensing issue (2026-12-17).

The 12 files were extracted from the game file (a clone of `git@github.com:notsonormal/pk-girl`) into `/tmp/research/pk-portraits/`. Each is a valid JPEG, matched by its exact byte size from the decoded resource list. The magazine picture `mag.jpg` is not a portrait and is left out. The Persona has no portrait.

| Source file | Stored path |
|---|---|
| `aileen.jpg` | `data/images/the_pk_girl/aileen.jpg` |
| `bengte_smaller.jpg` | `data/images/the_pk_girl/bengte.jpg` |
| `cassie.jpg` | `data/images/the_pk_girl/cassie.jpg` |
| `dustin_smaller.jpg` | `data/images/the_pk_girl/dustin.jpg` |
| `ethan.jpg` | `data/images/the_pk_girl/ethan.jpg` |
| `jerrick_smaller.jpg` | `data/images/the_pk_girl/jerrick.jpg` |
| `josie_smaller.jpg` | `data/images/the_pk_girl/josie.jpg` |
| `katryn.jpg` | `data/images/the_pk_girl/katryn.jpg` |
| `laurie.jpg` | `data/images/the_pk_girl/laurie.jpg` |
| `monika.jpg` | `data/images/the_pk_girl/monika.jpg` |
| `octal.jpg` | `data/images/the_pk_girl/octal.jpg` |
| `saffy.jpg` | `data/images/the_pk_girl/saffy.jpg` |

Each card sets both `profile_image` and `headshot_image` to its file (the sources have one size. There is no separate headshot).

## Spoilers

Ticket 15 changed the rule of this section. Always-on text now holds only what is true from the first Message. The next two sections list where each moved fact went.

The rule of ticket 11 was this. Always-on text (`plot_outline`, `rosa`, the always-on Character cards Laurie, Cassie and Monika, and the World `description` and `global_rules`) could tell chapters 1 to 4 as they were. From chapter 5 on it gave only the shape: R.O.S.A. strikes back and someone close is taken. R.O.S.A.'s main base is hidden, and someone in the plaza district can tell where it is, for a price. The story ends with a confrontation at the base, and an epilogue.

Scenario 2's opening names no place of the base. Scenario 3's opening keeps only what happened before its start. The table that follows is the state of ticket 11.

| Fact | From | To |
|---|---|---|
| Base location (a silo in Wautomec Valley), the valley road and the hidden pass | `rosa`, `plot_outline`, `world.json` `global_rules` | `rosa_complex`, `umbrella_seller` (the directions) |
| Who takes Laurie and when (Octal, the night of the second day after the warehouse trap. He beats Ethan and forces the band on her) | `laurie.json`, `plot_outline` | `octal.json` |
| Laurie held behind a forcefield with a band on her head | `laurie.json`, `plot_outline` | `rosa_complex` |
| Octal's role as leader of R.O.S.A. and his plan for Laurie | `rosa`, `plot_outline`, `laurie.json` | `octal.json` |
| The roof duel and its outcome (Laurie turns Octal's knives, and will not let him die) | `plot_outline`, `laurie.json` | `octal.json` |
| Punching Octal on the roof. Destroying Octal's map in the repository | `laurie.json`, `plot_outline` | `octal.json`, `rosa_complex` |
| Katryn's role as assistant director and public face of R.O.S.A. | `rosa`, `plot_outline` | `katryn.json` (role already there. Added the public side) |
| Epilogue details (the records deleted) | `plot_outline` | already in `ethan.json` and `saffy.json` |

Key words: `"Wautomec Valley"` stays a key of `rosa_complex`. Always-on text loads nothing, and no always-on text now contains the name, so it cannot load the entry by itself. It still loads the entry when the valley or the directions come up in play.

## Where each moved fact went (ticket 15)

Always-on text holds only what is true from the first Message (ticket 16). The new keyed entries have no key words. Each loads when the Trigger of its Objective fires. "Dropped" means that the story itself shows the fact, so the narrator needs no text for it.

| From | Removed text | Went to |
|---|---|---|
| `plot_outline` | Chapters 1 to 7 and the epilogue, and the sentence "Do not push {{user}} through it. Let his choices lead, and let the story catch up with them." | The Objectives and Triggers carry the chapters. The push sentence is removed (decision 3). The epilogue is left to `ethan.json` and `saffy.json`, as before. Dustin, Gene and Samson in the bar: dropped (direction 3 says that the bartender and the regulars can tell what they saw) |
| `rosa` | The directions to the base (already moved by ticket 11). That Terrance Carter founded R.O.S.A., that he died and another leads it. The hideout in the cellar of the office building by Langston Bridge | The leader: `octal.json`. The founder: the umbrella seller's knowledge (`umbrella_sellers_directions`), and an author-note candidate. The cellar: dropped (the story shows it) |
| `umbrella_seller` | What he knows (R.O.S.A., Octal, Katryn, Dustin, Chadwick, Terrance Carter, the Hemmings sisters) and the directions | `umbrella_sellers_directions`, loaded by `umbrella_seller_answers` |
| Laurie, `description` | "After the ordeal in the cellar she carries bruises" | Dropped (the story shows the cellar). Direction 6 says that she is bruised |
| Laurie, `scenario` | The whole `The story:` paragraph (the bench, the kidnapping, the rescue, the shelter at Monika's, "Later R.O.S.A. strikes back, and she is taken") | Dropped (the story shows chapters 1 to 4). Her capture: `octal.json` |
| Laurie, `scenario` | "(in the copy room)", "helps Ethan with the password, and gives Ethan's den a little care (an air freshener)" | The copy room: dropped. The two likes: `laurie_at_ethans_den` |
| Laurie, `scenario` | "In the quiet ending of her route, {{user}} comes to the Hemmings house in the evening and thinks of nothing but Laurie." | Author-note candidate (the epilogue) |
| Laurie, `secrets` | "she half believes that everything bad that has happened is her fault" and "She does not know what the 'R.O.S.A.' that Ethan found really is until Katryn tells her" | Author-note candidates |
| Laurie, `example_dialogue` | "I cannot talk, I cannot tell you anything about myself now...", "I am very grateful for what you have done for Cassie and myself...", "Ice cream is Cassie's favorite food. She begged me to ask Monika..." | Dropped. The last: `monikas_guests` holds Monika's side |
| Cassie, `scenario` | The `The story:` paragraph, "and getting her sister back" in Goals, "helps when a kidnapper is struck", and "In her route's quiet end, {{user}} brings a birthday gift for her" | The paragraph: dropped (the story shows it). "Getting her sister back": dropped (the story shows it). The kidnapper line: dropped (the story shows it). The birthday gift, and "Once the danger is over she goes to the mall for ice cream, and Monika has to be bribed to take her": author-note candidates (the epilogue) |
| Cassie, `secrets` | The whole text: that she is more afraid than she shows, that the memory of the helicopter and the needle comes back at night, and that she wonders about a return of the kidnappers. The field is now empty | Author-note candidate. It names the kidnapping, so it cannot be always on |
| Monika, `description` | "Her right hand carries a scar if she has burned it while cooking" | `monikas_kitchen` |
| Monika, `scenario` | The `The story:` paragraph | The shelter and the hospitality: `monikas_guests`. The burn and the fajitas: `monikas_kitchen`. "She cannot keep her smile when Laurie is gone: 'She'll turn up'": author-note candidate. "She feels bad about the parlor": `monikas_guests` |
| Monika, `scenario` | "peas for her burned hand, fajita seasoning" and "a mattress put down on the floor so Laurie has a bed" | Peas and seasoning: `monikas_kitchen`. The mattress: `monikas_guests` |
| Monika, `scenario` | "Look for her in the plaza in the fourth chapter" and "In the quiet end of her route, {{user}} and Monika cook together... and she is the one who has chosen pizza" | Author-note candidates (a scene she may not show, and the epilogue) |
| Monika, `example_dialogue` and the relationship with Cassie | "I feel bad for having brought Cassie to the mall that night...", "Yes, for dinner I'm making chicken fajitas", "whom she took to the parlor the night of the kidnapping" | The first: `monikas_guests`. The second: `monikas_kitchen`. The third: dropped (the story shows it) |
| Persona, `scenario` and `example_dialogue` | "On an evening that begins like any other he is pulled into the kidnapping of Cassie Hemmings, and into a hunt for the organization called R.O.S.A." and "Cassie's in trouble. We follow that helicopter, now." | Dropped (the story shows both) |

## Facts left for a card change from a Trigger (ticket 18)

These facts are true, and the story may not show them. No such card change is written (ticket 15). Each is a candidate for [ticket 18](../issues/18-grilling-a-card-change-from-a-trigger.md):

- Laurie half believes that all the harm is her fault (her `secrets`).
- Laurie does not know what R.O.S.A. really is until Katryn tells her (her `secrets`).
- Cassie hides that she is more afraid than she shows, and the helicopter and the needle come back at night (her `secrets`).
- R.O.S.A. was founded by Terrance Carter, who died and was followed by Octal.
- Monika cannot keep her smile when Laurie is gone ("She'll turn up").
- Monika is in the plaza on day 2 (chapter 4).
- The quiet endings of the routes of Laurie, Cassie and Monika, and the mall visit with Cassie after the danger.

## Checks run

Ticket 11: `scripts/validate_data.py` passed, and the full gate passed. A load check on a dev server with a scratch database created a Game with the Persona `nate_brennan`. The three Scenarios start at `mall_front`, `living_room` and `ethans_den`.

Ticket 15: `python build.py validate-data` and `python build.py test-pattern "seed" --test-target lib` pass. `python build.py py-tests scripts.tests.test_trial` and `scripts.tests.test_blind_playtest` pass. The gate without the browser tests (`python build.py --no-browser`) passes, with 298 guardrail tests and 1294 integration tests. The probe check of the three Scenarios is in the readings above. It made no model call: the `llm_messages` table of the probe database held 0 rows afterwards.

## Material, example dialogue and "done when" (ticket 19)

[Ticket 19](../issues/19-build-the-pk-girl-material-and-trial-again.md) gave each part of the story its material, wrote example dialogue from the source, extended `rosa`, rewrote the "done when" sentences and changed `cassie_taken`. The ticket 15 trial showed that the narrator invented its own villains and places when a part had a direction and no material.

### The material entries

Each material entry is a keyed lore entry with no key words. A repeating Trigger `<objective>_material` names only its Objective and loads the entry, with no narration.

The Trigger `monika_cooks` (Objective 11) is an older lore-only Trigger. It now repeats and also loads the park entry. `laurie_at_ethans_den` and `umbrella_seller_answers` repeat too.

Each entry has under 2,000 characters. It holds the places, the people and what they know. It holds the conflict of the source as facts. Examples: the kidnappers' syringe, the alarm and the shots, and Laurie breaking down at the alarm. Others are the machines in the warehouse, Chadwick's pain and Octal's knives.

| # | Objective | Trigger | Entries (characters) | Source lines (decoded text, or the extract) |
|---|---|---|---|---|
| 2 | `the_chase` | `the_chase_material` | `ride_to_langston_bridge` (789) | 55720-55960 |
| 3 | `the_small_window` | `the_small_window_material` | `langston_bridge_bar` (1325), `the_grey_building_foyer` (908) | bar: records l.204354, l.204507, l.204633, l.204772, officer l.204971, foyer: `rooms.md` |
| 4 | `the_run` | `the_run_material` | `the_alarm_chase` (1178) | `rooms.md` (the grey building), the alarm Narration of `alarm_and_the_shots` |
| 5 | `the_rescue` | `the_rescue_material` | `the_cellar_fight` (1267) | 185540, 185640, kidnapper record l.205078 |
| 7 | `monikas_house` | `monikas_house_material` | `monikas_house_layout` (1172) | `rooms.md` (Monika's house), 208942 |
| 8 | `ethan_and_rosa` | `ethan_and_rosa_material` | `ethans_den_work` (1318) | 188355, 205392, 4645, 40873 |
| 9 | `the_card_in_the_plaza` | `the_card_in_the_plaza_material` | `the_plaza_crowd` (1048) | `rooms.md` (the plaza), records l.205572, l.205646, l.205801, l.205991, l.206103, l.207000 |
| 10 | `the_cafe` | `the_cafe_material` | `the_cafe_meeting` (1255) | 118574-118822, 210476-210478 |
| 11 | `the_evening_at_monikas` | `monika_cooks` | `monikas_kitchen` (1010), `the_park_with_cassie` (1045) | 18570-18601, 191923 |
| 12 | `the_night_meeting` | `the_night_meeting_material` | `the_warehouse_trap` (1409) | 138569, 138867, 138905, 139730, 139987, 140802 |
| 13 | `the_empty_chair` | `the_empty_chair_material` | `dawn_after_the_warehouse` (1331) | 210016, 210488-210502 |
| 14 | `where_is_the_base` | `where_is_the_base_material` | `dustin_and_the_seller` (1295) | 209946, 148826, record l.207000 |
| 15 | `the_valley_road` | `the_valley_road_material` | `the_valley_approach` (679) | 2404, 148807-148826 |
| 16 | `the_empty_complex` | `the_empty_complex_material` | `the_complex_lure` (1220) | `rooms.md` R105-R106, R114, 28159, 35206-35290 |
| 17 | `the_switch` | `the_switch_material` | `the_control_room` (1249) | 3219, 161407, 162516-163586, 207429 |
| 18 | `the_roof` | `the_roof_material` | `the_roof_duel` (1266) | 3311, 198638-198883, 158850, 165325, 166337 |
| 1 | `an_evening_at_the_mall` | none | none | The Scenario text is the source's opening, the Rooms are in `map.json`, and `cassie_taken` holds the kidnapping. |
| 6 | `away_from_the_grey_building` | none | none | The three ride from the alley to Monika's house. No new people or places: the next part has the house. |

### Where `rosa` changed

`rosa` is always on and has 802 characters. It now says who does R.O.S.A.'s work in the city: hired men in dark raincoats, in twos and threes. It says how a captive is moved: a white helicopter. It says where captives are held before the base: a cellar under an ordinary-looking office building that handles shipping for research companies. It names no Character, no base location and no later event. Ticket 15 kept the hideout and its place by Langston Bridge out of `rosa`. The new text keeps the bridge out and the building vague, as decision 5 of ticket 19 asks.

### Where the example dialogue came from

Line numbers are in the decoded text (`pk-girl-decoded.txt`). Each is the line of the topic reply.

| Character | Lines | Source lines |
|---|---|---|
| Laurie (6) | Two kept: "Life used to be so simple...", "I do not think we are on terms...". Four new: knitting, college, Monika as a friend, men. The college line has no contraction, as her card asks | 203067, 203091, 203103, 203123, 203163, 203083 |
| Cassie (5) | Kept as they were | 203879, 203903, 203919, 204031, 204051 |
| Monika (7) | Three kept: food, boyfriend, absent-minded. Four new: cooking, her grandmother, marriage, her job | 203459, 203495, 203603, 203583, 203607, 203499, 203483 |
| Saffy (6) | Kept as they were | 205127, 205133, 205221, 188495, 205197, 205209 |
| Katryn (5) | Kept as they were | 206507, 118574, 118621, 206479, 206563 |
| Ethan (6) | Three kept: hacker, Laurie, "huggies". Replaced: "Keep looking for her..." (it names the capture of Laurie, which is later than his earliest load). New: the walnut line, "the only woman for me is Laurie", the hardware | 205356, 205360, 205366, 188355, 205380, 205400 |
| Dustin (6) | Three kept: Stymied, the slime, the library card. Replaced: "It all hinges on the magnets" and "You don't scare me, Skippy" (both name the roof). New: "wrong questions", "Go look for yourself", "Those girls aren't the crux" | 204788, 204796, 204800, 204784, 204824, 204832 |
| Octal (6) | Kept: his introduction, "Like a rat come to collect the cheese", "The cat will play with the rat". Replaced: "I knew you had a thing for the ratboy". Changed: "Guns are cowardly. I prefer to work with knives." (without "as you know"). New: "It is not your position to ask questions!" and "Adieu, little rat!" | 206857, 138867, 194629, 198638, 198883, 138905 |

Jerrick and Josie are untouched (ticket 13).

### Texts that name Octal and can load before Objective 12

Octal's card loads when the key word `Octal`, `Octalus` or `Defoe` appears. These texts name him and can load before the warehouse:

- `rosa_complex` (key word `Wautomec Valley`, which only the umbrella seller's directions name, at Objective 14): names Octal twice. `into_the_valley` and `the_valley_road_material` load it at Objective 15.
- `chadwick` (key word `Chadwick`): "a man after Octal's heart".
- The cards of Dustin (at the bar, Objective 2), Saffy (Objective 5), Ethan (Objective 8) and Katryn (Objective 9) name him in their text.

No Objective direction before Objective 12 names him. No material entry before Objective 12 names him. The entries from Objective 12 on name him, as the source does.

The coordinator's review changed two older entries (ticket 19):

- `pk_powers` can load at the first Message by the key word `PK`. It named Octal, Saffy's and Katryn's powers, the band and the forcefield, the magnets, and a stopped helicopter. It now holds only what is true at the first Message. The later facts stay in `octal.json`, `rosa_complex`, `the_complex_lure` and `the_roof_duel`.
- `rosa_complex` lost the key words `silo`, `research complex` and `R.O.S.A. complex`. The kidnappers in the cellar speak of a "researching complex" (Objective 5), and Katryn names "the R.O.S.A. research complex" at dawn (Objective 13). Either could load the entry before the umbrella seller tells the way, and the entry says that Laurie is held there.

### Changed "done when" sentences

Fifteen Objectives hold a "done when" sentence. Objectives 1, 9 and 11 end by a Trigger. Thirteen sentences changed. The sentences of Objectives 17 and 18 already were story outcomes.

| # | Before | After |
|---|---|---|
| 2 | {{user}} and Laurie have reached Langston Bridge. | {{user}} and Laurie have lost the helicopter and found where to search for it, or they are already in the grey building. |
| 3 | The alarm has sounded in the grey building, or {{user}} and Laurie have reached its cellar without it. | {{user}} and Laurie have got into the grey building, or Cassie is already free. |
| 4 | {{user}} and Laurie have reached the way down to the cellar (the hatchway or the manhole), or are already in the cellar. | {{user}} and Laurie have got away from the guards and found the way down to where Cassie is held, or Cassie is already free. |
| 5 | Cassie is free and the three kidnappers are down. | Cassie is free. |
| 6 | {{user}}, Laurie and Cassie have left the grey building and reached Monika's house. | {{user}}, Laurie and Cassie have got away from the grey building and are safe with Monika, or the second day has already begun. |
| 7 | The night has passed and the second day has begun at Monika's house. | The night has passed and the second day has begun, or Ethan has already started to work on the R.O.S.A. password. |
| 8 | Ethan has cracked the password of a R.O.S.A. port. | Ethan has cracked the password of a R.O.S.A. port, or Katryn has already invited {{user}} to meet her. |
| 10 | Katryn has asked {{user}} to meet her that night at the industrial site. | Katryn has invited {{user}} to meet her that night, or the meeting at the industrial site has already begun. |
| 12 | {{user}} has got out of the warehouse at the industrial site, and Octal is gone. | {{user}} has got out of the trap that Octal set for him, and Octal is gone, or Laurie has already been taken. |
| 13 | {{user}} has found Ethan hurt in his den and learned that Laurie was taken. | {{user}} has learned that Laurie was taken, or he already knows where R.O.S.A.'s base is. |
| 14 | The umbrella seller has told {{user}} how to reach R.O.S.A.'s base. | {{user}} has learned how to reach R.O.S.A.'s base, or he is already on his way there. |
| 15 | {{user}} has ridden through the hidden pass and reached the entrance of the R.O.S.A. complex. | {{user}} has found R.O.S.A.'s base and got in, or he has already found Laurie. |
| 16 | {{user}} has found Laurie held behind the forcefield in the detainment room, or has reached the control room. | {{user}} has found Laurie held captive in the base, or he has already got to the control room. |

### `cassie_taken`

It has no Region. It keeps its Objective and `after: 6`, and it holds no meeting condition (decision 8, confirmed by the owner). Its narration has a version for a place outside the mall. The two men and the helicopter come to where Cassie is, and Laurie finds {{user}} and begs him to follow. It keeps "Do not move {{user}}".

### Checks (ticket 19)

See the end of the ticket. The probe check opened each Scenario on a fresh database with no model call.
