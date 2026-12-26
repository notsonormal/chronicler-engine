# Fix the four bad comments

Type: task (AFK)
Status: resolved
Blocked by: none

## Question

Fix the comments that the audit found Stale or Excuse, and the code they hide. Nothing here needs a decision.

## Context

The four findings, with evidence, are in the [report](../assets/REPORT.md) ("Stale" and "Excuse"):

1. `Cargo.toml:68`. The comment says "temporary home … while ticket 02 moves them to `tests/http/`". Ticket 02 is now unrelated (`work/issues/closed/02-narrator-role-health-after-a-stop.md`), and the comment sits above the `storage` test entry. Delete it, or replace it with a true line about that entry.
2. `tests/http/requires_migration/server_impl_wiring.rs:1`. It names `server_impl.rs`, which does not exist. The code is now `src/adapters/driving/http/bootstrap/server.rs`.
3. `tests/infrastructure/guardrails/free_fn.rs:20`. A TODO above `PATH_EXEMPT_PATHS`. Two of its five entries no longer exist: `application/generation/slot.rs` and `application/pipeline/spawn.rs`. Remove the dead entries. Remove the TODO, or replace it with a fact that the code does not show.
4. `tests/infrastructure/guardrails/style.rs:208`. The guardrail allows the names `i`, `j`, `k` and `n` instead of checking for a for-loop header, "hard without parent pointers". Make the check do what the comment says it should, with a `syn` visitor that knows when it is inside a `for` pattern. If that is not small, stop and record why in the answer.

## Done when

- The four comments are fixed and the dead exemption entries are gone.
- `python build.py guardrails` and `python build.py clippy` pass, and their log tails are pasted in the answer.
- The owner approves the diff. Do not commit without that approval.

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. The named test file and the dead entries are already gone. The Cargo comment is left. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-rest.md`.
