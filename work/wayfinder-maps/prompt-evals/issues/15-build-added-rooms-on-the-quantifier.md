# Build added Rooms on the Quantifier

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Build the decisions of [Decide what happens off the map](04-moves-off-the-map.md): the LLM Quantifier names a place off the map and describes it, added Rooms can be found again, and the rewritten Quantifier preset is measured before it ships.

## Context

- **Today (known, code).** `attempt_movement` (`src/domain/model/utils/game_rules.rs`) turns a destination that is no Room id into `Room::new_dynamic(destination, "A place you have never seen before.")` with the id `dynamic_<unix seconds>` (`src/domain/model/map.rs`), kept in `movement.dynamic_rooms` of the Swipe state. The Quantifier's Room list is built from the World map only (`src/application/agents/quantifier/utils/orchestration.rs`). Its preset, `data/prompt_presets/quantifier/default.json`, never says that a new place may be named.
- **Measured.** Off-map moves went from 29–38 % to 91.7 % on issue 73's 8 off-map cases. The ticket's "0–5 %" came from the old scorer; under the name-key scorer today's preset already reads 29–38 %, so 91.7 % is measured against that. No name carried an underscore (0 of 25, against 6 of 9 today). **The stays rule is not met as the ticket wrote it.** The rewrite scores 95.1 % against the 98–100 % the ticket names, and it sits at or under every repeat of `base` (98.8 %). Most of the loss is `c25`, a repeatable off-map reading ("Service Corridor", 3 of 3 runs), not noise. The rule is not met as written. The owner accepted the trade on 2026-12-14, because the `c25` reading is defensible as another location. The 12 return cases were 100 % right in every version, which shows that the model picks a listed id and does not test the name lookup; only `added_rooms_tests.rs` tests that.
- **Shipped.** Migration 45 (`refresh_quantifier_default`; main took 44 for the call-kind column) refreshes the built-in Quantifier default.
