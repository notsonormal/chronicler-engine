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
