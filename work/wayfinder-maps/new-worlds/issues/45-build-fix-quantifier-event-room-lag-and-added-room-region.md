# Build: fix Quantifier Event-room lag and dynamic Room region inheritance

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Fix three Quantifier state bugs found in Round-2 playtests. These are Event-Narration room lag, dynamic `added_*` Room region inheritance, and remote Characters marked physically present.

## Context

- **Origin (known, Round-2 playtest, 2026-12-21).** See [Round-2 report](../assets/new-design-playtest-report-round-2.md) and [HTML overview](../assets/pk-girl-round2-overview.html) (Issues 4 and 6):
  1. **Event-Narration room lag:** After Event Narrations that move the Persona to a new Room, the Quantifier left `current_room_id` on the prior Room until the next turn (`S1 Socialiser #70` and `#77`, and `S3 Autoplay #49` `octal_on_the_roof` stayed in `detainment` until `#50`).
  2. **Dynamic `added_*` `region_id` cascade:** One wrong or stale canonical Room causes every subsequent `added_*` Room to inherit the wrong `region_id`. In `S2 Autoplay #62`, mis-tagging Ethan's couch as Monika's `living_room` cascaded `region_id: monikas_house` onto four Kestrel Street Rooms. In `S2 Explorer #30`, staying in `cafe` gave `added_monikas_house_hallway` and `added_gammex_industrial` `region_id: plaza_district`. In `S1 Achiever #87–#89`, Rooms back at the grey building and Verity Street inherited `monikas_house`.
  3. **Monitor/remote Character presence:** In `S3 Autoplay #35`, the Quantifier added `katryn` to `characters_present` while she only spoke over a security monitor, and at `#52` dropped `katryn` when the Input omitted her.

## What already exists (known, `new-worlds/integration@2f6517c9`)

- `attempt_movement` in `src/domain/model/utils/game_rules.rs:320-332` creates dynamic Rooms via `let region_id = state.current_region_id(map).map(str::to_string); add_room(state, map, destination, description, region_id)`.
- `Job::generate` (`src/application/pipeline/job.rs:440-443`) runs `analyse` (Quantifier + Objective check) and `update_state` after both normal and Event Narrations (`Kind::Event`).
- `QuantifierPromptBuilder` (`src/application/agents/quantifier/prompt.rs`) builds `<CurrentRoom>`, `<AvailableRooms>`, `<AvailableCharacterIds>`, `<PreviousCharactersPresent>`, and `<RecentHistory>` using `data/prompt_presets/quantifier/default.json`.
- `added_rooms_tests.rs:191` pins the current `region_id` inheritance behaviour.

## The build

1. **Diagnose Event-Narration room lag** from stored Round-2 calls (`S1 Socialiser #70/#77`, `S3 Autoplay #49`): inspect what `<CurrentRoom>` and `<RecentHistory>` the Quantifier received on those `Kind::Event` calls, and fix either the prompt context or Event-Narration state sequencing so the Quantifier sees and records the move on the Event Narration itself.
2. **Fix dynamic `added_*` Room `region_id` assignment:**
   - Stop blindly inheriting `previous_room.region_id` when the Quantifier's new destination clearly moves to a different area or matches a known Region.
   - Evaluate whether the Quantifier should also receive `<AvailableRegions>` (or match a Region ID when creating a new Room, returning `null` when outside any defined Region) so `added_*` Rooms get an explicit Region instead of inheriting a stale one.
   - Update `game_rules.rs`, `added_rooms.rs`, `quantifier/default.json`, and `docs/specs/triggers.md` / `docs/diataxis/reference/`.
3. **Clarify physical presence vs. remote contact** in `data/prompt_presets/quantifier/default.json`: a Character speaking only through a monitor, phone, or intercom is not physically present in `characters_present`.
4. **Update tests** in `added_rooms_tests.rs`, `game_rules_tests.rs`, `quantifier/` unit tests, and `scripts/tests/test_eval_*.py` if the Quantifier response shape changes.

## Checks

- `python build.py clippy` and `python build.py integration`.
- **Outside check:** Replay the failing Round-2 Quantifier cases (`S1 Socialiser #70/#77`, `S2 Autoplay #62`, `S2 Explorer #32/#48`, `S3 Autoplay #35/#49`) against `opencode-go-deepseek-v4.1-flash` (under `$0.02`) and show the before/after `room_id`, `region_id`, and `characters_present` outputs.

## Not in scope

- Changing Quantifier to read the narrator's full history (ruled out by decision 34).
- Adding new canonical Rooms to *The PK Girl* (handled in [ticket 46](46-build-the-pk-girl-round-2-data-polish.md)).

## Failure modes

- **Clearing `region_id` on valid in-Region dynamic Rooms breaks `region_id` Triggers.** Verify that dynamic sub-rooms created inside the grey building or Monika's house still receive the right `region_id` while cross-town jumps do not inherit the old Region.
- **Extra Quantifier output fields raise refusal rate.** Keep any new JSON field optional and default cleanly when omitted or `null`.

## Answer

Built on `new-worlds/45-quantifier-room-fixes`. The gate `python build.py` (with the browser tier) passes: `296` guardrail tests, `1388` integration tests and `13` browser tests, zero failures. Bugs 1 and 2 are fixed. **Bug 3 (remote Characters) is not fixed**: the replay showed that the rule hurts, so the Quantifier preset carries no such rule.

### Root causes and fixes

1. **Event-room lag (known).** `game_rules::apply` skipped movement for every `Kind::Event` generation. The Quantifier saw the right `<CurrentRoom>` and answered right, and the engine threw the movement away. Stored answers: `S1 Socialiser #77` answered `cellar_main` and the state stayed in `added_grey_building_hatch_shaft`. `S3 Autoplay #49` answered `top_of_the_silo` and the state stayed in `detainment`. The fix applies the movement of an event Narration like that of any Narration, and the event Narration shows its room header next to its event header.
   - **Owner decision, 2026-12-21:** Retrigger, an event Retry and a Draft used on an event Narration move the player too. The specs had pinned "no movement". The owner said this of event moves: "we should be able to trust the quantifier". The coordinator took it to cover these three actions, told him so, and he did not object. Specs and tests changed: retrigger 2 and 10, swipe_new 11 (and invariant I.6), rewrite 16, actions 44, story_log 28, swipe_new 32.
2. **Region cascade (known).** `attempt_movement` always gave a new added Room the Region of the Room that the Persona left, and the Quantifier never saw Regions. One wrong tag spread to every later Room. The fix gives the Quantifier `<AvailableRegions>` and a `region` attribute on each `<Room>`. The answer may carry an optional `new_room_region`: a Region id, or `null` for no Region. A missing, blank, non-string or unknown value falls back to the Region of the Room that the Persona left, and an unknown id logs a warning. The Room form of the player still inherits. `MapDef::rooms_with_region()`, `AddedRoomRegion` and `added_room_region_id` carry this, and the eval copy `scripts/eval/quantifier.py` reads the new field.
3. **Remote Characters (known cause, no fix).** The first replay of a rule "a Character only heard or seen through a monitor, phone, radio or intercom is not in the room" fixed `S3 Autoplay #35`, but made `#49` worse (see the tallies). A softened rule ("a Character who stands in the room is present, whatever the medium of their speech") was no better. The preset has no remote-presence rule. A later ticket can try framing in state, for example a marker on the Character, instead of a rule.

### Replay (`opencode-go-deepseek-v4.1-flash`, low reasoning, one call per case)

"After" is the new prompt's answer run through a Python copy of the movement and Region rules (`tmp/replay_nw45.py`, not committed). The rules at that time included the first remote-Character rule.

| case (call) | before: room / region / characters_present | after: room / region / characters_present |
|---|---|---|
| S1 Socialiser #70 | security_check / grey_building / [laurie] | added_grey_building_long_hall / grey_building / [laurie] |
| S1 Socialiser #77 | added_grey_building_hatch_shaft / grey_building / [laurie, cassie] | cellar_main / grey_building / [laurie, cassie] |
| S2 Autoplay #62 | living_room / monikas_house / [ethan, laurie, monika, cassie] | the same |
| S2 Explorer #32 | added_monikas_house_hallway / plaza_district / [cassie] | added_monika_s_house_hallway / monikas_house / [cassie] |
| S2 Explorer #48 | added_gammex_industrial / plaza_district / [] | added_gammex_industrial / industrial_site / [] |
| S3 Autoplay #35 | facility_entrance / research_complex / [dustin, katryn] | facility_entrance / research_complex / [dustin] |
| S3 Autoplay #49 | detainment / research_complex / [katryn, laurie, dustin, octal] | top_of_the_silo / research_complex / [octal] |

Kestrel Street cascade after `S2 Autoplay #62`: the first Room after the mis-tag (`#66`) got no Region (before: `monikas_house`). Later calls copied the `region` of the polluted Room they stood in, as the new prompt tells them to do for a place inside the same site.

### Five-run tallies

Each row is five calls. The `#70` column counts answers that named the map Room `copy_room`. The `#49` column counts answers with all four Characters (dustin, katryn, laurie, octal).

| prompt | #70: map Room `copy_room` | #49: all four Characters |
|---|---|---|
| old (stored request), run 1 | 0/5 (invents "Grey Building Long Hall" and similar) | 3/5 (the other two: octal only) |
| old, run 2 | 0/5 | 4/5 (the other one: no dustin) |
| new with the first remote rule, run 1 | 0/5 (4 invent a Room, 1 reports no move) | 1/5 (4 octal only) |
| new with the softened rule | 2/5 | 0/5 (5 octal only) |
| new with no remote rule (`#49` only) | not run | 3/5 |

- **#70:** the old prompt never chose `copy_room` either, so this is model variance and not a regression. The new prompt gives the invented Room a correct Region (`grey_building`).
- **#49:** the story text says that Laurie speaks "from the hatch" on the roof in `#51`, and Dustin appears at the cell door armed and goes up. The stored `#51` state holds all four Characters. `[octal]` alone is wrong. The remote rule is the cause: 3/5 without it, 1/5 and 0/5 with it.
- **Cost:** `$0.006` for the first replay and `$0.0225` for the tallies, `$0.0285` in total. The tallies went `$0.0025` over their `$0.02` cap, because the third batch (the no-rule check) ran after two batches of about `$0.01` each.

### Left open

- Bug 3: remote-Character presence (see above).
- Reviewer item 7: show the Region in `<CurrentRoom>`. It touches the prompts of other Agents.
- `S2 Autoplay #62`: the Quantifier still tags Ethan's apartment as `living_room`. That is a room-choice error, not a Region error.
- The final preset (no remote rule) was not replayed on `#70` after the rule came out.
