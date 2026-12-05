# Charting notes: how this map came about

Record of the charting conversation of 2026-12-03, written by the coordinator.

## Summary

- The owner gave a prompt: teach the expert words for what he is building, from his own files. The answer is [the reframe report](reframe-report.md), sections 1 to 8.
- The owner then moved the question three times. The gap is consistent use, not missing knowledge. A guide to the useful words matters more than a list. The software concepts count too, not only the domain words of `CONTEXT.md`. Section 9 of the report answers the third point.
- The coordinator proposed a list of seven concept names for `AGENTS.md`. The owner rejected it. The coordinator withdrew it and proposed the concept pass: one concept at a time, through four steps.
- The owner asked for this map. One round of four questions fixed the destination, the scope, the other maps and the outside check. The owner accepted each recommended option.

## The owner's words (verbatim)

1. After the first report: "THe question might not be a literal gap in knowledge but also not having a coherant consistent use of these terms and where and when they should be used. It's also possible that should be added into the docs/skills/readme in a more consistent way, so there is no need to expect always use the right terms myself in every conversation, the agent should already know them because they are in the code or docs"
2. "And writing them into the docs also might not be the best or final answer, but also giving me a guide of sorts to understand what words are actual useful to use consistently. In general, I'm not entirely use what is more useful to me, so don't laser focus on exactly what I said either"
3. "The context.md is one thing, but I'm not sure not is everythingl, there are also software concepts here that we are using or could use that might simpiler some of the rules, descriptions of the architecutre, skills and such things"
4. After the proposal for `AGENTS.md`: "I think that the 'vague sentence' there serves a different purpose, less we want to use more concrete concepts to say something similar. Ulimately, I'm not sure we can expect to just throw in keywords into the agents.md like we are doing SEO optimisation either. It feel like the architecutre or reference docs should have the useful terms in the right place, to frame the agents perspective. And this also means making sure that code is consistent and matches what is expected to align with the terms that we want the code to follow. So I think a lot of what you are saying makes no, I'm just struggling in how to make it actionalable"
5. "For now let's create a new /wayfinder map called 'reframe' around this concept"

## The charting round

The owner marked each chosen option "Looks good".

| Question | Chosen option |
|---|---|
| Q1. What does the end of this map look like? | **C: a proven method, then a decided list.** One or two concepts go through all four steps (state, audit, decide, check), with the edits made. The map ends when that is done and the other concepts are ranked and decided as hand-off issues. |
| Q2. Which words are in scope? | **C:** the software concepts, the code words with several meanings, and the words for what the engine does, with the one-line descriptions that disagree. Product changes that a word reveals stay out of scope and become hand-off issues. |
| Q3. How does this map relate to the two open maps? | **A:** it takes over the destination of the map "the concepts the code follows". That map closes with a pointer to this one, and its research becomes evidence here. This map does not wait for the framework note. Its first concept pass feeds that note as a worked case. |
| Q4. What is the outside check? | **C:** the inside check (the sentence is true of the code, and its check exists) and a fresh-agent test, with the test only for the one or two concepts of the first pass. |

The options that the owner did not choose: decisions only, or all edits in the map (Q1); a smaller scope (Q2); a map beside the two others, or a map that waits for the framework note (Q3); the inside check alone, or the fresh-agent test alone (Q4).

## What was not asked

- No second round mapped the frontier. The tickets come from the report and from the conversation. The owner did not review the list of tickets before the map was written.
- The working rule of the map Notes (the local word names the mechanism, and the well-known name stands beside it once) is the coordinator's proposal. The owner said that much of the proposal makes sense, and did not rule on this rule.
- [Prototype: worked case, the concept catalogue](../../conceptual-integrity/issues/07-prototype-worked-case-catalogue.md) still asks about a catalogue. The owner has not reworded it.
