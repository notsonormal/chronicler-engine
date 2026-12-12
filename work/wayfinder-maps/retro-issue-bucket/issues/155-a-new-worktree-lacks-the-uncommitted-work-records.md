# A new worktree lacks the issue and wiki pages that exist only uncommitted in the main checkout

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Issues and wiki pages are often written in the main checkout and not yet committed. A worktree made from `main` does not hold them, so the coordinator copies them by hand, and the copies drift from the originals. How should an issue that is not committed reach the worktree that builds it?

## Context

Source: `/retro` 2026-12-08, the coordinator session of issue 68 (`01a25333`, branch `browser-slot`) and its subagent sessions (strong-implementer `01a25334`, comment fixer `01a25356-09ca`, code-review fixer `01a2535d`).

- **known** Issue 68 and the page it links (`work/wiki/host-load-2026-12-07.md`) were untracked in the main checkout, and `work/wiki/efforts/build-and-test-speed.md` and `work/wiki/index.md` had uncommitted owner edits. The coordinator copied all four into `/workspace/worktrees/chronicler-engine/browser-slot` with `cp`.
- **known** The build then edited the copies (the wiki effort page, the incident page). The originals in the main checkout still hold the old text, so at merge time the same files differ in two places.
- **inferred** Other untracked issues in the main checkout (65, 66, 67) would hit the same path.

## Options to decide

- **A.** Commit a new issue and its wiki pages on `main` before a worktree is made for it (the commit needs the owner's approval, as every commit does).
- **B.** A script makes the worktree and copies the issue file plus the work records it links, and prints what it copied.
- **C.** The worktree branch owns the copies, and the coordinator deletes the originals in the main checkout once the copies exist.
- **D.** Nothing: a hand copy works when the coordinator says what it copied.

## More evidence (2026-12-12)

- **known** Prompt-evals ticket 08's worktree `eval-loop` was made from `main` while the checker contract existed only as an uncommitted edit of the ticket in the main checkout. The briefs pointed the agents at the main checkout's paths. The Standards reviewer read the worktree and reported "the ticket 08 file has no checker contract" as a finding. The coordinator rejected it for that reason.
