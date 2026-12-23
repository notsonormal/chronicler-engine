# Decide storage and data: old stored data, seeds and transactions

Type: grilling (HITL)
Status: open
Blocked by: 01

## Question

What does the owner intend at these three storage sites?

1. **Old stored data: keep it readable, migrate it, or wipe it (N02).** `CODING_STANDARDS.md:5` says "Do not preserve backward compatibility unless the user asks for it". The migrations hold 11 steps that backfill old rows, 6 that add a default, 2 that wipe data. Serde renames keep old `npc` keys. Pilot Q2.
2. **A seed at boot: the record exists, or the file is malformed (N06).** `ENVIRONMENT.md:99` says a data file is copied only when its record is missing. The code skips for some kinds and upserts for others, and the malformed-file policy has three forms. Pilot Q9.
3. **A storage write: inside the transaction unit, or a single statement (N12).** The `games` table is written through `Storage::transaction` and through single `with_backend_mut` calls. Nothing says when a write must be in a transaction.

## Context

- For each site: read its entry in [the sites](../assets/sites-2.md): the readings, the evidence, the options. Re-check each cited line against the current tree first, because the evidence cites the tree at `dad238e1`.
- The answer for each site is its intended reading and its disposition: delete the other forms, enforce one form with a type or a guardrail, or write one rule sentence. Prefer the first two.
- For each site that touches another map, record whether this map or the other map makes the change (map Notes, "Other maps").
- The answer graduates one task ticket per site (or per group of sites that one change closes). Each task blocks [Run the closing repeat probe](08-task-closing-repeat-probe.md).
- N02 overlaps the tickets "Research: backward-compatibility paths" and "Decide each compatibility path" of [Comment audit](../../comment-audit/map.md). N12 overlaps the writes that land whole in [invariant audit](../../invariant-audit/map.md).

## Comments

- 2026-12-23: **Site 1 (N02, old stored data) has no owner decision yet.** Asked whether the Go version must read old saved Games, the owner said that he has not decided, and that work can assume it is not needed. So no code is added to keep old Games readable, and existing migrations stay as they are. Sites 2 and 3 (N06, N12) are settled in Go: shipped data is read at each start and not copied, and every write goes through one function that opens a transaction.
