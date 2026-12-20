# Build Objectives

Type: build (AFK)
Status: resolved
Blocked by: 12 (resolved)
Plan review: done at `0cdb3504`. The owner decided the last section on 2026-12-18.

## Question

Build the Objectives that [Objectives that steer a story](12-grilling-objectives-that-steer-a-story.md) designed. A World has an ordered list of Objectives, and one is current. The narrator sees only the current Objective's direction. The Quantifier says when it is done, or a named Trigger marks it done. Triggers can wait for an Objective and for a count of Narrations. A Scenario names the Objective it starts at.

## Context

- **The design** is the Answer of ticket 12, points 1 to 7, 10 and 12. It overrides anything here. Words are from `CONTEXT.md`, which gains the word Objective in this build.
- **Left to this build** (ticket 12, "Not decided here"): the JSON shape of `objectives.json`, its schema, the checks of `scripts/validate_data.py`, and whether event Narrations add to the count. The decisions below propose each one.
- **The first case** is The PK Girl. Its data is a separate ticket, [Write The PK Girl's Objectives](15-build-write-the-pk-girl-objectives.md), which waits for this one. This build ships no Objectives for the seeded Worlds. A World without `objectives.json` plays as today.
- **Checks.** A change of the prompt assembly needs its seam cases. `/verify-gate` runs only when a function that `.agents/skills/verify-gate/coverage.toml` lists changes. `Job::update_state` and `Job::options_step` are listed. `Job::analyse` is not. Build so that the two listed functions stay as they are. A trial with paid calls needs the owner's yes.

## What already exists (known, `chronicler-engine@0cdb3504`)

- **The Quantifier** follows each analysed generation: Narration, Impersonate and event Narration, but not a Draft (`src/application/pipeline/job.rs:412-417`, `src/domain/model/generation.rs:74-76`). `Job::analyse` (`job.rs:920-940`) builds the input from the state before the generation. The reply is read into `QuantifierJsonResponse` (`src/application/agents/quantifier/utils/parser.rs:15-30`). That struct also reads from a list of its fields in order. `QuantifierResult` (`src/domain/model/quantifier.rs:5-12`) keeps the Characters and the movement. The system prompt is the preset plus generated lists (`src/application/agents/quantifier/prompt.rs:26-52`). A reply that does not parse gives a low-confidence fallback (`utils/orchestration.rs:113-161`). `scripts/eval/quantifier.py` copies the parser, and `parser_tests.rs` and `scripts/tests/fixtures/eval/quantifier_answers_issue73.jsonl` keep the copy matched.
- **The game rules** (`src/domain/model/utils/game_rules.rs:41-83`) set the Characters, evaluate Triggers (`240-330`), load their entries (`106-203`) and count meetings. They know no count of Narrations. An event Narration skips movement and Triggers (`:49`, `:64-65`).
- **A fired Trigger.** One with a `narration` joins `fired_triggers` only when its event Swipe is written (`src/domain/model/generation.rs:115-121`). A load-only one joins in `apply` (`game_rules.rs:138-140`). Only the first matching Trigger with a `narration` makes the event (`:122-136`).
- **The Swipe state** (`src/domain/model/state/swipe_state.rs:19-31`) holds movement, scene, encounters, fired Triggers, the event record and loaded entries. Each Swipe stores its own copy. A new Swipe clones the start state (`generation.rs:96-150`). A Retry starts from the state before the last Message (`src/domain/model/tail.rs:26-44`).
- **A Scenario** (`src/domain/model/scenario.rs:7-19`) reaches the state through `SwipeState::starting` (`swipe_state.rs:34-52`, `129-181`). `opening.rs:27-76` scans the Scenario text for key words at Message 0.
- **The Author's Note** is the precedent: `fixed_after_layers` (`src/application/prompting/assembler.rs:654-661`), shared by `fixed_tokens` (`:447`, the budget) and `assemble` (`:539`), and `render_authors_note` (`src/application/prompting/builders/sections.rs:75-79`). Options builds its own prompt (`src/application/agents/options/prompt.rs:63-92`) from `WorldView` (`src/domain/model/agent.rs:92-101`). `tests/http/games_authors_note.rs` is the model for a prompt test.
- **Key word loading** of the narrator: `loaded_for_call` (`src/application/narration/narrator.rs:289-312`) scans the Input, a Guide or an Impersonate direction. It keeps the result for that call only. The anchor is the last history row.
- **Storage.** `worlds.triggers` is a JSON column. The last migration step is 54 (`src/adapters/driven/storage/utils/plumbing.rs:94-97`). A step that adds a column checks `has_column` first (`:302-315`). A World row is written by `world_column_values` and `WORLD_COLUMNS` (`src/adapters/driven/storage/worlds.rs:276-306`, `382-397`) and read by `DbWorld` (`models/world.rs:14-57`).
- **Seeding.** `process_world_dir` reads `triggers.json` and `lorebook.json` only when the World is not in the database (`src/bootstrap/load.rs:113-135`). An existing World is never refreshed. Deleting a World records a tombstone, so it does not seed again (`worlds.rs:358-378`).
- **The dashboard.** The World form parses `scenarios_json` into `StartingScenario` and starts from the stored card, so Triggers and the Lorebook survive (`src/adapters/driving/http/worlds/handlers/worlds.rs:50-53`, `158-212`). The create path builds a new `WorldCard` (`:85-102`). The Trigger editor rebuilds the Trigger and copies only `region_id` and `loads` (`src/application/trigger_catalogue.rs:141-175`). It would drop `objective` and `after`. Delete and move keep the rest (`:177-210`).
- **The debug view** (`src/application/games/view_query.rs:162-195`, `src/application/debug/dto.rs:22-41`). `dto_tests.rs` lists each field and no spec names them.
- **Data checks.** Both `data/schemas/world.schema.json` (Scenario) and `triggers.schema.json` set `additionalProperties: false`. `validate_data.py` checks Trigger keys, loads and Scenario `fired_triggers` (`scripts/validate_data.py:180-326`).

## Wiring

- **Data.** `data/worlds/<key>/objectives.json` and `data/schemas/objectives.schema.json`. Add the file to `validate_all` and to `process_world_dir`. Seed data of `tests/data` is checked too (`SEED_DIRS`).
- **Storage.** `WorldCard.objectives` (`src/domain/model/world.rs`). A column `worlds.objectives TEXT NOT NULL DEFAULT '[]'` in migration step 55, with `has_column`. Update `WORLD_COLUMNS`, `world_column_values`, `DbWorld` and the create handler.
- **Trigger.** Optional `objective` and `after` on the model, the schema and `trigger_matches`. `Trigger::validate_fields` refuses `after` without `objective`. `update_trigger` keeps both fields.
- **Scenario.** Optional `objective` on the model and the schema. `SwipeState::starting` reads it. The World form round-trips it, because it parses into `StartingScenario`.
- **Swipe state.** One field with a serde default, holding the current key and the count, or "done". A state without it means no Objective. An Objective key that the World lacks is skipped and logged, as a missing Character is.
- **Quantifier.** Ask only when the current Objective has a "done when" sentence and the generation is a Narration or an event Narration. Put the question in a generated block of `build_system_prompt`, not in the preset. Read `objective_done` leniently: a wrong type reads as false and never drops the Characters or the movement. Carry it in `QuantifierResult` and in the fallback. Put the current Objective in `WorldView` (built by `WorldBundle::view`), not in `HookInput`. `analyse` blanks it for Impersonate.
- **Game rules.** One `GameWorld.objectives` list. The order inside `apply` is decision 3.
- **Prompt.** A `<Objective>` layer in `fixed_after_layers`, after `<AuthorsNote>`. It is blank for Impersonate (`PromptContext.impersonate`) and for a typed-input Draft. A Rewrite of a Narration shows it. The same block in the Options user prompt. The story memory writer gets none (decision 6).
- **Key words.** Scan the direction when an Objective becomes current, in `apply`, and at the opening (decision 5).
- **Debug view.** `objective` (key or null) and `objective_narrations` in `DebugStateView`, and in `dto_tests.rs`.

## Which generations act

| Generation | Quantifier runs | Asks `objective_done` | Adds to the count |
|---|---|---|---|
| Action, Continue, Guide, Autoplay Option | yes | yes | yes |
| Retry, Rewrite then use | yes, from the state before the Message | yes | once, because the start state is older |
| Event Narration, Retrigger | yes | yes | decision 2 |
| Impersonate Input | yes | no (a player attempt is no outcome) | no |
| Draft of typed input, Rewrite Draft call | no | no | no |

An Autoplay Cycle is an Impersonate and a Continue, so it adds one. The opening adds none.

## Tests (`tests/STRATEGY.md`)

- **Spec scenarios** in a new `docs/specs/objectives.md`, tier 1 in `tests/http/objectives.rs`, read from `ScriptedModel::calls()` and `/debug/state`: the direction shows in Narration, event Narration and Options calls and not in Impersonate. A later one never shows. The Quantifier is asked only with a "done when". "Done" moves to the next. A named Trigger moves it. A Trigger with `objective` and `after` waits. A Retry undoes an advance. A Scenario Swipe starts at its Objective. The debug state shows key and count.
- **One scenario in `docs/specs/triggers.md`**: an edit keeps `objective` and `after`. **One in `worlds.md`**: a Scenario edit keeps `objective`.
- **Unit tests** (the exception list names `apply` and the parsers): `game_rules_tests.rs` for the order rule, one advance per apply and the last Objective. `parser_tests.rs` for `objective_done` present, absent, a wrong type and the list form. Update `scripts/eval/quantifier.py` and its fixture.
- **Storage** (`tests/storage/world_storage.rs`): the column round-trip, and migration 55 from a step 54 database (the `plumbing_tests.rs` pattern).
- **Bootstrap**: seed a temporary World with `objectives.json`. Do not edit the shared `tests/data` World.
- **Python**: `scripts/tests/test_validate_data.py` for each check below.
- **Blast radius** (mechanical, found by search): about 58 `Trigger` literals, with 18 in `game_rules_tests.rs` and 24 in `tests/http`. 12 `StartingScenario`. 7 `SwipeState`. 4 `QuantifierResult`. 5 `WorldCard` and 99 that use `..Default`. 6 `WorldView`. 3 `GameWorld`. 2 `DebugStateView`. 8 `QuantifierPromptContext`. 4 `OptionsPromptContext`. 2 `PromptContext`. 11 `SwipeState::starting` calls.

## Data checks (`validate_data.py`, schema)

- FAIL: a duplicate or badly formed Objective key, or a blank direction.
- FAIL: `done_by` that names no Trigger, or a Trigger whose `objective` is another Objective.
- FAIL: an Objective with both `done_when` and `done_by`, or with neither (decision 1).
- FAIL: a Trigger `objective` or a Scenario `objective` that the World lacks, or one in a World with no Objectives.
- FAIL: a Trigger `after` without `objective`.
- WARN: a repeating Trigger with `after`.

## Failure modes

- The Quantifier says "done" too early. A Retry undoes it. The trials measure how often.
- No Quantifier Agent, or a failed call: `objective_done` reads false. An Objective with a "done when" then never ends. Only a `done_by` Objective still moves.
- The `done_by` Trigger is deleted in the dashboard. The Objective never ends. Log it at run time.
- A done-by Trigger with a `narration` advances at match, so its event Narration shows the next direction (decision 4).
- An existing database never receives `objectives.json` or the new Trigger fields (decision 9).
- The Trigger editor cannot save a Trigger without a Character (`triggers.rs:69-90`). Timed Triggers cannot be edited there today.
- The last Objective is done. No section shows, and a Trigger that names an Objective cannot fire.

## Not in scope

- The PK Girl's data and trial scripts (ticket 15). An on-screen hint (ticket 12, point 9). Editing Objectives or the new Trigger fields in the dashboard. A flag in the Trigger list for a missing Objective. Branches and side quests. A refresh of seeded Worlds (decision 9).

## Done when

- The wiring above is built, with its tests. `python build.py` passes, and `/verify-gate` passes if a listed function changed.
- `CONTEXT.md` defines Objective, and its Quantifier, Trigger and Scenario entries follow. The specs `objectives.md`, `triggers.md`, `worlds.md` and `options.md` hold the scenarios. The reference docs `storage.md`, `game_flow.md`, `narrative/prompt_system.md`, `narrative/agent_system.md`, `startup.md` and `frontend/dashboard.md` follow. [Notes for writing a World](../assets/notes-for-writing-a-world.md) gains an Objectives section, the new rows in its matrix and fields in sections 2 and 5, and the rule of ticket 12, point 12: a timed Trigger assumes no place. `http_routes.md` does not change, because no route is new.
- From the docs audit of 2026-12-18: `prompt_system_design.md` says why `<Objective>` sits after `<AuthorsNote>` and why the memory writer and Impersonate see no direction. `agent_system_design.md` says why the done question is generated into the Quantifier's System prompt and adds no call. `narrative/narration_system.md` holds the table of which generations ask `objective_done` and which add to the count. `docs/specs/actions.md` changes only if the order of Trigger evaluation inside `apply` changes for a scenario of it. It did not: the Objective steps come before the Triggers, and no scenario of `actions.md` holds an Objective.
- `/code-review` runs and its findings are fixed. The owner approves the merge.

## Decisions (owner, 2026-12-18)

The owner accepted the recommendation of each decision below. Decision 9 (b) is not a ticket yet. The map lists it as not yet specified.

**Round 1**

1. **The shape of `objectives.json`.** (a) An array like `triggers.json`: `{ "key", "direction", "done_when" or "done_by" }`, where `done_by` is a Trigger key. (b) An object with a header. Recommend (a). Exactly one way to be done. The last Objective may have neither, because it ends the story. If you want no exception, say so.
2. **Do event Narrations add to the count?** (a) No. Only Narration counts. (b) Yes. Recommend (a). The count measures the player's turns, and an event belongs to the turn that fired it. Impersonate never counts.
3. **The order inside `apply`.** (a) Count, then the Quantifier's advance, then Triggers on the new state, then the advance by a fired `done_by` Trigger. At most one advance of each kind, and a `done_by` Trigger is held back in the apply where its Objective became current. (b) Triggers first, on the old state, then one advance. Recommend (a). A chapter's load-only Trigger then loads at once. With (b) it loads one Narration late.
4. **Which Trigger "fires" a `done_by`.** (a) At match in `apply`. (b) When its event Swipe is written (`generation.rs:118`). Recommend (a). It is one place in the game rules. The cost: the event Narration shows the next direction. The author writes for that. Depends on 3.
5. **Key word loading from a direction.** (a) Stored in `loaded_entries` at the Message that made the Objective current, and at 0 for a Scenario start. Options and the debug view see it. (b) Per call, like a Guide. Recommend (a). The anchor is then the Narration that finished the earlier Objective. The entry stays loaded after the chapter, as a Trigger load does.
6. **The story memory writer.** (a) Sees no direction. (b) Sees the current one. Recommend (a). Memory records what happened, and a plan in it reads as a fact.
7. **Where the Quantifier question lives.** (a) A generated block in `build_system_prompt`. (b) The stored preset and a migration. Recommend (a). No Objective means no extra words, and no stored preset changes.

**Round 2**

8. **Storage.** (a) A new column, migration 55. (b) A key inside an existing JSON column. Recommend (a). It matches `triggers` and `lorebook`.
9. **How ticket 15's data reaches an existing database.** The seed skips a World that exists, a World with Games cannot be deleted, and a deleted one does not seed again. So no edit of `triggers.json`, `world.json` or `objectives.json` reaches an old database. (a) Play on a fresh database. (b) A separate ticket that refreshes a seeded World from its files. (c) A one-time fill of only the empty `objectives` column. (c) does not carry the new Trigger fields, so it is not enough. Recommend (b) before ticket 15 is played, and (a) until then.

## Answer

Objectives are built as ticket 14 and ticket 12 designed them, on the branch `new-worlds/14-objectives`. Merged to `main` on 2026-12-20 as `7108bba1`.

**What was built**
- **Data and storage.** `objectives.json` with its schema, `validate_data.py` checks and tests, seeding in `process_world_dir`, the column `worlds.objectives` (migration step 55 with `has_column`), and the World form and create handler.
- **Model.** `Objective`, `ObjectiveProgress` in the Swipe state (a state without it means none), `Trigger.objective` and `after` (`validate_fields` refuses `after` alone), and `StartingScenario.objective`. The Trigger editor and the World form keep the new fields.
- **Game rules.** `game_rules::apply` runs the Objective steps in the order of decision 3, and `objective_rules.rs` holds them. A new direction loads the keyed entries it names (decision 5), and so does a Scenario start.
- **Prompts.** `<Objective>` after `<AuthorsNote>` for a Narration, an event Narration, a Rewrite of a Narration and Options. Impersonate, a Draft of typed input and the memory writer see none.
- **Quantifier.** A generated block asks `objective_done` only for an Objective with a "done when" after a Narration or an event Narration. A wrong type reads as false. `scripts/eval/quantifier.py` and its fixture follow.
- **Debug view.** `objective` and `objective_narrations`.
- **No seeded Objectives.** The seeded Worlds and `tests/data` hold no `objectives.json`.

**Checks.** The full `python build.py` passes: 296 guardrail tests, 1270 integration tests (lib, http, storage and bootstrap) and 13 browser tests, plus the Python tests, Vale and the data checks. `/verify-gate` did not run, because no function of `coverage.toml` changed (`python scripts/verify_coverage.py check` agrees). Spec scenarios: `objectives.md` 1 to 8, `options.md` 31, `triggers.md` 9, `worlds.md` 25.

**Code review.** `/code-review` ran against the merge-base with two `strong-reviewer` runs. Fixed:
- A `done_by` event Trigger that matched but lost to an earlier event Trigger ended its Objective, so its own event could never fire. It now ends the Objective only in the apply where it fires. This refines decision 4 (a); the game rules still decide it in one place.
- A `done_by` Trigger with no `objective` could fire early and then never end its Objective. `validate_data.py` now fails it.
- A missing `done_by` Trigger and a Trigger that names an Objective the World lacks now log a warning.
- Added tests: the prompt seam cases (typed-input Draft and Rewrite), direction loading at the opening, and `Trigger::validate_fields`.
- Not changed: four places apply "no direction for a player attempt", because each reads a different fact (a prompt flag, a Draft, a Quantifier question). Opening and `apply` load a direction with different anchor rules.

**Departures from the ticket**
- The order, advance and last-Objective unit tests are in `objective_rules_tests.rs`, not `game_rules_tests.rs`, which would pass the 2000-line limit.
- `docs/specs/actions.md` is unchanged: the Objective steps come before the Triggers, and no scenario of it holds an Objective.

**Commits**

```
177de641 feat(objectives): model, game rules, prompt layer, Quantifier question, storage column (slice 1)
197e9ff8 feat(objectives): schema, validate_data checks, debug view, typed-input Draft blank
b1a8e6aa test(objectives): migration 55 test and pre-55 schema preparation
1fc7b3ba test(objectives): spec and tier 1 scenarios
26a4455c test(objectives): Options, Trigger edit and World update scenarios
d8dbadd3 feat(objectives): eval reader and fixture read objective_done; apply ignores a Trigger of an unknown Objective
78a26930 test(objectives): storage round trip, bootstrap seed and parser cases
4f1ecfdf docs(objectives): CONTEXT, reference, explanation, notes for writing a World
447d3466 docs(objectives): prose fixes; move Objective rule tests to their own file
d56cd4d1 fix(objectives): code-review findings (done_by fires with its event, missing-Trigger logs, seam tests)
```
