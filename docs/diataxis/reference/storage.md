---
diataxis: reference
title: Storage
---

## Overview

`Storage` is the engine's persistence boundary for Games, their stories, settings, and LLM messages. Bootstrap seeding, which writes the first rows, belongs to startup.

## Game Scoping

Every game-scoped read and write names its Game, typed `GameId`. `Storage::newest_game_of_world` finds a Game, so it takes no `GameId`. The active Game is in the Game Flow reference.

## Records of a Game

| Record | Holds | Lives in |
|---|---|---|
| Game | The World, the Persona, the Game settings, the names, and the **failure line** | `games` |
| Message | The place in the story, its kind (typed Input, Impersonate Input, Narration or event Narration) and the active Swipe. An event Narration also holds its event record. | `messages` |
| Swipe | The text, the stored inputs of its generation, the maker and the **Swipe state** | `message_swipes` |
| Memory entry | One scene of the Messages that left the history. It belongs to the Swipe whose Job wrote it. | `memory_entries` |
| Dock record | The offered set and at most one Options failure. A Game has one. | `game_docks` |

## Reads of the Story

`Storage::stories()` and `Storage::docks()` return the read handles `StoryReads` and `DockReads`. Each read names its Game. The story window, with the end-of-story facts, comes from one read.

## Transactions

One `Storage::transaction` call runs one **transaction**: a group of record writes that lands whole. A request can run several transactions. A Job opens one transaction for each save it makes. A transaction holds the backend mutex for its whole run, so the closure of a transaction makes no `Storage` call. That call would wait on the mutex.

- **`Tx`** holds the record writes of one transaction, and every record write exists only on `Tx`. It exists on SQLite only. A `Tx` serves one Game, so no write reaches another Game.
- **`TxToken`** is the capability that opens a transaction. Its constructor is crate-private, and guardrail Rule 3 (call site) limits its callers to `GameWriter`'s registry and `test_support/`.
- **`StorageCall`** is the typed key of one `Storage` method. The test layer fails a method by its `StorageCall`, so a test can fail one `Storage` method.
- **`TxWrite`** is the typed key of one record write. A write checks its key before it writes, so a test can fail one write in the middle of a transaction.
- **`Storage::transaction_new_game`** opens a transaction that creates a Game. It writes the Game row first. So the writes that follow it in the same transaction know the new Game.

A transaction lands **whole, or not at all**. A closure that fails and a closure that panics both roll the transaction back.

## Change Counters

`Storage` owns the change counters: a server id, made when `Storage` is built, and one number for each kind of data. A per-Game kind has one number for each Game. An engine-wide kind has one number for the engine. Every raise also raises the **revision**, one engine-wide number. So a client can tell that anything changed with one comparison. The stamp of a snapshot is `<server>:<revision>`.

The screen load reads the revision before it renders, so the screen holds at least that revision. A request answers the revision after its commit in `X-Revision`. `GET /changes` answers the snapshot for the active Game, and the dashboard screen loads when the stamp moves.

- **A number rises only after its data is committed.** `Storage` raises the kinds of a `StorageCall` after the call returns `Ok`, while the backend mutex is still held. A transaction raises the kinds of its `TxWrite`s once, after the commit. A read, a failed call and a rolled-back transaction raise nothing.
- **Two exhaustive maps give the kinds.** One maps each `StorageCall` to its kinds, and one maps each `TxWrite` to its kinds. Neither has a wildcard arm, so a new call or write does not compile until it names its kinds.
- **The busy-state registry raises busy state through `Storage`.** It raises it when the busy value of a Game changes. It raises games when the set of Games that an Autoplay run holds changes.
- **A Game that the server deletes or replaces loses its per-Game numbers.**

## Settings Persistence

Settings occupy a singleton row in the `settings` table — the engine's only settings read source.

## Read Contract: get_* and require_*

`Storage` exposes two absence policies for entity reads:

- **`get_*`** returns an optional result when absence is a valid runtime state.
- **`require_*`** returns a required result and turns absence into a typed error.

## Errors

A statement that SQLite refuses gives `EngineError::Database`. Its `context` names the storage operation that failed, and its `source` holds the rusqlite error. A rusqlite error becomes `EngineError` only through `db_context`, so every storage site names its context. A Message row with no Swipe row is a load error.

## Schema Versions

`PRAGMA user_version` holds the schema version of a database. The base schema, `schema.sql`, creates a new database at the base version. Each migration step after it adds one version. Opening a database runs each step that is newer than its version, in one transaction.

A database below the base version cannot open. The engine stops with an error that names both versions.

## Tables

The tables form three logical clusters:

1. **Game state** — the records of a Game (the table above), rooted at `games`.
2. **World catalogue** — the static world definitions and Characters, rooted at `worlds`.
3. **Engine-wide** — settings, prompt presets and LLM messages. Settings and prompt presets belong to no Game or World.

### World catalogue cluster

- **`worlds`** — world definitions, identified by a unique `key`. Root of the world catalogue: `maps` and `characters` belong to a world.
- **`maps`** — map data per world.
- **`characters`** — Character definitions per world. Each Character has a unique `key` within its world.
- **`personas`** — the Personas, identified by a unique `key`.

### Engine-wide tables

- **`llm_messages`** — the LLM messages. A row can name one Game, through a foreign key that cascades. A delete of a Game deletes its LLM messages. A reset moves the LLM messages of the old Game to the new Game. Storage keeps a fixed number of the newest rows over all Games.
- **`prompt_presets`** — the prompt presets of every type. `id` is a text key.

## Relationships

### Game state cluster

```mermaid
flowchart TD
    games["games<br/>Game record"]
    messages["messages<br/>the story"]
    swipes["message_swipes<br/>texts and Swipe states"]
    entries["memory_entries<br/>story memory of a cut"]
    docks["game_docks<br/>dock record"]

    games -->|"1 → ∞, cascades"| messages
    games -->|"1 → 1, cascades"| docks
    messages -->|"1 → ∞, cascades, UNIQUE(message_id, swipe_index)"| swipes
    swipes -->|"1 → ∞, cascades"| entries
```

### World catalogue cluster

```mermaid
flowchart TD
    worlds["worlds<br/>world definitions"]
    maps["maps<br/>per-world map data"]
    characters["characters<br/>per-world Characters"]
    personas["personas<br/>Personas"]

    worlds -->|"1 → ∞, cascades"| maps
    worlds -->|"1 → ∞, cascades"| characters
```

### Cross-cluster logical references (no SQL FKs)

Several relationships between clusters are **not** SQL foreign keys. Integrity for these is the application's responsibility:

- **`games.world_key → worlds.key`** (game state → world catalogue) — pins the world a game was created with.
- **`games.persona_key → personas.key`** (game state → world catalogue) — pins the persona a game was created with.

## Document References

- [Storage design](../explanation/storage_design.md) — why the storage layer is shaped this way.
- [Startup and Bootstrap](./startup.md) — the bootstrap seeding that writes the first rows.
- [Game Flow](./game_flow.md) — the active Game.
- [Dashboard](./frontend/dashboard.md) — the screen that loads when the revision moves.
