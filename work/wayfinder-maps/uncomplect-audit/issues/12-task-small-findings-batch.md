# Settle the batch of small findings

Type: task (AFK)
Status: claimed
Blocked by: —

## Question

Give one verdict for each of these four small findings, and put it in place:

- **The debug-only Game status (U24).** `GenerationStatus` exists only for `/debug/state`. The accepted design deletes it.
- **Dashboard copies of server rules (U27).** The error disclosure markup has three writers, `SLASH_COMMANDS` copies `Action::parse`, and some `<option>` lists are hand-written.
- **The fence gaps (U28).** The rows for rule 8 and rule 13 belong to [ticket 08](08-task-one-set-of-inputs-for-each-generation.md). Check that nothing else remains of U28.
- **Three ways from a stored row to a domain value (U29).**

## Context

- Findings in full: [the report](../assets/REPORT.md), group C, and the area reports it names.
- Overlap: http-03 of invariant-audit ticket 15 (U27), storage-06 of invariant-audit ticket 12 (U29), `work/issues/pending/26` (exemption paths near U28).
- A batch verdict can still treat one finding in its own way.

## Before any work

1. Read the finding again in the code, and record "holds" or "does not hold" under `## Answer`.
2. Read the finding's rows in [the overlap check](../assets/overlap.md). For each open ticket there, take the fix over (with a line in that ticket) or link it and stop. Stop and ask the owner when that ticket holds an open owner decision.
3. Follow the stop rule and the seven end items in the map's Notes.
