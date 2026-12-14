# Build manual Room selection, added Room creation, and Retry/Rewrite preservation

Type: build
Status: resolved

## Question

Build the manual Room change feature decided in [the map](../map.md): let the player select an existing Room or create a new added Room (with name and optional description) on the active Swipe of the last Message, preserve a player-chosen Room across Retries and Rewrites of that Message, fix whole-second added-Room ID collisions ([issue 05](../../../issues/closed/05-bug-added-room-id-from-whole-seconds.md)), and add HTTP tests verifying opening Rewrite (`Use this`) followed by Continue and Impersonate.

## Context

- Domain state: `MovementState` (`src/domain/model/state/movement.rs`), `SwipeState` (`src/domain/model/state/swipe_state.rs`), `Room` (`src/domain/model/map.rs`), `game_rules::apply` (`src/domain/model/utils/game_rules.rs`), `GenerationOrder` (`src/domain/model/generation.rs`), and `Tail` (`src/domain/model/tail.rs`).
- Gate and pipeline: `GameWriter` (`src/application/generation/gate.rs`) owns the synchronous idle write; `Job` (`src/application/pipeline/job.rs`) resolves the start state for Retry and Rewrite so a player-chosen Room carries into `<GameState>` and the new Swipe while keeping Character encounters and Scenario 9.8 rollback clean.
- HTTP and UI: room picker dialog fragment rendered into `#edit-dialog`, `POST` route under `game_bound_routes()`, Room button on the last Message's control row in `NarrationLogTemplate`, and JS for toggling the description preview and new-Room fields.
- Shared route tables and checks: `answer_words.rs`, `docs/specs/screen.md` (route tables and busy refusals), `docs/diataxis/reference/frontend/http_routes.md` (generated), `docs/diataxis/reference/frontend/dashboard.md`, `docs/diataxis/reference/game_flow.md`, and `/verify-gate`.

## Done when

- The player can open the Room dialog from the last Message's control row (including while the Rewrite panel is open), pick a World map Room or existing added Room with a live description preview, or create a new added Room with a required name and optional description.
- Newly created added Rooms (both manual and Quantifier-added) get unique IDs within their Swipe state, resolving [issue 05](../../../issues/closed/05-bug-added-room-id-from-whole-seconds.md).
- A player-chosen Room persists across subsequent Retries and Rewrites of that Message without breaking Scenario 9.8 of `docs/specs/swipe_new.md` or double-counting Character encounters.
- Specs and tests (unit, HTTP tier 1, browser tier 2/3) cover manual Room changes, Retry/Rewrite preservation, and opening Rewrite (`Use this`) followed by Continue and Impersonate.
- `/verify-gate` and the full `python build.py` gate pass.

## Answer

Built on 2026-12-14 in branch `rooms-and-transitions`:

- **Domain & unique added-Room IDs:** Added `MovementState::next_added_room_id`, `Room::added` (removing the whole-second clock read in `Room::new_dynamic` and closing [issue 05](../../../issues/closed/05-bug-added-room-id-from-whole-seconds.md)), `RoomChoice`, `ChosenRoom`, and `MovementState::player_chosen_room`.
- **Gate & Retry/Rewrite preservation:** Added synchronous idle-only `GameWriter::set_room`, wired `Tail::chosen_room` into `GenerationOrder` and `Job::start_state` so player-chosen Rooms carry across consecutive Retries and Rewrites without double-counting Character encounters or breaking Retry's rollback of Quantifier moves (Scenario 9.8 of `docs/specs/swipe_new.md`), and recorded `GameWriter::set_room` in `/verify-gate`.
- **HTTP, dialog & UI:** Added `GET /fragment/message/:id/room`, `POST /message/:id/room`, `RoomDialogTemplate`, `assets/dashboard-room.js`, and the `.room-btn` control on the last Message's control row beside `Rewrite` (staying visible while the Rewrite panel hides the visual sidebar).
- **Specs & tests:** Added `docs/specs/room.md` (49.1–49.6), `docs/specs/browser_room.md` (50.1–50.2), Scenario 47.21 of `docs/specs/rewrite.md` (opening Rewrite `Use this` feeding Continue and Impersonate), and updated `docs/specs/screen.md`, `dashboard.md`, and `game_flow.md`.
