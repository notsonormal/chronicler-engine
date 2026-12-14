# Build added Rooms on the Quantifier

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Build the decisions of [Decide what happens off the map](04-moves-off-the-map.md): the LLM Quantifier names a place off the map and describes it, added Rooms can be found again, and the rewritten Quantifier preset is measured before it ships.

## Context

- **Today (known, code).** `attempt_movement` (`src/domain/model/utils/game_rules.rs`) turns a destination that is no Room id into `Room::new_dynamic(destination, "A place you have never seen before.")` with the id `dynamic_<unix seconds>` (`src/domain/model/map.rs`), kept in `movement.dynamic_rooms` of the Swipe state. The Quantifier's Room list is built from the World map only (`src/application/agents/quantifier/utils/orchestration.rs`). Its preset, `data/prompt_presets/quantifier/default.json`, never says that a new place may be named.
- **Measured.** On issue 73's 8 clear off-map cases every Quantifier version was right 0–5 % of the time (ticket 01). One "off the map" line gave DeepSeek 93.5 % on movement but 66.7 % of the off-map moves (ticket 12). With that line, 6 of 19 names looked like ids (`parsonage_kitchen`).

## Steps

1. **The preset.** Rewrite `quantifier/default.json` as one text, with a reason for each sentence in the map's assets, as ticket 10 did: the off-map option, a plain place name and not an id, `new_room_description` (1–2 sentences on the place only: no Characters, no events) and one example of a new place.
2. **The parser and the answer.** `MovementParseResult` gains the optional description; the engine reads it only when the destination matches no Room.
3. **The Room list.** The Quantifier sees the added Rooms of the Swipe state beside the map Rooms.
4. **Reuse by name.** Before it makes a Room, the engine compares the name with every map Room and added Room, ignoring case and punctuation, reading `_` as a space and dropping a leading "the"; on a match the player moves there.
5. **Ids and words.** Ids become `added_<name as slug>` with a number on a clash. `dynamic_rooms` and `Room::new_dynamic` take the `CONTEXT.md` word, added Room, with a serde alias for the old field so stored Games still load.
6. **Measure.** Today's preset against the rewrite on `quantifier-issue73` (80 cases, 3 repeats) plus about 10 new cases of a return to an added Room. Passing: stays do not fall beyond the repeat spread (98–100 % today), off-map moves rise well above 0–5 %, and the return cases find the existing Room.
7. **Ship.** A migration refreshes the built-in Quantifier default, as migrations 41–43 do, and the full gate passes.

## Done when

The steps are done, the measurement is recorded in this map's assets, and the owner has approved the merge.

## Answer (2026-12-14)

Built and measured: reasons and figures in [quantifier-added-rooms.md](../assets/quantifier-added-rooms.md). The branch is `prompt-evals-15-added-rooms`; merging waits for the owner.

- **Engine.** The Quantifier answer carries an optional `new_room_description`. The engine finds a destination by id, else by name key (lower case, apostrophes dropped, any other character that is no letter or digit read as a space, a leading "the" dropped), and a match moves the player there. No match makes an added Room `added_<slug>`. The Quantifier sees the added Rooms beside the map Rooms. The stored key of the added Rooms stays `dynamic_rooms` (a serde rename, not an alias, so what a Swipe writes keeps its keys).
- **Measured.** Off-map moves went from 29–38 % to 91.7 % on issue 73's 8 off-map cases. No name carried an underscore (0 of 25, against 6 of 9 today). Stays went from 96.3 % (today) to 95.1 %, inside the repeat spread. The 12 return cases were 100 % right in every version.
- **Shipped.** Migration 44 (`refresh_quantifier_default`) refreshes the built-in Quantifier default.
