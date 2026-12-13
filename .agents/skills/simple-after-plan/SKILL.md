---
name: simple-after-plan
description: Post-implementation pass — comment cleanup, doc review, code review, full build, then a retro. Run after finishing a build branch or code plan, before proposing a merge to main.
---

Create a checklist (using `TaskCreate` in `pi` or `update_steps` in Antigravity) for all these steps.

1. Work out the review scope from git state: uncommitted changes, a commit on top of a commit, or a branch on top of `main` or another branch. Use that same scope for every step: the `comment_finder.py` mode (for example `--uncommitted`, `--branch <parent>`, or `--files …`) and the `/code-review` fixed point.
2. In parallel, run `/chronicler-comment-fixer` (`.agents/skills/chronicler-comment-fixer/SKILL.md`) in an `implementer` subagent and `/document-review` (`.agents/skills/document-review/SKILL.md`) in a `reviewer` subagent over the changed `.md` files in scope. Each brief carries its `SKILL.md` path and the scope. The scope picks the files; the comment pass cleans each of those files whole, not only the changed lines (retro decision 12).
3. Wait for both subagents to finish. Verify each finding — findings are inputs, not conclusions. Fix each valid finding, and list each rejected finding with the reason. Judge each comment the pass deleted, rewrote or kept by the KEEP test of `/chronicler-comment-fixer` (`.agents/skills/chronicler-comment-fixer/SKILL.md`), and read that test before you undo a change.
4. Run `/code-review` (`.agents/skills/code-review/SKILL.md`) against the scope's fixed point. Handle its findings as in step 3.
5. Run the full gate once, here: `python build.py`. All tests must pass, including tests whose failure seems unrelated to the changes.
6. Run `/retro` (`.agents/skills/retro/SKILL.md`) on this session and on each subagent session (in `pi`, find them with `session_list`; in Antigravity, grep `invoke_subagent` in this conversation's `transcript.jsonl` under `~/.gemini/antigravity-cli/brain/<conversation-id>/.system_generated/logs/`). Add new tickets to the retro bucket (`work/wayfinder-maps/retro-issue-bucket/map.md` says how to file one), or amend existing ones. Read `/wayfinder` (`.agents/skills/wayfinder/SKILL.md`) first for the ticket format.

## Slice mode

Use when the plan or the owner asks for it: one commit of a multi-slice build, done by an implementer subagent.

1. The implementer cleans its own comments and runs `python build.py --no-browser` once before it reports.
2. One `reviewer` checks spec, standards and comments/docs in one pass, from one bundle (`prepare_review_bundle.py --uncommitted`). It judges comments by the KEEP test of `/chronicler-comment-fixer`.
3. The fixes go back to the implementer's resumed session.
4. Run the full gate once: `python build.py`. Then commit.
5. Run the retro once per effort, not once per slice.
