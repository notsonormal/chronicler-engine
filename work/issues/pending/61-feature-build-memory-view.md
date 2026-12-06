# Build the memory view

Type: feature (AFK)
Source: the owner, 2026-12-06 (chat): moved from the closed map [Long-term memory and state](../../wayfinder-maps/long-term-memory-and-state/map.md), where it was ticket 22. Its decision tickets, [Decide the memory view of the dashboard](../../wayfinder-maps/long-term-memory-and-state/issues/19-memory-view.md) and [Write the story memory after the response, while the player reads](../../wayfinder-maps/long-term-memory-and-state/issues/21-write-the-story-memory-after-the-response.md), are resolved. The owner's hold under Comments still applies, so the issue is in `pending/`.

## Question

Build the Memory tab of [Decide the memory view of the dashboard](../../wayfinder-maps/long-term-memory-and-state/issues/19-memory-view.md), test first. A person reads the memory entries of the active Game, edits an entry as a new version, keeps an entry that left the prompt, and reads the Messages that an entry covers.

Done when the full `python build.py` passes and the browser checks of the new scenarios pass.

## Decisions

From the Answer of [Decide the memory view of the dashboard](../../wayfinder-maps/long-term-memory-and-state/issues/19-memory-view.md). The coordinator chose the points marked (coordinator, 2026-12-05).

- **The view.** Everything in the Answer of that decision: the tab, the "what leaves" line, the versions, "Read its Messages", and the crew defaults. The page follows `docs/diataxis/explanation/dashboard_design.md` and `docs/diataxis/reference/frontend/dashboard.md`: the list sends short rows, and the full entry and the edit form open in the edit dialog. The prototype markup is a sketch, not code to copy.
- **The writer's entry never changes.** An edit and a keep are stored beside the entry, never written over it, and they go with the entry's Swipe. A delete of that Swipe removes them. This needs a migration ("Standing rules" in the Notes of [Long-term memory and state](../../wayfinder-maps/long-term-memory-and-state/map.md)). The build's plan chooses the tables.
- **The prompt.** The prompt shows the newest version of each entry, and a kept entry counts in the list's space in story order. The next writer call reads the version that the prompt shows. A `PromptAssembler` seam case shows that an edit and a keep reach the narrator prompt, and that a Game with neither gets the same prompt as before.
- **After the write ahead (coordinator).** [Write the story memory after the response, while the player reads](../../wayfinder-maps/long-term-memory-and-state/issues/21-write-the-story-memory-after-the-response.md) changes which entries a prompt shows (the hold-back of the entries written ahead) and how entries are numbered. This build changes the same rules, so it starts after the write ahead is merged and builds on its code.
- **The busy rule.** A keep and an edit are writes of a Game, refused while the Game is busy. If the plan touches `gate.rs` or `job.rs`, run `/verify-gate`.
- **No trial (coordinator).** Autoplay makes no edit and no keep, so a trial reads the same prompt as before. The seam case above checks that instead.
- **Docs.** The build changes the docs its change makes wrong: `dashboard.md`, the specs of the story memory, `http_routes.md` (generated) and `CONTEXT.md` for the names of an entry version and a keep.

## Comments

**Held (owner, 2026-12-05).** The owner is holding this ticket for later. It stays open; do not work on it until the owner lifts the hold.
