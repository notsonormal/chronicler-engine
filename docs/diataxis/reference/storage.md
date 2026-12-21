---
diataxis: reference
title: Storage
---

## Overview

`Storage` is the engine's persistence boundary for Games, their stories, settings, and LLM messages. Bootstrap seeding, which writes the first rows, belongs to startup.

## Game Scoping

Every game-scoped read and write names its Game, typed `GameId`. `Storage::newest_game_of_world` finds the most recently updated Game of a World, so it takes no `GameId`. The active Game is in the Game Flow reference.

## Records of a Game

| Record | Holds | Lives in |
|---|---|---|
| Game | The World, the Persona, the Game settings, the names, and the **failure line** | `games` |
| Message | The place in the story, its kind (typed Input, Impersonate Input, Narration or event Narration) and the active Swipe. An event Narration also holds its event record. | `messages` |
| Swipe | The text, the stored inputs of its generation, the maker and the **Swipe state** | `message_swipes` |
| Memory entry | One scene of the Messages that left the history. It belongs to one Swipe. | `memory_entries` |
| Card change | One lasting edit to a Character or Persona card in one Game. Writer changes belong to one Swipe, and only the memory writer writes card changes today. Storage reads the `person` origin, and no code writes it. | `card_changes` |
| Rewrite chat | The requests of the player on one Message, and the Drafts that answer each request. | `rewrite_rows` |
| Dock record | The offered set and at most one Options failure. A Game has one. | `game_docks` |

## Concurrency

A file-backed database opens in WAL journal mode with an explicit busy timeout. An in-memory database keeps `memory` journal mode. The server does not open a file-backed database that SQLite cannot put in WAL mode.

WAL mode keeps the recent writes of a live database in a `-wal` file and a `-shm` shared-memory file beside the `.db` file.

A file copy of the `.db` alone is complete only when the server is stopped. `sqlite3 <db> ".backup <copy>"` makes a consistent copy of a live database.

## Reads of the Story

`Storage::stories()`, `Storage::docks()` and `Storage::rewrite()` return the read handles `StoryReads`, `DockReads` and `RewriteReads`. Each read names its Game. The story window, with the end-of-story facts, comes from one read.

## Transactions

One `Storage::transaction` call runs one **transaction**: a group of record writes that lands whole. A request can run several transactions. A Job opens one transaction for each save it makes. A transaction holds the connection mutex for its whole run, so the closure of a transaction makes no `Storage` call. That call would wait on the mutex.

- **`Tx`** holds the record writes of one transaction, and every record write exists only on `Tx`. A `Tx` serves one Game, so no write reaches another Game.
- **`TxToken`** is the capability that opens a transaction. Its constructor is crate-private, and guardrail Rule 3 (call site) limits its callers to `GameWriter`'s registry and `test_support/`.
- **`StorageCall`** is the typed key of one `Storage` method. A test fails a method by its `StorageCall`, so one `Storage` method can fail alone.
- **`TxWrite`** is the typed key of one record write. A write checks its key before it writes, so a test can fail one write in the middle of a transaction.
- **`Storage::transaction_new_game`** opens a transaction that creates a Game. It writes the Game row first. So the writes that follow it in the same transaction know the new Game.

A transaction lands **whole, or not at all**. A closure that fails and a closure that panics both roll the transaction back.

## Change revision

`Storage` owns the change revision: a server id, made when `Storage` is built, and one engine-wide number, the **revision**. The stamp of a snapshot is `<server>:<revision>`.

- **The revision rises only after a write is committed.** `Storage` raises it after a `StorageCall` that writes returns `Ok`, while the connection mutex is still held. A transaction raises it once, after a commit that wrote. A read, a failed call and a rolled-back transaction leave it as it was.
- **One exhaustive map says which `StorageCall` writes.** It has no wildcard arm, so a new call does not compile until it says whether it writes.
- **The busy-state registry raises the revision through `Storage`.** It raises it when the busy value of any Game changes.

## Settings Persistence

Settings occupy a singleton row in the `settings` table — the engine's only settings read source.

## Read Contract: get_* and require_*

`Storage` exposes two absence policies for entity reads:

- **`get_*`** returns an optional result when absence is a valid runtime state.
- **`require_*`** returns a required result and turns absence into a typed error.

## Errors

A statement that SQLite refuses gives `EngineError::Database`. Its `context` names the storage operation that failed, and its `source` holds the rusqlite error. A rusqlite error becomes `EngineError` only through `db_context`, so every storage site names its context. A Message row with no Swipe row is a load error.

## Schema Versions

`PRAGMA user_version` holds the schema version of a database. The base schema, `schema.sql`, creates a new database at the base version. Each migration step after it adds one version. An upgrade lands whole: the base schema and the steps newer than the database version commit in one transaction.

Open accepts an unversioned database or a database whose version is from the base version through the binary's latest version.

## Tables

The tables form three logical clusters:

1. **Game state** — the records of a Game (the table above), rooted at `games`.
2. **World catalogue** — the static world definitions, Characters and World Personas, rooted at `worlds`.
3. **Engine-wide** — settings, prompt presets and LLM messages. Settings and prompt presets belong to no Game or World.

### World catalogue cluster

- **`worlds`**: world definitions, identified by a unique `key`, with ordered Triggers, Lorebook, ordered Objectives, Story frame, and Writing style. Absent Objectives store an empty list, and an absent Story frame or Writing style stores empty text. Root of the world catalogue: `maps`, `characters`, and World Personas belong to a world.
- **`maps`** — map data per world. See [The map and its Regions](#the-map-and-its-regions).
- **`characters`** — Character definitions per world. Each Character has a unique `key` within its world. Deleting a Character works while Games of that World exist and keeps Triggers and other Characters' relationships in place.
- **`personas`** — the Personas, identified by a unique `key`. A World Persona carries a foreign key to its World that cascades on delete, and a free Persona has none. Deleting a Persona is refused while any Game uses it, naming those Games.
- **`images`** — the uploaded portraits, identified by `hash`, the SHA-256 of the bytes in lower-case hexadecimal. A card's image field names an upload as `/images/<hash>`, and any other value names a seed image. The same bytes make one row, so two cards that upload the same file share it. Each save of a Character or a Persona deletes the rows that no Character of any World and no Persona names, in the same transaction. Each delete of a Character, a Persona or a World does the same. So an upload lives as long as one card names it.
- **`deleted_seeds`** — keys of deleted Worlds, Characters and Personas. A Character entry is scoped by its World key. Deleting a World, Character, or Persona records the key atomically inside the delete transaction.

### The map and its Regions

A map is one overworld that holds Regions, and each Region holds Rooms. A Room belongs to the one Region that lists it. The `maps` table stores the whole map of a World as one record. `data/schemas/map.schema.json` names the fields, and `src/domain/model/map.rs` holds the model.

A Region groups Rooms for two uses:

- A Trigger place condition can name a Region in place of a Room. The Trigger then matches in every Room of that Region, authored or added.
- An added Room takes the Region that the Quantifier names for it, or none when the Quantifier says the place lies outside every Region. When the answer names no Region, or a Region the map lacks, the added Room inherits the Region of the Room that the Persona moved from, as does a Room that the player adds.

The Trigger editor also groups its Room choice by Region name.

The parts of the map reach these calls:

- **Narrator:** the name and description of the current Room.
- **Quantifier:** the id and name of every Room, authored and added. It also gets the name, description and navigation text of the current Room.
- **Objective check:** the name and description of the current Room, like the Narrator.
- **Options:** the name and description of the current Room, like the Narrator.
- **Story memory writer:** no part of the map.

The screen shows the name of the Room, its image (or the default Room image of the World), and its description in the Room picker.

The map stores some parts that no code uses. They are the `exits` and `items` of a Room, and the `id` and `name` of the overworld. The Region of an added Room is stored on the Room itself, and a map file cannot carry it.

### Engine-wide tables

- **`llm_messages`** — the LLM messages. Each row holds the kind of call when known, and any unprompted keyed entries named by a completed Narration or event Narration call. A row can name one Game, through a foreign key that cascades. A delete of a Game deletes its LLM messages. A reset moves the LLM messages of the old Game to the new Game. Storage keeps a fixed number of the newest rows over all Games, always retaining the newest row of each Role.
- **`prompt_presets`** — the prompt presets of every type. `id` is a text key.

## Relationships

### Game state cluster

```mermaid
flowchart TD
    games["games<br/>Game record"]
    messages["messages<br/>the story"]
    swipes["message_swipes<br/>texts and Swipe states"]
    entries["memory_entries<br/>story memory of a cut"]
    changes["card_changes<br/>card edits"]
    docks["game_docks<br/>dock record"]
    chats["rewrite_rows<br/>the Rewrite chat"]

    games -->|"1 → ∞, cascades"| messages
    games -->|"1 → ∞, cascades"| changes
    games -->|"1 → 1, cascades"| docks
    messages -->|"1 → ∞, cascades, UNIQUE(message_id, swipe_index)"| swipes
    swipes -->|"1 → ∞, cascades"| entries
    swipes -->|"1 → ∞, optional, cascades"| changes
    messages -->|"1 → ∞, cascades"| chats
```

### World catalogue cluster

```mermaid
flowchart TD
    worlds["worlds<br/>world definitions"]
    maps["maps<br/>per-world map data"]
    characters["characters<br/>per-world Characters"]
    personas["personas<br/>World Personas and free Personas"]
    images["images<br/>uploaded portraits"]

    worlds -->|"1 → ∞, cascades"| maps
    worlds -->|"1 → ∞, cascades"| characters
    worlds -->|"1 → ∞, optional, cascades"| personas
    characters -.->|"image field, optional, not FK"| images
    personas -.->|"image field, optional, not FK"| images
```

A Character or Persona image field that holds `/images/<hash>` names an `images` row.

### Cross-cluster logical references (no SQL FKs)

Several relationships between clusters are **not** SQL foreign keys. Integrity for these is the application's responsibility:

- **`games.world_key → worlds.key`** (game state → world catalogue) — pins the world a game was created with.
- **`characters.key → card_changes.card_character_id`** (world catalogue → game state) — a card change names the Character's key. Deleting a Character deletes her `card_changes` in the Games of her World.
- **`games.persona_key → personas.key`** (game state → world catalogue) — pins the persona a game was created with. Game reads resolve the Persona's current name through this reference.

## Document References

- [Storage design](../explanation/storage_design.md) — why the storage layer is shaped this way.
- [Startup and Bootstrap](./startup.md) — the bootstrap seeding that writes the first rows.
- [Game Flow](./game_flow.md) — the active Game.
- [Dashboard](./frontend/dashboard.md) — the screen that loads when the revision moves.
