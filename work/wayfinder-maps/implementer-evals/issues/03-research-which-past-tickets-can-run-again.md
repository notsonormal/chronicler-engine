# Which past tickets can be run again?

Type: research
Status: resolved
Blocked by: —

## Question

How many past build tickets have the ticket text, the commit before the work, the finished work, and tests that tell right from wrong?

## Answer

Report: [task-inventory.md](../assets/task-inventory.md), 2026-12-24, by a `scout` sub-agent. Of 88 Rust build tickets, 47 have all four. The table lists the 30 best candidates from a wider pool that includes one-off issues.

The coordinator checked a sample and corrects two points:

- **The ticket text is not lost.** The report calls this the main obstacle. For the seven candidates checked, the commit before the work already holds the ticket.
- **Some "final" commits hold more than one ticket.** `f81d8980`, given for `simplify` ticket 07, also merges `simplify` tickets 01, 02 and 03. `a6332d88`, given for `ui-review-fixes` ticket 04, also holds ticket 05. Take the commits of the ticket itself, and measure its size again.
