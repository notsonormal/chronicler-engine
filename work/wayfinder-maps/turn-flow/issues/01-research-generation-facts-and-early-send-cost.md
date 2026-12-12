# Research the generation facts and the cost of an early Send

Type: research (AFK)
Status: open
Blocked by: —

## Question

What does the engine offer today for an in-flight turn (a pending row and the Stop of a single Job), and what does it cost to release Send as soon as the Narration is saved?

1. **In-flight visibility and single-Job Stop.** Which engine facts would a pending row at the end of `#story-log` read, and what does a Stop of a single Job change on the screen and in the gate? Align with [Find what the engine offers for a visible generation](../../dashboard-design/issues/05-find-the-generation-facts.md): take its fact list over (does each step change raise `BusyState`, can `render_story_log_part` read the busy state, what the morph does with a row that comes and goes, `#stop-btn`, the `/status/reset-busy` words in `answer_words.rs`, the specs and browser tests that name Stop). Answer it once, for both maps.
2. **Early Send release.** Measure again what the span after a saved Narration holds today: the Quantifier, the Options, and the 11–20 s story memory write-ahead. For each, what must finish before the next Narration can start (the Game rules need the Quantifier result), and what may still run when Send is free again ([Release Send when the Narration is saved](../../../issues/closed/39-question-release-send-when-the-narration-is-saved.md)).
3. **The pending Input row.** How `Job::narrate` (`src/application/pipeline/job.rs`) handles an Input row that is not saved yet, through `NarrationLoad::stand_in_input` (`src/application/narration/narrator.rs`), and whether an atomic Action+Narration save can keep the prompt assembly unchanged (same cut, same history).

## Context

- Turn timings from the ambition audit (known, 2026-11-28): Narration visible after 2.8 to 3.6 s, Send usable after 3.4 to 4.7 s, on a normal turn with the Quantifier only. The story memory writer has run in the same span since then ([Write the story memory after the response](../../../_closed/long-term-memory-and-state/issues/21-write-the-story-memory-after-the-response.md)). Measure again: the Quantifier moved to reasoning "low" on 2026-12-11.
- The pending-row rule of the map Notes: the row stays in memory and is replaced whole when the committed Message lands, so streaming can plug in later.
- The gate is covered by `/verify-gate`. Name each covered function that each option touches, so ticket 02 can weigh the cost.
- Label each finding known, inferred or guessed. Local sources only, unless a provider fact is needed.

Done when the answer is in a linked asset (`../assets/generation-facts-and-early-send.md`) with source paths and fresh timings, and it names the options and their cost for the pending row, single-Job Stop, early Send release and the pending Input row. Post a pointer comment on [Find what the engine offers for a visible generation](../../dashboard-design/issues/05-find-the-generation-facts.md).
