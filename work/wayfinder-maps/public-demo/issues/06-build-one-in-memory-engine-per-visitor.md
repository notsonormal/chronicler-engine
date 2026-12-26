# Build: one in-memory engine per visitor

Type: build
Status: open
Blocked by: 02, 05

## Question

Can one server give each browser its own Games, Worlds and Settings, and write none of it to disk?

## Context

- This is the server half of browser storage mode. [The browser half](07-build-keep-the-saves-in-the-browser.md) keeps the saves. Without it, a visitor loses everything when he leaves, so the mode stays unannounced until both are in.
- [Facts](../assets/facts.md): `wiring.Wire` builds an engine over any store, and the in-memory store exists as test code.

## Plan

1. Move the in-memory store out of `internal/testkit` into a storage adapter. Its fixtures and assertions stay in the testkit. The contract suite still runs on both stores.
2. A layer above the engine finds the visitor by a random cookie (`HttpOnly`, `SameSite`, `Secure` behind HTTPS) and gives the request to his engine. A new visitor gets a new engine with the shipped data. The engine's own code does not learn about visitors.
3. Build the shared parts once: templates, assets, the model client, the shipped data and the text checker.
4. Remove an engine about 10 minutes after its last request, and stop its Jobs and Autoplay first. An open tab polls, so it keeps its engine.
5. Cap the number of visitors and the memory of one visitor. Uploaded images count. A full server says so in plain words and does not fall over.
6. The mode is chosen when the server starts, not in the Settings tab, because it decides which store opens. It forces the prompt setting on.

## Failure modes

- **One visitor sees another's data** through shared state, a cache, an image address or a debug route.
- **Something reaches the disk or the log**: temporary upload files of Go's form reader, a panic text, the mock script or a debug log.

## Done when

1. A test plays two visitors at once and finds no byte of one in the answers to the other.
2. **Outside check:** a whole session, with uploads, an import, a failed call and a shutdown, runs under a file trace such as `strace`. The server opens no file for writing.
3. Measured: memory for 1, 10 and 20 visitors, and the time to start one. 10 visitors fit in 256 MB with the text check off.
4. The normal mode with a database behaves as before.
