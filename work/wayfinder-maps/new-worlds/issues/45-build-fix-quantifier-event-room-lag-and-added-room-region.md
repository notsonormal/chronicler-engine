# Build: fix Quantifier Event-room lag and dynamic Room region inheritance

Type: build (AFK)
Status: claimed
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
