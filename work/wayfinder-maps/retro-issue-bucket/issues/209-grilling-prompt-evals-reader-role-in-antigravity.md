# `prompt-evals-2` map requires `judge-sonnet`, which does not exist in Antigravity

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

Since Antigravity provides `judge-hydrogen` and `judge-neon` rather than `judge-sonnet` (which exists only in `.pi/agents/judge-sonnet.md`), should `prompt-evals-2` accept `judge-hydrogen` for Antigravity blind readings or require `pi` and `judge-sonnet` for cross-ticket comparisons?

## Context

Source: `/retro` 2026-12-16 of the `prompt-evals-2` tickets 05–06 session (`5a1fdb8a`).

- **Known:** `work/_closed/prompt-evals-2/map.md:13` names `judge-sonnet` as today's reader and requires the same reader on both sides of a comparison.
- **Known:** `.pi/agents/judge-sonnet.md` exists only for `pi`, while Antigravity `.agents/agents/` defines `judge-hydrogen.md` and `judge-neon.md`. Ticket 05 ran its blind readings on `judge-hydrogen` in Antigravity and disclosed the difference under `## Not verified`.
- **Known:** Brief review also caught a blocking `## Output` mismatch when Ticket 05 copied `pi`-style file-writing instructions instead of `judge-hydrogen`'s inline reply contract.

## Options

- **A.** Update `work/_closed/prompt-evals-2/map.md` to name `judge-hydrogen` as the Antigravity reader (with inline reply output) alongside `judge-sonnet` in `pi`, and state whether cross-ticket comparisons may pair them.
- **B.** Keep `judge-sonnet` mandatory for `prompt-evals-2` blind readings (run them from `pi` only).
- **C.** Require a quick agreement check before switching readers between tickets.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. The map is closed, so no reading is left to run. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
