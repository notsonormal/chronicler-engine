# Grilling: synthetic chapter touch points and mechanical state setup for testing

Type: grilling
Status: open
Blocked by: —

## Question

How should we set up repeatable starting states for Chapters 4, 5, and 7 and arbitrary Objective, Trigger, Room, and Character combinations? We want to test them without playing 40 Cycles from Chapter 1 or adding spoiler Scenarios to `world.json`.

## Context

- **Origin (owner, 2026-12-21).** After reviewing the Chapter 1–7 story flow diagram, the owner wanted chapter touch points to test late-game states and state combinations mechanically rather than playing from Chapter 1 every time. The owner was not sure that it makes sense to add a Scenario for every chapter to `world.json`, because they spoil the story for players and lack prior message history anyway.
- **What exists today (known, `new-worlds/integration@2f6517c9`).**
  - Three authored Scenarios in `data/worlds/the_pk_girl/world.json` (`an_evening_at_the_mall` Ch. 1, `the_second_morning` Ch. 3, `laurie_is_gone` Ch. 6), with corresponding `scripts/trial_setups/pk_girl*.json` setups.
  - `scripts/trial.py resume <pack> --db <db>` can continue an existing trial database from a saved checkpoint.
  - No UI debug state editor and no CLI override flags exist to construct a synthetic Game state (Room, Characters present, `fired_triggers`, per-Objective states, `story_memory`, or recent history).
- **Related Round-2 harness polish (known, [Round-2 report](../assets/new-design-playtest-report-round-2.md)).**
  - The blind-playtest player screen does not show the Persona's name (`"Jake Calloway"`), so `S1 Achiever #74` invented `"Keller"`.
  - Autoplay overuses the full name `"Jake Calloway"` in dialogue.

## Options to decide

1. **Test-only synthetic fixtures (`scripts/trial_setups/` + DB seeder):** JSON fixtures outside `world.json` that seed a synthetic Room, Characters present, Objectives, `fired_triggers`, and a short `story_memory` summary (so the LLM has coherent history without 40 Cycles of chat) for Chapters 4, 5, and 7.
2. **CLI state-combination overrides on `scripts/trial.py`:** Flags to override starting Objectives, `fired_triggers`, Room, and Characters present on any Scenario or fixture so tests can sweep combinations automatically.
3. **Debug state-mutation controls in the dashboard:** A developer-only UI panel to toggle Objectives, Triggers, Room, and Characters in a live Game for interactive manual testing.
4. **Blind-playtest harness cleanup:** Show the Persona name on the blind player's view and trim Autoplay's full-name repetition.

Use `/grilling` and `/lplan`. Words are from `CONTEXT.md`.

## Output

The chosen testing mechanism under `## Answer` and the build ticket it asks for.

## Comments

### 2026-12-24 — What the test and trial audit adds

The [audit](../../../wiki/reports/test-and-trial-audit-2026-12-23.md) read the trials of 2026-12-09 to 2026-12-23. The agent of the audit recommends to take this ticket first. The owner has not decided that.

- **Why it matters more now.** Whole-Game decisions often rest on one Game for each setup, because a late scene takes a long Game to reach. Two Games with the same setup gave 36 % and 43 % second-person slips. Several short Games from the same late point show that spread, and one long Game hides it.
- **It can be cheap (known).** Ticket 63 played 16 short Games from a Scenario for $0.08, about one minute each. Tickets 56 and 58 played 8 to 40 Cycles for each Game to reach the scene under test.
- **A fifth option.** Start a new Game from a real pack at Message N. Its history, memory and Objectives were really played, so nobody has to invent them. It needs an import in the engine, which can only export today. `chronicler export` of the Go version writes one Game as JSON.
- **A related gap.** Agents have written their own scripts to play given Inputs at least four times (`hand.py`, `play63.py`, `probe15.py`, `drive47.py`). A start from a late point needs the same step after it.
- **To decide with the owner.** Whether to build it for Rust at all, because Go replaces Rust soon.
