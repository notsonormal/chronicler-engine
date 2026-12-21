# Build: The PK Girl Round-2 data polish

Type: build (AFK)
Status: claimed
Blocked by: [47](47-build-the-pk-girl-pk-powers-secrets-and-reveal.md)

## Question

Fix the concrete World-data seams in *The PK Girl* surfaced by the Round-2 playtests ([ticket 41](41-task-targeted-verification-across-chapters-1-to-7.md)), excluding PK powers `secrets` and reveal framing (handled in [ticket 47](47-build-the-pk-girl-pk-powers-secrets-and-reveal.md)).

## Context

- **Origin (known, Round-2 playtest, 2026-12-21).** See [Round-2 report](../assets/new-design-playtest-report-round-2.md) and [HTML overview](../assets/pk-girl-round2-overview.html) (Issues 5 and 6), plus remaining Scenario 2 and 3 scope from [one-off issue 108](../../../issues/pending/108-bug-a-game-does-not-say-whom-the-persona-knows-at-its-start.md).
- **What broke in Round 2 (known):**
  1. `chadwick` lore entry says `"He has no mean powers of his own"` (litotes). `deepseek-v4.1-flash` misread it as `"no powers"` and wrote him as a rumpled clerk with a screwdriver (`S3 Autoplay #34–#39`).
  2. `map.json` names Region `industrial_site` `"Industrial Site"` and its three Rooms `"Industrial Site: Outside"` (`outside_the_site`), `"Industrial Site: Warehouse"` (`warehouse`), and `"Industrial Site: Road at Night"` (`road_at_night`), while Katryn's dialogue and lore call it `"Gammex Industrial"`. `S2 Explorer #48` created `added_gammex_industrial`, which would miss `octal_at_the_warehouse` (`region_id: "industrial_site"`).
  3. Day-2 Trigger timings misfired. `dinner_knock` (`after: 7`) fired during breakfast in `S2 Autoplay #17`. `second_night_backstop` (`after: 13`) fired mid-escape in `S2 Autoplay #30`. `companion_tags_along` fired 8 times in `S2 Autoplay` and 3 times in `S2 Explorer` while companions were already present.
  4. Cellar and valley lore seams appeared. `S1 Achiever #47` named the unnamed cellar captive `"Katryn"`, loading her Day-2 card. `S1 Socialiser #85` repurposed `side_room_sound` into a kidnapper radio instead of Saffy. `S2 Explorer #62` leaked `"Wautomec Valley"` during Ethan's hack, firing `rosa_complex` early (`#64`), and `#80–#84` had Katryn volunteering complex interior details on `valley_road`.
  5. Narrative continuity seams appeared. `S2 Autoplay #66–#84` kept Laurie with Jake on Kestrel Street, contradicting `the_empty_chair` and `check_on_laurie_at_ethans`. `S3 Autoplay #40` (`laurie_behind_the_forcefield`) collided with Chadwick's `#39` lunge. `S3 Autoplay #79` sent Jake home alone without Laurie.
  6. Scenarios 2 (`the_second_morning`) and 3 (`laurie_is_gone`) do not yet explicitly state whom Jake already knows at their start ([issue 108](../../../issues/pending/108-bug-a-game-does-not-say-whom-the-persona-knows-at-its-start.md)).

## What already exists (known, `new-worlds/integration@2f6517c9`)

- `data/worlds/the_pk_girl/lorebook.json` (`chadwick`, `rosa_complex`, cellar and valley material entries).
- `data/worlds/the_pk_girl/map.json` (Region `industrial_site` with Rooms `outside_the_site`, `warehouse`, `road_at_night`, plus `valley_road` and `side_room`).
- `data/worlds/the_pk_girl/triggers.json` (`dinner_knock`, `second_night_backstop`, `companion_tags_along`, `side_room_sound`, `check_on_laurie_at_ethans`, `laurie_behind_the_forcefield`).
- `data/worlds/the_pk_girl/objectives.json` (`the_second_day`, `the_empty_chair`, `the_sunset`).
- `data/worlds/the_pk_girl/world.json` (Scenarios 2 and 3 opening text).

## The build

1. **Plain language for Chadwick:** Rewrite `chadwick`'s lore entry in `lorebook.json` so it states plainly that he is a dangerous, powerful psychokinetic rather than using `"no mean powers"`.
2. **Align Gammex Industrial naming:** Rename the Region `industrial_site` and its three Rooms (`outside_the_site`, `warehouse`, `road_at_night`) in `map.json` to include `"Gammex Industrial"` (for example, `"Gammex Industrial Site: Outside"`, `"Gammex Industrial Site: Warehouse"`, `"Gammex Industrial Site: Road at Night"`) while keeping all existing Region and Room IDs unchanged.
3. **Tighten Day-2 Trigger timings and Nudges:**
   - Adjust `dinner_knock` and `second_night_backstop` `after` thresholds and wording so they do not override morning scenes or mid-escape action.
   - Reword `companion_tags_along` so it explicitly says "if Jake is alone without Laurie, Cassie, or Monika". This stops it from nagging when a companion is already present. Note in the Answer if a dedicated engine `"no companions"` condition is still needed.
   - Reword `the_empty_chair` / `check_on_laurie_at_ethans` so it handles the case where Laurie stayed with Jake instead of staying at Ethan's.
4. **Tighten cellar, Saffy, valley, and epilogue seams:**
   - Clarify `side_room_sound` so the sound clearly comes from a trapped young woman (Saffy) behind the side door, not a radio, and note in cellar material that the unnamed cellar captive is not Katryn.
   - Guard Ethan's hack material so he finds the R.O.S.A. link without naming `"Wautomec Valley"` before Day 3, and clarify `valley_road` / Katryn arrival notes so Katryn does not dump the complex's full interior layout on the road.
   - Clarify `laurie_behind_the_forcefield` and `the_sunset` direction so Laurie stays with Jake after the roof escape.
5. **Scenarios 2 and 3 starting acquaintances:** Add one clear sentence to the opening text of `the_second_morning` and `laurie_is_gone` in `world.json` naming whom Jake already knows at that point (closing the remaining *The PK Girl* gap in [issue 108](../../../issues/pending/108-bug-a-game-does-not-say-whom-the-persona-knows-at-its-start.md)).

6. **One end state per `done_when` (from [ticket 44](44-grilling-guard-against-stale-objective-check-quotes.md), owner 2026-12-21).** Decision 32 of [ticket 21](21-grilling-how-a-story-moves-on.md) says a `done_when` is one plain sentence that states one outcome. Two outcomes that can happen far apart become two Objectives.
   - Rewrite `the_small_window`'s `done_when` ("{{user}} and Laurie have got into the grey building.") to name the moment both are inside, for example "Laurie is inside the grey building with {{user}}." In Round 2, `S1 Achiever` call 71 ended it early by quoting Jake's climb in alone at `#35`.
   - Check the other `done_when` sentences of `objectives.json` the same way. Candidates with two outcomes joined by "and" (known, `objectives.json` at `new-worlds/integration@15f0c735`): `the_run` ("got away from the guards and found the way down"), `away_from_the_grey_building` ("escaped the grey building and reached safety with Monika") and `the_valley_road` ("found R.O.S.A.'s base and got in"). For each, either rewrite it to one end state, or keep it and say in the Answer why its two parts cannot happen far apart. Split an Objective only when one sentence cannot name the end state. A split changes `needs`, Triggers' `done_by`, and Nudges that name the key.

## Checks

- `python scripts/validate_data.py` and `python build.py clippy`.
- `python build.py test-pattern "the_pk_girl" --test-target bootstrap` (or `python build.py integration`).
- **Outside check:** Start a probe server with a fresh database and verify `GET /debug/state` on Scenarios 1, 2, and 3, plus play 2 Cycles on Scenario 2 and Scenario 3 (under `$0.03`) confirming the updated Room name, Chadwick lore text, and opening acquaintance lines load cleanly.

## Not in scope

- PK powers `secrets` fields and reveal beat organization ([ticket 47](47-build-the-pk-girl-pk-powers-secrets-and-reveal.md)).
- Engine changes to Quantifier or Triggers ([ticket 45](45-build-fix-quantifier-event-room-lag-and-added-room-region.md)).
- Jerrick and Josie ([ticket 13](13-grilling-jerrick-and-josie.md)).

## Failure modes

- **Renaming Region or Room IDs breaks Triggers or Scenarios.** Keep Region ID `industrial_site` and Room IDs `outside_the_site`, `warehouse`, and `road_at_night` unchanged, editing only display names and descriptions.
- **Over-delaying `dinner_knock` or `second_night_backstop` stalls Day 2.** Keep `second_night_backstop` reachable well within a 40-Cycle Day-2 run.
