# Decide what the engine does when the story leaves the map

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

The engine already records a move to a place that is not on the World map: it makes a new Room for it. Is that what the owner wants, and what should the next calls see about such a place?

## Context

- **What the engine does (known, plan review 2026-12-10).** `attempt_movement` in `src/domain/model/utils/game_rules.rs` tries the Quantifier's `destination` as a Room id. When no map Room has that id, it makes a new Room named after the destination, with the description "A place you have never seen before." (`Room::new_dynamic`, `src/domain/model/map.rs`), keeps it in `movement.dynamic_rooms`, and moves the player there. The code is older than 2026-08-11 (`d8644394`). No doc and no `CONTEXT.md` entry describes it.
- **Why the Quantifier does not use it (inferred).** Its prompt lists `<available_rooms>`, asks for `"destination": "room_id"`, and its one movement example names a map Room. Nothing says that it may name a new place.
- **Measured (ticket 02, [jev.md](../assets/jev.md)).** Given one extra option, "a place that is not one of the Rooms listed", Jev named all 8 off-map moves, and lost some stays (85 to 91 % right, against 100 %). The 5 cases whose current Room is itself off the map are wrong in every design, because the question cannot name that Room.
- **Measured (issue 73, [quantifier.md](../../../issues/assets/73-prompt-rule-inventory/trial/quantifier.md)).** On 8 clear cases where the Narration moves the player off the map, every Quantifier version was right 0 to 5 % of the time; any destination that is not a map Room id counted as right. The model named the nearest map Room or said the player stayed. Moves to a map Room were right 87 to 97 % of the time, and stays 98 to 100 %. The trial report's reason, "the answer shape has no way to say off the map", is wrong: the answer can carry any name.
- **Open points for the owner.** Keep the new Room as it is, or change what it records (the fixed description, a name the Narration gave). What `<GameState>` shows the next Narration for such a Room. Whether a new Room should stay in the Game for a later return.
- **Unknown.** How often a story leaves the map in normal play. The trial over-sampled hard cases, so 8 of 41 is not a rate.
- **Scope (owner, charting).** A large change to how the engine stores the map goes out as its own issue.

## Done when

The owner has decided the behaviour. A small engine change is a ticket on this map, and a large one its own issue. [Run the prompt trials](09-run-the-prompt-trials.md) tests the prompt side.
