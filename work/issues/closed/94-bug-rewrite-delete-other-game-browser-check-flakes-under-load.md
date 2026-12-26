# `check_a_delete_of_another_game_leaves_the_panel_open` times out under concurrent browser load

Source: `/retro` 2026-12-15 of the `ui-review-fixes` batch run (sessions `cc5065fc` and `6a31e443`).

## The defect

`check_a_delete_of_another_game_leaves_the_panel_open` (`tests/browser/rewrite.rs:1357-1390`, Scenario 48.33) timed out twice on the same assertion while running under concurrent browser batch load, then passed when re-run in isolation:

- **Known (`cc5065fc`, 2026-12-15 19:52):** failed inside `run_full_stack_batch_3` (`16.273s [FAIL] check_a_delete_of_another_game_leaves_the_panel_open`) while running all five `run_full_stack_batch_*` batches; passed when `run_full_stack_batch_3` ran alone.
- **Known (`6a31e443`, 2026-12-15 21:38):** failed inside `run_full_stack_batch_3` during the full gate (`18.739s [FAIL]`, panicking at `tests/browser/rewrite.rs:25:5`: `timed out waiting for: the Games tab lists one Game` after the 10 s `wait_for` timeout); passed when `run_full_stack_batch_3` and the full gate ran again.
- **Known:** After `accept_confirmations(&page)` and `open_games_tab(&page)`, the check clicks `.games-list .game-item:not(.active) button[hx-post$="/delete"]` (`settle-guard-exempt`), which returns without error (~8.7 s into the check), and then polls `.games-list .game-item` count == 1 for 10 s while `screenTick()` polls `GET /changes` every 1000 ms (`assets/dashboard-screen.js:1,406-411`).
- **Inferred:** Under concurrent browser load, either the click raced with `open_games_tab` / `hx-confirm` dialog handling / a `screenTick` morph, or the `POST /games/{id}/delete` + `/changes` + `/screen` refresh exceeded 10 s. The failing server log was overwritten by later checks reusing the port (fixed by retro decision 192 in [retro-issue-bucket/map.md](../../wayfinder-maps/retro-issue-bucket/map.md)).

## Done when

- The root cause of the `the Games tab lists one Game` timeout is reproduced or traced (with the failing server log preserved) and fixed in the test helper or production code.
- Repeating `run_full_stack_batch_3` under concurrent browser load shows zero timeouts on Scenario 48.33.

## Comments

- 2026-12-15 (owner decision): this issue waited on retro decision 192 ([retro-issue-bucket/map.md](../../wayfinder-maps/retro-issue-bucket/map.md)), which preserves the failing test-server log. The audit found that 192 is the way to get the evidence that this issue needs. Issue 94 stays in `pending/` and is not merged. Now that 192 has landed, trace the cause here from the preserved failure log.
- 2026-12-21 (Go port S11, `a4eb255`): resolved for the Go version in `tests/browser/rewrite.spec.ts` using Playwright's virtual clock (`slowTheTimer` + `askNow`); passed 3/3 targeted repeats and the full 195-test Playwright gate without flake. Rust `pending/` issue stays open until the switch.
- 2026-12-23: Closed on 2026-12-23 (owner): already fixed or settled. The Go suite controls the refresh timer, and the Rust check was removed.
