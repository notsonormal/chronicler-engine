# Take the rules of the last Message from the Tail

Type: task (AFK)
Status: open
Blocked by: —

## Question

Give the rules of the last Message one home (U14). `Tail::accept_switch` and `Tail::accept_delete` return a `PlanError`, and the story window carries `LastMessageControls { can_delete, can_retry, can_retrigger }` built from the Tail.

## Context

- Today the rules sit in three places: `JobPlan::require_last` (`domain/model/generation.rs:282`), inline checks in `GameWriter::switch_swipe` and `delete_last` (`application/generation/gate.rs:513,554`), and the story log template (`adapters/driving/http/templates.rs:25`: `loop.last && entries.len() > 1` and `entry.log_type == ...`).
- Findings in full: [the domain report](../assets/areas/domain-config.md) F4, [the HTTP report](../assets/areas/http.md) F4.
- `gate.rs` functions are covered by `/verify-gate`.
- Fence: the template gets flags only.

## Before any work

1. Read the finding again in the code, and record "holds" or "does not hold" under `## Answer`.
2. Read the finding's rows in [the overlap check](../assets/overlap.md). For each open ticket there, take the fix over (with a line in that ticket) or link it and stop. Stop and ask the owner when that ticket holds an open owner decision.
3. Follow the stop rule and the seven end items in the map's Notes.
