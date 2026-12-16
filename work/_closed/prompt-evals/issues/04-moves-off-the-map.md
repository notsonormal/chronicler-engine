# Decide what the engine does when the story leaves the map

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

The engine already records a move to a place that is not on the World map: it makes a new Room for it. Is that what the owner wants, and what should the next calls see about such a place?

## Context

- **What the engine does (known, plan review 2026-12-10).** `attempt_movement` in `src/domain/model/utils/game_rules.rs` tries the Quantifier's `destination` as a Room id. When no map Room has that id, it makes a new Room named after the destination, with the description "A place you have never seen before." (`Room::new_dynamic`, `src/domain/model/map.rs`), keeps it in `movement.dynamic_rooms`, and moves the player there. The code is older than 2026-08-11 (`d8644394`). No doc and no `CONTEXT.md` entry describes it.
- **Why the Quantifier does not use it (inferred).** Its prompt lists `<available_rooms>`, asks for `"destination": "room_id"`, and its one movement example names a map Room. Nothing says that it may name a new place.
- **Measured (ticket 02, [jev.md](../assets/jev.md)).** Given one extra option, "a place that is not one of the Rooms listed", Jev named all 8 off-map moves, and lost some stays (85 to 91 % right, against 100 %). The 5 cases whose current Room is itself off the map are wrong in every design, because the question cannot name that Room.
- **Measured (issue 73, [quantifier.md](../../../issues/assets/73-prompt-rule-inventory/trial/quantifier.md)).** On 8 clear cases where the Narration moves the player off the map, every Quantifier version was right 0 to 5 % of the time; any destination that is not a map Room id counted as right. The model named the nearest map Room or said the player stayed. Moves to a map Room were right 87 to 97 % of the time, and stays 98 to 100 %. The trial report's reason, "the answer shape has no way to say off the map", is wrong: the answer can carry any name.
- **The owner's view (owner, 2026-12-10).** When the story leaves the map, the engine still makes a new Room, and a real LLM names it. Jev may answer the rest, if it is quick enough: [Measure a Quantifier that asks Jev first](12-measure-a-quantifier-that-asks-jev-first.md) measures that design.
- **Measured (ticket 12, [jev-quantifier.md](../assets/jev-quantifier.md)).** The owner's design, Jev first and then one DeepSeek call only after an "off the map" answer, gets 96.7 % of the clear cases right on movement. A Cycle that stays on the map takes a median of 0.24 s, and one that needs the second call takes 1.73 s. The shipped Quantifier gets 78.5 % at 1.14 s. One "off the map" line in the shipped prompt gets 93.5 %, but only 66.7 % of the off-map moves.
- **What the engine keeps of an added Room (known, code).** The Game state keeps added Rooms (`movement.dynamic_rooms` in `src/domain/model/state/movement.rs`), with an id made from a timestamp. The Quantifier's Room list comes from the World map only (`src/application/agents/quantifier/utils/orchestration.rs`). So an added Room is never offered again. Every Cycle after leaving the map then looks off the map, and a second visit with a different spelling makes another Room.
- **Outside practice (known, [issue 76's survey](../../../issues/assets/76-decision-model-usage/survey.md)).** Marinara Engine ships decision models for the same questions: "Does the latest message move the scene to a new place?" and who is in the scene. Its defaults: 1.5 s per statement, a late answer counts as no answer and the feature falls back, and safety never depends on a decision. One Noul per Room, normalised, is a design to try against one Choice.
- **Jev's list of Characters is between the two DeepSeek settings (known, [jev-quantifier.md](../assets/jev-quantifier.md)).** On the clear cases: DeepSeek at "none" 85.4 %, Jev 92.7 %, DeepSeek at "low" 99.2 %. On the ambiguous cases: 84.6 %, 87.2 % and 97.4 %. Jev's threshold of 0.3 was fitted on these same cases. The Triggers count visits from this list, so a Jev Quantifier should first try a better Characters question, for example one that names both sides, as the Persona-line control of ticket 02 did. The owner wants Jev for the Quantifier long term, with an LLM call at reasoning "low" only to name a new place (2026-12-11).
- **Open points for the owner.** Keep the new Room as it is, or change what it records (the fixed description, a name the Narration gave). What `<GameState>` shows the next Narration for such a Room. Whether a new Room should stay in the Game for a later return.
- **The owner's answer (owner, 2026-12-12).** An added Room stays in the Game, so the player can return to it, and it gets a description of its own instead of the fixed "A place you have never seen before." The coordinator's reading, not yet confirmed: the call that names the new place also writes a short description from the Narration. The Quantifier's Room list then includes the added Rooms, so a return finds the same Room and does not make another one. The narrator sees an added Room as it sees a map Room.
- **Unknown.** How often a story leaves the map in normal play. The trial over-sampled hard cases, so 8 of 41 is not a rate.
- **Scope (owner, charting).** A large change to how the engine stores the map goes out as its own issue.

## Done when

The owner has decided the behaviour. A small engine change is a ticket on this map, and a large one its own issue. [Run the prompt trials](09-run-the-prompt-trials.md) tests the prompt side.

## Answer

Resolved 2026-12-14 (owner, lplan round). The build is [Build added Rooms on the Quantifier](15-build-added-rooms-on-the-quantifier.md); the Jev Quantifier moved to its own map, [Jev in the Quantifier](../../../wayfinder-maps/jev-quantifier/map.md).

- **Today's single LLM Quantifier call learns to leave the map now.** Jev does not wait on it: the Jev design needs a new kind of Connection, and whatever names a new place there gives the same answer as here.
- **One answer names the place and describes it.** `destination` holds a Room id or a plain place name, and a new optional `new_room_description` is read only when the name matches no Room. The prompt gains the off-map option, a rule that a new place gets a plain name and not an id, and one example.
- **Added Rooms join the Quantifier's Room list, and the engine reuses a Room whose name matches** (case, punctuation, `_` as a space and a leading "the" ignored), so a return finds the same Room.
- **The description is written once, when the Room is made:** 1–2 sentences on the place only, no Characters and no events. The Narrator sees it in `<GameState>` like a map Room. A Retry or Swipe that undoes the move also undoes the Room, as the Swipe state already does.
- **The rewritten Quantifier preset is measured as one version against today's** on `quantifier-issue73` (80 cases, 3 repeats) plus about 10 new cases of a return to an added Room. It passes when stays do not fall beyond the repeat spread, off-map moves rise well above 0–5 %, and the return cases find the existing Room.
- **Readable ids:** `added_<name as slug>`, with a number on a clash, instead of `dynamic_<seconds>` (two Rooms made in one second share an id today).
- **The code says "added Room", as `CONTEXT.md` does:** `dynamic_rooms` and `Room::new_dynamic` are renamed, with a serde alias so stored Games still load.
- **No storage change:** added Rooms already live in the Swipe state, so the build is a ticket on this map and needs no migration.
