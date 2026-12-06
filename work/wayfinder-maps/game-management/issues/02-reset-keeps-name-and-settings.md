# Reset keeps the name and the Game settings

Type: task
Status: resolved
Blocked by: 01

## Question

Build it: a Reset replaces only the story, and keeps the Display name, the Narrator Mode, the posture, the presets and "Generate options after each narration".

## Context

- Decided at charting (owner, 2026-12-06). The review tested the current loss: [the Game tab review](../assets/game-tab-review/report.md), P2-1, shot `16-after-reset-name-and-tense-lost.png`.
- The confirm text says what Reset keeps and what it removes.
- Test first: a spec scenario and its integration test. Ends with `/simple-after-plan`.

## Answer

2026-12-06, on the branch `game-management` (uncommitted at the time of writing, on `89e9b4a5`). Built test first and reviewed with `/simple-after-plan`; the full `python build.py` passed (`logs/build_20261206_144102_1647459.log`: 268 guardrail, 923 integration and 44 browser tests).

- A Reset keeps the Display name and the Game settings: Narrator Mode, Perspective, Tense, the four presets and "Generate options after each narration". The new Game still gets a new id and a new generated name. Spec `docs/specs/reset.md` Scenarios 7.6 to 7.8, tests in `tests/http/reset.rs`.
- A kept preset id is not checked against storage, so a Reset never fails on a stale preset (Scenario 7.7).
- The code has one value for the Game settings, `GameSettings` (`src/domain/model/game.rs`), with two constructors: `from_world` for a create and `of_game` for a Reset. `NewGame` holds it and a `chosen_display_name`. The settings-form build reuses this value.
- The Reset confirm reads: "Reset this Game? The story so far is deleted, and the story starts again from the opening. The Display name and the Game settings are kept."
- `CONTEXT.md` gained the entry **Game settings**, with `_Avoid_: Game config, configuration`. The code still says "config" in `ConfigChange` and `save_config`; the settings-form build renames them.
- The gate model was not changed: it covers the active pointer and Game ids, not the settings a new Game gets. The coverage hashes of `create_game` and `reset` were recorded again.
