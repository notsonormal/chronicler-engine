---
name: chronicler-after-plan-workflow-plus-review
description: The post-implementation pass, plus the three review subagents and the consolidated findings report
disable-model-invocation: true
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
9. Run the full build with the script `build.py`. All tests must pass. Failing tests should be fixed even if they are failing for reasons that seem unrelated to the recent changes. "Seems unrelated" is a subjective opinion that is often wrong.
10. Run the 3 review subagents — `/thermo-nuclear-code-quality-review` and `/code-review` under the read-only `reviewer` definition, `/test-police` under `implementer`. Each brief carries its `SKILL.md` path; the read-only two also get the standards sources and one fixed diff. Build that diff with `python scripts/prepare_review_bundle.py --ref <fixed-point>` (or `--uncommitted` for work in progress) and pass the printed `tmp/review/...` bundle path to each read-only subagent, so both review the same diff even if the tree changes. The bundle replaces each reviewer skill's own diff-acquisition step. Reviews answer inline — write all three findings files under `tmp/` yourself.
11. Report the results of the different reviews to the user: every finding, grouped by priority and de-duplicated. Verify each finding yourself — they are inputs, not conclusions, and some are invalid or aimed at the wrong thing.
12. Fix the findings you accept. Then, when the scope changes production code in `src/`, start one mutation run: `python build.py mutants start` (with `--base <parent>` when the scope is committed work on a branch). It returns at once and runs detached. One run per effort, started after the last review fix. If a later step changes `src/`, start the run again. A scope with no production change prints a no-run and needs nothing more.
13. Once `python build.py mutants status` reports the run ended, handle its end state, its survivors and its timeouts as the docstring of `scripts/mutation.py` says. Do not wait for the run to commit the effort: the tests and `[[accepted]]` entries go in a follow-up commit. If you changed code after step 9 (review fixes or new tests), run `python build.py --no-browser` once more.

This is intentionally a copy of `.agents/skills/chronicler-after-plan-workflow/SKILL.md`. Everything is the same except for the additional review step and the mutation run, which starts after the review fixes.