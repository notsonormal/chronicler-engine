---
name: simple-after-plan
description: Post-implementation pass — doc review, code review, comment cleanup, full build, then a retro. Run after finishing a build branch or code plan, before proposing a merge to main.
---

Create a checklist (using `TaskCreate` in `pi` or `update_steps` in Antigravity) for all these steps.

1. If the scope is a branch on top of `main` and `main` has commits that the branch lacks (`git merge-base --is-ancestor main HEAD` fails), merge `main` into the branch and resolve the conflicts. Then work out the review scope from git state: uncommitted changes, a commit on top of a commit, or a branch on top of `main` or another branch. Use that same scope for every step: the `comment_finder.py` mode (for example `--uncommitted`, `--branch <parent>`, or `--files …`) and the `/code-review` fixed point.
2. In parallel, run `/document-review` (`.agents/skills/document-review/SKILL.md`) in a `reviewer` subagent, and the two `/code-review` (`.agents/skills/code-review/SKILL.md`) `strong-reviewer` subagents against the scope's fixed point. The document review covers the changed `.md` files in scope and the docs that describe the changed code.
   When the scope changes `assets/` or a template under `src/adapters/driving/http/`, also run `/chronicler-ui-investigator` (`.agents/skills/chronicler-ui-investigator/SKILL.md`) in a `strong-reviewer` subagent. Name the screens that changed and the specs that describe them, and ask for a judgement of what each screen shows at 1280, 768 and 375 px wide. The browser tests check only the state that a spec names, so this step is the only one that sees the page.
3. Wait for the subagents to finish. Verify each finding — findings are inputs, not conclusions. Fix each valid finding, and list each rejected finding with the reason.
4. Run `/chronicler-comment-fixer` (`.agents/skills/chronicler-comment-fixer/SKILL.md`) in an `implementer` subagent using the `comment_finder.py` mode from step 1. Accept its comment deletions and rewrites unilaterally (restore a comment only if step 5 fails a guardrail). Verify any reshape flags before fixing them.
5. Run the full gate once, here: `python build.py`. All tests must pass, including tests whose failure seems unrelated to the changes.
6. Run `/retro` (`.agents/skills/retro/SKILL.md`) on this session and on each subagent session (in `pi`, find them with `session_list`; in Antigravity, grep `invoke_subagent` in this conversation's `transcript.jsonl` under `~/.gemini/antigravity-cli/brain/<conversation-id>/.system_generated/logs/`). Read `/wayfinder` (`.agents/skills/wayfinder/SKILL.md`) first for the ticket format. Sort each finding by its fix, then file it in the retro bucket (`work/wayfinder-maps/retro-issue-bucket/map.md` says how), or amend an existing ticket:
   - A check, a script, or a correction to wrong text becomes a `build` ticket.
   - A judgement call that needs the owner becomes a `grilling` ticket.
   - A "remember to check X" rule or a one-off model slip is not filed. The retro report names it.

## Reports-only mode

Use when the branch changes only files under `work/` and `docs/`, such as a research ticket's report. Steps 2, 4 and 5 do not apply.

1. One `reviewer` does the document review and the spec review in one pass: does the report answer the ticket's "Done when", and does each claim hold against the raw data?
2. Verify each finding, fix the valid ones, and list each rejected finding with the reason. Send the implementer the reviewer's findings word for word, not a summary.
3. Run `python build.py validate-work-records`.
4. Run the retro as in step 6.

## Slice mode

Use when the plan or the owner asks for it: one commit of a multi-slice build, done by an implementer subagent.

1. The implementer runs `python build.py --no-browser` once before it reports.
2. Build one bundle (`prepare_review_bundle.py --uncommitted`). One `reviewer` reads `.agents/skills/simple-after-plan/slice-review.md` and reviews the bundle against the ticket. Its brief names the bundle directory, the ticket, the log of the implementer's gate run, and a focus list if you have one.
3. The fixes go back to the implementer's resumed session.
4. Run the full gate once: `python build.py`. Then commit.
5. Run `/chronicler-comment-fixer`, the visual check of step 2 and the retro once per effort, not once per slice.
