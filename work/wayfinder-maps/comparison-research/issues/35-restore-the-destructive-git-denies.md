# Restore the denies of the destructive git commands

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 5 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Id W-68.

## The defect

`AGENTS.md` says destructive git commands should be avoided. Commit `5142f1d` (2026-09-29) removed 28 git rules from the permission policy, among them the denies of `git reset`, `git rebase` and `git clean -f`. So nothing stops those commands now ([research: the process ideas](04-willison-process-ideas.md)).

## Done when

The permission policy refuses the destructive git commands again, and each refusal says what to do instead.

## Also in

These records cover nearby ground. They do not decide this ticket.

- [The `grep * . *` denial costs a turn because its reason starts with the problem](../../retro-issue-bucket/map.md#wont-do): how a denial reason should read.
- [Commit approval as a list of commands](36-commit-approval-as-a-command-list.md).

## Answer

Closed with nothing built (owner, 2026-12-18, audit of the tickets of the verification-articles review). The old list of `5142f1d` also denied commands that agents use every day: `git checkout`, `git restore`, `git rm`, `git pull`, `git switch`, `git rebase`. Since 2026-09-29 agents ran `git checkout -- <path>` 80 times, `git worktree remove --force` 49 times and `git branch -D` 29 times, mostly to clean up their own work, and no case of lost work was found. The owner keeps the one deny that matters, `git reset --hard`.
