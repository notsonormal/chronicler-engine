# Build: The PK Girl grey-building entry, capture fail-forward, and companion gates

Type: build (AFK)
Status: claimed
Blocked by: —

## Question

Fix the Chapter 1–2 grey-building deadlock and accidental companion-presence gates in *The PK Girl* exposed by live hand play on 2026-12-21. Also record the narrow authoring caution in [notes-for-writing-a-world.md](../assets/notes-for-writing-a-world.md).

## Context

- **Origin (known, live Game `The PK Girl — 21 Dec 2026 (1)` in `db/chronicler_3000.db` at `5b94a085`, plus grilling on 2026-12-21).** Following offered Options (`25/25`), the Persona told Laurie to wait by the motorcycle and climbed through the east alley window alone (`#32`–`#37`). From `#37` through `#51` (surrender and capture in an invented windowless office), the Game deadlocked:
  1. `the_small_window` (`done_when: "{{user}} and Laurie have got into the grey building."`) never closed because Laurie stayed outside. All eight `Objective check` calls accurately returned `false`.
  2. Because `the_small_window` stayed `current`, `the_run` never started, `the_alarm_chase` (copy room hatchway and west-alley manhole) never loaded, and `alarm_and_the_shots` never fired.
  3. Meanwhile, `the_grey_building_foyer` already ended with *"Unauthorized entry through the window trips a loud building-wide alarm, bringing armed officers running with instructions to shoot"*, so the narrator tripped the alarm from lore text alone and improvised a dead-end locked stairwell and upstairs interrogation office.
  4. Even if `the_small_window` had closed, `the_run`'s `done_when` (`"{{user}} and Laurie have got away from the guards and found the way down to where Cassie is held."`) stalls if Laurie is separate or if a passive player surrenders to guards.
- **Earlier trials showed the same split (known).** Three of five Scenario 1 trials entered the grey building without Laurie: Round-2 `S1 Achiever` wandered for 18 Messages and escaped only because of a stale false-positive `"yes"` in `Objective check` (now tracked in [ticket 44](44-grilling-guard-against-stale-objective-check-quotes.md)). Round-1 `Achiever` and `Explorer` escaped only because the narrator spontaneously dropped Laurie through the window on the next Message.
- **Original game check (`~/.local/share/chronicler-evidence/new-worlds/pk-girl-decoded.txt`, `T509` l.64034 and `Officers shooting` l.185081, known).** In the source game, Laurie lands right beside the player in the foyer a moment after climbing through the window. One foyer security officer rushes them, turns at a banging front door, and trips over his chair. Laurie pulls the player into the hall, and only then do the alarm and pursuing officers' gunshots begin (not *"swarms with armed officers converging from multiple directions"*).
- **Owner decisions settled on 2026-12-21 (grilling):**
  - World authoring only — no engine changes.
  - Keep `done_when` hidden from the narrator, and do **not** add a blanket rule that `direction` must always actively push every clause of `done_when` (some Objectives should stay hard to earn rather than pushy).

## What already exists (known, `5b94a085`)

- `data/worlds/the_pk_girl/objectives.json`: `the_chase` (lines 9–19), `the_bridge_lead` (lines 20–30), `the_small_window` (lines 31–41), `the_run` (lines 42–52), `the_rescue` (lines 53–63), `away_from_the_grey_building` (lines 64–73), `the_sunset` (lines 166–176).
- `data/worlds/the_pk_girl/lorebook.json`: `the_grey_building_foyer` (lines 130–135) and `the_alarm_chase` (lines 136–141).
- `data/worlds/the_pk_girl/triggers.json`: `alarm_and_the_shots` (lines 34–45), `laurie_breaks_down` (lines 46–53), `cellar_rescue` (lines 54–62).
- `data/worlds/the_pk_girl/world.json`: Scenarios 2 and 3 reference `alarm_and_the_shots` in `fired_triggers` (lines 41 and 59) — keep all Objective, Trigger, and Lore keys unchanged.
- `work/wayfinder-maps/new-worlds/assets/notes-for-writing-a-world.md`: `Authoring rules for Objectives, nudges, and hidden powers` (lines 326–339) and `Observed in Chronicler play` (line 463).

## The build

1. **Remove duplicate alarm lore and dial back guard intensity in `data/worlds/the_pk_girl/lorebook.json`:**
   - In `the_grey_building_foyer`, remove the final sentence about unauthorized window entry tripping a loud building-wide alarm and bringing armed officers running with instructions to shoot, so `alarm_and_the_shots` owns the alarm beat.
   - In `the_alarm_chase`, replace *"swarms with armed officers converging from multiple directions"* with pursuing security officers behind them (matching the foyer officer and backup in the source), keeping urgency without making escape feel impossible.
   - In `the_alarm_chase`, add concise static background for capture/cornering: security officers do not run upstairs interrogations in this temporary holding site — if they corner intruders, Laurie tries to pull `{{user}}` free (or disrupts them if she was separate), and anyone who actually surrenders or is captured is hauled straight down to the cellar where the kidnappers hold Cassie.
2. **Fix `the_small_window`, `the_run`, and `alarm_and_the_shots`:**
   - In `data/worlds/the_pk_girl/objectives.json`:
     - Update `the_small_window`'s `direction` to state that Laurie refuses to let `{{user}}` go into the grey building alone for Cassie and insists on coming right behind `{{user}}`.
     - Change `the_small_window`'s `done_when` to `"{{user}} has got into the grey building."`
     - Update `the_run`'s `direction` so it keeps the chase toward the copy room hatchway or west-alley manhole first, while noting that guards haul captured intruders straight down to the cellar rather than holding them upstairs.
     - Relax `the_run`'s `done_when` so reaching the cellar — whether by escaping the guards to the way down or by being hauled down to where Cassie is held — ends `the_run` and allows `cellar_rescue` to fire (removing `"{{user}} and Laurie"` and `"got away from the guards"` as hard blockers).
   - In `data/worlds/the_pk_girl/triggers.json`:
     - Rewrite `alarm_and_the_shots` so it handles both cases naturally. If Laurie entered with `{{user}}`, she grabs `{{user}}`'s arm toward the hall as before. If `{{user}}` entered alone and told her to wait outside, she drops through the window or bursts in right behind `{{user}}` as the alarm starts. Keep the foyer officer tripping over his chair and shots pursuing from behind rather than a full swarm.
     - Check `cellar_rescue` (`triggers.json`, lines 54–62) so it still reads smoothly if `{{user}}` and Laurie were hauled down to the cellar by guards (or if Laurie slipped in right behind a captured `{{user}}`).
3. **Audit all 16 Objectives in `data/worlds/the_pk_girl/objectives.json`:**
   - Relax `the_chase`'s `done_when` from `"{{user}} and Laurie..."` to `"{{user}}..."` (for example, `"{{user}} has reached Langston Bridge and lost the white helicopter's trail."`).
   - Relax `the_bridge_lead`'s `done_when` from `"{{user}} and Laurie..."` to `"{{user}}..."` (matching solo entry into the bar).
   - Keep `away_from_the_grey_building` (`"{{user}}, Laurie and Cassie..."`) and `the_sunset` (`"{{user}} and Laurie..."`) as group outcomes.
   - Review the remaining 10 Objectives (`an_evening_at_the_mall`, `the_rescue`, `monikas_house`, `the_second_day`, `the_empty_chair`, `where_is_the_base`, `the_valley_road`, `the_empty_complex`, `the_switch`, `the_roof`) and confirm in the Answer that none has an accidental companion-split or dead-end capture gate.
4. **Update `work/wayfinder-maps/new-worlds/assets/notes-for-writing-a-world.md`:**
   - Under `Authoring rules for Objectives, nudges, and hidden powers` (`One plain done_when`), add a narrow caution: avoid accidental extra requirements in `done_when` (such as naming a companion when the player can naturally split from them, or requiring "got away from guards" when capture is plausible) unless the World actually intends to gate on them. Do not turn this into a blanket rule that `direction` always pushes every clause of `done_when`.
   - Under `Observed in Chronicler play`, add a short entry citing the 2026-12-21 grey-building solo-entry and capture deadlock (plus the duplicate-alarm lore entry) and the fix.

## Checks

- `python scripts/validate_data.py`
- `python build.py clippy` (includes Vale prose check on `notes-for-writing-a-world.md` and `validate-work-records`)
- `python build.py test-pattern "the_pk_girl" --test-target bootstrap`
- **Outside check (live probe, target under `$0.08`):** Start a probe server on a fresh database (so the edited World seeds cleanly), create a Scenario 1 Game (`the_pk_girl`, `jake_calloway`), and drive a short guided run (using `/guide` to reach the east alley quickly, then testing solo window entry without Laurie and surrendering to guards during `the_run`). Verify via `GET /debug/state` and the story log that:
  1. Entering the grey building alone closes `the_small_window`, promotes `the_run`, loads `the_alarm_chase`, and fires `alarm_and_the_shots` once with Laurie joining straight behind `{{user}}`.
  2. Surrendering to guards during `the_run` fails forward to the cellar (closing `the_run` and firing `cellar_rescue`) instead of stalling in an upstairs room.

## Not in scope

- Engine changes to Objectives, Triggers, Quantifier, or `PromptAssembler` (owner decided World authoring only). Stale `Objective check` quotes stay in [ticket 44](44-grilling-guard-against-stale-objective-check-quotes.md).
- Day 2–3 data seams ([ticket 46](46-build-the-pk-girl-round-2-data-polish.md)) and PK powers `secrets`/reveal framing ([ticket 47](47-build-the-pk-girl-pk-powers-secrets-and-reveal.md)).
- Renaming any Objective, Trigger, Lore, Region, or Room key.

## Failure modes

- **Renaming a key breaks `world.json`, `triggers.json`, or `objectives.json`.** Keep all keys (`the_chase`, `the_bridge_lead`, `the_small_window`, `the_run`, `the_grey_building_foyer`, `the_alarm_chase`, `alarm_and_the_shots`, `cellar_rescue`) unchanged.
- **Capture fail-forward shortcuts the chase when the player wants to run.** Keep `the_run` and `the_alarm_chase` focused on escaping toward the copy room hatchway or west-alley manhole first. Use the cellar haul-down only when `{{user}}` actually surrenders or gets caught.
- **Over-broad authoring rule makes future Worlds pushy.** Keep the `notes-for-writing-a-world.md` note scoped to accidental `done_when` gates, preserving room for hard or earned Objectives.
