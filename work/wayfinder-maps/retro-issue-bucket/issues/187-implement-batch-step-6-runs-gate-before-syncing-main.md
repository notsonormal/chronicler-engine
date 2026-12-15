# implement-batch Step 6 runs the final full gate before syncing a moved main

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Should `.agents/skills/implement-batch/SKILL.md` Step 6 check whether `main` has moved and merge `main` into the integration branch before running `/simple-after-plan`'s final gate, or keep `main` syncs user-initiated?

## Context

Source: `/retro` 2026-12-14 of `test-suite-lean` batch (`86fd8f89`).

- **known** `.agents/skills/implement-batch/SKILL.md:18` (Step 6) runs `/simple-after-plan` (which runs the final comment-fixer and full gate) against `main` and reports the integration branch for merge approval, without checking whether `main` has moved since branching.
- **known** During the `test-suite-lean` batch (`86fd8f89`), `main` merged `pending-log-entries` (`c24f2db2`), `turn-flow/integration` (`88427bbc`, 13 conflicts), and `rooms-and-transitions` (`89e8b3ee`, 3 conflicts plus 2 new routes), forcing a cancelled in-flight full gate and a user reminder to sync `main`.

## Options to decide

- **A.** Update `.agents/skills/implement-batch/SKILL.md` Step 6 so the coordinator checks whether `main` has advanced and merges `main` into the integration branch (resolving conflicts and integrating new routes) before running `/simple-after-plan`'s final gate.
- **B.** Have Step 6 check `git rev-list --count HEAD..main` and ask the user whether to merge `main` before starting `/simple-after-plan`'s final gate.
- **C.** Keep `main` syncs user-initiated and leave Step 6 unchanged.
