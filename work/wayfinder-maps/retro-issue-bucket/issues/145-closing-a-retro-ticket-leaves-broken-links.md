# Closing a retro ticket deletes its file and leaves links to it broken

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

A closed retro ticket is deleted. Commit `96d5205f` deleted ticket 126 while `work/wiki/unclebob-quality-tools-map-run.md` still linked to it, so the `validate-work-records` step of the gate failed on `long-term-memory-2`. How should closing a ticket keep the links whole?

## Context

Source: `/retro` 2026-12-06 of the chief-of-staff session `01a2474f`.

- **known** `96d5205f` (2026-12-05 23:26, "a comment-fixer deletion quotes the reason the code carries (retro 126)") deleted `issues/126-comment-rewrite-drops-a-reason-unlisted.md`.
- **known** At `cd2d40e3`, `python build.py --no-browser` failed: `work/wiki/unclebob-quality-tools-map-run.md:37: BROKEN_RECORD_LINK: ../wayfinder-maps/retro-issue-bucket/issues/126-comment-rewrite-drops-a-reason-unlisted.md`.
- **known** The map's Notes say "A closed ticket is deleted. Its gist goes to Decisions so far … The full text stays in git history." No step says to look for links first. `scripts/move_issue.py` moves one-off issues and fixes their links; nothing does that for a deleted map ticket.
- **inferred** The closing session did not run `validate-work-records` before it committed, or ran it before the wiki line existed.

## Options to decide

- **A.** A script, for example `scripts/move_issue.py close <ticket>`, that deletes a map ticket and rewrites each link to it as plain text with the ticket number, or refuses while links remain.
- **B.** One line in the map's Notes: run `python build.py validate-work-records` before you commit a closed ticket.
- **C.** No change: the gate step already catches it.

## Comments

- 2026-12-06, retro of the build-slot effort (coordinator session `01a248cb`): the work-records check failed three times on `work/wiki/unclebob-quality-tools-map-run.md`, an uncommitted page of another session with a link to a missing asset. Each time the coordinator had to judge by hand that the failure was not its own. Option: the report marks a failing file whose changes the current session did not make (for example, uncommitted and not in the session's diff).
