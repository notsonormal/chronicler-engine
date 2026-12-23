# The document review reads a moving tree and a two-dot diff, so it reports work that is not in the change

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

`/simple-after-plan` runs the comment pass and the document review at the same time, in the same worktree. `/code-review` gives its reviewers a fixed bundle, but `/document-review` has no such input. Should the document review read the same fixed bundle, built with a three-dot diff before both passes start?

## Context

Source: `/retro` 2026-12-09 of the follow-ups branch (issues 67, 69, 70, 71), document review on branch `followups`.

- **known** The coordinator's brief told the reviewer to judge `git diff main -- <file>`. `main` had gained four commits from a docs audit after the branch was cut. The two-dot diff showed those commits reversed, so the reviewer reported a DOC anchor change in `src/application/games/active.rs` as scope creep of issue 71 (finding 17). The coordinator rejected it only after reading `git log HEAD..main`.
- **known** The reviewer saw uncommitted edits in 11 files appear during its run and reported "another agent is likely editing this worktree" (finding 18). They were the comment pass that `/simple-after-plan` step 2 starts in parallel.
- **known** `.agents/skills/document-review/SKILL.md` says what to review in a diff (§Scope), but not which diff to take. `scripts/prepare_review_bundle.py --ref main` takes the three-dot diff and freezes it, and `/code-review` step 4 already uses it.
- **inferred** Neither finding changed the work, but each cost the coordinator a check, and a less careful coordinator could have reverted the docs audit's change.

## Options to decide

- **A.** `/simple-after-plan` step 2 builds the bundle first (`prepare_review_bundle.py --ref <parent>`), and the document review reads its `docs.patch`. `/code-review` builds its own later bundle as today.
- **B.** `/document-review` §Scope says: for a branch, take `git diff <parent>...HEAD` (three dots), and ignore uncommitted edits.
- **C.** No change: the coordinator checks each finding anyway.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. The comment pass now runs in step 4, after the reviews, and step 1 merges a moved `main` first. Both causes are gone. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
