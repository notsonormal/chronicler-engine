# The same inputs and the same recorded LLM answers give the same Game

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 1 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Id W-34 (Battle Drones replaced `Math.sin` and `Math.cos` so the simulation is the same on every browser, and seeded its random maps).

## The idea

A Game run is deterministic apart from the LLM: from one start state, the same requests and the same model answers give the same Messages, Swipe states and fired Triggers. A story fault found in a long run can then be replayed exactly.

## Also in

These records cover nearby ground. They do not decide this ticket.

- [The Trigger that fires follows the hash order of the Characters](../../../issues/closed/14-bug-trigger-choice-follows-hash-order.md): one known source of randomness.
- The replay rule of the [long-term memory map](../../../_closed/long-term-memory-and-state/map.md): recorded writer answers are replayed through the engine's reader.
- [Run many Autoplay games to find story faults](11-autoplay-story-fault-trials.md): the runs whose faults would be replayed.

## Not yet decided

Which other sources of randomness exist (only the Trigger order is known), and whether a test checks the whole run.

## Answer

Closed with nothing built (owner, 2026-12-18, audit of the tickets of the verification-articles review). Its one known source of randomness, the Trigger order, is fixed (closed bug 14). Reopen it when a trial fault cannot be replayed.
