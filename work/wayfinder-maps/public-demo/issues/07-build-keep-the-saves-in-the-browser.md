# Build: keep the saves in the browser

Type: build
Status: open
Blocked by: 04, 06

## Question

Can a visitor close the tab, come back later, and go on with his Game, when the server kept nothing?

## Context

- This is the browser half of browser storage mode. The store is IndexedDB. Local storage stops at about 5 MB, and one portrait can be 10 MB.
- The Game and World data in a save use the code of [the World file](03-build-export-and-import-a-world.md) and [the Game file](04-build-export-and-import-a-game.md). A save keeps the IDs, because it brings the visitor's own data back. It also holds Settings, Connections, presets, Personas and what the visitor deleted.

## Plan

1. Write the short design first: what one save holds, when the page fetches it, and how the server knows that it is newest. Write it as scenarios.
2. The page saves after each change, and only what changed: one Game at a time, and each image once.
3. When a visitor comes back and his engine is gone, the page gives the save to a new engine before the dashboard shows a Game. A server restart in the middle of a visit takes the same way.
4. Several tabs of one browser share one save. An older tab never overwrites a newer save.
5. API keys stay out of the save. The page keeps them for the tab only, until [the password](08-build-protect-the-browser-copy-with-a-password.md) exists.
6. "Forget everything" in the Settings tab deletes the browser copy and the engine on the server, after a question.
7. Say on the screen when the browser refuses to save (full, private window, blocked). Ask the browser to keep the data (`navigator.storage.persist`). Point to the Game file as the backup.

## Failure modes

- A save that a newer version of the server must read. It carries a version and is converted, as the database is.
- A save that the visitor changed by hand. The server checks it like an import.
- The restart comes during a turn. At most that turn is lost, and the screen says so.

## Done when

1. Browser tests: play, stop the server, start it, reload, and the Game goes on. The next prompt is the same, byte for byte, as without the restart.
2. Browser tests: two tabs with two Games, then a restart, and both are there.
3. After "Forget everything", IndexedDB, session storage and the server hold nothing of the visitor.
4. No API key is in IndexedDB. A test searches it.
5. **Outside check:** the owner plays, closes the browser, and goes on the next day.
