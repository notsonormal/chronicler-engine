# Build Objectives

Type: build (AFK)
Status: open
Blocked by: 12 (resolved)

## Question

Build the Objectives that [Objectives that steer a story](12-grilling-objectives-that-steer-a-story.md) designed. A World has an ordered list of Objectives, and one is current. The narrator sees only the current Objective's direction. The Quantifier says when it is done, or a named Trigger marks it done. Triggers can wait for an Objective and for a count of Narrations. A Scenario names the Objective it starts at.

## Context

- **The design** is the Answer of ticket 12, points 1 to 7, 10 and 12. It overrides anything here. Words are from `CONTEXT.md`, which gains the word Objective in this build.
- **Left to this build** (ticket 12, "Not decided here"): the JSON shape of `objectives.json`, its schema and `scripts/validate_data.py` checks, and whether event Narrations add to the count.
- **The first case** is The PK Girl. Its data is a separate ticket, [Write The PK Girl's Objectives](15-build-write-the-pk-girl-objectives.md), which waits for this one. This build ships no Objectives for the seeded Worlds. A World without `objectives.json` plays as today.
- **Checks.** A change of the prompt assembly needs its seam cases. A change of `src/application/pipeline/job.rs` or of a file under `src/application/generation/gate/` runs `/verify-gate`. A trial with paid calls needs the owner's yes.

## What already exists (known, `chronicler-engine@c9813343`)

- **The Quantifier** follows every analysed generation (`src/application/pipeline/job.rs:412-417`, `920-939`). Its reply is parsed into `QuantifierJsonResponse` (`src/application/agents/quantifier/utils/parser.rs:15-30`), which keeps only the present Characters and the movement in `QuantifierResult` (`src/domain/model/quantifier.rs:5-12`). The prompt is built in `src/application/agents/quantifier/prompt.rs:26-73`. When the reply does not parse, a low-confidence fallback keeps the earlier state (`orchestration.rs:113-161`).
- **The game rules** (`src/domain/model/utils/game_rules.rs:41-83`) move the Persona, set the present Characters, evaluate Triggers (`240-330`), load Trigger entries (`106-203`) and count meetings. They know no count of Narrations.
- **The Swipe state** (`src/domain/model/state/swipe_state.rs:19-31`) holds movement, scene, encounters, fired Triggers, the event record and loaded entries. Each Swipe stores its own copy (`message_swipes.state`).
- **A Scenario** (`src/domain/model/scenario.rs:7-19`) sets the starting Room, the present Characters and the fired Triggers through `SwipeState::starting` (`swipe_state.rs:34-52`, `129-181`).
- **The Author's Note** is the precedent for the new section: `fixed_after_layers` in `src/application/prompting/assembler.rs:654-684` and `render_authors_note` in `src/application/prompting/builders/sections.rs:75-79`. Options builds its own prompt (`src/application/agents/options/prompt.rs:63-92`).
- **Key word loading** reads the Input, a Guide, the recent Messages, the opening and memory (`src/domain/model/lorebook.rs:108-173`, `src/application/narration/narrator.rs:289-311`).
- **The debug view** shows fired Triggers and meeting counts (`src/application/games/view_query.rs:162-195`, `src/application/debug/dto.rs:23-40`).

## Wiring

- `data/worlds/<key>/objectives.json` (optional) and its schema under `data/schemas/`, seeded with the World like `triggers.json`.
- Trigger: optional `objective` and `after` in the model, the schema and `trigger_matches`.
- Scenario: optional `objective` in the model, the schema and `SwipeState::starting`.
- Quantifier: the current Objective's "done when" sentence in its prompt, only when the current Objective has one, and an `objective_done` field in the reply, the result and the fallback.
- Game rules: mark the current Objective done (from the Quantifier's answer or from a fired Trigger that it names), advance to the next, reset the count, and add to the count for each Narration. Decide the order within one `apply`: whether a Trigger that the advance makes eligible can fire in the same step.
- Prompt: a `<Objective>` section next to `<AuthorsNote>` for Narration and event Narration, and the same text in the Options prompt. Not for Impersonate or Draft.
- Key word loading: the current direction is one more text that is scanned.
- Debug view: the current Objective's key and count.

## Tests (`tests/STRATEGY.md`)

- Unit tests of the game rules: done by the Quantifier, done by a named Trigger, the count and its reset, `objective` and `after` on a Trigger, the last Objective done, a World with no Objectives.
- Seam cases for the prompt: the section appears for Narration, event Narration and Options, and not for Impersonate or Draft. A later Objective never appears.
- The Quantifier parser: the field present, absent and malformed.
- A storage or bootstrap test that seeds a World with `objectives.json` and a Scenario that names its Objective.
- A Retry and a Swipe keep the Objective of their own Swipe state.

## Failure modes

- The Quantifier says "done" too early. A Retry undoes it. The trials measure how often it happens.
- A Scenario or a Trigger names an Objective that the World lacks. `validate_data.py` fails on seed data. At run time, the game rules skip and log it, as for a Trigger with a missing Character.
- The last Objective is done. No section is shown, and a Trigger that names an Objective cannot fire.

## Not in scope

- The PK Girl's data (ticket 15). An on-screen hint (ticket 12, point 9). Editing Objectives in the dashboard. Branches, side quests and tasks in any order.

## Done when

- The wiring above is built, with its tests. `python build.py` passes, and `/verify-gate` passes if the gate changed.
- `CONTEXT.md` defines Objective. The World schema, the specs that cover Triggers, Scenarios and the prompt, and [notes for writing a World](../assets/notes-for-writing-a-world.md) describe the new fields. The notes also gain the writing rule of ticket 12, point 12: a timed Trigger assumes no place.
- `/code-review` runs and its findings are fixed. The owner approves the merge.

## Output

The change on a branch, with tests, seam cases and docs, ready for the owner's approval to merge.
