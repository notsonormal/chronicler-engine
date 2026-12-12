# A commit links to work records that are not committed, and every other branch fails the gate

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

The work-record check reads the working tree, so it passes in the checkout where the linked files exist but are not committed. A commit made from there puts broken links on `main`, and every branch that merges `main` then fails its full gate. Should a check look at what is committed?

## Context

Source: `/retro` 2026-12-12 of issue 80, coordinator session `01a25c6f`. This is a kind of shared-checkout collision ([Won't do](../map.md#wont-do), D2), filed with new evidence: the accepted reason there is that efforts share one checkout on purpose, but here the cost lands on other branches, and a script can find it before the commit.

- **known** Commit `dd8de2b6` (another session, 2026-12-12 12:21) linked to closed issue 75, to pending issue 77 and to the `game-rules` map. Those moves existed only as uncommitted changes in the main checkout, so `validate-work-records` passed there.
- **known** `main` alone then held 6 broken links (`work/issues/closed/79-task-explore-future-states-of-chronicler-engine.md` lines 39, 40 and 61, `work/wayfinder-maps/future-states/issues/01-research-how-sillytavern-rewrites-a-message.md:21`, `work/wiki/efforts/future-states.md:9` twice). Issue 80's branch could not pass its full gate until the owner approved committing the other session's moves (`57856a81`).
- **known** The coordinator checked `main` after that commit with a detached worktree of `HEAD`: 530 live records, no broken link. That check by hand is the deterministic form of the fix.
- **inferred** Each map or issue move that a session does not commit can do this again, because closing an issue moves its file.

## Options to decide

- **A.** `validate_work_records.py --committed` validates the tree of `HEAD` (or the index) instead of the working tree. A `pre-commit` hook runs it, so a commit with a link to an uncommitted target is refused before it lands.
- **B.** The same check as a step of the full gate only. It finds the fault on the branch that made it, but only when that branch runs the gate before its commit.
- **C.** Nothing: the next branch finds it, and the owner approves the missing commit.

Recommended: A, with B as the fallback if hooks are not wanted (there is no active hook today; `.git/hooks` holds only two old `pre-commit.bak` files).
