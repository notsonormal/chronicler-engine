# `generate_tests_structure_index.py --help` rewrites `tests/AGENTS.md`

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Should every `scripts/` entry point parse its arguments, so `--help` never runs the script?

## Context

Source: `/retro` 2026-12-05, the chief-of-staff session of unclebob tickets 26, 27 and 29 ([map](../../unclebob-quality-tools/map.md)).

- **known** A read-only reviewer ran `scripts/generate_tests_structure_index.py --help` to learn its flags. The script ignores its arguments and rewrote `tests/AGENTS.md` in the worktree under review. The reviewer restored it by hand.
- **inferred** Other generator scripts may do the same; not checked.

## Options to decide

- **A.** Add `argparse` to that script.
- **B.** A check in `py-tests` that runs each `scripts/*.py` with `--help` in a scratch copy and fails when a tracked file changes.
