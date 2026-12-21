# The "Highest number used" line of this map has no check

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Must `validate_work_records.py` fail when this map's "Highest number used" is lower than the highest ticket file number?

## Context

Source: `/retro` 2026-11-13, the long-term-memory-and-state session `01a1cc56` (base story memory, ticket 14, and its `/simple-after-plan` pass).

- **known** The line said 110 while tickets 111 and 112 existed. The coordinator found it by hand before it filed 113.

## Options to decide

- **A.** A check in `scripts/validate_work_records.py`.
- **B.** Delete the line; the next number is the highest file number plus one, and closed numbers stay in Decisions so far and Won't do.
- **C.** Nothing.

## More evidence (2026-11-30, retro scout `132a1a0c`)

- **known** `issues/` holds 43 ticket files, and the map links 27 of them. Tickets 113–117 and 119–127 are open but not listed. The scout almost filed duplicates of 122, 123 and 126 because the list did not show them.
- **inferred** The check this ticket asks for could also check that the map lists every ticket file.

## More evidence (2026-12-21, session `9c2dc486`, retro scout `3facc8f8`)

- **known** `map.md:27` said `The highest number used is 236.` while `issues/` already held `237`, `238`, and `239`, and 10 open ticket files (`214`, `215`, `220`, `229`, `230`, `231`, `232`, `237`, `238`, `239`) were missing from `## Open tickets`.
