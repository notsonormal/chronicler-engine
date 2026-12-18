# Map: Rooms and Scene Transitions

Labels: wayfinder:map
Status: open

## Destination

The player can change the current Room of the active Swipe of the last Message (by selecting an existing Room or creating a new added Room with a custom name and description), keep that Room choice across Retries and Rewrites, and initiate intentional next-prompt Scene Transitions / Time Skips without fighting stale `<GameState>` or the System preset's no-time-skip rule. The map closes when its three tickets are resolved.

## Notes

- **Origin.** A play session on 2026-12-14 where the owner rewrote the opening Narration of Redmist Estate into a completely different scene. While Rewrite saved and sent the new text to later Continue and Impersonate calls, `<GameState>` still showed `Current Room: Front Gates` until the text explicitly named another Room (such as `Financial Office`), pulling early Drafts, Continues, and Impersonates back toward the Front Gates.
- **Code facts the design rests on** (as of 2026-12-14):
  - Each Swipe holds its own `SwipeState` (`current_room_id`, `dynamic_rooms`, `characters_present`, `encounters`, `event_record`) (`src/domain/model/state/swipe_state.rs`).
  - `Room::new_dynamic` (`src/domain/model/map.rs`) hardcodes the description `"A place you have never seen before."` and uses whole Unix seconds as the ID, causing collisions within one second ([issue 05](../../issues/closed/05-bug-added-room-id-from-whole-seconds.md)).
  - `Tail::start_at()` (`src/domain/model/tail.rs`) starts a Retry or Rewrite of Message 2+ from the Message before it (preserving Scenario 9.8 of `docs/specs/swipe_new.md`), and starts Message 1 from the nearest `Maker::WorldOpening` Swipe.
  - The Rewrite panel hides the visual sidebar while open (`docs/diataxis/reference/frontend/dashboard.md`), and `.location-header` in the story log only renders when the Room changed from the previous entry (`src/domain/model/story_window.rs`).
  - The System preset (`data/prompt_presets/system/default.json`) tells the narrator not to *"yes, and"* a location change or time skip unless it logically follows the previous sequence, which is right for ordinary Actions but requires a separate next-prompt mechanism for intentional Scene Transitions / Time Skips.

## Decisions so far

- [Build manual Room selection, added Room creation, and Retry/Rewrite preservation](issues/01-build-manual-room-selection-and-creation.md): built on 2026-12-14 in branch `rooms-and-transitions`, closing [issue 05](../../issues/closed/05-bug-added-room-id-from-whole-seconds.md). Manual Room selection/creation sits on the last Message's control row beside `Rewrite`, opens in `#edit-dialog`, preserves player-chosen Rooms across Retries and Rewrites, and adds opening-Rewrite Continue/Impersonate tests (`docs/specs/room.md`, `docs/specs/browser_room.md`, `docs/specs/rewrite.md` 47.21).

All decisions below were agreed with the owner in `/lplan` on 2026-12-14:

**Manual Room selection and creation (Ticket 01)**

- **Idle-only on the last Message:** The player can change the current Room of the active Swipe of the last Message whenever the Game is idle — before or after a Rewrite, after a pencil edit, or after a Quantifier mistake.
- **Select existing or create added Room:** One form in `#edit-dialog` offers a dropdown of the World's map Rooms, the Game's existing added Rooms, and *"Create a new Room…"*. Picking an existing Room shows a read-only preview of its description. Picking *"Create a new Room…"* reveals a required Name field and an optional Description textarea (omitting the description line in `<GameState>` and previewing *"No description."* if left blank). Newly created added Rooms get unique IDs within the Swipe state (closing [issue 05](../../issues/closed/05-bug-added-room-id-from-whole-seconds.md)).
- **UI placement:** A Room button showing the current Room name sits on the last Message's control row beside Swipe controls and `Rewrite`, so it stays visible even when the Rewrite panel hides the visual sidebar. Saving updates the story log Room header and visual sidebar automatically through screen polling, keeping existing Room image fallback rules.
- **In-place edit and Retry/Rewrite preservation:** Changing the Room updates the active Swipe in place and marks the Room as player-chosen on that Swipe state so subsequent Retries and Rewrites of that Message keep the chosen Room in `<GameState>` and on the new Swipe without double-counting Character encounters or breaking Retry's rollback of Quantifier-detected moves (Scenario 9.8 of `docs/specs/swipe_new.md`).
- **Synchronous and Room-only:** Changing the Room is a synchronous idle write under `GameWriter` (like `edit` and `switch_swipe`). It runs no LLM call, fires no Triggers, and adds no Character-present toggles to the dialog.
- **Quantifier unchanged:** Keep the Quantifier prompt as-is; add HTTP integration tests confirming that using a Draft on the opening Narration saves the active Swipe and feeds into subsequent Continue and Impersonate calls.

**Scene Transition / Time Skip (Tickets 02–03)**

- Scene Transition / Time Skip is a separate next-prompt action (applying to the next generation rather than rewriting the current Message) and will be designed in [ticket 02](issues/02-grilling-scene-transition-and-time-skip.md) after manual Room changes land.

## Not yet specified

- **A World that keeps growing.** In a free World, such as one closer to Skyrim, the Quantifier keeps adding Rooms, and later Characters may be added too. A long Game then needs a way to merge or retire added Rooms, because every Room makes the Quantifier's choice harder (owner, 2026-12-18).
- How Scene Transition / Time Skip is invoked in the dashboard, how it overrides the System preset's no-time-skip rule, and how it interacts with the Room picker and Quantifier (covered by [ticket 02](issues/02-grilling-scene-transition-and-time-skip.md)).

## Out of scope

- Changing the Room on earlier Messages (Messages before the last one).
- Manual editing of `Characters present` in the Room dialog.
- Changing the default Quantifier prompt preset.
