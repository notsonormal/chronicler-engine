# Build: the Objective block says that it is a plan

Type: build (AFK)
Status: open
Blocked by: none

## Question

Make the `<Objective>` block say what it is: where the author wants the story to go, which has not happened unless the story shows it. Today the block holds only the author's direction, and nothing tells a call that it is a plan. This ticket is the demo step of point 10 of [the design](../assets/how-a-story-moves-on-design.md) (owner, 2026-12-20).

## Context

- **What the owner saw (known, 2026-12-20).** During the kidnapping, Options offered "Rev the engine and ride west with Laurie toward Langston Bridge". The words come from the direction of the Objective `the_chase`: "Laurie begs Jake Calloway to follow the helicopter and climbs on behind him. She says that there is no time. The helicopter went west, and Langston Bridge is the only lead." The engine made `the_chase` current one Narration before the kidnapping, so the event Narration of the kidnapping and the Options after it both had this direction. The evidence is in `~/.local/share/chronicler-evidence/new-worlds/owner-play-2026-12-20/` (`options-20.md`, `story.md`).
- **Decisions.** [Ticket 21](21-grilling-how-a-story-moves-on.md), decision 46: a plan that reads as the story is fixed in the shared part of the prompt, which every call reads, and not in one call. The owner's view: the narrator, Impersonate or any call can read a plan as the story in the same way (2026-12-20).
- **Decision 10 stays.** A direction states the standing situation and its pressure, not the next beat. The PK Girl's directions are rewritten in the design build ([ticket 36](36-build-the-pk-girl-data-for-the-new-design.md)). Until then, the directions are beats, and this sentence is what tells a call that a beat has not happened.

## What already exists (known, `main` at `30231fd3`)

- `render_objective` in `src/application/prompting/builders/sections.rs:84-90` writes `<Objective>`, the rendered direction and `</Objective>`. It calls `render_non_blank_layer(open, prefix, body, close)` with an empty prefix. The guided `/options` block passes its lead-in sentence as that prefix (`src/application/agents/options/prompt.rs`, `render_direction`).
- Two production callers: the narrator's assembler (`src/application/prompting/assembler.rs:753-755`, `render_objective_layer`) and the Options prompt (`options/prompt.rs:81`). After [ticket 27](27-build-options-read-the-narrators-story.md), only the assembler is left. Either order of the two tickets works.
- The calls that get the block: Narration, event Narration, Options and a Rewrite of a Narration. Impersonate, the Draft of typed input and the story memory writer get none (`docs/diataxis/explanation/prompt_system_design.md`, the Objectives section).
- Tests that hold the block: 4 matches of `<Objective>` in the `*_tests.rs` files of `src/`, and 5 in `tests/`.

## The build

1. Give `render_objective` a fixed lead-in sentence inside the block, before the direction. The proposed text: "Where the author wants the story to go next. It has not happened unless the story above shows it." Keep it one or two plain sentences. A Rewrite of a Narration reads "the story above" too, so do not name a call.
2. Update the tests that compare the block's text, and add one test that shows the sentence in the prompts of a Narration, an event Narration and Options, and in no Impersonate prompt.
3. Update `docs/specs/objectives.md` (line 3 and the Scenarios that describe the block), `docs/specs/options.md` Scenario 31, and the Objectives section of `docs/diataxis/explanation/prompt_system_design.md`.

## Checks

- `python build.py clippy`, then `python build.py --no-browser`.
- **The outside check.** Start a probe server on its own port and a new database, never the dashboard's. Play The PK Girl from the mall to the Narration after the kidnapping, about 8 Cycles, with `scripts/trial.py run` and a copy of `scripts/trial_setups/pk_girl_objectives.json` with another `out` folder. It costs under $0.05 (inferred from ticket 23). Show the `<Objective>` block of the kidnapping's event Narration call from the stored calls, and quote the last paragraph of that event Narration. Say whether it ends with the ride already under way. This is evidence for [ticket 31](31-task-the-demo-check.md), not a pass rule: one Narration cannot show a change.

## Not in scope

- Where an Objective's own lore entries sit, and a heading for them (point 10, still open).
- Which calls get the block. Impersonate and the Draft keep their written reason for no direction.
- The text of The PK Girl's directions.
- When the engine makes the next Objective current (the design build).

## Failure modes

- **The narrator stops following the direction.** "It has not happened" could make the narrator push less. The outside check shows one event Narration. Ticket 31 and the owner's play show more. If the narrator ignores the direction, the report of ticket 31 says so.
- **A test compares a whole prompt with a stored text.** Update the stored text in the same commit, and name the file in the report.
