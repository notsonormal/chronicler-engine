# The Trigger that fires follows the hash order of the Characters

Source: ticket 03 of the state-machine map, the apply ticket of the server Game state ([dispositions](../../wayfinder-maps/state-machines-next/assets/03-dispositions.md), row B3; scan 2 question 9)

## The defect

`docs/diataxis/reference/game_flow.md:137` says: "The first matching Trigger fires." The code does not define "first".

`fired_trigger` (`src/domain/model/utils/game_rules.rs:87-101`) takes the first result of `evaluate_triggers`. `evaluate_triggers` (`game_rules.rs:166-210`) loops over `characters.values()`, and `characters` is a `HashMap<String, CharacterCard>` (`GameWorld.characters`, `game_rules.rs:23`). The Job builds this map again for each read of the World bundle (`src/application/pipeline/job.rs:435-440`). A std `HashMap` gets a random hash seed for each instance. So the loop order of the Characters is random for each Job (known).

When the Triggers of two Characters match in the same generation, either one can fire. A Retry from the same start state can fire the other Trigger. Only one event Narration follows, and the other Trigger stays unfired until a later generation matches it again (inferred from `game_flow.md:137` and `game_rules.rs:87-90`).

## Impact (inferred)

Low to medium. A World with two Characters whose Triggers can match at the same time, such as two first-encounter Triggers in one Room, tells a different story on each run. A test that sets up two matching Triggers can pass or fail by chance.

## Done when

- One defined order picks the Trigger that fires: the Characters in the order of their id, then the Triggers of each Character in the order of its file (owner, 2026-11-29, see the comment below).
- `game_flow.md` names that order.
- A test with two matching Triggers of two Characters gets the same Trigger on every run.

## Comments

- 2026-11-29 (owner, through the ambition audit): the first matching Trigger fires. No order exists today because a World holds few Triggers.
  - "First" needs an order, and only part of it exists. The Triggers of one Character are a list in its file (`character.rs:67`), so their order is the file order. Each Character is its own file, and nothing orders the files. So the order of the Characters is the order of their id. `CharacterCard::in_id_order` (`character.rs:75`) already sorts by id, and every prompt uses it.
  - This is choice 4 of [invariant-audit ticket 01](../../wayfinder-maps/invariant-audit/issues/01-grilling-game-rules.md), and the world-04 row of change 10 of [fable-audit ticket 02](../../wayfinder-maps/fable-audit/issues/02-task-engine-fixes.md) names the same fix. Whichever lands first, write one line in the other two records.
  - A test exists that fails today: `prop_one_state_fires_the_same_trigger_on_every_read_of_the_world` (`game_rules_tests.rs`) in `03-bugs-to-properties/properties.patch` of [the ambition audit](../assets/ambition-audit-2026-11-28/README.md). Its shrunk counterexample changes from run to run, because the hash order is random. Delete the saved proptest seeds before each run, because proptest replays them first (the audit's `03-bugs-to-properties/report.md`, section 2).
- 2026-11-29 (implementer): `evaluate_triggers` now loops over the Characters through `CharacterCard::in_id_order`, then each Character's Triggers in file order. `in_id_order` takes any iterator of card references, so the map values need no copy. `game_flow.md` names the order. Added `test_two_matching_triggers_fire_the_one_of_the_first_character_in_id_order` and `prop_one_state_fires_the_same_trigger_on_every_read_of_the_world` to `game_rules_tests.rs`.
