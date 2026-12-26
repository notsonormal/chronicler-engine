# Bootstrap stdout-tee tests read the live tee file before the drain thread flushes the boot line

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Can `test_engine_output_teed_to_file` and `test_failing_check_preserves_server_log_across_port_reuse` in `tests/bootstrap/run_branches.rs` poll briefly for `"HTMX Dashboard running"` in the live tee file instead of racing `TestServer`'s background stdout drain thread on a single read?

## Context

Source: `/retro` 2026-12-16 of the Issues 88/89/95 session (`577e5ddf-e8cf-4553-92a4-3d887c213138`, step 200, `logs/build_20261216_174246_113316.log`).

- **Known:** `run_branches::test_failing_check_preserves_server_log_across_port_reuse` panicked at `tests/bootstrap/run_branches.rs:212:5` (`"live tee should reflect the second server"`), then passed on immediate re-run with no edits to `tests/bootstrap/` or `tests/test_utils/server.rs`. The second server's preserved stdout log showed startup had reached `Created new game (id=1)` while `"HTMX Dashboard running"` had not yet reached `tmp/test_server_logs/3022_stdout.log`.
- **Known:** `src/adapters/driving/http/bootstrap/server.rs:39-47` binds `TcpListener` (`:39`) before logging `"HTMX Dashboard running at http://{addr}"` (`:47`). `TestServer::start` (`tests/test_utils/server.rs:666`) returns once `wait_for_server` passes, while `drain_to_buffer_and_tee` (`tests/test_utils/server.rs:314-322`) copies the child's stdout pipe to `tmp/test_server_logs/{port}_stdout.log` on a background thread.
- **Known:** Both `test_engine_output_teed_to_file` (`tests/bootstrap/run_branches.rs:150-157`) and `test_failing_check_preserves_server_log_across_port_reuse` (`tests/bootstrap/run_branches.rs:209-219`) read the live tee file once immediately after `TestServer::new_*` returns.
- **More evidence (2026-12-17, lorebook build of new-worlds ticket 10).** `run_branches::test_failing_check_preserves_server_log_across_port_reuse` failed with `live tee should reflect the second server` in three separate worktree gates the same day (Slice 1 full gate, Slice 2 and Slice 3 `--no-browser`), each time while other worktrees built, and passed on rerun with no edit. Each failure cost one extra gate run.
- **More evidence (2026-12-17, character-and-persona-editor integration, session `01a284c7-a900-707f-8198-7f3984f4eb29`).** The same test failed twice more while other worktrees built: once in the merge of `main` (`f5d5500c`) and once in the full gate of ticket 21 (`logs/build_20261217_174005_2367575.log` ran after the failed run). Each passed on rerun with no edit.

- **More evidence (2026-12-21, new-worlds batch 2, session `01a29859-bb46-7201-a128-7c6de919b972`).** `run_branches::test_failing_check_preserves_server_log_across_port_reuse` failed once more in the full gate of `37884357` on `new-worlds/integration` while other worktrees built, and passed on rerun with no edit.

## Done when

1. Both `test_engine_output_teed_to_file` and `test_failing_check_preserves_server_log_across_port_reuse` in `tests/bootstrap/run_branches.rs` wait with a bounded poll until the live tee file contains `"HTMX Dashboard running"` before asserting on its contents (while still asserting that the first server's marker is absent in the port-reuse test).
2. `python build.py test-pattern "run_branches" --test-target bootstrap --repeat 10` passes without failure.

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. Go has no tee file: its browser launcher waits for the `msg=serving` line. Until the switch, the Rust test can still fail at random: run it again. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
