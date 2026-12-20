# Task: design and write the storage layer of an interactive fiction engine, in Go

You are a software designer and a Go programmer. After this task text come two parts:

1. a behaviour spec, in plain words;
2. a Go package of interfaces, plain data types, errors, and export wire structs (`internal/application/storespec`). It fixes what your storage implementation offers (`storespec.Design`, `storespec.Store`, `storespec.GameTx`) and its `GameExport` JSON format.

The spec describes the persistent storage of an interactive fiction engine: schema migrations, a file-backed SQLite store with an exclusive OS file lock, an in-memory store with the same behaviour, a read-only overlay of shipped resources with user copies and tombstones, atomic Game transactions, Rewrite chats, Story memory, Card changes, LLM message history with Role health preservation, reference-counted uploaded images, and read-only JSON export. Design that layer from these two parts alone, then write it.

## What you have

- The two parts below, and nothing else. You have no tools, no files and no other context.
- If you take a SQLite or Go storage pattern from another project, name the project and the idea in your Assumptions.
- You cannot ask questions during this task. Write them down in your output (section 9).

## The rules

- Meet every requirement `S1` to `S34` of the spec (and respect section 10, Not in scope).
- Do not change `internal/application/storespec`. Put your root package at `internal/adapters/storage/<name>` (with optional sub-packages under `internal/adapters/storage/<name>/...`). Your code implements `storespec.Store` and `storespec.GameTx`, and exports the exact function `func Design() storespec.Design` in that root package. If the contract stops you from meeting a requirement, say so in your Questions and write the nearest code that compiles.
- Use Go 1.27. The Go module is `github.com/notsonormal/chronicler-engine-go`. The target judge OS is Linux. Use only the Go standard library, `internal/application/storespec`, and `modernc.org/sqlite` v1.64.0 (pure-Go SQLite, no CGO). Do not add any other third-party library, and do not import `golang.org/x/sys/unix` directly.
- Import `modernc.org/sqlite` as `_ "modernc.org/sqlite"` and open SQLite with `sql.Open("sqlite", dsn)`. Keep `modernc.org/sqlite` isolated to your SQLite adapter package under `internal/adapters/storage/`. Per-connection pragmas (`foreign_keys=ON`, `synchronous=NORMAL`, `busy_timeout=5000`) must apply to every connection in the pool (for example via `modernc.org/sqlite`'s `_pragma=` DSN query parameters with URI-safe path encoding, or a custom driver connector). Write transactions must use `BEGIN IMMEDIATE` (for example via `_txlock=immediate` on the writer DSN or pinning a `*sql.Conn`).
- Keep stored row structs strictly private inside your adapter packages and separate from `storespec` types; do not put `db:` or `sql:` tags on `storespec` types.
- Keep each Go package under 2,000 production lines (split cleanly into sub-packages if needed, for example a shared/schema package and adapter packages).
- Both `OpenSQLite` and `OpenMemory` must be safe for concurrent callers under `go test -race`.
- For `OpenSQLite`, acquire an exclusive non-blocking lock on a sibling `<path>.lock` file using `syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)` (not `fcntl` `F_SETLK`, which is per-process and fails same-process contention), before opening SQLite, so a second concurrent open fails immediately with `storespec.ErrDatabaseLocked`. Release it by closing the file descriptor in `Close()` without unlinking `<path>.lock`.
- Take every timestamp from `Options.Clock` (defaulting nil to `time.Now().UTC()`), never directly from `time.Now()`.
- Leave no leaked goroutines, open handles, or held file locks after `Close()`.
- Do not add features that the spec does not ask for. If you think one is necessary, put it in your Questions.
- If two requirements disagree, say so. Do not drop either one without a word.
- Do not ask about a point that the spec already states.

## Output

Write one Markdown document with these sections, in this order.

1. **Summary.** The main ideas of the design, in at most 300 words.
2. **Schema and migrations.** Every table, primary key, foreign key, uniqueness and check constraint, and index; how `Migrations()` applies them with `PRAGMA user_version`; SQLite pragmas, writer/reader handles, and the OS file lock.
3. **Shipped overlay, user copies and tombstones.** How reads resolve user copies over shipped resources, how tombstones hide deleted shipped Worlds, Characters and Personas across restarts and reserve their keys, how World updates preserve Triggers, Lorebook and Objectives, how built-in presets stay read-only, and how boot Settings initialization works.
4. **Transactions, concurrency and commit callbacks.** How `Update` and Store-level mutations guarantee atomicity (`BEGIN IMMEDIATE` on SQLite, serialization in memory), how the read pool interacts with the writer, when `Options.OnCommit` runs, and how the design stays race-free under `go test -race`.
5. **Story invariants, Rewrite chats, memory, images and export.** How contiguous Swipe indexing and active Swipe bounds are enforced, how `UseDraft` copies memory entries and card changes except those covering the target Message, how `PruneLLMMessages` preserves the newest call per Role across all Games, how portrait reference-counted cleanup avoids racing with `PutImage`, and how `ExportGame` builds a consistent JSON snapshot without API keys.
6. **The code.** The Go source of every file, each in its own fenced block that starts with a line `// file: <path>`. Paths start with `internal/adapters/storage/<name>/` (your chosen root package name under `internal/adapters/storage/`, exporting `func Design() storespec.Design`). Include your own tests if you write any; they are not required.
7. **Requirement trace.** A table with one row for each requirement `S1` to `S34`: the section of your design and the function that meets it, and "forced" (the requirement leaves you one choice) or "free" (you chose among two or more options that meet it).
8. **Assumptions.** Each point where the spec is silent or unclear and you made a choice, with your reason.
9. **Questions for the owner.** For each question: why it matters, and the answer that you would take if nobody answers.

Make the design part as long as it must be. A length of 3,000 to 6,000 words before the code is a good target. Write all the code: no "the rest is similar" and no placeholders.

The two parts follow.

---
