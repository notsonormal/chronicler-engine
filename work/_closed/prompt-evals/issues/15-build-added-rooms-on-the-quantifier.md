# Build added Rooms on the Quantifier

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Build the decisions of [Decide what happens off the map](04-moves-off-the-map.md): the LLM Quantifier names a place off the map and describes it, added Rooms can be found again, and the rewritten Quantifier preset is measured before it ships.

## Context

- **Today (known, code).** `attempt_movement` (`src/domain/model/utils/game_rules.rs`) turns a destination that is no Room id into `Room::new_dynamic(destination, "A place you have never seen before.")` with the id `dynamic_<unix seconds>` (`src/domain/model/map.rs`), kept in `movement.dynamic_rooms` of the Swipe state. The Quantifier's Room list is built from the World map only (`src/application/agents/quantifier/utils/orchestration.rs`). Its preset, `data/prompt_presets/quantifier/default.json`, never says that a new place may be named.
- **Measured (corrected 2026-12-15).** Off-map moves went from 16.7 % (`today` and `base`, 4 of 24) to 95.8 % (23 of 24) on issue 73's 8 off-map cases. The ticket's "0–5 %" came from the old scorer; under the name-key scorer today's preset already reads 16.7 %, so 95.8 % is measured against that. No name carried an underscore (0 of 26, against 3 of 4 today). Clear-case movement went from 82.9 % to 96.7 % (95.1–97.6). **The stays rule is not met as the ticket wrote it.** The rewrite scores 96.3 % against the 98–100 % the ticket names; that is 2.5 points under `base` (98.8 %), inside `base`'s repeat spread of 3.7 points. All the loss is `c25`, a repeatable off-map reading ("Service Corridor", 3 of 3 runs), not noise. The owner accepted the trade on 2026-12-14 for a first-run result of 95.1 %, because the `c25` reading is defensible as another location; the corrected 96.3 % is 1.2 points higher, inside the spread, with the same cause, and the acceptance is recorded for 95.1 %, not restated for 96.3 %. The 12 return cases were 100 % right in every version, which shows that the model picks a listed id and does not test the name lookup; only `added_rooms_tests.rs` tests that. **Correction:** the first run's prompts for `today` and `rewrite1` carried a stale copy of the old rules after the new preset (a builder defect in `make_versions.py`); the shipped preset file was never affected. First-run figures were 91.7 % off-map, 95.1 % stays, 95.1 % clear movement. See [the Correction](../assets/quantifier-added-rooms.md#correction-2026-12-15).
- **Shipped.** Migration 45 (`refresh_quantifier_default`; main took 44 for the call-kind column) refreshes the built-in Quantifier default.
