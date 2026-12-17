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

The World sets third person, past tense. A trial showed the narrator copying the present tense and "you" from the Scenario openings and the World description, so every text that reaches the narrator was checked.

| Text | Change |
|---|---|
| `world.json` `description` | Third person: "{{user}} is a young man with a motorcycle ...", "drags him", "cross his". No "you". |
| `world.json` Scenario `text`, all three | Third person, past tense, `{{user}}` and he/him. The source's wording is kept; only verb tenses and pronouns changed. Scenario 2 also lost the vague "a name". |
| Card `example_dialogue`, five cards (Cassie, Ethan, Laurie, Monika, Saffy) | Stage directions in asterisks moved to past tense ("*She laughed.*"); the one non-narration tag "*(friends)*" became "(asked about friends)". The spoken lines are unchanged: "you" inside a quotation is a Character speaking, which is right. |
| `triggers.json` `dinner_knock`, `katryn_on_the_monitor` | "The girls" became "The women" and "The girl is here as well" became "Laurie is here as well" (all adults). |

Checked and left as they are:
- **Trigger directions:** they are instructions in the present tense and already name {{user}}. Every "you" in them sits inside a Character's quoted line.
- **Room descriptions:** no "you" in any Room description (the "your motorcycle" lines were rewritten when the map was built). They stay in the present tense because they describe a place, not an event. The `navigation_description` lines keep "You can go north ...", as an instruction-like line.
- **Lore entries and card fields** (`description`, `personality`, `scenario`, `secrets`): no "you" addressed to the Persona; they are background in the present tense, not story text.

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

## Checks run

`scripts/validate_data.py` passes (schemas and relations); `python build.py test-pattern "seed" --test-target lib` passes (37 tests, seeding the shipped data). The full gate passes (guardrails 286, integration 1145, browser 13 tests). Load check: a dev server on a scratch database created a Game with the Persona `nate_brennan`; the three Scenarios (Swipes of Message 0) start at `mall_front`, `living_room` and `ethans_den`, with the fired Triggers of the lists above and no error.
