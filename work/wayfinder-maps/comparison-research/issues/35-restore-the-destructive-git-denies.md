# Restore the denies of the destructive git commands

Type: task
Status: open
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 5 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Id W-68.

## The defect

`AGENTS.md` says destructive git commands should be avoided. Commit `5142f1d` (2026-09-29) removed 28 git rules from the permission policy, among them the denies of `git reset`, `git rebase` and `git clean -f`. So nothing stops those commands now ([research: the process ideas](04-willison-process-ideas.md)).

## Done when

The permission policy refuses the destructive git commands again, and each refusal says what to do instead.

## Also in

These records cover nearby ground. They do not decide this ticket.

- [The `grep * . *` denial costs a turn because its reason starts with the problem](../../retro-issue-bucket/issues/109-grep-denial-reason-names-no-fix-first.md): how a denial reason should read.
- [Commit approval as a list of commands](36-commit-approval-as-a-command-list.md).
