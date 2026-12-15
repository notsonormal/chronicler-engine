# Measure a Quantifier that asks Jev first

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

Is a Quantifier that asks Jev first, and calls an LLM only when Jev says the player left the map, as right as the LLM Quantifier, and how much faster and cheaper is it?

## Context

- **The owner's idea (owner, 2026-12-10).** Replace parts of the Quantifier with Jev if it is quick enough. The Quantifier must make a new Room when the story leaves the map, and Jev writes no text. So: call Jev first, and call a real LLM only when a new Room needs a name.
- **What the Quantifier answers (known, `src/application/agents/quantifier/types.rs`).** The Characters present and a destination. `attempt_movement` turns a destination that is not a map Room id into a new Room ([Decide what the engine does when the story leaves the map](04-moves-off-the-map.md)). So Jev can give every part of the answer except the name of a new place.
- **Speed (known, measured on the same 80 cases).** A Jev call with the Room and every Character took a median of 0.24 s (90th percentile 0.30 s) in ticket 02. The DeepSeek Quantifier calls of issue 73 took a median of 1.51 s (90th percentile 1.92 s). The two were measured on different days.
- **Accuracy (known, [jev.md](../assets/jev.md) Test 1).** Jev with an "off the map" option: 94.3 % right on movement in the clear cases, 100 % of the off-map moves, but 85 to 91 % of the stays (DeepSeek: 80.0 %, 5.0 % and 100 %). One of the lost stays is a case whose current Room is itself off the map, which the question could not name. A second call to an LLM after an "off the map" answer could also turn a false move back into a stay.
- **The fair comparison.** Most of Jev's gain came from the "off the map" option, not from the model. So DeepSeek must be measured with the same option, in today's shipped prompt (after [ticket 05](05-remove-quantifier-lines.md)).
- **Not an engine change.** Every Connection today speaks the chat completions API (`src/adapters/driven/llm/transport/utils/client.rs`); Jev needs another API. This ticket measures the design offline; the engine change comes after it.

## Done when

`../assets/jev-quantifier.md` compares, on issue 73's 80 labelled cases, with repeats: the DeepSeek Quantifier as shipped, DeepSeek with an "off the map" line, Jev alone, and Jev first with an LLM call after an "off the map" answer. For each: the scores of Test 1 in [jev.md](../assets/jev.md), the time per turn, the cost per 100 turns, and for the two-step design how often the second call ran and how often it changed the answer. [Decide what the engine does when the story leaves the map](04-moves-off-the-map.md) reads it.

## Answer

Resolved 2026-12-10. Report: [jev-quantifier.md](../assets/jev-quantifier.md). Raw data and scripts: `~/.local/share/chronicler-evidence/prompt-evals/ticket-12/`. 906 calls for $0.07, with no errors and no answers cut off. Each design ran 3 times on issue 73's 80 labelled cases.

- **The owner's design is the most accurate on movement (known).** Jev first, then one short DeepSeek call only after an "off the map" answer: 96.7 % right on movement in the clear cases. The shipped Quantifier gets 78.5 %, and the shipped Quantifier with one "off the map" line gets 93.5 %. Its stays are 96.3 % right, and its off-map moves 95.8 %. Gaps under about 5 points are within the noise between sessions.
- **The one line alone is worth 15 points to DeepSeek (known).** It still misses a third of the off-map moves (66.7 %).
- **The second call earns its place (known).** It ran on 38.8 % of the Cycles of this set, which over-samples off-map moves. It turned 47 of Jev's 93 "off the map" answers into stays, and it was right when it kept a move off the map.
- **Fast on the map, slower off it (known).** A Cycle that stays on the map takes a median of 0.24 s. One with the second call takes 1.73 s, where the shipped Quantifier takes 1.14 s.
- **Today's engine would make every Cycle after leaving the map slow (inferred from the code).** The Quantifier's Room list comes from the World map only (`src/application/agents/quantifier/utils/orchestration.rs`). Rooms that the engine adds stay in the Game state (`movement.dynamic_rooms`), but they are never offered as a choice.
- **The names are good, but they need a rule (known).** Examples: `Salt Lane chandlery`, `Guildhall steps on Pell Street`. With the one-line prompt, 6 of 19 names look like ids (`parsonage_kitchen`). Both designs spell one place in more than one way, and each spelling would make a new Room.
- **Cost does not decide it (inferred).** It is $0.01 to $0.02 per 100 Cycles for every design.

