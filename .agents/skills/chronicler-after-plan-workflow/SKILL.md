---
name: chronicler-after-plan-workflow
description: Post-implementation pass over landed changes — verify the plan, update docs and tests, clean up, run the full build
disable-model-invocation: true
metadata:
  language: rust
  workspace: chronicler_engine
---


# What I do

Create a checklist (using `TaskCreate` in `pi` or `update_steps` in Antigravity) for all these steps.

1. Verify that the implementation matches the existing plan. This is a post implementation verification so you must read the plan and actively check changed files. Any deferred, missing or changed features must be clearly presented to the user, with the reasoning included.
2. If the work belongs to a map created through `/wayfinder` (`.agents/skills/wayfinder/SKILL.md`), follow the ticket-resolution workflow in the wayfinder skill (`docs/agents/issue-tracker.md`).
3. Update all the unit and integration tests as needed for the latest changes.
4. Ensure that there is no 'ai slop' or 'hacks' in the code due to repetitive fixes without a cleanup.
5. Check if there is any duplicated code, any 'bad tests', any implemented or missing features.
    - The full gate already lists duplicate-code clones scoped to files changed vs `main`, and fails on a new production clone. This is the `Checking for duplicate code...` step. The rule and the accept mark are in `docs/diataxis/reference/coding_standards/guardrails.md`. Read that summary from the gate log instead of running the script again, so the two scopes cannot disagree. For a whole-repo view or a different base ref, run `python build.py duplicates --all` or `python build.py duplicates --ref <ref>` (full options: `--help`).
6. Check to make sure that the code is consistent with any existing patterns or, if the new pattern is an improvement, that older code is updated to match.
7. Update the docs in `docs/` that the changes make false. Do this after the steps above that change code. A behaviour change edits its spec in `docs/specs/`. A doc in `docs/diataxis/` changes only when the changes add, remove or rename a part, an invariant or a name that the doc states (`docs/AGENTS.md` §Where a fact lives). Standards: `/chronicler-docs-hygiene` (`.agents/skills/chronicler-docs-hygiene/SKILL.md`).
8. Run the `/chronicler-comment-fixer` skill against the (usually uncommitted) changes. Sometimes comments are written in lieu of fixing issues, surface any comments like that for investigation.
9. When the scope changes production code in `src/`, start one mutation run now: `python build.py mutants start` (with `--base <parent>` when the scope is committed work on a branch). It returns at once and runs detached; the steps below go on meanwhile. One run per effort, started after the last code change of steps 3–8. If a later step changes `src/`, start the run again. A scope with no production change prints a no-run and needs nothing more.
10. Run the full build with the script `build.py`. All tests must pass. Failing tests should be fixed even if they are failing for reasons that seem unrelated to the recent changes. "Seems unrelated" is a subjective opinion that is often wrong.
11. Once `python build.py mutants status` reports the run ended, handle its end state, its survivors and its timeouts as the docstring of `scripts/mutation.py` says. Do not wait for the run to commit the effort: the tests and `[[accepted]]` entries go in a follow-up commit. If you added tests, run `python build.py --no-browser` once more.
