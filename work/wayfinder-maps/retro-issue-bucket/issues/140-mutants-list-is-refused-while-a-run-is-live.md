# `mutants start --list` is refused while a run is live

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

`python build.py mutants start --base 06927e5a --list` printed "A mutation run is live; `python build.py mutants status` shows it. Not started." It listed nothing. `--list` starts nothing, so must it wait for the run lock?

## Context

Source: `/retro` 2026-12-05, session `01a233a2-6e45-7196-abb8-ac780288f110`. The agent wanted to see which of the 132 mutants of the live run came from the one changed `src/` file.

- **known** `scripts/mutation.py:344` takes the run lock with `take_run_lock`, and line 346 returns when the lock is held. `args.list` is read only at line 374, after the lock and after `prepare_worktree`.
- **known** `--help` says: "`--list` Print the mutants and start nothing."
- **inferred** The listing needs the run's worktree, which the live run uses. So the fix is not only a move of the check.

## Options to decide

- **A.** Make `--list` work from a separate scratch worktree, with no lock.
- **B.** Keep the refusal, but say why: "`--list` needs the run worktree, and a run is live."
- **C.** No change. `mutants status` names the run's `run.json`, which lists the changed functions.
