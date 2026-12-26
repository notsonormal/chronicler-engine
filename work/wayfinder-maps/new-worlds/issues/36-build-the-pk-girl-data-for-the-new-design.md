# Build: The PK Girl's data for the new design

Type: build (AFK)
Status: resolved
Blocked by: [32](32-build-objectives-with-needs.md), [33](33-build-the-objective-call.md), [34](34-build-the-nudge.md), [35](35-build-the-story-frame-and-the-writing-style.md)

## Question

Write The PK Girl's data for the new design. It covers the `needs` and the material of each Objective, directions written as a situation and its pressure, and one plain "done when" for each Objective. It also covers the first night's nudge, the story frame and the writing style. This is build 5 of [the whole design](../assets/how-a-story-moves-on-design.md), section 5.

## Context

- **Decisions of [ticket 21](21-grilling-how-a-story-moves-on.md)** that this ticket follows: 10 (a direction states the standing situation and its pressure, and a beat goes into a nudge), 12 and 13 (`needs` and the Scenario lists), 27 and 32 (one plain "done when", no "or a later step already happened", two outcomes far apart become two Objectives), 35 (the first night ends with a nudge and an event as the backstop), 41 (the story frame and the writing style), 44 (the material list replaces the load-only Triggers).
- **The rule of 19 December (reworded 2026-12-20).** A data change runs when a decided design or a build needs it. Tickets 32 to 35 are that build.
- **The source.** The extracts of the source are in `~/.local/share/chronicler-evidence/new-worlds/pk-girl-extracts/`. The first night: Monika opens the door, the reunion, Laurie asks if she and Cassie may go to bed while Cassie yawns, Monika wishes good night, and the second day begins with breakfast. [The World note](../assets/pk-girl-world-note.md) and [the ticket 19 report](../assets/pk-girl-material-trial-report.md) hold the rest.
- **The branch.** Build on a branch from `new-worlds/integration`, and merge back into it.

## What already exists (known, `main` at `30231fd3`)

- **The files.** `data/worlds/the_pk_girl/` holds `world.json`, `objectives.json` (18 Objectives), `triggers.json` (33 Triggers), `lorebook.json` and `map.json`. After [ticket 32](32-build-objectives-with-needs.md), each Objective needs the one before it, and the three Scenarios use `objectives` lists.
- **The 15 material Triggers.** Each is repeating, has no event, names one Objective and loads only lore: `the_chase_material`, `the_small_window_material`, `the_run_material`, `the_rescue_material`, `monikas_house_material`, `ethan_and_rosa_material`, `the_card_in_the_plaza_material`, `the_cafe_material`, `the_night_meeting_material`, `the_empty_chair_material`, `where_is_the_base_material`, `the_valley_road_material`, `the_empty_complex_material`, `the_switch_material`, `the_roof_material`.
- **Three more Triggers of the same shape** are not named `_material`: `laurie_at_ethans_den` (`ethan_and_rosa`), `monika_cooks` (`the_evening_at_monikas`) and `umbrella_seller_answers` (`where_is_the_base`). Each is repeating, names only an Objective, and loads only lore. A fourth, `into_the_valley`, is one-time and needs the Room `valley_road`.
- **The "done when" sentences.** 15 Objectives have one, and 3 end by a `done_by` Trigger (`an_evening_at_the_mall`, `the_card_in_the_plaza`, `the_evening_at_monikas`). 12 of the 15 end in "or … already …". An "and" joins two outcomes in `the_chase`, `the_small_window`, `the_run`, `away_from_the_grey_building`, `monikas_house`, `the_night_meeting`, `the_switch` and `the_roof`.
- **The directions** are 140 to 310 characters, and most of them tell beats. An example is `the_chase`: "Laurie begs Jake Calloway to follow the helicopter and climbs on behind him…".
- **The opening of the mall** says that Jake knows nobody there ([ticket 29](29-task-jake-knows-no-one-at-the-mall.md)).

## The build

1. **Material.** Each Objective lists the lore entries that its material Trigger loads today. The 15 material Triggers go. The three Triggers of the same shape (`laurie_at_ethans_den`, `monika_cooks`, `umbrella_seller_answers`) also become material of their Objective and go, because decision 44 covers their shape. `into_the_valley` stays, because it needs a Room.
2. **The "done when" sentences.** Remove each "or … already …" tail. Each "and" sentence: if its two outcomes can happen far apart, split the Objective into two, and the next Objective needs both. Otherwise keep one sentence that states the outcome as the author means it, for example "Cassie is free, and they have beaten or escaped the kidnappers." Give a list of each "and" sentence with your choice and one line of reason.
3. **The directions.** Write each one as the standing situation and its pressure, for example "Cassie is gone. Laurie will not rest until they find her." A beat that should come once or now and then becomes a nudge.
4. **The material texts (decision 52, Design Point 10B).** Rewrite each material entry so it states available places, people, facts, mannerisms, and signature dialogue lines (especially for minor NPCs without Character cards) as static background and habits — what is there and how people tend to talk if met. Remove play-by-play narration of `{{user}}`'s actions and scripted event sequences that read as if they have already happened, without stripping The PK Girl's voice or concrete flavor.
5. **The first night.** At `monikas_house`: a nudge with an `every` (Laurie and Cassie grow tired, and Laurie asks if they may go to bed), and an event after more Narrations as the backstop (the women go to bed, and the second day begins).
6. **The story frame and the writing style.** Start from the drafts of 2026-12-19:
   - Story frame: a thriller about a hidden organization that hunts people with PK. The conflict comes from R.O.S.A. and the men it hires. The narrator may add R.O.S.A. officers, hired men or places that serve its goals, as Octal does. Another conspiracy, a murder mystery, organ trading or a crime with no link to R.O.S.A. does not fit.
   - Writing style: "Light and quick. The humor comes from the Characters' banter, not from the narrator's asides. Action scenes are short and physical."
7. **PK powers: secrecy, narrative weight, and reveal aftermath (decision 54).** Update The PK Girl's global rules, `pk_powers` lore, Character cards (`laurie.json`, `cassie.json`, `monika.json`), and the cellar/reunion Objectives or nudges so that: (a) Laurie and Cassie actively avoid using PK powers openly in front of `{{user}}` (at most subtle, ambiguous slips beforehand); (b) any obvious use in front of `{{user}}` carries strong narrative weight and fear of exposure rather than reading as ordinary; and (c) once powers are used obviously in front of `{{user}}` (such as in the cellar fight), Laurie or Cassie initiates an explanation or apology afterward even if `{{user}}` does not confront them directly.
8. **The notes for writing a World** ([notes-for-writing-a-world.md](../assets/notes-for-writing-a-world.md)) get the rules this ticket follows: `needs`, material on the Objective, one plain "done when", directions as a situation, beats as nudges, and giving secret powers a clear reveal beat and aftermath.

## Checks

- `python scripts/validate_data.py` passes, and so do the seed tests and `python build.py --no-browser`.
- A table in the report: each Objective with its `needs`, its material, its "done when" and its direction, old and new side by side.
- **The outside check.** Start a probe server on its own port and a new database. Open each of the three Scenarios and play 2 Cycles of each on a paid model (under $0.05, inferred). Show from `GET /debug/state` the current Objectives and the loaded material at the start of each.

## Not in scope

- Engine changes. If the data needs one, stop and report.
- Jerrick and Josie ([ticket 13](13-grilling-jerrick-and-josie.md)).
- Whom the Persona knows in the later Scenarios ([issue 108](../../../issues/pending/108-bug-a-game-does-not-say-whom-the-persona-knows-at-its-start.md)).
- The playtest ([ticket 37](37-task-the-playtest-round-of-the-new-design.md)).

## Failure modes

- **A split Objective that a Trigger names.** Each Trigger that names a split Objective must name the right half. The validator catches an unknown key, but not the wrong half. List each such Trigger in the report.
- **Lost material.** Every lore entry that a removed Trigger loaded is on some Objective's list. Show a check of this in the report.

## Answer

Built and merged into `new-worlds/integration` (commits `4c559bc4`, `bff9cc58`, and `035f7460`).

- Replaced the 18 load-only material Triggers with Objective `material` lists, rewrote directions as standing situations, removed `"or ... already ..."` tails from `done_when` sentences, and added the first-night bedtime Nudge and morning backstop Event.
- Added The PK Girl's `story_frame` and `writing_style`, rewrote material lorebook entries as static background with flavor and signature lines (decision 52), and added initial PK secrecy and aftermath rules (decision 54).
- Later simplified in [ticket 40](40-build-simplify-the-pk-girl-flow.md) (16 Objectives with one freeform Day-2 Objective, `region_id` Events, and neutral early Wautomec Valley navigation). Remaining Round-2 World-data polish is tracked in [ticket 46](46-build-the-pk-girl-round-2-data-polish.md) and PK powers `secrets` framing in [ticket 47](47-build-the-pk-girl-pk-powers-secrets-and-reveal.md).
