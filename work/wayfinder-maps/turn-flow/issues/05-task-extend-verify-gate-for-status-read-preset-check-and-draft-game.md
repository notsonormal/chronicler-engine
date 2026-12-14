# Extend `verify-gate` with the status read, the preset check and the draft Game

Type: task
Status: resolved
Blocked by: 06

## Question

Close three races that share state with `VerifyGate.tla`, and model each one in the `verify-gate` TLA+ model. The owner accepted these dispositions in [Decide the product behaviour, and review the dispositions that cost work](../../../_closed/state-machines-next/issues/06-grilling-decide-the-behaviour-and-review-the-dispositions.md) (2026-12-12): a race that shares gate state extends `verify-gate`, and a tier-1 test with a held `ScriptedModel` reproduces it before the fix.

1. **B1, the two-step status read.** `GameViewQuery::status` (`src/application/games/view_query.rs`) reads the busy registry in one hold, then reads `games.failure` in a second read outside the hold. An accept between the two reads clears the line and inserts the holder, so a status read can answer `Idle` while the Game is busy. Fix: read the busy value and the failure line inside one `BusyRegistry::hold` (a `GameWriter::status`, as `stop` reads the dock). TLA+: a status read in two steps, with the invariant "a status read that sees a holder or a line answers it". Keep the restart behaviour: a restart during a Job leaves the Game `Idle` with no failure line (owner, N2).
2. **B12, the preset mode check outside the hold.** `set_preset_selection` (`src/application/games/catalogue.rs`) checks each changed preset id against `game.narrator_mode` of a Game it read before the hold of `save_config`. A `switch_mode` between the check and the write leaves a Game in the new mode with a preset that the selection surface refuses for that mode. Fix: run the mode check inside the `save_config` hold. TLA+: split `YouChangeTheConfig` into a read and a write, with the mode and one preset slot as variables, and the invariant "a selection lands only when its mode check read the mode that the write sees".
3. **G5, the draft Game against the active pointer.** The page's shown Game (`shownGame`) and the draft pin (`draftGame`, `data-draft-game`) can name a Game other than the engine's `active` pointer while a load that shows the new Game is in flight. The server refuses the stale request with `409` (`refuse_stale_game`; scenarios 16.55 to 16.57 of `docs/specs/browser_dashboard.md`). TLA+: add the page's shown Game and the draft pin next to `active`, with the invariant "a request that names a Game other than `active` is refused, and a request is never applied to a Game it does not name".
4. **Strip comments from `VerifyGate.tla` and keep rule docs only in `verify-gate/SKILL.md` (retro decisions 105 and 156, owner 2026-12-13).** Remove all comments from `.agents/skills/verify-gate/model/VerifyGate.tla` so the `.tla` file is pure TLA+. In `.agents/skills/verify-gate/SKILL.md`, replace verbatim spec quotes in the Rule table with scenario ID pointers (for example `dashboard.md 39.5, 39.21`) plus a short, stable one-line description of what each invariant checks, and state explicitly what belongs in `SKILL.md` versus `.tla`.

## Context

- **Timing.** Do this ticket in the same pass as the `/verify-gate` update of the build tickets of [Decide the turn lifecycle: atomic save, Stop and early Send](02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md), so `VerifyGate.tla` and its diagrams change once.
- The item 2 of [Harden the action-area state and the failure-line writes](04-task-harden-action-area-state-and-failure-writes.md) (the preview send keeps `data-draft-game`) touches the client side of G5.
- Evidence: the B1 and B12 rows and work ticket W1 of [the ticket 03 dispositions](../../../_closed/state-machines-next/assets/03-dispositions.md), the G5 row of [the ticket 05 dispositions](../../../_closed/state-machines-next/assets/05-dispositions.md), and their sketches. Read each call site again first: the line numbers date from 2026-11-09, and ticket 02 may move them.
- TLC must find each race on the code before the fix, then pass on the fixed code.
- Regenerate the `failure_lines` view with the status read, and add a view for the config selection, in `docs/diataxis/reference/diagrams/`.

## Done when

1. A tier-1 test with a held `ScriptedModel` reproduces the B1 race and the B12 race before the fix, and passes after it.
2. `VerifyGate.tla` holds the three additions and their invariants with no comments, `verify-gate/SKILL.md` replaces verbatim spec quotes with scenario IDs plus short invariant lines (and states what belongs in `SKILL.md` vs `.tla`), and `/verify-gate` passes on the fixed code.
3. The diagrams in `docs/diataxis/reference/diagrams/` are regenerated.
4. `python build.py test-pattern` for each new test, `python build.py integration` and `python build.py validate-docs` pass.

## Comments

- 2026-12-13 (coordinator, resolving [ticket 02](02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md)): the blocker moves from ticket 02 to [Build the atomic turn save, the pending row and single-Job Stop](06-task-atomic-turn-save-pending-row-and-single-job-stop.md), which makes the first `/verify-gate` pass. This ticket pairs with [Release Send early and lock Game settings mid-Job](07-task-early-send-release-and-mid-job-settings-lock.md) for the second pass, so `VerifyGate.tla` and its diagrams change once for B1, B12, G5, the `send_free` phase and the mid-Job settings lock.

## Answer

Built on branch `turn-flow/05-07-early-send-verify-gate` paired with [Release Send early and lock Game settings mid-Job](07-task-early-send-release-and-mid-job-settings-lock.md):

1. **B1 (single-hold status read).** Added `GameWriter::status`, `GameWriter::screen_snapshot`, `GameWriter::status_from_loaded`, and `GameWriter::status_from_result` (`src/application/generation/gate.rs`), wired `GameViewQuery::screen_snapshot` (`src/application/games/view_query.rs`) into live `GET /screen` (`src/adapters/driving/http/screen/handlers/screen.rs` and `parts.rs`), and ensured a tail-only holder surfaces `games.failure` before returning tail status. Keeps `Status::Idle` on restart when idle without a failure line (N2).
2. **B12 (preset check inside hold).** Moved `GameWriter::check_presets` inside `GameWriter::save_game_settings` hold (`src/application/generation/gate.rs`), removing the split pre-hold read from `GameCatalogue::save_game_settings` (`src/application/games/catalogue.rs`).
3. **G5 & Pure TLA+ (`VerifyGate.tla` / `SKILL.md`).** Modelled `shownGame` and `draftGame` against `active` (`NamedGameMatchesActive`), B1 (`StatusReadConsistent`), B12 (`ConfigCheckMatchesWrite`), `send_free` (`NoConcurrentNarration`, `SendFreeNoFailure`), tail fence (`DockMatchesCurrentSwipe`, `NextJobKeepsHolder`), and mid-Job Game settings lock (`ActiveJobRefusesGameSettings`). Stripped all comments from `.agents/skills/verify-gate/model/VerifyGate.tla`, replaced verbatim spec quotes in `.agents/skills/verify-gate/SKILL.md` with scenario IDs and one-line invariant descriptions, and stated the `.tla` vs `SKILL.md` split.

Pre-fix reproductions & verification:

- **Pre-fix B1 & B12 reproductions** (`logs/build_20261213_225112_285627.log`): verified all three tests failed before fixes (`test_b1_status_read_never_returns_idle_during_failed_to_busy_transition`, `test_b12_save_game_settings_preset_check_does_not_race_with_mode_switch_and_delete`, `test_b12_save_game_settings_refuses_autoplay_before_checking_presets`).
- **Specs & tests:** `docs/specs/dashboard.md` Scenarios 39.25, 39.26 (`tests/http/races.rs`), `docs/specs/games.md` Scenario 20.80 (`tests/http/races.rs`), `docs/specs/autoplay.md` Scenario 41.30 (`tests/http/races.rs`), and `docs/specs/browser_dashboard.md` Scenarios 16.55–16.57 (`tests/browser/stub/game_header.rs`).
- **`/verify-gate`:** all 8 configs hold (`delete-race`, `drafts`, `games-run`, `games`, `jobs`, `run-and-jobs`, `runs`, `two-runs`), 46/46 mutants caught (including `two-step-status-read`, `status-masks-failed-behind-tail`, `preset-check-outside-hold`, and `request-without-active-game-check`), all 21 diagrams regenerated in `docs/diataxis/reference/diagrams/` (including updated `failure_line_and_options_failure.md` and new `config_selection.md`), and `python3 scripts/verify_coverage.py check` exited 0 with zero warnings.
- **Full `python3 build.py` gate** (`logs/build_20261214_184728_759620.log`, exit code 0): `260/260` guardrails, `1033/1033` integration tests (2 LLM tests skipped), `47/47` browser tests, formatting, `http_routes.md`, clippy, spec-coverage, docstrings, validate-docs, validate-work-records, Vale, and duplicates all passed.
