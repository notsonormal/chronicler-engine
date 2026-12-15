# Decide how Jev and an LLM share the Quantifier's work

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Which parts of the Quantifier's work does Jev do, which does an LLM do, and is a mix worth the complexity it adds?

## Context

- **The owner's doubt (2026-12-14).** It is not a choice between the LLM Quantifier and a decision model. Even when Jev decides the Room, a new Room needs something that names it, so a Jev Quantifier still needs an LLM sometimes, and a "weird mix" of the two may make things much more complicated.
- **The parts (known).** The Room, and whether the player moved; the Characters present; for a new place, its name and its description ([Build added Rooms on the Quantifier](../../../_closed/prompt-evals/issues/15-build-added-rooms-on-the-quantifier.md)).
- **Measured design (ticket 12).** Jev first, then one DeepSeek call only after an "off the map" answer: 96.7 % on movement (measured against the Quantifier preset from before [ticket 15](../../../_closed/prompt-evals/issues/15-build-added-rooms-on-the-quantifier.md), with the second call on its own short DeepSeek prompt; the shipped Quantifier alone now reads 96.7 % on the same set, [quantifier-questions.md](../assets/quantifier-questions.md)), and the second call turned 47 of Jev's 93 "off the map" answers back into stays. It ran on 38.8 % of Cycles of an over-sampled set; the real rate in play is unknown.
- **Possible shapes to grill.** Jev only for the Characters, the LLM for the Room; Jev for both, the LLM only to name a new place; Jev as a fast first pass and the LLM when Jev is unsure; Jev never, the LLM Quantifier kept. Each one's cost in code paths and in failure cases.
- **A constraint from the game-rules map.** The engine must still work with no decision model set.
- **Reads** [Measure the Quantifier questions on both case sets](03-measure-the-quantifier-questions.md) when it is done; the grilling can start before.

## Done when

The owner has decided the shape, and the build tickets that follow from it are on this map.
