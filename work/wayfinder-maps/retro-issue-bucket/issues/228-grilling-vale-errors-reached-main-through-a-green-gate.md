# Vale errors reached main through a merge whose gate was reported green

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

The character editor branch reached `main` with 9 Vale errors, though its session reported the full gate passed. Why, and what stops a red Vale step from reaching `main` again?

## Context

Source: `/retro` 2026-12-18 of the ticket 223 session. The renumbering branch had to fix the 9 errors before its own gate passed (`af4dc4e4`).

- **known** `scripts/vale_lint.py` on `git archive` trees, on `minipc` with Vale 3.25.1: `58d58fb7` (main before the merge) 0 errors; `15109268` (integration, the handoff state) 6 errors; `0bb2f439` 9; `68682594` and `edab7698` (the merge into main) 9.
- **known** The integration session `01a284c7-a900-707f-8198-7f3984f4eb29` (on `wsl`) reports `python build.py passed` several times. The errors were in `docs/specs/characters.md`, `docs/specs/personas.md` and three reference docs.
- **known** A second time on 2026-12-20 (`/retro` of the issue 104 branch session): the merge `7108bba1` (new-worlds/integration into main) gives 9 Vale errors where its first parent gives 0, by the same `git archive` method. The errors were in `docs/specs/objectives.md` and the reference docs `dashboard.md`, `game_flow.md`, `startup.md` and `trials.md`. The issue 104 branch fixed them before its own gate passed. Option C no longer holds.
- **I don't know** whether that gate ran on the commit that merged, whether the `wsl` Vale gave other results, or whether the merge into main ran a gate at all.

## Options to decide

- **A.** Investigate the `wsl` gate runs first (Vale version, which tree, whether the step ran).
- **B.** A pre-merge rule: the merge into main runs the full gate on the merge result.
- **C.** Nothing: one incident.
