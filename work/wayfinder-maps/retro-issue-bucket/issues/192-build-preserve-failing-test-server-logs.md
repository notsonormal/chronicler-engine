# Port reuse overwrites failing TestServer logs before a browser batch finishes

Type: build (AFK)
Status: claimed
Blocked by: —

## Question

Can `TestServer` preserve its log across port reuse (or attach the failing server's log tail when a check panics) so a failing check inside a multi-check browser batch does not lose its server log before the run ends?

## Context

Source: `/retro` 2026-12-15 of the `ui-review-fixes` batch run (sessions `cc5065fc` and `6a31e443`).

- **Known:** `tee_log_path` (`tests/test_utils/server.rs:84-96`) writes `tmp/test_server_logs/{port}_{stream}.log` using `File::create`, truncating any earlier log for that port.
- **Known:** `get_available_port` (`tests/test_utils/server.rs:410`) scans upward from `3010`, and `FullStackRunner::run` (`tests/browser/support.rs:28-35`) starts and drops a fresh `TestServer` for each check in a batch.
- **Known:** When `check_a_delete_of_another_game_leaves_the_panel_open` failed as check 3 of 5 inside `run_full_stack_batch_3`, later checks in the same batch and concurrent batches reused its freed port and truncated `{port}_stdout.log` before the coordinator could inspect whether `POST /games/1/delete` reached the server.

## Done when

1. A failing check inside `FullStackRunner` leaves its server stdout/stderr trace intact (for example, unique per-run log filenames or preserving/dumping the failing check's log tail inside `CheckReports::record` on failure).
2. A passing batch does not leave unbounded log growth or break existing `tests/AGENTS.md` log-path expectations (update `tests/AGENTS.md` if the path format changes).

## Comments

- 2026-12-15 (owner decision): [issue 94](../../../issues/pending/94-bug-rewrite-delete-other-game-browser-check-flakes-under-load.md) is the first user of the preserved log. Its check `check_a_delete_of_another_game_leaves_the_panel_open` (`tests/browser/rewrite.rs:1357-1390`) timed out twice in `run_full_stack_batch_3` under concurrent browser load. The failing server log was overwritten by a later check that reused the port, so the cause is still unknown. Issue 94 stays in `pending/` and waits on this ticket. After this ticket lands, trace the cause of 94 from the preserved log.
