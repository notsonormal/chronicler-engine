# Use SQLite WAL mode and `synchronous=NORMAL`

Source: the ambition audit of 2026-11-28, track 01 ([report](../assets/ambition-audit-2026-11-28/01-faster/report.md), section B4)

## The change

The database runs with the SQLite defaults: the `delete` journal and `synchronous=FULL`. The only pragma the engine sets is `foreign_keys` (`src/adapters/driven/storage/db.rs:20`). One connection behind a mutex serves every request (`db.rs:13`).

Measured on a copy of the probe database (Python `sqlite3`, same disk):

| Mode | Commit of one small write |
|---|---|
| `delete` + `FULL` (today) | 2.43 ms |
| WAL + `FULL` | 0.86 ms |
| WAL + `NORMAL` | 0.04 ms |

A turn makes 4 to 8 commits, so today they cost about 15 ms of a turn of 3 to 5 s (inferred). The gain matters only when requests wait for each other on the one connection.

## The question for the owner

With WAL and `synchronous=NORMAL`, a power loss can lose the last commits, but the database stays whole. WAL also adds two files next to the database (`-wal` and `-shm`), which matters for a copy or a backup of the database. Is that loss acceptable for saved Games?

## Done when

- A decision.
- If yes: the pragmas are set when the connection opens, a test reads them back, and `ENVIRONMENT.md` says how to copy a database safely.

## Comments

- 2026-11-29 (owner decision: won't do). The gain is about 15 ms of a turn of 3 to 5 s. The engine has one connection behind a mutex, so WAL lets no read run beside a write (known, `src/adapters/driven/storage/db.rs` at `22ffc107`). Every test database is `:memory:`, so the tests would not get faster. `synchronous=NORMAL` can lose the last saves on a power loss, and the `-wal` file makes a plain copy of the database unsafe while the server runs. Look at WAL again if the engine moves to more than one connection.
