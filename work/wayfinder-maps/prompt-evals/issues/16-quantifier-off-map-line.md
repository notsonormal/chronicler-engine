# Try a Quantifier line for places off the map

Type: task (HITL)
Status: open
Blocked by: 04, 07, 08

## Question

Does a Quantifier prompt line that allows a place not in `<available_rooms>` raise the score on moves off the map, without making the Quantifier report moves that did not happen?

## Context

- [Decide what the engine does when the story leaves the map](04-moves-off-the-map.md) holds the engine facts and the owner's decision on the new Room.
- **Base scores (issue 73, [quantifier.md](../../../issues/assets/73-prompt-rule-inventory/trial/quantifier.md)).** Off the map 0 to 5 %, moves to a map Room 87 to 97 %, stays 98 to 100 %. The stay score is the one to watch: a line that invites new places may turn stays into false moves.
- 8 clear off-map cases is a small group. [Build the fixed test cases](08-build-the-test-cases.md) adds more.

## Done when

The owner keeps or drops the line, with the scores, and a kept line is in `data/prompt_presets/quantifier/default.json`.
