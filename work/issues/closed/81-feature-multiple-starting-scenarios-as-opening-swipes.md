# Load a World's starting scenarios as Swipes on the opening Message

Source: owner decision (2026-12-12) after prompt-evals ticket 09 showed Redmist Estate's third-person opening (`approaches {{user}}`) poisoning second-person and Interactive Fiction Games.

## Goal

When a World defines more than one starting scenario in `scenarios`, a new Game loads every starting scenario as a `Maker::WorldOpening` Swipe on its opening Message (each with its own rendered text and `SwipeState` — starting Room and Characters present), active on `default_scenario_id` (or Swipe 0 when absent or unmatched).

Because every Swipe already holds its own `SwipeState` and the dashboard already renders swipe controls on the last Message, a player can swipe between starting scenarios before taking their first Action, and `scripts/trial.py` can switch a trial Game to a named starting scenario before Autoplay starts.

## Scope

1. **Domain & creation:**
   - `WorldCard::default_scenario_index` resolves `default_scenario_id` in `scenarios`, falling back to `0`; `WorldCard::default_scenario` reads that index.
   - `opening_message` (`src/domain/model/utils/opening.rs`) builds one `Maker::WorldOpening` Swipe per scenario in `world.scenarios` (each with its rendered text and `SwipeState::starting`), active on `world.default_scenario_index()`, preserving the single empty-text Swipe fallback when `world.scenarios` is empty.
   - `GameWriter::create_in_tx` (`src/application/generation/gate.rs`) inserts every Swipe of `opening.swipes` (and sets `active_swipe_index` via `insert_message`).
   - `Tail::start_at` (`src/domain/model/tail.rs`): when the story holds only its opening (`state_before_last` is `None`), start Retry from the active Swipe if it is `Maker::WorldOpening`, otherwise the nearest preceding `Maker::WorldOpening` Swipe (falling back to Swipe 0).
2. **Redmist Estate second-person scenario:**
   - Keep `bodyguard_intro` first (index 0, default) in `data/worlds/redmist_estate/world.json`.
   - Add `bodyguard_intro_second` second with `approaches you` instead of `approaches {{user}}`.
3. **Trial runner (`scripts/trial.py` & `scripts/trial_setups/`):**
   - Support an optional `"scenario"` id in a trial setup JSON; when set, `trial.py` finds that scenario's index in the World's `scenarios` and calls `POST /message/{opening_id}/swipe/{index}` before Autoplay starts (raising `TrialError` if the scenario id does not exist).
   - Point `scripts/trial_setups/redmist_julian_if.json` and `scripts/trial_setups/redmist_julian_second.json` at `"scenario": "bodyguard_intro_second"`.
4. **Specs, tests, and docs:**
   - Add spec scenarios in `docs/specs/games.md` and `docs/specs/swipe_switch.md` with HTTP E2E tests in `tests/http/` (red-before-fix proof on the new scenarios).
   - Update `docs/diataxis/reference/game_flow.md` (and check `verify_coverage.py`).

## Done when

- A new Game in a World with multiple scenarios starts with one opening Swipe per scenario, active on `default_scenario_id` (or Swipe 0).
- Switching the opening Message to another scenario's Swipe updates both the opening text and the starting Room / Characters present.
- Retrying the opening Message after switching to another scenario starts from that scenario's state, not Swipe 0.
- `data/worlds/redmist_estate/world.json` has `bodyguard_intro_second`, and `scripts/trial.py` switches to a named `"scenario"` when configured (covered by Python unit tests in `scripts/tests/test_trial.py`).
- Full `/simple-after-plan` and `python build.py` pass.

## Answer

Implemented in commit `f97e39a3` (merged to `main` as `cc6db2bd`):
- `WorldCard::default_scenario_index` resolves `default_scenario_id` with a `0` fallback (dead `default_scenario()` and `starting_room_id()` deleted).
- `opening_message` builds one `Maker::WorldOpening` Swipe per scenario in `world.scenarios` (each with rendered text and `SwipeState::starting`), keeping the single empty Swipe when `scenarios` is empty.
- `Tx::insert_message_with_swipes` persists the Message and all of its Swipes together (used by `GameWriter::create_in_tx` and test fixtures).
- `Tail::start_at` starts a Retry of the opening from the active `Maker::WorldOpening` Swipe, or the nearest preceding one, falling back to Swipe 0.
- `data/worlds/redmist_estate/world.json` adds `bodyguard_intro_second` (`approaches you`) at index 1 while keeping `bodyguard_intro` as the default at index 0.
- `scripts/trial.py` validates an optional setup `"scenario"` id against the World before sending any HTTP request, switches the opening Swipe before Autoplay starts, and lists it in `pack.md`. `redmist_julian_if.json` and `redmist_julian_second.json` select `bodyguard_intro_second`.
- Added spec scenarios `20.76`–`20.77` (`docs/specs/games.md`), `36.9` (`docs/specs/swipe_switch.md`), and `9.9` (`docs/specs/swipe_new.md`), updated `docs/diataxis/reference/game_flow.md`, and passed the full `python build.py` gate (`19/19 [OK]`, `logs/build_20261212_222847_2472264.log`: 1,067 Python tests, 667/667 spec coverage, 269 guardrail tests, 972 integration tests, 49 browser tests).

Follow-up filed as [issue 82](../pending/82-feature-retry-from-any-opening-swipe-in-dashboard.md) for allowing Retry from any opening Swipe in the dashboard swipe controls.
