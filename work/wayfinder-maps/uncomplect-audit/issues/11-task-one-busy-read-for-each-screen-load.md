# Read the busy state once for each screen load

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Make one screen load read the busy state of the Game once, and let each part derive its flag from that value (U25).

## Context

- Today one load reads the busy registry up to six times, through three predicates: `busy_of_game` (`adapters/driving/http/layout/handlers/action_controls.rs`), `is_busy` and `autoplay_holds` (`app_state.rs`, `games/handlers/games.rs`), and `GameViewQuery::status`.
- Finding in full: [the HTTP report](../assets/areas/http.md) F6.
- Move: `screen_handler` reads `busy` once after the revision, into `ScreenView`.

## Before any work

1. Read the finding again in the code, and record "holds" or "does not hold" under `## Answer`.
2. Read the finding's rows in [the overlap check](../assets/overlap.md). For each open ticket there, take the fix over (with a line in that ticket) or link it and stop. Stop and ask the owner when that ticket holds an open owner decision.
3. Follow the stop rule and the seven end items in the map's Notes.

## Answer

Holds. Implemented and fenced in [simplify ticket 14](../../../_closed/simplify/issues/14-task-single-screen-busy-read-and-error-answers.md) (`be062578`): `screen_handler` snapshots `BusySnapshot` (via `GameWriter::busy_snapshot`) and the active `Game` once into `ScreenView`, every part derives its busy state from that snapshot, `busy_of_game` / `is_busy` / `autoplay_holds` are removed, and guardrail rows 19–21 in `tests/infrastructure/guardrails/walker_rows.rs` fence against new registry reads in screen renderers.
