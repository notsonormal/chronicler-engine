# Run the baseline repeat probe

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Before any change: which form do fresh agents take at each of the 14 high sites today?

## Context

- The closing check of this map compares against this baseline ([Run the closing repeat probe](08-task-closing-repeat-probe.md)). Without it, the closing check cannot show that a change moved what agents do.
- Use the tasks of [the second-reader brief](../assets/second-reader-brief.md), minus T10, T16 and T17 (their sites moved to medium). Change the question: the agent writes a plan (files, form, names) for the task, and does not do it.
- Run each task at least 3 times with fresh agents that see only the repository. Record per site: the forms the plans took, and how many runs took each.
- A site where every run takes the same form is a candidate to drop from the map: report it to the owner, do not drop it.
- Write the result to an asset of this map. Change no code.

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. They measure how agents act in the Rust tree; no probe ran in the month since charting. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-audits.md`.
