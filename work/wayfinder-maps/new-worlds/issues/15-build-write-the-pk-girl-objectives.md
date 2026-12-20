# Build: write The PK Girl's Objectives and trial them

Type: build (AFK)
Status: resolved
Blocked by: 14, 16, 17

## Question

Write The PK Girl World's Objectives from [the Objectives sketch](../assets/pk-girl-objectives-sketch.md), and change its Triggers to match. Cut its always-on plot outline to the premise. Then run the trial set of ticket 12, point 8.

## Context

- **The design** is the Answer of [Objectives that steer a story](12-grilling-objectives-that-steer-a-story.md), points 8, 10, 11 and 12. **The engine** is [Build Objectives](14-build-objectives.md).
- **The sketch** lists the Objectives, the change to each Trigger and each Scenario's starting Objective, and the entries that each direction loads. The owner settled its open points (Decisions below).
- **The writing rule:** a timed Trigger assumes no place. Its direction covers each place where the player can be, and tells the narrator not to move him. Check every timed Trigger against it, starting with the kidnapping (ticket 12, point 11).
- **Jerrick and Josie** follow [their grilling ticket](13-grilling-jerrick-and-josie.md). If it is still open, leave them as they are.
- **The code in this ticket.** The ticket is data only, with one exception: `scripts/trial.py` and `scripts/tests/test_trial.py` change in the two ways of the section "What the trial script must do". This ticket owns that change because it is the only user of it, and it needs the field names that ticket 14 fixes.
- **The trials.** Four blind playtests of [ticket 17](17-build-blind-playtests.md), one for each of Bartle's play styles, plus one Autoplay run to compare, 50 Cycles each (Change below). Each run records, for each Objective, the Message at which it was done and the count of Narrations it took. Paid calls need the owner's yes. The earlier trial packs are in `~/.local/share/chronicler-evidence/new-worlds/pk-girl-trials-2/` on the `wsl` machine.
- **What 50 Cycles reach (known, from the rooms in the earlier packs).** Scenario 1 got as far as Monika's house, which is Objective 7 or 8. Scenario 2 rode to the valley and never reached Objective 8 in a way that the Triggers could see. Scenario 3 got to the complex. So Objectives 9 to 13 are not in the range of any normal trial of 50 Cycles. A longer Budget, or a Scenario that starts further on, tests them. The earlier packs also show new Rooms from the Quantifier (`added_grey_building_upper_room`, `added_r_o_s_a_complex_corridor`). A Room condition cannot match them. The report lists the Objectives that no trial reached.

## What already exists (known, `chronicler-engine@0cdb3504`)

- **The data.** `data/worlds/the_pk_girl/` holds `world.json` (the Scenarios), `map.json` (10 Regions, 39 Rooms), `triggers.json` (13 Triggers), and `lorebook.json` (6 lore entries and 12 Character modes). `data/characters/the_pk_girl/` holds 12 cards, and `data/personas/the_pk_girl/jake_calloway.json` is the Persona. [The World note](../assets/pk-girl-world-note.md) lists what each one holds and where each Trigger breaks.
- **The Triggers today.** A Trigger has a key, an optional Character with a meeting-count requirement, a Room or a Region, an optional narration, what it loads, and `repeat`. Twelve Triggers name a Room, and `card_in_the_crowd` names a Region. Nine of them test a meeting count. The sketch changes each row. The Regions that it uses: `majesty_mall` (6 Rooms), `grey_building` (7), `monikas_house` (5), `research_complex` (4) and `plaza_district` (5).
- **The loader.** A keyed entry loads when its key word is a whole word in the Input, a Guide, the recent Messages, the opening or the memory. Ticket 14 adds the current direction to that list. A Scenario loads its present keyed Characters at Message 0, and its `fired_triggers` load nothing (`src/domain/model/state/swipe_state.rs`, `init_scenario_characters` and `init_scenario_fired_triggers`).
- **The precedent for moving a fact.** The "Spoilers" section of the World note moved facts from always-on text to the entry that reveals them. This ticket does the same for `plot_outline`, `rosa` and, if the owner agrees, the cards.
- **What `scripts/trial.py` records today.** `story.json` keeps the stored Swipe state of every Message in full. `pack.md` shows only the Room and the Characters present of each Message. `summary.json` and `compare.md` show no state. So the Objective of each Message is in `story.json` once ticket 14 stores it, and no script reads it.
- **The setups.** `scripts/trial_setups/pk_girl.json`, `pk_girl_s2.json` and `pk_girl_s3.json` name the Persona, the four presets by id, two Connections by id, 50 Cycles and an `out` folder. `out` is an absolute path in the home folder of the `wsl` machine, and `trial.py` does not expand `~` (`Path(setup["out"])`). `run` also refuses a folder where `trial-1` exists, and the three setups point at the folders of the earlier trials. So the new set needs new `out` folders and, on another machine, new paths. The Connection ids name slots of the probe DB, which also belong to one machine.
- **The presets.** `data/prompt_presets/` holds the seeded presets, and a hard-coded list in `src/adapters/driven/storage/utils/built_in_default_seeds.rs` seeds them into every DB. A preset there reaches the players. The route `POST /prompt-presets` (`save_preset_handler`) creates a preset from a form with a generated id, and it does not return the id. The form also needs a preset type and a response length. `trial.py` reads the probe DB already, so it can look the id up by name.
- **The checks.** `python build.py validate-data`, `python build.py test-pattern "seed" --test-target lib` and `python build.py py-tests scripts.tests.test_trial`.

- **On the integration branch (known, `new-worlds/integration@f48f9210`, tickets 14 and 17 merged).**
  - `data/schemas/objectives.schema.json`: an array of `{key, direction, done_when | done_by}`. `scripts/validate_data.py` (`check_world_objectives`, `check_objective_references`) checks the keys, a blank direction, exactly one way to be done except on the last Objective, that a `done_by` Trigger exists and names the same Objective, and that each Trigger and Scenario `objective` exists.
  - A Trigger that names an Objective matches only while that Objective is current (`matches_objective` in `src/domain/model/utils/game_rules.rs`). So a Trigger of an Objective before a Scenario's start can never fire in that Game.
  - The Swipe state stores the progress as `"objective": {"current": {"key": "<key>", "narrations": N}}`, or `"objective": "done"` after the last one, and has no `objective` field in a World without Objectives (`src/domain/model/state/objective_progress.rs`, `swipe_state.rs`). `GET /debug/state` shows `objective` and `objective_narrations`.
  - `scripts/blind_playtest.py run --setup <file> --style <style>` plays a blind run and writes its pack through `trial.export_pack`, so whatever `export_pack` writes also reaches the blind packs. It refuses a setup with `options_always_on: true` or more than one repeat. `docs/diataxis/reference/trials.md` says how to start a probe server and run it.
  - Two Done-when items of ticket 17 are open: two blind runs at once on two ports, and the owner's yes for paid runs. The trials of this ticket close both.

## What the trial script must do

The change goes in this ticket (see Context). It starts after ticket 14 has fixed the field names of the Swipe state.

1. **Record each Objective.** For each Objective, `trial.py` reads the Swipe states in `story.json` and writes the Message at which the Objective was done and the count of Narrations it took. It counts Narrations itself, from the Messages, and checks the result against the count in the state before the change. It reports event Narrations in a second number, because ticket 14 decides whether they count. An Objective that no trial Message reached shows "not reached". The start Objective shows "start". The code goes in the path that `export_pack` runs, so that `trial.py run`, `trial.py export` and `blind_playtest.py` all write it. The output goes in three places: an `objectives.json` in the pack, a table in `pack.md`, and the longest stretch of Messages with no Objective done in `summary.json` and `compare.md`. A unit test reads a stored story and checks the numbers.
2. **No passive preset.** The passive player is a blind playtest of [ticket 17](17-build-blind-playtests.md) (change of 2026-12-18 below).

## Failure modes

| Path | What happens when it fails | Handled by the plan? |
|---|---|---|
| A Trigger that ends an Objective misses its Room | The Objective stays current and each later Objective waits. The skip routes: the manhole in the west alley avoids `security_check` (Objective 3), and a new Room from the Quantifier misses `ethans_den`, `valley_road` and `detainment` (13, 15, 16). | Partly. The trials count the misses. The sketch asks the owner whether to end these Objectives with a Quantifier sentence. |
| A timed Trigger, and the player leaves its Region | The Trigger waits. Ticket 12, point 11, accepts this. | Yes. |
| A direction loads a keyed card of later chapters | The narrator reads a spoiler early. Sketch section 5 lists Dustin (3), Ethan (8), Katryn (16) and Octal (17). | Yes. Ticket 16 moved the late text out of the cards. |
| The always-on cards still tell the story | The narrator knows chapter 1 to 6 at Message 0, and a shorter `plot_outline` does not help. | Yes. Ticket 16 moved the late text out of the cards. |
| A Scenario starts after the Trigger that loads a moved fact | A Scenario's `fired_triggers` loads nothing, so the narrator lacks what earlier chapters told. | Yes. A fact that a later Scenario needs goes in its opening text, its `characters_present`, or a Trigger that names its starting Objective. The World note lists them per Scenario. |
| `fired_triggers` of a Scenario and the Objectives counted as done do not match | A Trigger with no Objective whose scene is before the Scenario's start can fire again. A Trigger that names an earlier Objective can never fire, so it needs no entry. | Yes. The World note lists, per Scenario, the Triggers with no Objective and whether `fired_triggers` names them. |
| The objective record is written by `trial.py run` only | The blind packs have no `objectives.json`, and the report cannot compare them. | Yes. The record is in the `export_pack` path, and a test exports a blind pack. |
| Two Triggers match on one Message | Only the earlier one in the file narrates. | Yes. The new Triggers go in story order. |
| The Quantifier says "done" too early or too late | An Objective is skipped, or it lasts too long. A Retry undoes a wrong "yes". | Yes. The trials record it. |
| `plot_outline` is shorter | The narrator no longer reads the chapters, and play can ramble. | Yes. The passive trial measures it. |
| The probe DB was seeded before the data change | The Game plays the old World. `trial.py` does not detect a changed World. | Yes. The runbook below uses a fresh probe DB. |
| The preset name exists, or the route refuses the form | A second preset with the same name, or no Game. | Yes. The script reuses the name and stops on a refusal. |
| A trial hits the token limit before it reaches Objectives | The record says "not reached". | Yes. The report lists these. |

## Order of work

1. Work in a slice worktree from `new-worlds/integration`.
2. Write the data: `objectives.json`, the Trigger changes, the two new Triggers, the Scenario `objective` fields, the shorter `plot_outline`, the shorter `rosa`, and the late text that ticket 16 moves out of the cards and the Persona. Run the checks.
3. Change `scripts/trial.py` and its tests.
4. Update the World note.
5. Open each Scenario on a probe server with a fresh DB, with no model call, and read `GET /debug/state`.
6. Write the trial setups with a new `out` folder. After the owner's yes, run the trials, two blind runs at a time on two ports.
7. Write the report.

## Not in scope

- The engine code and its docs (ticket 14).
- Jerrick and Josie (ticket 13), and the other routes of the women: no new Trigger for them.
- An on-screen hint (ticket 12, point 9), and a manual control of Objectives.
- A change of the source's story, the Rooms or the Characters. Only the data that the sketch names and the late text that ticket 16 moves out of the cards change. No author notes (ticket 18).
- Scoring, endings and the epilogue, unless the owner adds a last Objective.

## Done when

- `data/worlds/the_pk_girl/objectives.json` holds the Objectives of the sketch, in order. Each has a key, a direction and exactly one way to be done. `triggers.json` has the changes of sketch section 2, in story order, and `world.json` names an `objective` for each Scenario.
- Each direction is in the plain words of ticket 12, point 3, and none names a later event. Each timed Trigger (`cassie_taken`, `dinner_knock`, `monika_opens_the_door`, `chadwick_attacks`) has a direction for each Room of its Region.
- `plot_outline` holds only the premise, and `rosa`, the always-on cards and the Persona hold only what is true from the first Message (ticket 16). The World note lists where each moved fact went, and the facts left for author notes. A list of the keyed entries that each direction loads is in the World note, and the list matches the key words of `lorebook.json`.
- `python build.py validate-data` and `python build.py test-pattern "seed" --test-target lib` pass.
- On a probe server with a fresh DB, each of the three Scenarios opens, and `GET /debug/state` shows its starting Objective and the loaded entries that the World note expects. No model call runs for this check.
- `trial.py run`, `trial.py export` and `blind_playtest.py` write the record of each Objective. `python build.py py-tests scripts.tests.test_trial` passes with a test of it, and a test exports a blind pack with it.
- [The World note](../assets/pk-girl-world-note.md) describes the Objectives, the weak points of each timed Trigger and the Triggers that end an Objective.
- The five runs ran, two blind runs at once on two ports at least once, and each pack has its `objectives.json`. Ticket 17's two open items are checked. A short report, a linked asset, compares them with the trials of 2026-12-17, gives the longest stretch with no progress for each, and lists the Objectives that no trial reached.
- The owner picks the longest acceptable stretch with no progress.

## Decisions (owner, 2026-12-18)

The owner accepted these recommendations of the plan review. The numbers are the review's own.

1. Shorten `rosa`, and move each always-on card's `story:` paragraph out of the card (option b). Where the text goes is set by [ticket 16](16-grilling-what-changes-when-the-story-moves-on.md): see the change below.
2. Reword directions 3 and 17 so that they do not name Dustin or Octal. Split the keyed cards by chapter only if the trials show a leak.
3. The premise loses the sentence that starts "Do not push {{user}} through it", with no replacement. The Objectives carry the push now (owner, 2026-12-18, after the plan review).
4. Keep both new timed Triggers, `monika_opens_the_door` and `chadwick_attacks`.
5. A direction may point the way, as the source's hints do (ticket 12, point 9).
6. Keep both inferred pushes and mark them as inferred.
7. No Objective for the epilogue.
8. Objectives 3, 13, 15 and 16 end on a "done when" sentence, not on a Trigger that names one Room.
9. Event Narrations do not add to the count (ticket 14, decision 2).
10. A larger token budget for the trial that starts on the second morning. Check the cost first. It no longer applies: all five runs start at the mall (owner, 2026-12-18, after the plan review). Objectives 9 to 18 wait for a later round.
11. Replaced by the change below: the passive player is a blind playtest.

## Change (owner, 2026-12-18)

The trials run as blind playtests of [ticket 17](17-build-blind-playtests.md). There is one run of each play style (Bartle's Achiever, Explorer, Socialiser and Killer), plus one Autoplay run to compare. The passive Impersonate preset of decision 11 is no longer needed.

## Change (owner, 2026-12-18, ticket 16)

[Ticket 16](16-grilling-what-changes-when-the-story-moves-on.md) decided where the late story text goes:

- The always-on cards of Laurie, Cassie and Monika, the always-on lore entries and the Persona hold only what is true from the first Message. The `story:` text in each card's `scenario` field goes, and so does text about a later chapter in `description` and `secrets` (for example Laurie's bruises from the cellar and Monika's scar). The Persona's `scenario` loses the line about the hunt for R.O.S.A.
- Text that the narrator needs later moves into keyed lore entries that a Trigger loads. A Trigger that names an Objective loads text for that part of the story.
- A Character fact that the story itself shows is dropped. A fact that the story may not show is listed in the World note as a candidate for an author note ([ticket 18](18-grilling-a-card-change-from-a-trigger.md)). This ticket writes no author notes.
- A direction that points at a secret tends to make the narrator reveal it. Keep secrets out of the directions unless the Objective is meant to bring them out.

## Output

The data on a branch, merged after the owner's approval, the changes to `scripts/trial.py`, and the trial report as a linked asset.

## Answer

Resolved on 2026-12-19. The data and the trial script are on the branch `new-worlds/integration`, merged from the slice as `4fc051b5`. They reach `main` when the owner approves the merge of that branch. Merged to `main` on 2026-12-20 as `7108bba1`.

**What was built**
- **Objectives.** `data/worlds/the_pk_girl/objectives.json` holds the 18 Objectives of the sketch. Four end on a `done_by` Trigger and the others on a "done when" sentence. Directions 3 and 17 name neither Dustin nor Octal.
- **Triggers.** Every Trigger names its Objective except the two Saffy scenes, and the old meeting-count conditions are gone. `cassie_taken` and `dinner_knock` name a Region and have a direction for each place. New: the timed `monika_opens_the_door` and `chadwick_attacks`, and the lore-only `laurie_at_ethans_den`, `monika_cooks` and `umbrella_seller_answers`.
- **First-Message truth (ticket 16).** The always-on cards, Jake Calloway's Persona, `plot_outline` and `rosa` hold only what is true from the first Message. [The World note](../assets/pk-girl-world-note.md) lists where each moved fact went and the candidates for author notes.
- **The trial script.** `scripts/trial.py` writes `objectives.json` in each pack, a table in `pack.md`, and the longest stretch with no Objective done in `summary.json` and `compare.md`. The code is in the `export_pack` path, so blind packs carry it too.

**Checks.** `validate-data`, the seed tests and `scripts.tests.test_trial` pass. A probe server with a fresh DB opened the three Scenarios with no model call. They start at Objectives 1, 8 and 14, with the lore that the World note expects.

**Known gap.** The Trigger that loads Monika's shelter lore names Objective 7. So it never loads in `the_second_morning`, which starts at Objective 8.

**The trials.** Four blind playtests and one Autoplay run, 50 Cycles each from the mall, two blind runs at a time on two ports. [The trial report](../assets/pk-girl-objectives-trial-report.md) has the results and a story review of each run. In short:
- The Objectives work only while the story follows the route of the "done when" sentence. No run reached Objectives 6 to 18.
- In every run the narrator replaced The PK Girl's plot with its own villains and places. Two earlier runs with the full plot outline drifted much less. The inferred cause is that the World gives each part of the story a goal but no material.
- The kidnapping fired on time in all four blind runs. The Autoplay player left the mall before it, so it never fired.

**Done when.** Every item is met except the last one. The owner picks the longest acceptable stretch with no progress after the rerun of [ticket 19](19-build-the-pk-girl-material-and-trial-again.md) (owner, 2026-12-19).

**What follows (owner, 2026-12-19).** [Ticket 19](19-build-the-pk-girl-material-and-trial-again.md) gives each part of the story its material from the source. It also adds example dialogue, extends `rosa`, and rewrites the "done when" sentences as story points. Then it runs the five runs again with the story review. [Ticket 20](20-grilling-keep-a-loaded-entry-for-the-rest-of-the-game.md) decides whether an author can keep a loaded entry for the rest of the Game.
