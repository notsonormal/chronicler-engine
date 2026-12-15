# Named target folders in the main checkout are never pruned

Source: the clean-up after issue 41, 2026-11-29. Owner: "we shouldn't be keeping all these massive target folders when we are done with them."

## The defect

Agents build into their own target folders inside the main checkout, such as `target/ui-investigator`, `target/lt11` or `target/test-police`, through `--target-dir` or `CARGO_TARGET_DIR`. Nothing removes them when the work ends. `scripts/remove_worktrees.py --prune-targets` weighs only `<tree>/target` of a linked worktree, and it keeps the target folder of the main checkout on purpose. So a folder under the main `target/` stays until someone deletes it by hand.

On 2026-11-29 the main `target/` held five such folders that had been idle for 1 to 4 weeks, 10.6 GB in total (`rf-coverage` 6.2 GB, `ui-investigator` 1.5 GB, `lt11` 1.2 GB, `lt15` 1.2 GB, `fable-audit-nodefault` 0.6 GB). They were deleted by hand. `target/test-police` (7.0 GB, idle 16 hours) was kept.

## Done when

- `remove_worktrees.py --prune-targets` (or the full gate, which runs it) also weighs each folder directly under the main checkout's `target/` other than `debug/`, `nextest/` and `tmp/`, with the same idle and live-process rules it uses for a worktree's target folder.
- A test shows that an idle named folder is pruned, and that a folder in use or younger than the age limit is kept.
- `ENVIRONMENT.md` says that a named target folder is pruned when idle, so a probe database in it is not kept.

## Comments

- 2026-12-15 (owner decision): closed. Superseded by issue [48](../closed/48-task-build-output-and-worktrees-outside-the-checkout.md) (`5527e684`). Build output now lives outside every checkout, under `~/.cache/chronicler-targets/`, and `ENVIRONMENT.md` says so. No `target/` exists in the main checkout. `scripts/remove_worktrees.py` prunes the target folders of the cache and keeps at most 8 of the non-main ones (`d7784623`).
