---
name: simple-after-plan
description: Post-implementation pass — comment cleanup, doc review, code review, full build, then a retro
disable-model-invocation: true
---

Create a task list (using `TaskCreate`) for all these steps.

1. Work out the review scope from git state: uncommitted changes, a commit on top of a commit, or a branch on top of `main` or another branch. Use that same scope for every step: the `comment_finder.py` mode (for example `--uncommitted`, `--branch <parent>`, or `--files …`) and the `/code-review` fixed point.
2. In parallel, run `/chronicler-comment-fixer` (`.agents/skills/chronicler-comment-fixer/SKILL.md`) in an `implementer` subagent and `/document-review` (`.agents/skills/document-review/SKILL.md`) in a `reviewer` subagent over the changed `.md` files in scope. Each brief carries its `SKILL.md` path and the scope. The scope picks the files; the comment pass cleans each of those files whole, not only the changed lines (retro decision 12).
3. Wait for both subagents to finish. Verify each finding — findings are inputs, not conclusions. Fix each valid finding, and list each rejected finding with the reason.
4. Run `/code-review` (`.agents/skills/code-review/SKILL.md`) against the scope's fixed point. Handle its findings as in step 3.
5. When the scope changes production code in `src/`, start one mutation run now: `python build.py mutants start` (with `--base <parent>` when the scope is committed work on a branch). It returns at once and runs detached; the steps below go on meanwhile. One run per effort, started after the last review fix. If a later step changes `src/`, start the run again. A scope with no production change prints a no-run and needs nothing more.
6. Run the full gate once, here: `python build.py`. All tests must pass, including tests whose failure seems unrelated to the changes.
7. Run `/retro` (`.agents/skills/retro/SKILL.md`) on this session and on each subagent session (find them with `session_list`). Add new tickets to the retro bucket (`work/wayfinder-maps/retro-issue-bucket/map.md` says how to file one), or amend existing ones. Read `/wayfinder` (`.agents/skills/wayfinder/SKILL.md`) first for the ticket format.
8. Once `python build.py mutants status` reports the run ended, handle its end state, its survivors and its timeouts as `docs/diataxis/reference/coding_standards/guardrails.md` §Mutation Testing says. Do not wait for the run to commit the effort: the tests and `[[accepted]]` entries go in a follow-up commit. If you added tests, run `python build.py --no-browser` once more.

## Slice mode

Use when the plan or the owner asks for it: one commit of a multi-slice build, done by an implementer subagent.

1. The implementer cleans its own comments and runs `python build.py --no-browser` once before it reports.
2. One `reviewer` checks spec, standards and comments/docs in one pass, from one bundle (`prepare_review_bundle.py --uncommitted`).
3. The fixes go back to the implementer's resumed session.
4. Run the full gate once: `python build.py`. Then commit.
5. After the last slice, start one mutation run for the whole effort: `python build.py mutants start --base <the effort's first parent>`. Then follow main steps 5 and 8.
6. Run the retro once per effort, not once per slice.
