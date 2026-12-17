# Take the rules of the last Message from the Tail

Type: task (AFK)
Status: resolved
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

## Comments

- 2026-12-16 (owner, in chat): keep the names `shows_control_row` and `shows_swipe_arrows` in the domain `LastMessageControls` (option A). They name what the last row shows; a rule name would claim a server refusal that does not exist, and moving them to the HTTP view would split the decision of the last row again (U14).

## Answer

Resolved on 2026-12-17, merged into main as `8db07fc8` (owner approved in chat).

1. **Holds** at `58c0c39a`. The rules sat in `JobPlan::require_last` and `last_named`, inline checks in `switch_swipe`, `show_draft`, `set_room` and `delete_last` (`gate.rs`), `room_picker` (`view_query.rs`), the SQL `MessageChat.is_last` (`storage/rewrite.rs`) and the story template (`templates.rs`).
2. **Breaking tests:** `src/domain/model/tail_tests.rs`, including `a_control_that_shows_is_a_request_that_the_story_accepts`, which checks that every shown control is a request that the `Tail` accepts. The rules had no seam, so the tests did not compile before the fix; a mutation check (`index >= len` to `index > len`, `count > 1` to `count > 0`) made them fail.
3. **verify-gate:** the four covered functions changed only their named-Message and index check, which the model leaves out of scope; `coverage.toml` hashes were recorded again.
4. **Build:** the full gate passed after the rebase onto `ea47e2db` (`logs/build_20261217_111325_3569780.log` in the worktree).
5. **Review:** document review and the two `/code-review` passes; four valid findings fixed, ten rejected with reasons (the after-plan report). Comment-fixer pass applied.
6. **One commit:** `8db07fc8`, squashed from `da18b207`, `93e42ecb` and `8089c1f9`.
7. **Fence:** the type. The template reads only `LastMessageControls` flags, and only the last row carries them. No guardrail row fits: the rows parse Rust items, not template text.

Left out: the Retry rule still sits in `controls().can_retry` and `JobPlan::redo` (pre-existing; a possible `Tail::accept_retry`).
