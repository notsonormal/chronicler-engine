---
name: implement-batch
description: "Implement a batch of tickets or issues on one integration branch, with Slice mode review per branch and a full review on the integration branch."
disable-model-invocation: true
---

Implement a set of tickets — a wayfinder map's build tickets or a group of issues — on one **integration branch**, ending with a clean, reviewed branch ready for approval to merge into `main`.

The coordinator owns the integration branch, `map.md`, merges, and every `../simple-after-plan/SKILL.md` pass. Each slice runs in a background subagent briefed with context pointers, editing only its own worktree and ticket file.

## Steps

1. **Plan the slices.** Read the tickets and their blockers. Group tickets that share a contested artifact or heavy verification pass into one slice so it runs once. Schedule unblocked slices concurrently only where their file overlap is low and host capacity (`ENVIRONMENT.md`) allows.
2. **Create the integration worktree.** First commit on `main` the batch's tickets and the work records they link, staging each path by name, so every worktree holds them. Then branch `<effort>/integration` off `main` in its own linked worktree, leaving the main checkout untouched on `main`.
3. **Run each ready slice.** Branch a linked worktree off the current integration branch tip and delegate the slice. The slice subagent stops after `../simple-after-plan/SKILL.md` Slice mode step 1, leaving its changes uncommitted for review.
4. **Review, gate, and merge the slice.** When a slice reports done, run the rest of `../simple-after-plan/SKILL.md` Slice mode: review the uncommitted diff, send verified fixes back to the resumed slice subagent, and have it run the full gate, resolve its ticket per `docs/agents/issue-tracker.md`, and commit on the slice branch. Merge the slice branch into the integration worktree, remove the slice worktree, and delete the slice branch.
5. **Advance the frontier.** As merges unblock waiting tickets (or free overlapping files), dispatch them from the updated integration tip until every ticket in the batch is merged.
6. **Finish the integration branch.** Update `map.md` (and any affected wiki or cross-map records). If `main` has moved since the integration branch was made, merge `main` into it and resolve the conflicts. Then run the full `../simple-after-plan/SKILL.md` against `main`, and report the integration branch for merge approval.

**Done when** every ticket in the batch is resolved and merged into the integration branch, all slice worktrees are removed, and the full `/simple-after-plan` pass on the integration branch is green.
