# Tickets that exist only uncommitted in the main checkout cannot be updated from a worktree

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Where should a build ticket live while an agent in a linked worktree builds it, so the agent can write its resolution into the ticket?

## Context

- **Source:** Retro of the `test-suite-lean` coordinator session `01a27189` (2026-12-13 to 2026-12-14) and its sub-agent sessions.
- Tickets 08, 09–12 were created uncommitted in `/workspace/chronicler-engine` and the worktrees were branched from `main` without them. The ticket 12 agent treated the main checkout as read-only and reported that the resolution text "still has to be pasted there"; the integration spec review then found tickets 06, 08 and 12 still `Status: claimed` with no answer.
- The coordinator copied the work records onto the integration branch by hand and wrote the three answers itself.
- Related to 164 (a commit links to work records that are not committed), which is about the gate, not about who can write the ticket.
