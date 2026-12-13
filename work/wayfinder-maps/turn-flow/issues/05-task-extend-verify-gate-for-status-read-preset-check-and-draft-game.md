# Extend `verify-gate` with the status read, the preset check and the draft Game

Type: task
Status: open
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
