# The Go gate trims its build cache before the disk is full

Type: build (AFK)
Status: open
Blocked by: —

## Question

Should the Go gate delete old entries of the Go build cache when the disk gets low, as the Rust gate already does for its own build folders?

## Context

Source: `/retro` 2026-12-25 of [the Rust catch-up](../../go-port/issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md), coordinator session `01a299f5-da2b-77a4-aa3b-9ea1088fc873`.

- **known** On 2026-12-24 the disk had 11 GB free of 227 GB, and `~/.cache/go-build` held 48 GB. The owner had to ask for a cleanup. Deleting the entries older than 24 hours freed 35 GB.
- **known** One day later the cache held 31 GB again, and 28 GB were free.
- **known** Go itself deletes only entries that were not used for about five days.
- **known** A copy of the tree is not the cause: `go test ./...` in a fresh copy added 0.1 GB. What adds the rest is not known. The gate builds with `-race`, and each worktree builds from its own path.
- **known** In the Rust repo, `scripts/remove_worktrees.py` deletes old build folders by age, and the gate runs it.

## Done when

1. Measure first: which step of the gate adds how much to the cache, in a new worktree. If one flag removes most of the growth (for example `-trimpath`, so that worktrees share entries), use that flag and stop here.
2. If not, the gate deletes entries that were not used for 24 hours, only when less than 40 GB of the disk are free, and prints how much it freed. It does not delete while another `go` or `golangci-lint` process runs.
3. A run with a fake cache folder and a fake free-space value proves both branches.
4. `./scripts/public_check.sh` and the full gate pass.
