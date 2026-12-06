# Decide the story memory type a person chooses

Type: question (grilling, HITL)
Source: the owner, 2026-12-06 (chat): moved from the closed map [Long-term memory and state](../../wayfinder-maps/long-term-memory-and-state/map.md), where it was ticket 23. Its blocker, [Measure a short form of the story memory](../../wayfinder-maps/long-term-memory-and-state/issues/18-short-form-memory-test.md), is resolved. The owner parked it (section "Parked" below), so the issue is in `pending/`.

## Question

The owner chose on 2026-12-05 that the engine offers the short form beside the memory entries, as a story memory type that a person chooses. What does the choice look like, and what does the build need?

## Context

- **The measurement** ([Measure a short form of the story memory](../../wayfinder-maps/long-term-memory-and-state/issues/18-short-form-memory-test.md), Answer). The short form scores 78 % at the high frequency and 66 % at medium, against 92 % for the memory entries. It costs about 65 tokens for each Cycle at high and 36 at medium, against 105. It loses exact values, places, times of day, reasons and the story day. The owner read this and chose to offer it.
- **The origin (owner, 2026-11-22).** Another application lets a person set the summary frequency to none, low, medium or high. Each summary has 5 events and 2 key facts. The short form measurement measured medium (about 4,000 tokens of Messages a summary) and high (about 2,000). Low was not measured: one summary over a whole cut is the 600-word summary case, 67 %.
- **The form** ([the short form, measured](../../wayfinder-maps/long-term-memory-and-state/assets/short-form.md), "The form and the writer prompt"). One JSON object for each writer call, with `from`, `to`, `events` and `key_facts`. The narrator sees `<Opening>` and `<Summaries>` in `<StoryMemory>`, where it sees the memory entries today.
- **What exists.** The memory entries are built ([Build the scene entries](../../wayfinder-maps/long-term-memory-and-state/issues/17-build-scene-entries.md)). [Write the story memory after the response](../../wayfinder-maps/long-term-memory-and-state/issues/21-write-the-story-memory-after-the-response.md) moves the writer after the response, and [Build the memory view](61-feature-build-memory-view.md) adds the Memory tab with keep and edit.
- **Questions to settle.** These are suspected:
  - where the choice lives: a Connection field, a preset, a setting, or a choice at the start of each Game;
  - whether the choice can change during a Game, and what happens to the list already written;
  - which frequencies the person sees, and whether "none" is one of them;
  - what the Memory tab shows for a short-form Game, and whether keep and edit apply to a summary;
  - whether the short form keeps the writer prompt as measured, or gets a list of what to keep (part of its gap may be the prompt, inferred in the short form measurement);
  - the check: a trial of a short-form Game, and the reading pack.

## Parked (owner, 2026-12-05)

The owner asked to keep this as an open ticket and not to work on it now. The first round of questions was prepared and not answered: where the type is chosen, which types are offered, and whether a summary carries the story day. The prep is in [the memory type grilling](../../wayfinder-maps/long-term-memory-and-state/assets/23-memory-type-grilling.md). No paid run was made.

## Output

A resolution with the decisions that a build ticket needs, and the build ticket.
