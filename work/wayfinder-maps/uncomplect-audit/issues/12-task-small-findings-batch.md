# Settle the batch of small findings

Type: task (AFK)
Status: resolved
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

## Answer

| Finding | Holds at HEAD | Verdict |
|---|---|---|
| U24 | Holds: `GenerationStatus` had one reader, `GameViewQuery::debug_state`, which maps `gate::Status` into it. | Done. The enum is deleted from the domain. `/debug/state` answers through `DebugStatus` in `application/debug/dto.rs`, with the same names (`Idle`, `Busy`, `Failed`). Spec scenario `dashboard.md` 39.6 pins the three answers and did not change. No test fails before the fix, because the enum had no behaviour of its own: the type is the fence. Fence: the type. |
| U27 | Holds for the three copies. | Done. The error disclosure in the browser is cloned from the shell `<template id="error-disclosure">`, and a guardrail compares the template with the server's `error_disclosure`. The text-check `<option>` list comes from `TextCheckMode::ALL`. A sweep row rejects a literal `<option value>` in the HTTP adapter. A guardrail checks that each `cmd` of the slash palette is a command that `Action::parse` reads; the palette stays a script list, and it passed before the fix. An unknown `check_mode` still saves `Disabled`: the 400 that `areas/http.md` F8 proposes is a new refusal, and it waits for the owner. |
| U28 | Partly holds. | Rule 13 done in 8806d473. Exemption paths done in afd5aeb9 (issue 26). Rule 8 row belongs to ticket 08. Nothing else remains. |
| U29 | Holds. | Done for the JSON columns: one `Json<T>` decoder (`storage/utils/json_column.rs`) for every stored JSON column. The `*_json: String` fields, the second `message_type` decoder, `maker_of` and the inline parses of `worlds.rs`, `docks.rs`, `stories.rs` are gone. Fence: the sweep row "stored JSON is read by `Json<T>`". The `mappers/` folder stays: it holds the `TryFrom` of a row to a domain value, which is one path now. |

Merged into main on 2026-12-17 as `8941dd13` (owner approved in chat), after the after-plan review and a rebase onto ticket 15. Open for the owner, not built: an unknown text-check mode still saves `Disabled` (a 400 would be a new refusal; U11 fog, fable-audit ticket 02 and issue 84).
