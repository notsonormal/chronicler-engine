# The PK Girl World: build note

Written for [ticket 11](../issues/11-build-write-the-pk-girl-world.md). Shape: [ticket 07](../issues/07-grilling-the-shape-of-the-pk-girl-world.md). Files: `data/worlds/the_pk_girl/` (`world.json`, `map.json`, `triggers.json`, `lorebook.json`), `data/characters/the_pk_girl/` (12 cards), `data/personas/the_pk_girl/nate_brennan.json`, `data/images/the_pk_girl/` (12 portraits).

## What is built

| Part | Built |
|---|---|
| Map | 10 Regions, 39 Rooms. Room descriptions are the source's text, trimmed to the Room; "your motorcycle" lines are rewritten as "the motorcycle". The cellar is part of the grey-building Region. |
| Characters | 12. Laurie, Cassie, Monika always on; the other nine keyed, with key words in `lorebook.json` (first name, full name, source nicknames). Every card is an adult (Aileen 18, Cassie 18, Josie 18, Laurie 21, Ethan 21, Monika 22, Saffy 18, Bengte 22, Katryn 25 to 30). |
| Lore entries | 6. Always on: `plot_outline` (seven chapters and the epilogue), `rosa`. Keyed: `pk_powers` (key words), `rosa_complex` and `chadwick` (loaded by the valley road Trigger; also key words), `umbrella_seller` (loaded by the plaza Trigger; also key words). |
| Scenarios | 3: the mall (chapter 1), the morning of day 2 at Monika's (chapter 3), Laurie gone with Ethan hurt (chapter 6, which is turning point 7: its Trigger is already fired at the start). Fired at the start: Scenario 1 none; Scenario 2 `cassie_taken`, `alarm_and_the_shots`, `cellar_rescue`, `saffy_in_the_side_room`; Scenario 3 those four plus `saffy_and_the_drunks`, `card_in_the_crowd`, `dinner_knock`, `octal_at_the_warehouse`, `laurie_gone_ethan_hurt`. |
| Persona | One World Persona, the young man with the motorcycle, written minimally from the source (the source gives him no features). **The owner picks the name.** Proposed: Nate Brennan (written), Ryan Mercer, Jake Calloway. To change it, edit `name` and rename the file `nate_brennan.json`. |
| Triggers | 13, in the order of the story (array order decides which one narrates when two match on one turn): the owner's ten main-plot turning points, his two Saffy scenes (ticket 07, round 3, Q14), and `into_the_valley`, which loads lore and has no narration. Why a 13th: ticket 07 decision 12 says a Trigger loads the complex and Chadwick when the Persona reaches the valley road. No turning point sits there (the ten start inside the complex, at its entrance), so the load needs its own Trigger. The other scenes of each woman's route (Monika's cooking, Bengte in the rain, Josie and the stalker) and Ethan's search, the cafe meeting and Monika's door are left to the narrator, the plot outline and the cards. |

The relationship routes are text in each woman's card (what she values, what wins or loses her, her quiet ending), from the author's hints in `relationship-scores.md`. No score and no ending (ticket 07, decision 9). The jokes about the game itself are left out.

## The Triggers and their weak points

The ten turning points are the owner's list (ticket 07, note 14, round 3 question, Option A). A Trigger condition can test only how many times one Character has been met, and one Room or one Region. Every Trigger fires once (`repeat: false`). Array order is story order.

| # | Key (turning point) | Character | Room / Region | Condition | Loads | Where its order can break |
|---|---|---|---|---|---|---|
| 1 | `cassie_taken` (1, the kidnapping) | Cassie | Room `ice_cream_parlor` | met at least once | none | If Cassie has not entered a scene before the player reaches the parlor (count 0), it never fires; if the player never goes to the parlor, it never fires. The narrator can stage the kidnapping elsewhere. |
| 2 | `alarm_and_the_shots` (2, alarm and shots) | Laurie | Room `security_check` | met at least once | none | Fires on the first Message in the foyer. The foyer is also reached from the copy room, and a player who enters it alone on another path gets the scene without the window. Laurie met 0 times (never joined) means it never fires. |
| 3 | `cellar_rescue` (3, the syringe) | none | Room `cellar_main` | none | none | Fires on the first Message in the cellar, even if Cassie was never kidnapped or the player is alone. |
| 4 | `saffy_in_the_side_room` (Saffy) | Saffy | Room `side_room` | met 0 times | Saffy | Fires without the cellar fight if the player goes straight east; the side room opens only from the cellar, so it follows 3 in normal play. |
| 5 | `saffy_and_the_drunks` (Saffy) | Saffy | Room `street_end` | met at least once | Saffy | Never fires if Saffy was never met. It does not test that it is day 2: a player who passes the street end on night 1 with Saffy already met gets the scene then. |
| 6 | `card_in_the_crowd` (4, Katryn's card) | Katryn | Region `plaza_district` | met 0 times | Katryn, `umbrella_seller` | Fires on the first Message in any plaza Room, even before day 2 or before Ethan. The umbrella seller loads here for the same reason. The count is checked before it rises, so it still fires if Katryn is put in the scene on this Message. |
| 7 | `dinner_knock` (5, the knock at dinner) | Katryn | Room `dining_room` | met at least once | none | The dining room has a meal on every day, and no condition tests the time. Katryn met at least once (the cafe, chapter 4) keeps it from firing at breakfast on day 2; it never fires if Katryn was never marked present in the cafe, and it fires at the first visit to the dining room after that, not necessarily at dinner. |
| 8 | `octal_at_the_warehouse` (6, Octal's trap) | Octal | Room `warehouse` | met 0 times | Octal, Katryn, Saffy | Fires at the first visit, even without the cafe meeting; nothing tests that it is the evening of day 2. |
| 9 | `laurie_gone_ethan_hurt` (7, the empty chair) | Octal | Room `ethans_den` | met at least once | Ethan | Octal met at least once (the warehouse) keeps it from firing at the chapter 3 visit. If the player has not met Octal (skipped Trigger 8), it never fires. It fires on the first visit to the den after that, not necessarily at dawn. Scenario 3 starts here and lists it as fired. |
| 10 | `into_the_valley` (load only; decision 12) | none | Room `valley_road` | none | `rosa_complex`, `chadwick` | No narration: the Room description is the arrival. It fires when the player first reaches the valley, even if the umbrella seller gave no directions. Both lore entries also have key words, so a mention loads them earlier. |
| 11 | `katryn_on_the_monitor` (8, Katryn on the monitor) | none | Room `facility_entrance` | none | Katryn | Fires on the first Message at the entrance, with no check that the player has entered the booth, as in the source. |
| 12 | `laurie_behind_the_forcefield` (9) | none | Room `detainment` | none | Katryn | Fires on the first Message in the room, even if Laurie was not taken (a Scenario 1 or 2 player who rides there early). |
| 13 | `octal_on_the_roof` (10) | none | Room `top_of_the_silo` | none | Octal, Dustin, Katryn, Saffy | Fires on the first Message on the roof, even if the forcefield is still up. Only one narrating Trigger fires per turn: when two match, the earlier in the file narrates and the other waits for a later turn. |

Known limits not covered by any Trigger: the epilogue, the death-trap rescue variants, the Chadwick fight, the cafe meeting with Dustin, Ethan's password and the peddler's directions. They are left to the plot outline, the lore and the cards. The order of the story is likely, not certain.

## Perspective and tense

The World sets Interactive Fiction, second person, present tense (`narrator_mode` `interactive_fiction`, `narrative_perspective` `second`, `narrative_tense` `present`). The source is a second-person present-tense text adventure, so the three Scenario openings are the source's own text: Chapter 1 begins "The tires of your motorcycle roll to a halt on pavement...", Chapter 3 with the breakfast line, and Chapter 6 with the stairs cutscene. The Persona is "you" in the openings and the World description; the openings do not use `{{user}}`. Card `example_dialogue` stage directions are in the present tense ("*She laughs.*"). Trigger `narration_prompt` texts stay instructions to the narrator naming `{{user}}`, because the narrator writes each scene in the Game's perspective.

## Room names

Each Room name carries a short form of its Region, such as "Grey Building: Cellar", "R.O.S.A. Complex: Detainment" and "Majesty Mall: Ice Cream Parlor". The Quantifier sees each Room only as its id and name, and in a trial it put the player in "Detainment" (a R.O.S.A. complex Room) while he was in the grey building, firing a chapter 7 Trigger on night 1. Room ids are unchanged; Triggers and Scenarios use ids, and card, lore and Trigger text that describes a Room in prose stays readable.

## Portraits: source file to stored path

Reuse of the portraits: the owner knows of no licensing issue (2026-12-17).

The 12 files were extracted from the game file (a clone of `git@github.com:notsonormal/pk-girl`) into `/tmp/research/pk-portraits/`, each a valid JPEG matched by its exact byte size from the decoded resource list. The magazine picture `mag.jpg` is not a portrait and is left out. The Persona has no portrait.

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

Each card sets both `profile_image` and `headshot_image` to its file (the sources have one size; there is no separate headshot).

## Spoilers

Always-on text (`plot_outline`, `rosa`, the always-on Character cards Laurie, Cassie and Monika, and the World `description` and `global_rules`) may tell chapters 1 to 4 as they are. From chapter 5 on it gives only the shape: R.O.S.A. strikes back and someone close is taken; R.O.S.A.'s main base is hidden, and someone in the plaza district can tell where it is, for a price; the story ends with a confrontation at the base, and an epilogue. Scenario 2's opening names no place of the base; Scenario 3's opening keeps only what happened before its start. No Trigger condition, Room id or Scenario fired list changed.

| Fact | From | To |
|---|---|---|
| Base location (a silo in Wautomec Valley), the valley road and the hidden pass | `rosa`, `plot_outline`, `world.json` `global_rules` | `rosa_complex`, `umbrella_seller` (the directions) |
| Who takes Laurie and when (Octal, the night of the second day after the warehouse trap; he beats Ethan and forces the band on her) | `laurie.json`, `plot_outline` | `octal.json` |
| Laurie held behind a forcefield with a band on her head | `laurie.json`, `plot_outline` | `rosa_complex` |
| Octal's role as leader of R.O.S.A. and his plan for Laurie | `rosa`, `plot_outline`, `laurie.json` | `octal.json` |
| The roof duel and its outcome (Laurie turns Octal's knives, and will not let him die) | `plot_outline`, `laurie.json` | `octal.json` |
| Punching Octal on the roof; destroying Octal's map in the repository | `laurie.json`, `plot_outline` | `octal.json`, `rosa_complex` |
| Katryn's role as assistant director and public face of R.O.S.A. | `rosa`, `plot_outline` | `katryn.json` (role already there; added the public side) |
| Epilogue details (the records deleted) | `plot_outline` | already in `ethan.json` and `saffy.json` |

Key words: `"Wautomec Valley"` stays a key of `rosa_complex`. Always-on text loads nothing, and no always-on text now contains the name, so it cannot load the entry by itself; it still loads the entry when the valley or the directions come up in play.

## Checks run

`scripts/validate_data.py` passes (schemas and relations); `python build.py test-pattern "seed" --test-target lib` passes (37 tests, seeding the shipped data). The full gate passes (guardrails 286, integration 1145, browser 13 tests). Load check: a dev server on a scratch database created a Game with the Persona `nate_brennan`; the three Scenarios (Swipes of Message 0) start at `mall_front`, `living_room` and `ethans_den`, with the fired Triggers of the lists above and no error.
