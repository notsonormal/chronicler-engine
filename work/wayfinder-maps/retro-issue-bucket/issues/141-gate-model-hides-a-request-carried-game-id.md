# The verify-gate model reads the active Game where the code takes a Game id from the request

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

`YouResetTheGame` reads `active` under the lock. The code of `GameCatalogue::reset` took a `current_id` that the request read before the lock, and did not check it again. The model passed for weeks, and no step of the verify-gate skill compares where a model action gets its Game with where the code gets it. Must the model or the coverage check catch this kind of gap?

## Context

Source: `/retro` 2026-12-05 of invariant-audit ticket 05 ("Read the active Game once per request"), coordinator session `01a24807`, implementer session "Refuse a stale reset under lock" (`01a2481f`).

- **known** `.agents/skills/verify-gate/model/VerifyGate.tla:205`: `/\ LET g == active IN`. `src/application/games/catalogue.rs:229` at `bd6bea54`: `pub fn reset(&self, current_id: GameId)`, with no check that `current_id` is still active.
- **known** The coordinator ran `check.py` at 21:08: all 7 configs held, and `verify_coverage.py check` reported every hash current. The gap was found by reading the code (21:29), not by the model.
- **known** The implementer tried a scratch mutant that lets the reset act on any existing Game (`\E g \in exists :`). Result: `scratch-reset-acts-on-a-stale-game: MISSED: breaks nothing (21268 states)`. It added a "leaves out" line to `verify-gate/SKILL.md` in the worktree: "The model has no Game id that a request carries … no mutant can remove the check of `GameCatalogue::reset`."
- **known** Its open question 2 ("Should the model get a rule that a reset does not move the pointer away from another request's choice?") was not passed to the owner. The coordinator went on to the code review.
- **known** The double read itself (F7) had a TLC trace only in the audit's side models (`work/issues/assets/ambition-audit-2026-11-28/04-invariants/tla/F7TwoReads.tla`). The verify-gate "leaves out" list did not name the HTTP-layer read.
- **inferred** The same pattern can hide in any listed function that takes a `GameId` or a `JobId` parameter and whose model action reads a state variable instead.

## Options to decide

- **A.** The model gets a request-carried Game id: a request reads `active` in one step and acts in a later step. Add a rule that a reset never moves the pointer away from another request's choice, and a mutant that removes the check.
- **B.** `coverage.toml` names, for each listed function with an id parameter, where the model gets that id ("under the lock" or "carried by the request"). `verify_coverage.py check` fails on a listed function whose id parameter has no entry.
- **C.** A finding of an audit's side model in the gate's area must end as a verify-gate config or a "leaves out" line. One line in `verify-gate/SKILL.md`.
- **D.** The "leaves out" line is enough. No change.
