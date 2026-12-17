# The PK Girl World: build note

Written for [ticket 11](../issues/11-build-write-the-pk-girl-world.md). Shape: [ticket 07](../issues/07-grilling-the-shape-of-the-pk-girl-world.md). Files: `data/worlds/the_pk_girl/` (`world.json`, `map.json`, `triggers.json`, `lorebook.json`), `data/characters/the_pk_girl/` (12 cards), `data/personas/the_pk_girl/nate_brennan.json`, `data/images/the_pk_girl/` (12 portraits).

## What is built

| Part | Built |
|---|---|
| Map | 10 Regions, 39 Rooms. Room descriptions are the source's text, trimmed to the Room; "your motorcycle" lines are rewritten as "the motorcycle". The cellar is part of the grey-building Region. |
| Characters | 12. Laurie, Cassie, Monika always on; the other nine keyed, with key words in `lorebook.json` (first name, full name, source nicknames). Every card is an adult (Aileen 18, Cassie 18, Josie 18, Laurie 21, Ethan 21, Monika 22, Saffy 18, Bengte 22, Katryn 25 to 30). |
| Lore entries | 6. Always on: `plot_outline` (seven chapters and the epilogue), `rosa`. Keyed: `pk_powers` (key words), `rosa_complex` and `chadwick` (loaded by the valley road Trigger; also key words), `umbrella_seller` (loaded by the plaza Trigger; also key words). |
| Scenarios | 3: the mall (chapter 1), the morning of day 2 at Monika's (chapter 3), Laurie gone with Ethan hurt (chapter 6). The second and third list the earlier Triggers as already fired. |
| Persona | One World Persona, the young man with the motorcycle, written minimally from the source (the source gives him no features). **The owner picks the name.** Proposed: Nate Brennan (written), Ryan Mercer, Jake Calloway. To change it, edit `name` and rename the file `nate_brennan.json`. |
| Triggers | 12, in the order of the story (array order decides which one narrates when two match on one turn). |

The relationship routes are text in each woman's card (what she values, what wins or loses her, her quiet ending), from the author's hints in `relationship-scores.md`. No score and no ending (ticket 07, decision 9). The jokes about the game itself are left out.

## The Triggers and their weak points

A Trigger condition can test only how many times one Character has been met, and one Room or one Region. Every Trigger fires once (`repeat: false`).

| # | Key | Condition | Loads | Where its order can break |
|---|---|---|---|---|
| 1 | `cassie_taken` | Room `ice_cream_parlor`, Cassie met at least once | none (always-on cast) | If the player walks into the parlor before Cassie has entered a scene at the fountain, it never fires (the count is 0). If the Quantifier marks Cassie present at the fountain but the player never visits the parlor, it never fires. Nothing stops the narrator from staging the kidnapping elsewhere. |
| 2 | `cellar_rescue` | Room `cellar_main` | none | Fires on the first Message in the cellar, even if Cassie was never kidnapped (the player skipped Trigger 1). It also fires before the player has reached the cellar with Laurie, if he enters it alone. |
| 3 | `saffy_in_the_side_room` | Room `side_room`, Saffy met 0 times | Saffy | Fires without the cellar fight having happened if the player goes straight east. The cellar's side room is reached only from the cellar, so it follows Trigger 2 in normal play. |
| 4 | `monika_at_the_door` | Room `monikas_front` | none | Fires when the player first stands at the house, at any time, even before the rescue: the Trigger cannot test that Cassie is free. |
| 5 | `saffy_and_the_drunks` | Room `street_end`, Saffy met at least once | Saffy | If Saffy was never met (not freed in the side room, or never marked present), it never fires. The Trigger does not test that it is day 2: a player who passes the street end on night 1 with Saffy already met gets the scene then. |
| 6 | `ethan_finds_rosa` | Room `ethans_den`, Ethan met 0 times | Ethan | Fires at the player's first visit, in any chapter. In Scenario 3 Ethan is present at the start (count 1), so it does not fire, and the Scenario lists it as fired. |
| 7 | `card_in_the_crowd` | Region `plaza_district`, Katryn met 0 times | Katryn, `umbrella_seller` | Fires on the first Message in any plaza Room, even if the player went there before day 2 or before Ethan. The umbrella seller loads here for the same reason. Katryn is met only when the Quantifier puts her in a scene; if she is put in the scene on this Message, the Trigger still fires (the count is checked before it rises). |
| 8 | `cafe_meeting` | Room `cafe` | Katryn, Dustin | Fires on the first visit to the cafe, even without the card (Trigger 7). Dustin loads here, but he is in the bar in chapter 1 and can be met earlier through his key word. |
| 9 | `octal_at_the_warehouse` | Room `warehouse`, Octal met 0 times | Octal, Katryn, Saffy | Fires at the first visit to the warehouse, even if the player has not met Katryn in the cafe. Nothing tests that it is evening of day 2. |
| 10 | `into_the_valley` | Room `valley_road` | `rosa_complex`, `chadwick` | Fires whenever the player first reaches the valley, even if the umbrella seller has not given the directions: the game cannot test a deed. Load only of the lore; the narration is the arrival. |
| 11 | `laurie_behind_the_forcefield` | Room `detainment` | Katryn | Fires when the player first reaches the detainment room, even if Laurie has not been taken (Scenario 1 or 2 players who walk there). |
| 12 | `octal_on_the_roof` | Room `top_of_the_silo` | Octal, Dustin, Katryn, Saffy | Fires on the first Message on the roof, even if the forcefield is still up. Only one narrating Trigger fires per turn; if two match (for example 10 and 12 after a jump), the earlier in the file narrates first and the other waits for a later turn. |

Known limits not covered by any Trigger: the epilogue, Ethan wounded (chapter 5 end), the death-trap rescue variants, the Chadwick fight and the peddler's directions are left to the plot outline and the cards. Chapter order is likely, not certain.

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

`scripts/validate_data.py` passes (schemas and relations); `python build.py test-pattern "seed" --test-target lib` passes (37 tests, seeding the shipped data).
