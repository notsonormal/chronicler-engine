# Read the active Game once per request

Type: task (AFK, decide and do)
Status: resolved
Blocked by: —

## Question

Make the Game that the header check verifies the same Game that the handler writes (gate-02 = http-01). Choose the fix under the enforcement order of the map Notes, and put it in place.

Today `refuse_stale_game` reads the active Game pointer (`src/adapters/driving/http/utils/request_layers.rs:45`). `CurrentGame` reads it again (`src/adapters/driving/http/utils/current_game.rs:34`). A switch or a create on another thread in between makes `/action`, `/reset` or `/status/reset-busy` act on the new Game.

The candidate fixes: `refuse_stale_game` puts its one read into a request extension, and `CurrentGame` reads that extension; or the writes check the pointer under the `PointerHold`.

## Context

- Findings in full: gate-02 in [the gate report](../assets/gate.md), http-01 in [the http report](../assets/http.md). Two scouts found it on their own, and the coordinator confirmed it in the code.
- The layer is a layer on purpose: axum turns a rejected `Option<CurrentGame>` into `None` (the doc comment of `refuse_stale_game`). Keep that reason.
- The window between the two reads is small, so the test needs a seam that holds the request between the layer and the extractor. If no seam exists, say so (map Notes).
- The six end conditions of the map Notes apply. A change to `catalogue.rs` or `active.rs` runs `/verify-gate`.

## Answer

**Findings read again at `bd6bea54`:**

- gate-02 (the Game a request writes is the Game its header check verified): **holds**. `refuse_stale_game` read the pointer (`request_layers.rs:44`), and `CurrentGame` read it again (`current_game.rs:33`). Nothing held the pointer between the two reads.
- http-01 (the Game a request is checked against and the Game it writes come from two reads): **holds**, the same defect. The exposed routes are the 11 Game-bound routes (`game_bound_routes` in `router.rs`). `/action`, `/action/check`, `/reset`, the Autoplay start and `/status/reset-busy` are the ones that write.

**Verdict: enforce**, at preference 2 of the map Notes (the type system), with one read in one layer.

- `read_active_game_once` (`src/adapters/driving/http/utils/current_game.rs`) wraps every route in `build_router`. It reads the pointer once and puts an `ActiveGameOfRequest` into the request extensions.
- `ActiveGameOfRequest` has a private field, so only that layer can make one.
- `refuse_stale_game` compares the header with `ActiveGameOfRequest`. It does not read the pointer.
- `CurrentGame` takes its Game from `ActiveGameOfRequest`. It has no read of its own. When the extension is missing, it answers `500`, and it does not read the pointer. So a second read cannot come back through a missed layer.
- `GET /changes` takes `ActiveGameOfRequest` in place of `Option<CurrentGame>`. A missing layer there is a `500` too, not a silent `None`.
- A request with no header acts on the Game of that one read (spec I.3).
- The reason for the layer stays in the doc comment of `refuse_stale_game`: axum turns a rejected `Option<CurrentGame>` into `None`.
- This is the fix that `F7OneRead.tla` models. The second candidate fix (each write checks the pointer under the `PointerHold`) needs a change in each write path, and it would add a new refusal that the player sees.

**Breaking tests** are in `src/adapters/driving/http/utils/current_game_tests.rs`. The seam is a test-only middleware. The test builds a router with the production layers in the order of `build_router`, and the middleware sits between the Game header check and the handler. It switches the active Game. No production hook was added.

- `test_a_switch_after_the_game_check_leaves_the_request_on_the_game_it_checked`
- `test_a_switch_after_the_read_leaves_a_request_without_the_header_on_the_game_it_read`
- `test_current_game_without_the_read_layer_fails_instead_of_reading_the_active_game`

With the old `CurrentGame` body (a read of the pointer) all three fail: `left: "2" right: "1"` twice, and `left: 200 right: 500`. With the fix all three pass.

**Docs:** `docs/diataxis/reference/storage.md` (Game Scoping) states the one read. `docs/specs/screen.md` gets property I.6.

**Not changed:** `screen_handler` still reads the pointer itself, after its stamp. That order matters for S.1, so it does not use the early read. The one-read fix changed no function in `.agents/skills/verify-gate/coverage.toml`. The reset fix of the comment of 2026-12-05 (second step) changed `GameCatalogue::reset`, so `/verify-gate` ran for it.

**Issue 15** is not fixed. The id that a request carries now comes from the layer, not from `CurrentGame`. A reset or a delete after that read still sends a refused accept to a removed Game, as before.

## Comments

- 2026-11-29 (ambition audit, F7): **a TLC trace, and a model of the fix that holds.** `04-invariants/tla/F7TwoReads.tla` in [the ambition audit](../../../issues/assets/ambition-audit-2026-11-28/README.md) gives a trace of 4 states: the layer reads Game 1, a switch makes Game 2 active, and `CurrentGame` reads Game 2. `F7OneRead.tla` models the first candidate fix (the layer puts its one read into a request extension, and `CurrentGame` reads it). It passes with 3 Games and 2 requests (675 distinct states). The `.out` files next to them are the TLC output.
  - The audit found two more exposed routes: `/action/check` and the Autoplay start. So the list is `/action`, `/action/check`, `/reset`, the Autoplay start and `/status/reset-busy`. `/reset` is the worst case, because it rebuilds the wrong Game.
  - [Issue 15](../../../issues/pending/15-bug-a-refused-accept-on-a-deleted-game-raises-its-counters.md) starts from the same single read of the pointer in `CurrentGame`.
- 2026-12-05 (implementation, worktree `read-active-once`): the one-read fix is in place, with the three breaking tests above. They fail with the two-read `CurrentGame` and pass with the fix. End conditions 1 to 3 are true. For condition 4, `python build.py --no-browser` passes. The browser tier did not run, because no JS or template changed. Conditions 5 (`/code-review`) and 6 (the commit, after the owner approves it) are still open, so the Status is `claimed`, not `resolved`. One effect for the owner to see: in the race window, a `/reset` now resets the Game that its page named. That reset then moves the pointer to the fresh Game, away from the Game that the other tab just made active. Before the fix, it reset the wrong Game.
- 2026-12-05 (second step, worktree `read-active-once`, approved by the owner): **a reset of a Game that is no longer active is refused.** The first step left one gap. `GameCatalogue::reset` got its id from the read of the request, before `ActiveGame::lock`, and it did not check that id again. So in the race window, a reset rebuilt a Game that the player had left, and `set_new` moved the pointer away from the Game of the other tab. Now `reset` checks under the lock, before `GameWriter::replace`, that its Game is still the active Game. If not, it returns `NotAccepted::GameChanged` and writes nothing. `answer_for_error` answers that with the refusal of screen.md I.4 (`RefusalKind::GameChanged`, `409`, the same two lines). The second line now has one source, `NotAccepted::GameChanged.line()`, for the header check and for the reset.
  - Test: `test_a_reset_whose_game_a_switch_left_is_refused_and_writes_nothing` (`src/adapters/driving/http/chat_window/handlers/chat_window_tests.rs`). It uses the seam of the first step, which moved to `src/test_support/http.rs` (`router_that_switches_after_the_game_check`), with the real `reset_handler`. Before the fix it failed with `left: 200 right: 409`. After the fix it passes, and so do the three tests of the first step.
  - Docs: reset.md I.1, storage.md (Game Scoping), game_flow.md.
  - `/verify-gate`: the model needed no change, because `YouResetTheGame` already reads `active` under the outer lock. `check.py` and `--mutants` pass, and the hashes are recorded. A scratch mutant that let the reset act on any existing Game was `MISSED`: no rule reads the Game that a request carries. `SKILL.md` lists this as a limit of the model. The trial log has a row.
  - The effect named in the comment above (a reset in the race window moves the pointer away from the other tab) is gone.
- 2026-12-05 (code-review step, worktree `read-active-once`): a code review of the two steps above found six items, and all are fixed.
  - The test seam `router_that_switches_after_the_game_check` rebuilt the layer order of `build_router` by hand. Now `router.rs` has `with_request_layers` (read, describe, stamp) and `with_game_header_check`. `build_router` and the seam both call them, so a reorder in `build_router` changes the seam too. The seam adds its switch between the Game header check and the handler.
  - The no-op `#[allow(clippy::expect_used)]` on `active_and_second_game` is gone. `CurrentGame` names its local `active_game_of_request`.
  - `storage.md` states the reset invariant without the order of steps (the TLA+ model holds the order), and notes that `GET /screen` makes its own later read of the pointer, so "one read per request" is not claimed for it.
  - The reset property (now reset.md I.1; it was screen.md I.7 at this step) says in plain words that a reset acts only on the active Game. It also states the case of a deleted Game: tab B switches away from Game 1 and deletes it, and tab A's reset gets `400` "Game not found" from `storage.get_game`, before the lock. I chose to state this case in that property and not to answer `409` there: that would need the pointer check before the storage read, which is a second check, not a one-line change. The `400` is also true: the Game does not exist.
  - The `409` on `/reset` has only a unit-level test (`chat_window_tests.rs`). A tier-1 test in `tests/http/` cannot force the switch between the Game header check and the handler without the test seam (`tests/STRATEGY.md` rule 1), and no production hook was added for it.
- 2026-12-05 (after-build review, worktree `read-active-once`): a comment pass and a document review ran after the build. Four order comments that the pass had deleted are back (`GameWriter::stop`, `GameWriter::replace`, `GameCatalogue::create_game`, `GameCatalogue::reset`), and `verify_coverage.py record` ran for the comment-only change. Property I.7 moved from screen.md to reset.md I.1, because it covers one route. The sentence on the later read of `GET /screen` left storage.md; a comment in `screen_handler` now gives that reason.
- 2026-12-05 (coordinator): the full gate `python build.py` passed after the after-build review (`logs/build_20261205_*`, 928 integration, 268 guardrail and 44 browser tests). The mutation run of this change is still owed: `python build.py mutants start` was refused because the whole-codebase run `20261205-210944-all` held the slot. Start it once that run ends (retro bucket ticket 143). The "fails before the fix" run of the first three tests was made with the old `CurrentGame` body put back by hand, not at `bd6bea54` (retro bucket ticket 142).
- 2026-12-05 (coordinator): committed as `bad465e2` and merged into `long-term-memory-2` as `c106edbb` with the owner's approval. The owed mutation run is dropped: on 2026-12-05 the owner removed the mutation run from `/simple-after-plan`.
