# Build: simplify The PK Girl flow and remove fragile seams

Type: build (AFK)
Status: resolved
Blocked by: [38](38-build-objective-check-respects-needs-and-recent-proof.md), [39](39-build-quantifier-and-options-knowledge-boundaries.md)

## Question

Clean up *The PK Girl*'s World data in one coherent pass so its Objectives, Triggers, Lorebook, and Map work naturally off the happy path. Replace exact-Room Event locks with Region gates, and fix Day-1 stalls and Night-1 patchwork. Convert Day 2 into one freeform Objective with Nudges and optional Events (Option B), and close early-visit and stranger-framing leaks.

## Context

- **Evidence (known, from [Ticket 37](../assets/new-design-playtest-report.md) and the end-to-end flow audit).** Ticket 37 and our review of all 20 Objectives and 25 Triggers surfaced six concrete data seams:
  1. **8 Events locked to exact seeded `room_id`s** (`alarm_and_the_shots`, `saffy_in_the_side_room`, `saffy_and_the_drunks`, `octal_at_the_warehouse`, `laurie_gone_ethan_hurt`, `katryn_on_the_monitor`, `laurie_behind_the_forcefield`, `octal_on_the_roof`) plus orphan load-only `into_the_valley` break whenever the Quantifier creates an `added_*` Room or the Persona takes an alternate route. By contrast, `cellar_rescue` (`region_id: grey_building`) and `chadwick_attacks` (`region_id: research_complex`) held up cleanly.
  2. **Day-1 stalls and wording traps:** `the_bridge_lead` closed early on guesses or sedan tracks in 3 of 5 Games. `alley_east` and `the_grey_building_foyer` did not state that the east window is reachable from the dumpster, causing a 72-Message stall in Socialiser. `bar` in `map.json` named `Gene` and `Samson`. `away_from_the_grey_building` had zero material and zero Nudge suggesting Monika's house (3 of 4 blind Games drifted away). `monika` drifted into a parlor employee in Explorer, and the mall opening felt too chummy with strangers.
  3. **Night-1 patchwork (`monikas_house`):** 4 stacked Triggers caused `monika_opens_the_door` (`after: 3`) to fire at `#58` after Monika had already opened the door at `#51`, and `monikas_bedtime_nudge` (`after: 4, every: 3`) to drag sleeping sisters back downstairs at `#68`.
  4. **Day-2 linear deadlocks:** 6 sequential Objectives (`ethan_and_rosa` → `the_card_in_the_plaza` → `the_cafe` → `the_evening_at_monikas` → `the_night_meeting` → `the_empty_chair`) included two unbacked Region-gated `done_by` bottlenecks (`card_in_the_crowd`, `dinner_knock`), a one-shot Ethan Nudge that let Autoplay stall 19 Messages baking cake, and no companion Nudge if the Persona went into town alone.
  5. **Saffy under-wired:** easy to miss without any cellar/escape Nudge hinting at the side room.
  6. **Early Wautomec Valley navigation leak:** `valley_road`'s `navigation_description` in `map.json` immediately gave away `"You can go east through the hidden pass to the silo"`, and `the_silo` assumed the Day-3 evacuated doorway was already open.
- **Owner decisions (2026-12-20 to 2026-12-21):**
  - Keep `the_bridge_lead` as its own skippable Objective (works naturally under Ticket 38's `current` + immediate-next check) with sharper `done_when` wording.
  - Use **Option B for Day 2**: replace Day 2's rigid 5-step sequence (`ethan_and_rosa` through `the_night_meeting`) with **one freeform Day-2 Objective (`the_second_day`)** driven by soft Nudges and optional location-reactive Events, converging onto `the_empty_chair` (Laurie taken).
  - Keep early Wautomec Valley closed off via neutral `map.json` Room/navigation text (no new early-visit Trigger).
  - Do not add spoiler Scenarios for Chapters 4, 5, or 7 to `world.json`. Keep the 3 existing Scenarios (`an_evening_at_the_mall`, `the_second_morning`, `laurie_is_gone`) wired cleanly to the updated Objectives and Triggers.
- **The branch.** Build on a branch from `new-worlds/integration`, and merge back into it.

## What already exists (known, `new-worlds/integration` at `c6983e3f`)

- **World files:** `data/worlds/the_pk_girl/world.json`, `objectives.json` (20 Objectives), `triggers.json` (25 Triggers), `lorebook.json` (27 entries), `map.json` (10 Regions, 36 Rooms), and `data/characters/the_pk_girl/monika.json`.
- **Validator:** `python scripts/validate_data.py` checks Objective `needs` cycles, Trigger/Scenario Objective references, Scenario `fired_triggers`, and `check_unreachable_keyed_entries` (every keyed Lore entry must be reachable by keyword, Objective `material`, or Trigger `loads`).

## The build

1. **Mall opening & Day-1 fixes (`world.json`, `map.json`, `objectives.json`, `triggers.json`, `lorebook.json`, `monika.json`).**
   - **Strangers & Monika:** In `an_evening_at_the_mall` direction, note that Laurie, Monika, and Cassie are absorbed in their own outing and treat `{{user}}` as a stranger. In `monika.json` (or `world.json` rules), clarify that Monika is a friend and customer at the mall who returns home after the kidnapping, not a parlor worker.
   - **Bridge Bar (`the_bridge_lead`):** Tighten `done_when` so it requires learning where the white helicopter went down (such as the grey office building across from the bar), not a guess or an unrelated car. Remove `Gene` and `Samson` by name from `map.json`'s `bar` description (keep their roles and descriptions, since their names already live in `langston_bridge_bar`).
   - **Grey building entry (`the_small_window`):** State clearly in `map.json`'s `alley_east` and `lorebook.json`'s `the_grey_building_foyer` that the small east window sits just above the dumpster and is easily reachable by climbing onto the dumpster. Add a soft Nudge on `the_small_window` (for example, `after: 4`: Laurie notices the dumpster under the low east window or hears footsteps inside).
   - **Escape & Saffy (`away_from_the_grey_building`):** Add a repeating Nudge (for example, `after: 2, every: 3`) where Laurie suggests getting Cassie to Monika's house—the only place she trusts—so the suggestion comes from Laurie rather than Jake's Options. Add a subtle one-shot Nudge on `away_from_the_grey_building` (or `the_rescue`, `after: 0`) hinting at a muffled thump or half-open door to the cellar side room so attentive players can discover Saffy without making her mandatory.
   - **Cellar `done_when` (`the_rescue`):** Tighten `"Cassie is free."` slightly (for example, `"Cassie is free from the kidnappers in the grey building."`) so an invented off-route scene cannot close it prematurely.
2. **Simplify Night 1 (`monikas_house`).**
   - Move `monikas_guests` onto `monikas_house.material` (alongside `monikas_house_layout`) and remove the duplicate `monika_opens_the_door` (`after: 3`) Event Trigger, since `away_from_the_grey_building` already ends upon reaching safety with Monika.
   - Reword `monikas_bedtime_nudge` (`after: 4, every: 3`) so it adapts to whoever is still awake (if Laurie and Cassie have already gone upstairs, Monika yawns or asks `{{user}}` to turn in for the night) and never walks sleeping Characters back downstairs.
   - Lower `second_morning_backstop` from `after: 10` to `after: 7` or `8` so Night 1 does not drag when the player chats casually.
3. **Redesign Day 2 under Option B (`the_second_day` → `the_empty_chair`).**
   - Replace the 5 linear Day-2 Objectives (`ethan_and_rosa`, `the_card_in_the_plaza`, `the_cafe`, `the_evening_at_monikas`, `the_night_meeting`) with **one freeform Objective `the_second_day`** (`needs: ["monikas_house"]`).
   - Standing direction states Day 2's open situation. Morning has arrived. Laurie wants her hacker friend Ethan to investigate R.O.S.A. Cassie is cooped up and restless to get out to the plaza district. Monika expects everyone back for dinner before evening settles in.
   - **Soft Nudges on `the_second_day` (all declinable):**
     - `laurie_suggests_ethan` (`after: 0`, once, or gentle repeat if still at Monika's house).
     - `cassie_asks_for_plaza` (`after: 3`, once).
     - A companion Nudge (for example, `after: 2` or `every: 4` while outside Monika's): if `{{user}}` heads out into the city alone, Cassie or Laurie insists on coming along rather than sitting idle.
     - `cassie_wants_the_park` (`after: 6`, once).
   - **Optional location-reactive Events on `the_second_day` (NOT `done_by` deadlocks):**
     - `card_in_the_crowd` (`region_id: plaza_district`, `objective: the_second_day`, loads `katryn`, `umbrella_seller`, `the_plaza_crowd`, `the_cafe_meeting`).
     - `dinner_knock` (`region_id: monikas_house`, `objective: the_second_day`, `after: 6` or `7`).
     - `octal_at_the_warehouse` (`region_id: industrial_site`, `objective: the_second_day`, loads `octal`, `katryn`, `saffy`, `the_warehouse_trap`).
   - **Transition into `the_empty_chair` (Day 3 start):** End `the_second_day` either via `done_when` (when the Persona has survived Octal's night trap or night has fallen and dawn of the third day is near) **plus** a Day-2 night backstop Event (`after: 12`–`14`, location-adaptive) if the player skips Katryn completely, advancing cleanly into `the_empty_chair` (`needs: ["the_second_day"]`). Add a Nudge on `the_empty_chair` (`after: 1, every: 3`) pulling the Persona to check on Laurie at Ethan's den if they linger elsewhere.
   - Ensure every Day-2 keyed Lore entry (`ethans_den_work`, `laurie_at_ethans_den`, `the_plaza_crowd`, `the_cafe_meeting`, `monikas_kitchen`, `the_park_with_cassie`, `the_warehouse_trap`) stays reachable via `the_second_day.material`, Day-2 Trigger `loads`, or `lorebook.json` keywords so `validate_data.py` passes with zero unreachable entries.
4. **Move fragile exact-`room_id` Events to `region_id` and delete orphan `into_the_valley`.**
   - **`alarm_and_the_shots` (important region-timing catch):** Because `alley_east`, `street_end`, and `alley_west` all sit inside `region_id: grey_building`, placing `alarm_and_the_shots` on `region_id: grey_building` + `objective: the_small_window` would fire outside on the street before the Persona gets inside. Instead, attach `alarm_and_the_shots` to **`region_id: grey_building` + `objective: the_run`** (`after: 0`), and keep its prose location-adaptive so it fires right after `the_small_window` ends (whether the Persona entered via the east window, the west manhole, or an `added_*` Room).
   - **Location-adaptive outer-room Regions:** `industrial_site` includes `outside_the_site` and `road_at_night`, and `ethans_building` includes `front_of_ethans`. Move `octal_at_the_warehouse` to `region_id: industrial_site` and `laurie_gone_ethan_hurt` to `region_id: ethans_building` (`objective: the_empty_chair`), keeping each prompt location-adaptive so it does not abruptly teleport from the street or doorway.
   - **Complex Events (`research_complex`):** Move `katryn_on_the_monitor` (`region_id: research_complex`, `objective: the_empty_complex`, `after: 0`), `laurie_behind_the_forcefield` (`region_id: research_complex`, `objective: the_empty_complex`, `after: 2`, so the two Events never collide on the same Message), and `octal_on_the_roof` (`region_id: research_complex`, `objective: the_roof`).
   - Move `chadwick` onto `the_switch.material` and delete the orphan `into_the_valley` load-only Trigger.
   - Keep `saffy_in_the_side_room` (`room_id: side_room`, `saffy == 0`) and `saffy_and_the_drunks` (`room_id: street_end`, `saffy >= 1`) cleanly documented—Ticket 39 fixes the Quantifier mislabeling that broke them.
5. **Neutral early Wautomec Valley (`map.json`).**
   - Rewrite `valley_road`'s `navigation_description` so it does not reveal the hidden east pass before Day 3, and make `the_silo`'s static description describe a quiet, sealed concrete silo rather than assuming the Day-3 evacuation commotion (which belongs in `the_valley_approach` / `the_complex_lure` Objective material).
6. **Sync Scenarios (`world.json`).**
   - Update Scenario 2 (`the_second_morning`) so `objectives` is `["the_second_day"]` and `fired_triggers` lists every Day-1 one-shot Event Trigger cleanly.
   - Update Scenario 3 (`laurie_is_gone`) so `fired_triggers` matches the updated Trigger keys (removing deleted `monika_opens_the_door` if listed, keeping `card_in_the_crowd`, `dinner_knock`, `octal_at_the_warehouse`, `laurie_gone_ethan_hurt`, and any Day-2 backstop key).

## Checks

- `python scripts/validate_data.py` passes (zero broken references, zero `needs` cycles, zero unreachable keyed Lore entries).
- `python build.py --no-browser` passes (including seed tests and Vale lint).
- Report includes a clean before/after table of Objectives, Triggers (showing every `room_id` → `region_id` change and deleted Trigger), and Scenario starting lists.
- **Outside check:** Start a probe server on its own port with a fresh database and play 2 Cycles on each of the 3 Scenarios (`an_evening_at_the_mall`, `the_second_morning`, `laurie_is_gone`) on `opencode-go-deepseek-v4.1-flash` (under `$0.05`, inferred). Show from `GET /debug/state` the active Objectives, loaded Lore entries, and pre-fired Triggers at the start of each Scenario.

## Not in scope

- Engine or Rust changes (already handled by [Ticket 38](38-build-objective-check-respects-needs-and-recent-proof.md)).
- Prompt preset changes (already handled by [Ticket 39](39-build-quantifier-and-options-knowledge-boundaries.md)).
- Adding Chapter 4, 5, or 7 Scenarios to `world.json` (rejected as spoilers).
- Full playtest verification round ([Ticket 41](41-task-targeted-verification-across-chapters-1-to-7.md)).

## Failure modes

- **Syncing Scenario `fired_triggers`:** If a Day-2 night backstop Trigger is added (or `monika_opens_the_door` is deleted), Scenario 2 (`the_second_morning`) and Scenario 3 (`laurie_is_gone`) must list the exact matching Trigger keys in `fired_triggers`. `scripts/validate_data.py` checks every key against `triggers.json`.
- **Unreachable Day-2 Lore entries.** Removing 5 Day-2 Objectives can orphan keyed Lore entries if they are not moved onto `the_second_day.material` or Day-2 Trigger `loads`. `scripts/validate_data.py` catches this automatically.
- **Day-2 `the_second_day` ending too early or too late.** If `done_when` is too vague, `Objective check` could end Day 2 after breakfast. If the backstop `after` is too high, a player who skips Katryn could spend 20 Cycles in town. Tune `done_when` to require either surviving Octal's night trap or Day 2's evening ending, paired with a moderate backstop (`after: 12`–`14`).

## Answer

Merged to `new-worlds/integration` as `cb73ec76` (commit `c8c17d35`, verified with `python scripts/validate_data.py` and `python build.py --no-browser`: `296` guardrail and `1372` integration tests passing, zero Vale errors, zero unreachable keyed Lore entries).

- **Objectives (`20` → `16`):** Replaced the 5 sequential Day-2 Objectives with one freeform Objective (`the_second_day`, `needs: ["monikas_house"]`, `the_empty_chair` needs `["the_second_day"]`). Added stranger framing to `an_evening_at_the_mall`, clarified Monika's clinic role in `monika.json`, tightened `the_bridge_lead` and `the_rescue` `done_when`, placed `monikas_guests` on `monikas_house.material`, and placed `chadwick` on `the_switch.material`.
- **Triggers (`25` → `29`):** Moved 6 fragile exact-`room_id` Events (`alarm_and_the_shots` on `the_run`, `octal_at_the_warehouse`, `laurie_gone_ethan_hurt`, `katryn_on_the_monitor`, `laurie_behind_the_forcefield` at `after: 2`, and `octal_on_the_roof`) onto `region_id` with location-adaptive prose. Deleted duplicate `monika_opens_the_door` and orphan `into_the_valley`. Added `dumpster_below_window`, `side_room_sound`, `laurie_suggests_monikas`, `companion_tags_along`, `second_night_backstop` (`after: 13`), and `check_on_laurie_at_ethans`. Tuned `second_morning_backstop` to `after: 8` and reworded `monikas_bedtime_nudge`.
- **Map & Scenarios:** Removed `Gene` and `Samson` from `map.json`'s `bar`, clarified the dumpster below the east window in `alley_east` and `the_grey_building_foyer`, neutralized `valley_road` and `the_silo` for early visits, and synced Scenarios 2 (`the_second_day`, 5 Day-1 `fired_triggers`) and 3 (`where_is_the_base`, 11 `fired_triggers`).
- **Outside check (3-Scenario 2-Cycle probe on `deepseek-v4.1-flash`, fresh DB, `$0.028` total):**
  - `an_evening_at_the_mall`: `current: ["an_evening_at_the_mall"]`, `0` done, `0` `objective_check` calls during the `done_by` opening, `fired_triggers: ["cassie_wants_ice_cream"]`.
  - `the_second_morning`: `current: ["the_second_day"]`, `8` done, `loaded_entries: {"characters": {"ethan": 0}}`, all 5 Day-1 one-shot Triggers pre-fired.
  - `laurie_is_gone`: `current: ["where_is_the_base"]`, `10` done, `loaded_entries: {"characters": {"ethan": 0}, "lore": {"pk_powers": 0, "umbrella_seller": 0}}`, all 11 Day-1/Day-2/Day-3-start one-shot Triggers pre-fired.
