# Build: The PK Girl day 2 as five scenes

Type: build (AFK)
Status: open
Blocked by: —

## Question

Split day 2 of *The PK Girl* into five small Objectives, so that each thing happens when it makes sense. The knock at dinner comes only after {{user}} has been out and is back at the table. Then play it, to see whether small scenes steer a story better than one Objective for the whole day.

The build changes World data only. It waits for the owner's go.

## Context

- **What goes wrong today (known).** The whole day is one Objective, `the_second_day`, and its events wait for a number of Narrations. In the Round-2 Autoplay Game, `dinner_knock` came during breakfast (Message 17), and the trip to the plaza shrank to one paragraph. Nothing says who knocks, so the narrator invented a siege and a shipping company, and the World's own story was gone ([Round-2 report](../assets/new-design-playtest-report-round-2.md)).
- **The owner's points (2026-12-21).** Dinner must not come while the player still hangs around the house: he must leave and come back. He asked what moves the player from Ethan to the plaza. He also saw that the narrator needs no event for what is in a place, if it knows the place before the player arrives.
- **The source answers both questions (known, `~/.local/share/chronicler-evidence/new-worlds/pk-girl-decoded.txt`).**
  - Ethan's password search can take all day, and he says to come back later (l.188355). Then Cassie remembers that the kidnappers spoke of a "silo" (l.188974), and Laurie thinks of the plaza (l.189030).
  - The knock is a false alarm. Vin and Gill come to say sorry about the motorcycle (l.128573). If nobody opens, the women relax (l.128663).
  - In the night, Ethan phones Laurie about a "breakthrough". She goes to him early the next morning (l.209256).
- **This replaces Option B of [ticket 40](40-build-simplify-the-pk-girl-flow.md).** Option B made day 2 one free Objective, because the strict line before it got stuck. This is not that line again: Ethan and the plaza are open together, no scene ends through `done_by`, and a late event moves on a player who lingers.
- **The bigger question.** This is the trial for [ticket 55](55-grilling-rethink-how-a-story-is-steered.md). [The record](../assets/rethink-how-a-story-is-steered.md) holds the evidence.

## The five scenes

| Objective | `needs` | `done_when` |
|---|---|---|
| `ethan_and_rosa` | `monikas_house` | Ethan has started to search for the people who took Cassie. |
| `the_plaza` | `monikas_house` | {{user}} has been to the plaza district on the second day and has left it again. |
| `home_before_dinner` | `the_plaza` | Dinner at Monika's house on the evening of the second day has begun with {{user}} at the table. |
| `the_dinner` | `home_before_dinner` | Dinner at Monika's house on the evening of the second day is over for {{user}}. |
| `the_night_meeting` | `the_dinner` | The night after the second day is over, and the third day is dawning. |

`the_empty_chair` then needs `ethan_and_rosa` and `the_night_meeting`.

| Objective | Background text (`material`) | Nudges | Events |
|---|---|---|---|
| `ethan_and_rosa` | `ethans_den_work`, `laurie_at_ethans_den` | Laurie asks to go to Ethan, and comes along if asked. Later, if nobody has gone, she phones him. | none |
| `the_plaza` | `the_plaza_crowd`, `the_cafe_meeting`, new: Monika out shopping | Once Ethan is at work, Cassie remembers the "silo" and Laurie thinks of the plaza | `card_in_the_crowd`, late event |
| `home_before_dinner` | `monikas_kitchen`, `the_park_with_cassie` | Cassie whispers that she wants to sneak out to the park. Monika calls everyone to the table. | late event |
| `the_dinner` | new: who knocks | The meal comes to its end | `dinner_knock` |
| `the_night_meeting` | `the_warehouse_trap` | Ethan phones Laurie | `octal_at_the_warehouse`, late event |

Cassie's trip is optional, and it needs no Objective of its own. It belongs to `home_before_dinner`, so it is over when everyone sits down to eat.

## What already exists (known, `new-worlds/integration` at `ccd9a4be`)

- **Opening and skipping.** `needs`, several open Objectives and skipping work ([Objectives spec](../../../../docs/specs/objectives.md)). An Objective that ends also skips the Objectives it needs.
- **Every scene must lead to a later one.** An Objective that no other needs stays open for the rest of the Game. In Scenario 3 it would even open on day 3, because its own `needs` count as done there.
- **Background text shows from the Message where its Objective opens.** So the plaza text is there from breakfast on.
- **An event can fire on the Narration that opens its Objective.** With `after: 1`, it waits for one more Narration.
- **`python scripts/trial.py`** plays Autoplay Games, and `scripts/trial_setups/pk_girl_s2.json` starts on the second morning.

## The build

All files are in `data/worlds/the_pk_girl/`. Follow [notes-for-writing-a-world.md](../assets/notes-for-writing-a-world.md): a `direction` is pressure from the world, never a task for {{user}}.

1. **`objectives.json`.** Replace `the_second_day` with the five Objectives above. Each `direction` speaks only of its own scene:
   - `ethan_and_rosa`: Laurie wants her old friend Ethan to look into the men. He finds a way in, but the password can take all day, so he sends visitors off until later.
   - `the_plaza`: it is the busiest part of the city, and somebody there may know something. Waiting brings nothing.
   - `home_before_dinner`: everyone is back at Monika's house, she cooks, and Cassie is bored of staying in.
   - `the_dinner`: the first quiet meal together. Laurie asks how the day went.
   - `the_night_meeting`: if Katryn asked {{user}} to meet her, she expects him at Gammex Industrial after dark. The others go to bed.
2. **`the_empty_chair`.** Change its `needs`. Its `direction`, the entry `dawn_after_the_warehouse` and the Nudge `check_on_laurie_at_ethans` tell the phone call: Ethan rang in the night, and Laurie left for his den early.
3. **`lorebook.json`.**
   - New `monika_in_the_plaza`: on this day Monika shops for dinner at the plaza, and is glad of company and a ride home. She may meet {{user}} there, or not.
   - New `who_knocks_at_dinner`: Vin and Gill, whose friend Jerrick tampered with the motorcycle at the mall, saw it outside and want to say sorry. They mean no harm. If nobody opens, they go away. Their names load Jerrick's card (known). Leave out his invitation, because [ticket 13](13-grilling-jerrick-and-josie.md) is open.
   - `the_plaza_crowd`: asked about a silo on this day, the umbrella seller knows more than he says, and says nothing for free.
   - `the_cafe_meeting`: the gate at Gammex Industrial stays shut until night.
4. **`triggers.json`, Nudges.**
   - Keep `laurie_suggests_ethan`, on `ethan_and_rosa`. Add the phone call, at `after` 8, in Monika's house.
   - Replace `cassie_asks_for_plaza` with the "silo" Nudge: `after` 4, `every` 4, in any Region, so that Laurie can say it in Ethan's den. Its text says to wait until Ethan is at work.
   - Rewrite `cassie_wants_the_park` as the whisper from the source (l.209178): `after` 1, once, in Monika's house, on `home_before_dinner`.
   - Add Monika's call to the table: `after` 3, `every` 2, in Monika's house.
   - Add the end of the meal: `after` 4, `every` 3, on `the_dinner`.
   - Add Ethan's phone call: `after` 0, once, in Monika's house, on `the_night_meeting`.
   - Delete `companion_tags_along`. It fired 11 times in Round 2 while companions were already there.
5. **`triggers.json`, events.**
   - `card_in_the_crowd`: on `the_plaza`. It loads Katryn only, because the texts are now background text.
   - `dinner_knock`: on `the_dinner`, `after` 1, in Monika's house. Remove the parts for other Rooms and for "an earlier scene", because everyone now sits at the table.
   - `octal_at_the_warehouse`: on `the_night_meeting`. It loads its three Characters only.
   - Three late events, for a player who does not move on. Their prompts must state the outcome in the `done_when` that they serve:

   | Late event | Objective | `after` | What it tells |
   |---|---|---|---|
   | new `the_day_slips_by` | `the_plaza` | 20 | The day passes. {{user}} eats a quiet dinner at Monika's table, and nobody knocks. |
   | new `the_evening_passes` | `home_before_dinner` | 12 | At home, everyone sits down to eat. Out in the city, dinner is over without him, and it is dark. |
   | `second_night_backstop` | `the_night_meeting` | 12 | As today, but Ethan is already at work on the search, and the third day dawns. |

   The numbers are guesses. The trial shows whether they fit.
6. **`world.json`.** Scenario 2 starts with `ethan_and_rosa` and `the_plaza`. Scenario 3 adds the two new late events to `fired_triggers`.

## Ways through the day

The planned `needs` were run through a copy of the engine's rules on 2026-12-21. No way got stuck, and at most two scenes were open at once.

| The player | What happens |
|---|---|
| Ethan, the plaza, home | All five scenes in order |
| The plaza first | Dinner still opens. Laurie phones Ethan, or the last late event says that he is at work. |
| Never leaves the house | The day slips by. No knock. |
| Leaves the cafe and stays out | Dinner passes without him, and the night opens |
| Starts in Scenario 3 | No scene of day 2 opens |

**The weak spot:** if nobody asks Ethan for help, `the_empty_chair` cannot open and its event cannot fire. The phone call and the last late event are there to prevent this.

## Checks

- `python scripts/validate_data.py` and `python build.py --no-browser`.
- **Outside check (cap `$0.60`, expected about `$0.40`, inferred from `$0.13` for the stored Autoplay Game).** Use a probe server on its own fresh database and port, and `opencode-go-deepseek-v4.1-flash`.
  1. Two Autoplay Games of 40 Cycles from Scenario 2. Copy `pk_girl_s2.json` with 40 Cycles and an `out` folder of its own under `~/.local/share/chronicler-evidence/new-worlds/day-2-scenes/`.
  2. Two short Games by hand: one player never leaves the house, and one goes from the cafe straight to Gammex Industrial. Stop each when `the_night_meeting` has opened.
- **A reader who has not seen this ticket** gets the stories and lists the scenes in order, with the Message of each. Then compare with the stored Round-2 Games `s2-autoplay` and `s2/explorer`:
  - Did the knock come only after a trip and at the table?
  - Which of the World's scenes were played, and in which order?
  - Which people and places are not in the World's files?
  - How many scenes were open at each Narration, and which late events fired?
- **Done when** the knock is never early, no Game gets stuck, and the owner has the comparison and both Autoplay stories to read. Two Games cannot prove that the design is better. They can show that it breaks.
- If a Game gets stuck, change the wording or a number once and play that way again. If it gets stuck again, stop and take it to ticket 55.

## Not in scope

- Engine changes, such as a Trigger that asks whether an Objective has ended. The trial shows whether they are needed, and ticket 55 decides.
- Days 1 and 3, except the lines of `the_empty_chair` named above.
- [The kidnapping's helicopter](53-build-the-pk-girl-kidnapping-names-where-the-helicopter-waits.md) and [the Quantifier's wrong Rooms](54-grilling-the-quantifier-adds-a-room-close-to-a-map-room.md).

## Failure modes

- **The Objective check ends the plaza too early,** for example when {{user}} steps from the crossing into the cafe. Then dinner opens while he is still there. Its event cannot fire away from Monika's house, but the reader must look for it.
- **The narrator uses background text too soon,** for example Katryn's name before the cafe. The reader notes each case.
- **Two directions pull at once in the morning.** The reader notes each Narration that mixes Ethan and the plaza.
- **Running Games keep the old World data.** They are test Games, so start new ones.
