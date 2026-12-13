# Research the generation facts and the cost of an early Send

Type: research (AFK)
Status: resolved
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

## Answer

Resolved at `e70a1419`. The facts, the measurements and the options are in [the generation facts asset](../assets/01-generation-facts.md). It answers the three questions of this ticket and every question of [Find what the engine offers for a visible generation](../../dashboard-design/issues/05-find-the-generation-facts.md) once, for both maps.

**The gist, for ticket 02.**

1. **Busy steps and the screen.** Every *change* of `Busy` raises `GameKind::BusyState` (`gate.rs:178-217`, raise at 211) and every raise bumps the engine `revision` (`changes.rs:27-30`), so a step is on screen within the ~1 s poll (`index.html:2`, `dashboard-screen.js:1`). A repeated `step()` with the same value raises nothing. The story-log part already reads the busy state (`app_state.rs:95-105`, `templates.rs:35-50`) and already renders a busy-only line at its end (`.story-memory-line`, template 19-23; browser 30.27), so a pending row needs one new in-memory fact — the turn's text and kind — and nothing else; `Busy` carries only the step. The morph is keyed by `id="entry-{{id}}"`, and the follow rule counts `.log-entry`s and the memory line (`dashboard-story-log.js:189-279`).
2. **A single-Job Stop.** The engine can already stop a plain Job (`POST /status/reset-busy` → `GameWriter::stop`, `endpoints.rs:103-111`, `gate.rs:518-532`; spec 39.18 already says so). Two things hide it, and both cost more than the render: (a) the CSS keys the Autoplay layout on `:has(#stop-btn)` and hides the Action input, Send and Autoplay (`styles.css:767-770`, `792-794`), which contradicts the owner's rule that the text box stays usable; (b) the refusal words say "Autoplay run was not stopped" (`answer_words.rs:160`). `autoplay_controls_answer`'s `is_autoplay` condition (`action_controls.rs:32-42`) is the smallest of the three.
3. **Early Send, measured again.** The Quantifier at `reasoning_effort: low` is **p50 2.0 s, p90 3.9 s** (240 generations, 2026-12-11), not the 0.6–1.2 s of issue 39; the text save is ~0.01 s. So today's post-narration busy span is p50 ~2.0 s on a normal turn and ~13–22 s on a cut turn, because the write ahead holds 11.00–20.06 s (LTM 21). The next Narrator strictly needs the Quantifier result **and its state save** (`load_narration` reads `start_state`, `job.rs:327-358`) plus any Trigger event — not the Options and not the write ahead. Options A (release before Options + write ahead), B (release after the text save, tail at the next Job's start) and C (release before the write ahead only) are in §2.4-2.5 with their gate functions and TLA work; C buys the largest wait for the smallest gate change, A buys the Quantifier too and needs a dock fence for the in-flight Options.
4. **The atomic save keeps the prompt.** Today the Input is in the history, so `after_layers` suppresses `<PlayerInput>` and `sanitize_for_prompt` never runs for a typed Action (`assembler.rs:385-396`, `570-573`; `narrator.rs:249-259`). Passing the pending row through `NarrationValues.history` — the pattern the write ahead already uses (`job.rs:465-486`, `narrator.rs:88-100`) — reproduces the same layers, roles and cut; only an id *ordering* after the last Message is needed. What changes: `JobWriter::save_input` becomes a builder, `save_text` inserts both rows in one transaction, and `/verify-gate` moves the `last' = "input"` write from `AJobStartsAGeneration` to `TheTextIsSaved` with the hash of both functions re-recorded.

**Not done here.** The pointer comment on [Find what the engine offers for a visible generation](../../dashboard-design/issues/05-find-the-generation-facts.md) is the one step of this ticket's "Done when" this run left: it edits a file of the `dashboard-design` map, and the run was scoped to `work/wayfinder-maps/turn-flow/`. The asset answers that ticket's questions in full, so the comment can be a link and nothing else. The ticket also names `../assets/generation-facts-and-early-send.md`; the asset is `../assets/01-generation-facts.md`, so it sorts with the tickets of this map.
