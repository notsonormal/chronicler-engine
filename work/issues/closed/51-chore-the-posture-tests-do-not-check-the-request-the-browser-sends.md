# The posture tests do not check the request the browser sends

Source: the agent-text audit, 2026-12-04 ([results](../assets/agent-text-audit-2026-12-04/RESULTS.md)).

## The gap

Two scenarios say what the browser sends when a posture select changes:

- Scenario 27.1 (`docs/specs/browser_games.md`): "Then the browser POSTs /games/{id}/posture with the posture group".
- Scenario 29.2 (`docs/specs/browser_worlds.md`): "Then the browser POSTs /worlds/test/posture with the posture group".

Their tests do not check that clause:

- `test_games_posture_change_reaches_server` (`tests/browser/games.rs`) changes the Tense select through `select_option_and_settle`, which waits for the Games panel to settle.
- `test_world_posture_change_autosaves_server_state` (`tests/browser/worlds.rs`) changes it through `select_option_and_await_saved` (`tests/test_utils/browser.rs`), which waits only for the Saved mark.

Both tests then reload the page and find "present" selected. That proves that some request saved the tense. It does not prove the route, the method, or that the request carried the whole posture group: Narrator Mode, Perspective and Tense. A request that carried only the tense, or went to another route, passes both tests.

## Done when

- Each test records the request that the select change sends, and finds a POST to the route the scenario names, with all three posture fields in its body. `start_counting_requests` in `tests/test_utils/browser.rs` already wraps `XMLHttpRequest.open`, and can grow to record the method, the path and the body.
- Or, if the route and the body are not part of the contract, the two scenarios drop the clause, and say only that the change reaches the server.

## Answer

Closed by [Save the World editor with one Save](../../wayfinder-maps/ui-review-fixes/issues/09-build-one-save-for-the-world-editor.md): the Game half (`Scenario 27.1`, `/games/:id/posture`) was already removed when Game settings moved to one Save, and the World half (`Scenario 29.2`, `/worlds/:key/posture`) is now removed with the World auto-save route. The replacement browser scenario (`Scenario 29.7` of `docs/specs/browser_worlds.md`, `check_world_update_saves_narration_fields_and_cancel_discards` in `tests/browser/worlds.rs`) inspects the `XMLHttpRequest` method, path, and URL-encoded body to verify that `"Update World"` sends `POST /worlds/test` with `narrator_mode`, `narrative_perspective`, and `narrative_tense`.
