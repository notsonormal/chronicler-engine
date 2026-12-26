# The Go gate trims its build cache before the disk is full

Type: build (AFK)
Status: open
Blocked by: —

## Question

Should the Go gate delete old entries of the Go build cache, as the Rust gate already does for its own build folders?

## Context

Source: `/retro` 2026-12-25 of [the Rust catch-up](../../go-port/issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md), coordinator session `01a299f5-da2b-77a4-aa3b-9ea1088fc873`.

- **known** On 2026-12-24 the disk had 11 GB free of 227 GB, and `~/.cache/go-build` held 48 GB. The owner had to ask for a cleanup. Deleting the entries older than 24 hours freed 35 GB.
- **known** One day later the cache held 31 GB again, and 28 GB were free.
- **known** Go itself deletes only entries that were not used for about five days.
- **known** A copy of the tree is not the cause: `go test ./...` in a fresh copy added 0.1 GB.
- **known** In the Rust repo, `scripts/remove_worktrees.py` deletes old build folders by age, and the gate runs it.

**Measured on 2026-12-26** at Go `1d6c58c`, with a cache folder of its own. The disk had filled completely that morning (214 MB free, the cache at 34 GB):

- **known** Everything the gate builds, from an empty cache, takes about 580 MB.
- **known** An edit of one low package (`internal/domain/story`) adds 85 MB for the race tests, 90 MB for the linter, and 93 MB for a plain `go test ./...`. Go keeps the output of each version of the code, and nobody uses the old ones again.
- **known** The same commit in a second folder adds 200 MB. With `-trimpath` it adds nothing, the race test build took 2 s and not 58 s, and all tests pass. The linter still reports a planted unused function.
- **known** Go deletes an entry only when nobody used it for five days. That limit is fixed in its source (`cmd/go/internal/cache/cache.go`).
- **inferred** The growth is therefore normal output of many edits, gates, planted faults and worktrees, and not a leak. The sessions of 2026-12-23 to 25 hold roughly 140 gate calls and 480 `go test` calls, many of them loops over planted faults.
- **known** Go marks an entry as used at most once an hour, so a file time older than 24 hours means that nobody used it for at least 23 hours. After half of the entries were deleted at random, the next build passed.

## Done when

1. The gate deletes the entries of the Go build cache that nobody used for 24 hours, and prints how much it freed. This replaces the size limit that was proposed on 2026-12-26: a full clear also deletes what the next build needs.
2. The scripts of the Go repo build with `-trimpath`, so that worktrees share entries. Plain `go` commands of agents get the same flag, or they store a second variant.
3. A run with a fake cache folder proves that old entries go and new ones stay.
4. `./scripts/public_check.sh` and the full gate pass.
