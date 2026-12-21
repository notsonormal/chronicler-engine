# Build: Objectives with needs

Type: build (AFK)
Status: resolved
Blocked by: none (decisions 47 and 50 resolved; [ticket 31](31-task-the-demo-check.md) merged)

## Question

Replace the one ordered list of Objectives, with one current at a time, by Objectives that name what they need. Several Objectives can then be current at once, and a part of the story that already happened is skipped. Each Objective also lists its material, which loads when the Objective becomes current. This is build 1 of [the whole design](../assets/how-a-story-moves-on-design.md), section 5.

## Context

- **Decisions of [ticket 21](21-grilling-how-a-story-moves-on.md)** that this ticket builds: 2 (needs and the skip rule), 11 (four states), 12 (`needs`, the order of the list), 13 (the Scenario list), 14 (what the build covers), 17 (an Objective ends only in the state of a saved Narration), 40 (an ended Objective stays ended), 44 (the material list), 47 (append-only `<ObjectiveStarted>` / `<ObjectiveEnded>` lifecycle stream + post-cut re-inclusion for active Objectives), and 50 (no old-database upgrade step).
- **Why (known).** In the ticket 15 and 19 runs, an Objective stayed current when the story took another route, and the material of an Objective that ended on its first Narration never loaded (the ride to Langston Bridge, 3 of 5 runs). See section 2 of the design.
- **The branch.** The design track builds on `new-worlds/integration`, made again from `main` after the demo. Each ticket of it gets its own branch from there and merges back. `main` gets the design track after the playtest round ([ticket 37](37-task-the-playtest-round-of-the-new-design.md)).
- **Between this ticket and [ticket 33](33-build-the-objective-call.md),** only a `done_by` Trigger can end an Objective on the branch. This ticket removes the Quantifier's "done" question, and ticket 33 adds the call that replaces it.
- **The facts below** come from a read of `main` at `30231fd3` (2026-12-20). Check the line numbers again before the build.

## What already exists (known, `main` at `30231fd3`)

- **One current Objective.** `ObjectiveProgress` is `Current { key, narrations } | Done` (`src/domain/model/state/objective_progress.rs:10-16`). `advance` takes the next item of the list (`:72-92`), and `starting` picks the first one (`:21-39`). `SwipeState.objective` holds one value (`src/domain/model/state/swipe_state.rs:33-35`).
- **Where one Objective passes.** `WorldView.objective` (`src/domain/model/agent.rs:104`) gives one Objective to the narrator (`src/application/pipeline/job.rs:691`), Options (`src/application/agents/options/types.rs:19`) and the Quantifier (`src/application/agents/quantifier/utils/orchestration.rs:59`). `render_objective` writes one `<Objective>` block (`src/application/prompting/builders/sections.rs:84-91`). The debug state has `objective` and `objective_narrations` (`src/application/debug/dto.rs:33,35`, filled in `src/application/games/view_query.rs:188-196`).
- **The rules.** `objective_rules::advance` (`src/domain/model/utils/objective_rules.rs:33-59`) loads the keyed entries that the new direction names. `matches_objective` (`src/domain/model/utils/game_rules.rs:379-421`) compares a Trigger's `objective` with the one current key. One apply moves at most one Objective (`game_rules.rs:117-132`). The Quantifier's "done" answer moves it (`game_rules.rs:116-128`).
- **A `done_by` end (differs from decision 17).** `advance_on_done_by_trigger` (`game_rules.rs:137-163`) ends the Objective in the state of the Narration whose apply matched the Trigger. The event Narration's state only marks the Trigger fired (`src/domain/model/generation.rs:114-119`). So a failed event call still ends the Objective. Decision 17 says it ends nothing.
- **The Scenario.** `StartingScenario.objective: Option<String>` (`src/domain/model/scenario.rs:21-23`). Every earlier Objective counts as done by its place in the list.
- **Material today.** A repeating, load-only Trigger that names an Objective loads its entries while the Objective is current (`record_trigger_loads`, `game_rules.rs:196-209, 260-283`). Its keys go into `SwipeState.held_by_repeating_triggers` (`swipe_state.rs:30-32`). `LorePlacer::post_cut_keys` (`src/application/prompting/builders/lore_placement.rs:176-203`) brings a held entry back after a history cut. Trigger loads take only entries with `mode == Keyed` (`game_rules.rs` near 246, `lore_placement.rs:186`). The 21 entries that The PK Girl's load-only Triggers load are all keyed. Only `rosa_complex` has a key word ("Wautomec Valley"), so the others load only through a Trigger.
- **The Quantifier's question.** `objective_question` in `src/application/agents/quantifier/prompt.rs:55-71`, `objective_done` in `quantifier/types.rs:50,59,77`, `src/domain/model/quantifier.rs:15,28`, and the reader `quantifier/utils/parser.rs`.
- **Data and checks.** `Objective` has no name field, and `data/schemas/objectives.schema.json` refuses extra keys (`src/domain/model/objective.rs:9-21`). `scripts/validate_data.py` checks Objectives at `:278-417`. `scripts/trial.py:1530-1556` reads `state["objective"]`.
- **Tests that pin one current Objective.** All of `src/domain/model/utils/objective_rules_tests.rs` and `tests/http/objectives.rs`. Parts of `game_rules_tests.rs`, `opening_tests.rs:90`, `swipe_state_tests.rs:86`, `world_tests.rs:70`, `dto_tests.rs`, `tests/http/worlds.rs:1590`, `tests/http/options.rs:1418`, `tests/http/triggers.rs:807`, `tests/storage/world_storage.rs`, `scripts/tests/test_validate_data.py` and `scripts/tests/test_trial.py:2398-2563`. The Quantifier tests that read `objective_done` are in `quantifier/utils/parser_tests.rs:253-300`, `agent_tests.rs` and `orchestration_tests.rs`.

## The build

1. **The data.** An Objective gets `needs` (a list of Objective keys, may be empty) and `material` (a list of lore entry keys, may be empty). A Scenario's `objective` becomes `objectives`, a list of the Objectives current at its start. The key stays the name: no name field (decision 14 designs a one-line name, but does not build it). Change the schemas, `WorldManifest`, the World types and `scripts/validate_data.py`. The validator refuses a `needs` or Scenario key that no Objective has, a loop of `needs`, and a `material` key that no lore entry has.
2. **The states.** The Swipe state holds, for each Objective, one of waiting, current, done or skipped, and a count of Narrations for each current Objective. The rules, all in the domain:
   - At the start of a Game, every Objective that the Scenario names is current. Every Objective that they need, directly or through others, is done. With no Scenario list, every Objective without `needs` is current.
   - An apply takes a list of Objective keys that are done (from [ticket 33](33-build-the-objective-call.md) later, and empty until then). Each one that is not ended becomes done. Each Objective that it needs, directly or through others, and that has not ended, becomes skipped.
   - Then each waiting Objective whose `needs` are all done or skipped becomes current, with a count of 0. Repeat until nothing changes.
   - An ended Objective stays ended. Only a Retry undoes it, because the Swipe state holds it (decision 40).
   - Only a Narration adds 1 to the count of each current Objective, as today.
3. **A `done_by` end follows decision 17.** The Objective ends in the state of the event Narration that the Trigger writes. A failed event call ends nothing, and the Trigger can fire again on the next Narration, or the player uses Retrigger. A `done_by` Trigger with no event Narration ends its Objective in the state of the Narration that matched it, as today.
4. **Triggers.** A Trigger's `objective` condition means "this Objective is current". Its `after` counts that Objective's own Narrations. The other conditions stay.
5. **Material and lifecycle stream (decision 47).** Keep history append-only so prompt caching stays intact. When an Objective becomes current at a Message, append `<ObjectiveStarted>` (naming the Objective and its material) at that Message. When an Objective ends (`done` or `skipped`) at a Message, append `<ObjectiveEnded>` (naming the Objective and its end status) at that Message. Keep the active `<Objective>` direction block after the history for recency. On a history cut, re-include an active Objective's material if its `<ObjectiveStarted>` left the history; once ended, a cut drops it.
6. **The prompt.** The `<Objective>` block holds the direction of every current Objective, in the order of the World's list, under the plan sentence of [ticket 28](28-build-the-objective-block-says-that-it-is-a-plan.md). The calls that get the block stay the same.
7. **The Quantifier loses its "done" question.** Remove `objective_question`, `objective_done` and their tests. The Quantifier keeps movement and the Characters present.
8. **The PK Girl keeps working.** Add `needs` to its Objectives so that each one needs the one before it, and change its three Scenarios to the `objectives` list. Do not change its texts or Triggers here: that is [ticket 36](36-build-the-pk-girl-data-for-the-new-design.md).
9. **Old databases (decision 50).** No upgrade step. Refuse an old Swipe state shape with a clear error telling the player to start a new database, and never guess.
10. **The debug state** shows each Objective with its state, and the count of each current one. Change `dto.rs`, `view_query.rs` and their tests.
11. **The docs.** `docs/specs/objectives.md` (all Scenarios), `docs/specs/worlds.md` Scenario 25, `docs/specs/triggers.md` Scenario 9, `docs/diataxis/reference/game_flow.md`, `narration_system.md`, `prompt_system.md`, `agent_system.md`, `docs/diataxis/explanation/prompt_system_design.md` and `agent_system_design.md`, and `CONTEXT.md` (Objective, Scenario, Swipe state, and the new words: needs, waiting, current, done, skipped, material).

## Checks

- **Tests.** Domain tests for each rule of step 2, including:
  - a done Objective skips every Objective that it needs, through two steps.
  - two Objectives become current at once when they need the same done Objective.
  - an Objective that needs two others waits until both have ended.
  - a Retry undoes a done, a skip and a load of material.
  - a failed event call of a `done_by` Trigger ends nothing (step 3).
  - the material of an Objective that ends on the Narration where it starts still loaded on that Narration.
  HTTP tests replace `tests/http/objectives.rs`. The Python tests cover the validator and `scripts/trial.py`.
- **The gate model.** This ticket changes `view_query.rs`, so run `/verify-gate` (`.agents/skills/verify-gate/SKILL.md`).
- `python build.py --no-browser`, then the full gate before the merge into `new-worlds/integration`.
- **The outside check.** Start a probe server on its own port and a new database, never the dashboard's. Play 3 Cycles of The PK Girl from each of its three Scenarios, with the stub model if the server can use it, else a paid model (under $0.05). Show from `GET /debug/state` which Objectives are current, done and skipped at the start of each Scenario, and show one narrator prompt with its `<Objective>` block.

## Not in scope

- The Objective call ([ticket 33](33-build-the-objective-call.md)), the nudge ([ticket 34](34-build-the-nudge.md)) and The PK Girl's new texts ([ticket 36](36-build-the-pk-girl-data-for-the-new-design.md)).
- What decision 42 puts off: several endings, an Objective that fails, "needs enough of", a Trigger condition on a done Objective, an Objective's Region.
- An editor for Objectives in the dashboard. The World form keeps the Objectives that it does not show, as today.

## Failure modes

- **A Trigger of an Objective that a skip ends.** Its condition stops matching, so its event never plays. This is the purpose of the skip rule. Say in the report which PK Girl Triggers a skip can pass over.
- **Many current Objectives.** A World whose Objectives have no `needs` makes all of them current at the start. The validator does not refuse this, because a side goal is valid. Say in the report how long the `<Objective>` block gets for The PK Girl.
- **An old Game.** If the owner chose D1, an old Game refuses to load. Check that the error names the cause and does not crash the server.

## Answer

Built and merged into `new-worlds/integration` (commits `02a4e02e`, `ff7ea76c`, `758dfbb5`, and `2481a08c`).

- Replaced the single ordered Objective list with `needs`, `material`, the four per-Objective states (`waiting`, `current`, `done`, `skipped`), per-Objective Narration counts, the skip rule, and `Scenario.objectives`.
- Moved `done_by` Objective completion onto the saved event Narration state (decision 17) so a failed event call ends nothing.
- Added the append-only `<ObjectiveStarted>` and `<ObjectiveEnded>` lifecycle blocks in history with post-cut material re-inclusion for current Objectives (decision 47), and removed `objective_done` from the Quantifier.
- Refused old Swipe state shapes with a clear error instead of migrating them (decision 50), updated debug state, docs, `CONTEXT.md`, and verified the gate model.
- Verified in Round-1 and Round-2 playtests ([ticket 37](37-task-the-playtest-round-of-the-new-design.md) and [ticket 41](41-task-targeted-verification-across-chapters-1-to-7.md)).
