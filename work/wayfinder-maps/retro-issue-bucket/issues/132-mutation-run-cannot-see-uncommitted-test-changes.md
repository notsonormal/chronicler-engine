# A mutation run cannot test uncommitted work that touches `tests/`

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

How should `python build.py mutants start` test an uncommitted change that also edits files outside `src/`?

## Context

Source: `/retro` 2026-12-05, the chief-of-staff session of unclebob tickets 26, 27 and 29 ([map](../../unclebob-quality-tools/map.md)).

- **known** The changed-function form copies only `src/` changes into the `mutants` worktree (`copy_caller_changes` in `scripts/mutation.py`). Ticket 26's run `20261205-001914-changed` failed its baseline: `tests/http/actions.rs` still called a deleted function.
- **known** `--all` tests a commit. Three runs this session worked around it with a snapshot commit on no branch: a dangling commit built with a temporary index (ticket 26), and `git stash create` (tickets 29 and 26 again), passed as `--all --commit <sha> --file …`. That form tests whole files, not the changed functions: 182 mutants instead of about 25.
- **known** `copy_caller_changes` also fails on an untracked file in a new folder: it does not make the parent folder. Ticket 26 moved its test baseline into an existing folder for that reason.
- **known** `guardrails.md` §Mutation Testing and the after-plan skills assume one `mutants start` covers the change.

## Options to decide

- **A.** `mutants start` snapshots the working tree itself (`git stash create`, untracked files included) and runs the changed-function form on that commit. One fix covers both faults.
- **B.** Copy every changed file, not only `src/`, and make parent folders.
- **C.** Document the snapshot workaround in `guardrails.md`.
