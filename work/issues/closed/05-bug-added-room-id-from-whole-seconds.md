# Two added Rooms in one second get the same id

Source: the sweep of implicit state machines, 2026-11-08 ([catalogue](../../_closed/state-machines-next/assets/catalogue.md), row B9)

## The defect

`Room::new_dynamic` (`src/domain/model/map.rs:52`) makes the id of an added Room from the Unix time in whole seconds: `format!("dynamic_{timestamp}")`. `attempt_movement` (`src/domain/model/utils/game_rules.rs:127`) calls it when the Persona walks to a place that the map does not know. It then puts the Room into `SwipeState.movement.dynamic_rooms` under that id.

So two added Rooms that are made in the same second get the same id. The second one overwrites the first in `dynamic_rooms`, and the Persona can no longer go back to the first.

## Impact (inferred)

Low. One generation adds at most one Room, because the Quantifier result has one destination. A Narration with a real model call takes more than one second. A collision needs two generations in one lineage of Swipe states inside one second, which a fast or mocked model call can reach.

## Done when

- The id of an added Room is unique in its Swipe state, whatever the time.
- A test makes two added Rooms with the same clock second and finds both in `dynamic_rooms`.
- A decision about the old ids: the stored Swipe states hold ids of the form `dynamic_<seconds>`. They must still read.
- The tests of [`probe_05_added_room_ids.rs`](../assets/agent-text-audit-2026-12-04/probe_05_added_room_ids.rs) pass as a module of `tests/http/`. They read the stored state as JSON, so they hold for any id scheme.

## Comments

- 2026-11-29 (ambition audit): a property test that fails today. `prop_each_walk_to_an_unknown_place_adds_its_own_room` (`game_rules_tests.rs`) in `03-bugs-to-properties/properties.patch` of [the ambition audit](../assets/ambition-audit-2026-11-28/README.md). Shrunk counterexample: two walks to unknown places keep one Room, `["far_aab"]` against `["far_aaa", "far_aab"]`. The audit wrote no fix. The patch was written at `d0c84fc1`.
- 2026-12-05 (agent-text audit): the clock read in `Room::new_dynamic` is one of three in the domain code. [Issue 52](../pending/52-chore-the-domain-code-reads-the-clock.md) moves them out and adds a guardrail. A fix of this issue that only makes the id unique at the call site leaves the clock read in place.
