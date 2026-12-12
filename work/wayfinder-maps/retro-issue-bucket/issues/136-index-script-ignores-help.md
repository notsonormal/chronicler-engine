# `generate_tests_structure_index.py --help` rewrites `tests/AGENTS.md`

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Should every `scripts/` entry point parse its arguments, so `--help` never runs the script?

## Context

Source: `/retro` 2026-12-05, the chief-of-staff session of unclebob tickets 26, 27 and 29 ([map](../../../_closed/unclebob-quality-tools/map.md)).

- **known** A read-only reviewer ran `scripts/generate_tests_structure_index.py --help` to learn its flags. The script ignores its arguments and rewrote `tests/AGENTS.md` in the worktree under review. The reviewer restored it by hand.
- **inferred** Other generator scripts may do the same; not checked.

Re-check, 2026-12-05, after the agent-text prune (`56415d33`):

- **known** The prune deleted `scripts/generate_tests_structure_index.py` and the other three index generators, so the cited case cannot happen again.
- **known** Six `scripts/*.py` entry points still read no arguments, so `--help` runs them. Two of them write: `install_git_hooks.py` installs the hooks into `.git/hooks/`, and `refine_character_json.py` rewrites every file in `data/characters/`. Four only read: `check_python_docstrings.py`, `check_test_structure.py`, `validate_data.py` and `validate_feature_spec.py`. The list comes from a search of the sources; no script was run.

## Options to decide

- **A.** Add `argparse` to the two scripts that write.
- **B.** A check in `py-tests` that runs each `scripts/*.py` with `--help` in a scratch copy and fails when a tracked file changes.
