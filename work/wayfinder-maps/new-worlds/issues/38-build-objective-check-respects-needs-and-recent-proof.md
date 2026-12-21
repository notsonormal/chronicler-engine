# Build: Objective check respects needs and recent proof

Type: build (AFK)
Status: resolved
Blocked by: [37](37-task-the-playtest-round-of-the-new-design.md)

## Question

Limit the Objective check call to `current` Objectives and immediate next Objectives whose `needs` are ended or `current` with `done_when`. Require proof that the outcome actually happened rather than stale quotes or speculation. This fixes Faults 1 and 2 of [the Ticket 37 playtest report](../assets/new-design-playtest-report.md).

## Context

- **Evidence (known, from [Ticket 37](../assets/new-design-playtest-report.md)).** Across 5 playtest Games (25 `"yes"` answers), checking every unended Objective caused 5 clear wrong ends and 1 structurally wrong end. In Achiever (`#69`), an invented Night-1 doctor naming an invented base satisfied `where_is_the_base` (Objective 15) and skipped 8 Objectives (`away_from_the_grey_building` through `the_empty_chair`). In Killer (`#63`, `#73`), the Objective check quoted lines from 14 to 44 Messages earlier (`#19`, `#59`) to close `the_chase` and `the_bridge_lead`.
- **Design choice (owner, 2026-12-20).** `needs` must act as a real progression gate while still letting a player skip one immediate `done_when` step (such as skipping the roadside bar to enter the grey building directly). A `done_by` Objective has no `done_when` because its Trigger must end it, so the check must not skip across an active `done_by` Objective.
- **Cost (known).** In Ticket 37, `objective_check` cost `$0.1641` (slightly more than `narration` at `$0.1512`) because it evaluated every remaining Objective with reasoning enabled on every Narration. Checking only the active frontier shrinks both output tokens and calls (for example, returning zero askable Objectives during a `done_by` opening).
- **Go port rule.** Every engine change on this map updates its spec in `docs/specs/`.
- **The branch.** Build on a branch from `new-worlds/integration`, and merge back into it.

## What already exists (known, `new-worlds/integration` at `c6983e3f`)

- **`askable_objectives`** (`src/application/agents/objective_check/utils/prompt.rs:9-23`): pure function returning every unended (`Waiting` or `Current`) Objective with a non-blank `done_when`. Its unit tests live in `src/application/agents/objective_check/utils/prompt_tests.rs`.
- **`build_objective_check_question`** (`src/application/agents/objective_check/utils/prompt.rs:25-46`): renders the `<ObjectiveCheck>` block with the list of askable Objectives and rules.
- **`check_objectives`** (`src/application/agents/objective_check/utils/orchestration.rs:17-75`) and **`job.rs:1022`** (`src/application/pipeline/job.rs:1022`): both production callers invoke `askable_objectives`. When `askable_objectives` returns empty, `job.rs:1022` skips launching the Objective check thread completely (saving calls and latency during a `done_by` opening), and `check_objectives` returns `ObjectiveCheckResult::default()`. No change to `job.rs` is needed.
- **Built-in preset:** `data/prompt_presets/objective_check/default.json` holds the role, instructions, writing style, and output format for `ObjectiveCheck`.
- **Completion & skip apply:** `ObjectiveProgress::mark_done_and_promote` (`src/domain/model/state/objective_progress.rs:171-244`) marks done Objectives `Done`, marks their unended transitive `needs` as `Skipped`, and promotes ready `Waiting` Objectives. No change is needed there.
- **Specs & docs:** `docs/specs/objectives.md` (currently states: *"It checks every unended Objective that defines a `done_when` sentence."*), `docs/diataxis/reference/narrative/agent_system.md`, `docs/diataxis/reference/narrative/prompt_system.md`, and `docs/diataxis/reference/game_flow.md`.

## The build

1. **Frontier rule in `askable_objectives`.** Return an Objective `O` if and only if `O` has a non-blank `done_when` and:
   - `O` is `Current`, **or**
   - `O` is `Waiting`, `O.needs` is non-empty, and every key `N` in `O.needs` is either ended (`Done` or `Skipped`) or (`Current` and has a non-blank `done_when`).
   An Objective waiting behind a `Waiting` dependency, a missing dependency key, or a `Current` `done_by`-only Objective is not asked about. Preserve World order.
2. **Tighten the proof rule in the preset and question block.** Update `data/prompt_presets/objective_check/default.json` and `build_objective_check_question` (`prompt.rs`) so that:
   - `"done": true` requires the story prose (especially recent Messages / `<LatestMessage>`) to show the actual outcome happened — not speculation, not an unrelated vehicle or place, and not a refusal or passing mention from many Messages earlier.
   - When an Objective describes a concrete target (such as a helicopter trail or a specific lead), unrelated guesses or side tracks stay `false`.
3. **Update specs and docs.** Update `docs/specs/objectives.md` (overview prose plus a Gherkin scenario proving a `Waiting` Objective two steps ahead or behind a `done_by` Objective is not asked, while an immediate next Objective behind a `Current` `done_when` Objective is asked), plus `docs/diataxis/reference/narrative/agent_system.md`, `prompt_system.md`, and `game_flow.md`. Keep `CONTEXT.md` consistent if its `Objective check` entry mentions "every unended Objective".

## Checks

- **Unit tests (`prompt_tests.rs`):**
  - Update existing tests `askable_objectives_omits_ended_and_done_by_only_entries` (`prompt_tests.rs:66`) and `prompt_places_question_after_history_omits_objective_direction_and_renders_world_blocks` (`prompt_tests.rs:106`) so `waiting_obj` declares `needs: ["current_obj"]` (matching real World graphs).
  - `Current` `done_when` Objective is included.
  - Immediate next `Waiting` Objective behind a `Current` `done_when` Objective is included (both single dependency and multi-dependency where all other `needs` are already ended).
  - `Waiting` Objective two hops ahead (needing a `Waiting` Objective) is excluded.
  - `Waiting` Objective behind a `Current` `done_by`-only Objective is excluded (and during a single `done_by` opening, `askable_objectives` returns empty so `job.rs:1022` skips the call completely).
  - Parallel `Current` Objectives (two branches active at once) are both included along with each branch's immediate next `done_when` Objective.
- **HTTP / integration tests:** Add or extend an Objective test matching the updated `docs/specs/objectives.md` scenario.
- **Gate:** `python build.py --no-browser` passes with zero warnings or Vale errors.
- **Outside check:** Replay the stored Achiever `#69` and Killer `#63`/`#73` prompts (or run a 10-Cycle probe on a fresh DB with `opencode-go-deepseek-v4.1-flash`, under `$0.03`, inferred) and report:
  1. Zero `objective_check` calls made while `an_evening_at_the_mall` (`done_by: cassie_taken`) is `Current`.
  2. The `<ObjectiveCheck>` list on a Day-1 Narration shows at most 2 Objectives (`current` + immediate next), never `where_is_the_base`.
  3. On Achiever `#69` / Killer `#63` cases, the tightened prompt no longer returns wrong `"yes"` answers on stale quotes or off-route guesses.

## Not in scope

- Changing `ObjectiveProgress::mark_done_and_promote` or adding new `objectives.json` schema fields (such as `any_needs` or `optional`).
- Changing the Quantifier, Options, or Impersonate presets ([Ticket 39](39-build-quantifier-and-options-knowledge-boundaries.md)).
- Editing *The PK Girl* World data ([Ticket 40](40-build-simplify-the-pk-girl-flow.md)).

## Failure modes

- **Blocking a legitimate 1-step skip (such as Autoplay skipping `the_chase` to finish `the_bridge_lead` at `#19`, or skipping `the_bridge_lead` straight into `the_small_window`).** The immediate-next rule keeps 1-step skips alive across `done_when` Objectives. Unit tests verify this case.
- **A `Waiting` Objective with `needs: []` somehow remaining `Waiting`.** `ObjectiveProgress::starting` starts all empty-`needs` Objectives as `Current`, and guarding `O.needs` non-empty avoids accidentally asking an orphaned unstarted Objective if state is malformed.
- **A `done_by` Objective paired with a non-empty `done_when` (invalid by schema).** Schema validation already forbids setting both `done_by` and `done_when`. Checking `done_by.is_none()` alongside non-blank `done_when` makes the guard airtight even on hand-built test fixtures.

## Answer

Merged to `new-worlds/integration` as `1cc8b656` (commit `7ce7aeab`, verified under `77ccd38a` with `python build.py --no-browser`: `296` guardrail and `1372` integration tests passing, `850 / 850` spec coverage, `vale` clean).

- **Frontier rule:** `askable_objectives` (`src/application/agents/objective_check/utils/prompt.rs`) now returns only `Current` `done_when` Objectives (with `done_by.is_none()`) and immediate next `Waiting` `done_when` Objectives whose `needs` are non-empty and all ended or `Current` with `done_when`.
- **Proof rule:** Tightened `data/prompt_presets/objective_check/default.json` and `build_objective_check_question` to require recent prose / `<LatestMessage>` proof and reject speculation, stale passing mentions, and off-target substitutes.
- **Specs & docs:** Updated `docs/specs/objectives.md` (Scenario 11 + HTTP test `test_objective_check_asks_only_the_active_frontier_http`), `CONTEXT.md`, and the reference docs.
- **Outside check (`deepseek-v4.1-flash`, `design-round-1` replays):**
  - `Achiever #69` (`away_from_the_grey_building` Current): frontier holds only `["away_from_the_grey_building", "monikas_house"]` (`where_is_the_base` omitted), returning `done: false` for both.
  - `Killer #63` (`the_chase` stale quote): returned `done: false` for both `the_chase` and `the_bridge_lead`.
  - `Killer #73`: `the_bridge_lead` still matched an unrelated `"No. The grey van"` line, confirming the sharper helicopter-specific `done_when` in [Ticket 40](40-build-simplify-the-pk-girl-flow.md).
