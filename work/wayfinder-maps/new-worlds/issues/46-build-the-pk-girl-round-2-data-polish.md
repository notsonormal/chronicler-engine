# Build: The PK Girl Round-2 data polish

Type: build (AFK)
Status: resolved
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

## Answer

Completed on 2026-12-21 on `new-worlds/46-pk-girl-data-polish`. Only World data of The PK Girl changed (`data/worlds/the_pk_girl/`: `lorebook.json`, `map.json`, `objectives.json`, `triggers.json`, `world.json`). No engine code and no Character card changed. Ticket 47's PK text is kept.

**Changes per item (known):**
1. **Chadwick.** The `chadwick` lore entry now says "He is a dangerous, powerful PK user, not a clerk or a technician: a glare from him drives blinding pain into a target's skull and knocks things from a grip." The source's "possesses no mean powers" is a litotes. The `chadwick_attacks` Trigger adds "He attacks with his own power, a glare that drives blinding pain into {{user}}'s skull." Katryn still swings the fire extinguisher.
2. **Gammex naming.** Region `industrial_site` is now "Gammex Industrial Site", and its Rooms are "Gammex Industrial Site: Outside", "…: Warehouse" and "…: Road at Night". No Region or Room id changed.
3. **Day-2 Triggers.**
   - `dinner_knock`: `after` goes from 7 to 14, and the prompt adds "If the story is still in an earlier scene, close it in a line first."
   - `second_night_backstop`: `after` goes from 13 to 26. The prompt lets a running scene (such as Octal's trap at the Gammex Industrial warehouse) finish first, and has Laurie part from {{user}} to go to Ethan's den if she was with him. I inferred the numbers from Round-2 Message counts, at about one Narration per two Messages. 26 is reachable inside a 40-Cycle run.
   - `companion_tags_along`: it now reads "Only if {{user}} has headed out into Rittersburg truly alone, away from Monika's house and with none of Laurie, Cassie or Monika beside him, …".
   - `the_empty_chair` direction: "Laurie went on to Ethan's den to wait, leaving {{user}} behind if she had been with him."
   - `check_on_laurie_at_ethans`: it handles the case where Laurie was at {{user}}'s side when the night began and has gone on ahead.
4. **Cellar, Saffy, valley, epilogue.**
   - `side_room_sound` now names a bound young woman (Saffy Lee, a stranger to {{user}}) trying to make herself heard.
   - The `the_cellar_fight` lore says the woman tied in the side room is a stranger, Saffy Lee, whose name {{user}} learns when she gives it or the story shows it.
   - `ethans_den_work`: "The hack finds only that link into R.O.S.A.'s network. The base's whereabouts come from the umbrella seller on the third day."
   - `the_valley_approach` lore: "Katryn greets {{user}} and points him on; {{user}} sees the inside for himself, room by room."
   - `laurie_behind_the_forcefield`: it settles a running scuffle first, and Laurie now cries "{{user}}, we cannot stay!", pleading to be taken out of there with him. The source has Laurie say "we cannot stay!" (decoded line 197317).
   - `the_complex_lure` and `the_switch` have Laurie urge {{user}} to hurry and get her out.
   - `the_sunset` direction: Laurie stays at {{user}}'s side after the roof, and they head home together.
5. **Starting acquaintances.** `the_second_morning` adds "You know Laurie, Cassie and Monika by name now." `laurie_is_gone` adds "You know Laurie, Cassie, Monika and Ethan, and you have met Katryn, who gave you her name in the cafe, and Octal, who gave you his at the warehouse." Both are positive lists. A closing clause such as "you know no one else" would be false on some real routes (Dustin, Gene and Samson at the bar, Aileen at the mall, Saffy, Bengte).
6. **One end state per `done_when`.**

| Objective | `done_when` | Decision and reason |
|---|---|---|
| `the_small_window` | "Laurie is inside the grey building with {{user}}." | Rewritten. It names the moment both are inside. Round 2 ended it early on Jake's solo climb. |
| `the_run` | "{{user}} and Laurie have found the hatchway or the manhole that leads down to the cellar where Cassie is held." | Rewritten. "Got away from the guards" is dropped, because finding the way down is the escape. The data and the source use both ways down, so I name both. |
| `away_from_the_grey_building` | "Laurie and Cassie are with {{user}} at Monika's house." | Rewritten. Leaving the building and arriving can be a city ride apart. |
| `the_valley_road` | "{{user}} has got inside R.O.S.A.'s base." | Rewritten. The doorway is open, so "found" and "got in" are one walk. |
| `the_chase`, `the_bridge_lead`, `the_rescue`, `monikas_house`, `the_empty_chair`, `where_is_the_base`, `the_empty_complex`, `the_roof` | unchanged | One end state each. |
| `the_second_day` | unchanged, "or" kept on purpose | Two routes to one end (Day 2 is over). Either quote is right, and neither can be early. |
| `the_switch` | unchanged | The one switch drops the field and frees Laurie in the same act. |
| `the_sunset` | unchanged | Laurie and {{user}} watch it together on the roof. |

No Objective was split, so no `needs`, `done_by` or Nudge key changed.

**Accepted effect (known).** `laurie_is_gone` names Katryn and Octal, so their keyed cards load at Message 0 of Scenario 3 (the probe's `/debug/state` shows `ethan`, `katryn` and `octal` loaded). The names stay: Jake has met both, so the Narrator should have their cards, and hiding context to steer the model is out of scope (decision 53).

**Checks (known):**
- **Probe (port 19455, fresh database, stopped and removed afterwards):**
  - Round 1 played Scenario 1 for 1 Cycle and Scenarios 2 and 3 for 2 Cycles each. All three Games loaded cleanly with 0 failed calls, with the new Room names and opening sentences in the prompts. Cost about $0.0133 list cost.
  - Round 2 played Scenario 3 for 1 Cycle after the review edits. It loaded cleanly with the new opening, 0 errors, cost about $0.0025.
  - Total about $0.0158, under the $0.03 cap.
  - The keyed `chadwick` text did not load in 2 Cycles, so I confirmed it in the seeded database.
  - Evidence: `~/.local/share/chronicler-evidence/new-worlds/ticket-46/` and its `round2/` folder.
- **Gate:** `python scripts/validate_data.py`, `python build.py --no-browser` and the full `python build.py` all pass (296 guardrail, 1376 integration and 13 browser tests). Log: `logs/build_20261221_133614_498107.log` in the `nw-46` worktree.

**Still open or unproven in play:**
- None of the new Trigger and Nudge wording has play evidence beyond the 1 to 2 Cycle load checks. That covers `dinner_knock` and `second_night_backstop` timing (`after: 14` and `26`), the "close the earlier scene first" lines, `companion_tags_along`, the Ethan hack without "Wautomec Valley", Katryn on `valley_road`, Laurie staying with Jake after the roof, and the forcefield scene not colliding with a lunge. A long Day-2 run would show that the backstop stays reachable inside 40 Cycles.
- `companion_tags_along` still needs the engine "no companions present" Trigger condition, which is in the map's Not yet specified. Wording lowers the nagging, but the nudge still shows.
- The eval fixtures under `scripts/eval/cases/` are frozen snapshot cases and were not touched.
