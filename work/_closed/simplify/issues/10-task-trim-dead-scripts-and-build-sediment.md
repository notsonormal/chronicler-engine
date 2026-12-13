# Trim dead scripts and build.py sediment

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

How do we remove the proven dead scripts, one-check plugin registry, retired git-hook installer, and stale flags from `build.py` and `scripts/`?

## Context

From [scripts-audit.md](../assets/scripts-audit.md) (ticket 05):

- `scripts/coverage_summary.py` (39 lines) reads a path nothing writes and is superseded by `scripts/parse_coverage.py`.
- `scripts/refine_character_json.py` (56 lines) is a completed one-shot migration that corrupts character files if re-run.
- `scripts/healthcheck.py` spends 55 lines on a plugin registry, `CheckResult` plumbing, and an `all` subcommand for one check (`duplicates`), plus four flags nothing calls (`--out`, `--verbose`, `--jscpd-min-lines`, `--max-snippet`).
- `scripts/install_git_hooks.py` (154 lines, 180 test lines) has a completely dead hook-installer half (`scripts/git-hooks/` is gone). Only its four worktree-layout functions are live (`scripts/mutation_worktree.py` imports `main_checkout` and `worktrees_home`).
- `scripts/vale_lint.py` parses an unused `--all` flag, and `scripts/check_python_docstrings.py` carries a dead shebang rule and a stale `scripts/issue_tracker/` docstring reference.
- `build.py` carries a dead `--release` flag, a stale "packaging" claim, a 97-line docstring duplicating `ENVIRONMENT.md` and `AGENTS.md`, a hand-copied `_GATE_ONLY_FLAGS` list, and duplicate step-plan builders.

## Scope

1. Delete `scripts/coverage_summary.py` and `scripts/refine_character_json.py`.
2. Collapse `scripts/healthcheck.py` to one flat `duplicates` command and remove its plugin registry, `all` subcommand, and unused flags (`--out`, `--verbose`, `--jscpd-min-lines`, `--max-snippet`). Keep `--all`, `--ref`, `--report`, and `--skip-run`.
3. Remove the unused `--all` flag from `scripts/vale_lint.py`. Remove the dead shebang rule and stale `scripts/issue_tracker/` reference from `scripts/check_python_docstrings.py`.
4. Split `scripts/install_git_hooks.py`: move `main_checkout`, `worktrees_home`, `ensure_worktrees_link`, and `link_worktrees_in_main_checkout` into `scripts/worktrees.py`. Point `scripts/mutation_worktree.py` and `build.py` at `scripts/worktrees.py`, update tests, and delete `scripts/install_git_hooks.py`.
5. Clean `build.py`: remove `--release` and the stale "packaging" claim, trim the docstring that duplicates `ENVIRONMENT.md` and `AGENTS.md`, derive `_GATE_ONLY_FLAGS` from the parser, and unify `_test_steps`, `_plan_gate_steps`, and `_step_plan` into one plan assembler.

Out of scope: machine slots, checkout locks, nextest reuse, target seeding, evals, mutation scripts, `scripts/validate_docs.py` (ticket 11), `scripts/verify_coverage.py`, and the SillyTavern card scripts.

## Done when

- Dead scripts and unused flags listed above are deleted, and `scripts/worktrees.py` replaces `scripts/install_git_hooks.py`.
- `build.py` slots, locking, seeding, nextest reuse, evals, and mutation flows are unchanged.
- `python build.py --no-browser` passes cleanly, including all Python tests under `scripts/tests/`.

## Answer

Merged into `main` as `bbf17429` (−522 net lines across 15 files). `scripts/worktrees.py` owns worktree linking under the `worktrees-link` gate step, `healthcheck.py` runs one flat `duplicates` command, and `build.py` uses one plan assembler (`_plan`).
