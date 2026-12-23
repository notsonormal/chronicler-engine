# Run the closing repeat probe

Type: task (AFK)
Status: resolved
Blocked by: 01, 02, 03, 04, 05, 06

## Question

After the changes: do fresh agents take the intended form at each site that this map closed, or does a check fail when they do not?

## Context

- Use the same tasks and run count as [Run the baseline repeat probe](06-task-baseline-repeat-probe.md), and compare with its result.
- A site is closed when every run takes the intended form, or when the build fails for a run that takes another form.
- This ticket also waits for every task ticket that the grilling tickets graduate. Add each one to "Blocked by".
- A site that is not closed goes back to the owner with the plans that missed.

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. They measure how agents act in the Rust tree; no probe ran in the month since charting. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-audits.md`.
