# Audit build.py and validator scripts for sediment

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

What dead, overlapping, or oversized checks sit in `build.py` and the validator scripts under `scripts/`, excluding the machine-slot, seeding, eval, and mutation systems?

## Context

- `ENVIRONMENT.md` proves that the build slot, browser slot, checkout lock, nextest reuse, and target seeding earn their keep on this 3-CPU, 8 GiB container.
- The eval harness (`scripts/trial.py`, `scripts/eval/`) and mutation testing (`scripts/mutation*.py`) are actively used and stay out of scope.
- Outside those systems, `build.py` (1,692 lines), `scripts/validate_docs.py` (1,441 lines), `scripts/healthcheck.py` (678 lines), and several smaller scripts (`install_git_hooks.py`, `check_python_docstrings.py`, `build_history.py`, `coverage_summary.py`, `extract_images.py`, `refine_character_json.py`) plus their tests add heavy maintenance cost.

## Scope

1. Audit `build.py` for dead flags, redundant plumbing, and steps that overlap with other validators. Leave `machine_slot*.py`, `checkout_lock.py`, `nextest_reuse.py`, `target_seed.py`, `mutation*.py`, `trial.py`, and `scripts/eval/` alone.
2. Audit `scripts/validate_docs.py`, `scripts/healthcheck.py`, `scripts/validate_feature_spec.py`, `scripts/check_test_structure.py`, `scripts/check_python_docstrings.py`, `scripts/install_git_hooks.py`, and `scripts/build_history.py` for overlap or obsolete rules (for example leftover pre-commit hook logic).
3. Check the four unreferenced root scripts (`coverage_summary.py`, `extract_images.py`, `extract_sillytavern_png.py`, `refine_character_json.py`) to see which are manual tools to keep versus dead one-offs to delete.
4. Write a short keep, simplify, or delete table with line counts (including `scripts/tests/` lines saved) to `work/wayfinder-maps/simplify/assets/scripts-audit.md` for owner review.

## Done when

- `work/wayfinder-maps/simplify/assets/scripts-audit.md` gives a concrete keep, simplify, or delete recommendation for each audited script and `build.py` area, with line savings.
- Build slots, browser slot, target seeding, evals, and mutation scripts are untouched.
- No script is deleted yet. Approved cuts become follow-up task tickets after owner review.

## Answer

Resolved 2026-12-12 in `f854aa4d`. The full table and ranked cut list are in [scripts-audit.md](../assets/scripts-audit.md) (26 files, 8,575 script lines, and 6,034 test lines audited). Realistic savings are about 985 lines (485 pure dead code). Follow-up task tickets wait on owner selection from the ranked cuts.
