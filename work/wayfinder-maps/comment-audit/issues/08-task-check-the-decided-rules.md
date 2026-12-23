# Check the decided rules

Type: task (HITL)
Status: resolved
Blocked by: 02, 04, 05, 06, 07

## Question

Do the decided rules give one clear verdict, and does the owner like what they produce?

## Context

This ticket is the outside check of the map (map, Notes).

1. **Agreement test (AFK part).**
   - Write the decided rules as one short brief.
   - Draw a random sample of 60 comment blocks from [comment-audit.tsv](../assets/comment-audit.tsv), stratified by category. Re-extract with `~/.local/share/chronicler-evidence/comment-audit/comment-audit-Nov/extract.py` if the code has moved.
   - Give the brief and the sample to two fresh agents that have not seen this map. Each labels every block keep, rewrite or delete.
   - The rules pass when the agents agree on at least 90 % of the blocks. Each disagreement shows a rule to sharpen.
2. **Owner review (HITL part).**
   - Pick 3 dense files: one domain model file, one storage file, one test-support file.
   - Apply the rules in a scratch worktree, and show the owner the before-and-after diff. Do not commit.

## Done when

The agreement rate is recorded with each disagreement and the rule it points to. The owner has accepted the diff, or has named the rule that must change. Any rule changes go back to their tickets.

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. Its sample is Rust comments, and the rules it tests fall away. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-rest.md`.
