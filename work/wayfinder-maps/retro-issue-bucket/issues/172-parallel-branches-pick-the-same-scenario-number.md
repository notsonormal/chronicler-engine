# Parallel branches pick the same scenario number, and the clash shows only at merge

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

How should parallel ticket branches pick new scenario numbers in one spec file so that two branches never take the same one?

## Context

- **Source:** Retro of the `test-suite-lean` coordinator session `01a27189` (2026-12-13 to 2026-12-14) and its sub-agent sessions.
- `test-suite-lean/08-spec-contract` renumbered the second `games.md` 20.74 to 20.78; `test-suite-lean/06-drain-quarantine` had also added a 20.78. The coordinator caught it by reading both reports; ticket 06 renumbered to 20.79 (`e09fd40f`).
- Ticket 08 skipped 42.11 of `browser_autoplay.md` and 16.95–16.97 of `browser_dashboard.md` only because its agent found them in the uncommitted tree of the `turn-flow-04` worktree.
- `spec-coverage` now fails on a number declared twice in one file, so the clash is caught at merge time, not when the number is picked. `turn-flow/integration` also declares 42.11 with two tests, which the new one-test check will fail when it merges.
- Options to weigh: keep merge-time detection only; a helper that lists numbers declared on every local branch and worktree; a reservation line in the ticket.
