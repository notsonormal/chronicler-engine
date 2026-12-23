# Build: start a Game with the lore that its opening names

Type: build
Status: claimed
Blocked by: —

## Question

Does a new Game in Go start with the same loaded lore and Character cards as in Rust, from one piece of code that the tests test?

## Context

- **The fault [K].** The `/retro` of 2026-12-22 found it. When a Game starts, Rust loads entries in three ways (`src/domain/model/utils/opening.rs` and `SwipeState::init_scenario_characters`, both already at the last sync `0ca44729`):
  1. a keyed Character who is present at the start;
  2. the keyed entries that the opening text names;
  3. the keyed entries that the direction of the starting Objective names.

  Go does none of the three. This is a mistake of the port and not an inherited defect, so it is fixed before the switch.
- **What the player loses [K, run on Go `main` `a54a06c` with the shipped data].** Go stores no loaded entry for any shipped Scenario. By Rust's rule, two of six have some, both in The PK Girl:

  | Scenario | Missing at the start |
  |---|---|
  | `the_second_morning` | the card of Ethan |
  | `laurie_is_gone` | the card of Ethan, who stands in the Room; the lore entries `pk_powers` and `umbrella_seller` |

  An entry still loads later, when an Input or a Narration names it. The retro report lists only the two lore entries: it did not see way 1, and `Store.World` returns a World without its Characters, so a check on that World finds no Character.
- **Why no test failed [K].** Three functions write the opening. The tests of the opening test the first one, which the product never calls:
  - `internal/domain/story/opening.go`, `NewOpening`: way 3 only;
  - `internal/adapters/storage/sqlite/play.go`, `openingSwipes`: the product, none;
  - `internal/testkit/memstore/engine.go`, `openingSwipes`: the test store, none. So the comparison of the two stores passes.

  The test of `story_memory.md` Scenario 35 writes the loaded entries of the opening in by hand (`internal/application/prompt/lore_placement_test.go`).
- **Two smaller differences between the copies [K].** For a Scenario that names an unknown Objective, `NewOpening` and Rust take the first one, and the stores keep the unknown key. For a fired Trigger that the World does not have, Rust skips it, and all three Go copies keep it.

## Plan

1. Give `story.NewOpening` ways 1 and 2, in Rust's order: Characters present, opening text, Objective direction, all at Message 0. Skip a fired Trigger that the World does not have.
2. Let both stores call it, and delete both `openingSwipes`. The World must carry its Characters at that call: `start` in `play.go` reads them on their own.
3. Test through a real start of a Game, over both stores (`internal/testkit/storesuite`): one case per way, plus the unknown Objective and the unknown Trigger. Let Scenario 35 get its opening entries from a real start too.
4. Add a spec scenario to Rust `docs/specs/story_memory.md`: a new Game starts with these entries loaded. The specs do not state it today. It reaches Go with the sync of [ticket 28](28-build-catch-up-with-rust-changes-since-the-last-sync.md).

## Not in scope

- A repair of Games that already exist.
- The Objectives with needs, which Rust added after the last sync. Ticket 28 ports them, and then has one function to change and not three.

## Done when

1. `openingSwipes` is gone from both stores, and each new test fails on the code before the fix.
2. A Game started on `the_second_morning` and one on `laurie_is_gone` hold the entries of the table above. The probe is `~/.local/share/chronicler-evidence/go-port/opening-lore/opening_test.go.txt`.
3. The full gate passes.
