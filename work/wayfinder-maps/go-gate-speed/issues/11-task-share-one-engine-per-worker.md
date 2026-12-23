# Task: share one engine per worker, reset between tests

Type: task
Status: claimed
Blocked by: 08, 09

## Question

How much more does the browser step save if each worker keeps one engine and resets it between tests, after the engine pool of ticket 09? What isolation does that lose?

## Context

- Read the map's [Notes](../map.md#notes) first. This is a **coverage trade** that the owner asked to try (2026-12-21). The go-port second opinion advised against it; measure it, and let the owner judge.
- The fixed cost per test was about 460 ms mean at Go `dfdd654` [K, [browser speed research](../../go-port/assets/browser-speed-research.md)]. [Ticket 09](09-task-start-the-next-engine-early.md) hides the engine start in the background; this ticket measures what is left.
- A reset needs a test-only control. Reuse the loopback control listener of [ticket 08](08-task-replace-mock-delays-with-hold-gates.md) and do not add a route to the main HTTP server. A reset must at least give a fresh SQLite file and fresh in-memory state (Jobs, caches, the mock script). `internal/adapters/storage/sqlite/sqlite.go` rejects `:memory:` on purpose.
- If ticket 09 leaves under about 5 s of engine cost, stop early and record that the trade is not worth it.
- List each kind of state that the reset does not clear (goroutines, caches, the `harper-ls` process, open connections).

## Done when

The experiment branch is pushed (or the early stop is recorded), and the Answer follows the map's Answer rules, with the list of state that leaks.
