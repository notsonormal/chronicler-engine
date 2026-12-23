# Task: share one engine per worker, reset between tests

Type: task
Status: resolved
Blocked by: 08, 09

## Question

How much more does the browser step save if each worker keeps one engine and resets it between tests, after the engine pool of ticket 09? What isolation does that lose?

## Context

- Read the map's [Notes](../map.md#notes) first. This is a **coverage trade** that the owner asked to try (2026-12-21). The go-port second opinion advised against it; measure it, and let the owner judge.
- The fixed cost per test was about 460 ms mean at Go `dfdd654` [K, [browser speed research](../../../wayfinder-maps/go-port/assets/browser-speed-research.md)]. [Ticket 09](09-task-start-the-next-engine-early.md) hides the engine start in the background; this ticket measures what is left.
- A reset needs a test-only control. Reuse the loopback control listener of [ticket 08](08-task-replace-mock-delays-with-hold-gates.md) and do not add a route to the main HTTP server. A reset must at least give a fresh SQLite file and fresh in-memory state (Jobs, caches, the mock script). `internal/adapters/storage/sqlite/sqlite.go` rejects `:memory:` on purpose.
- If ticket 09 leaves under about 5 s of engine cost, stop early and record that the trade is not worth it.
- List each kind of state that the reset does not clear (goroutines, caches, the `harper-ls` process, open connections).

## Done when

The experiment branch is pushed (or the early stop is recorded), and the Answer follows the map's Answer rules, with the list of state that leaks.

## Answer

**Verdict: drop, on paper.** No branch. No code changed. Per-test times: median of the 5 runs of `d1a3fbd` in `~/.local/share/chronicler-evidence/go-gate-speed/engine-start/final-merged/`. 219 tests on 2 workers, about 82 s and 173 CPU-s [K].

**What a reset must still do** [K, phase times measured at `158747b`, see [ticket 09](09-task-start-the-next-engine-early.md)]: open a new SQLite file (1–4 ms), run the migrations (11–12 ms) and make the first Game (7–10 ms), so 19–26 ms of a 41–62 ms start. It must also put the data folder back, because tests write to it. Only the rest can be saved.

**Upper bound.** The step is bound by the CPU, so the bound counts CPU-seconds.

| part | CPU per test |
|---|---|
| engine, spawn to kill (40 starts, `wait4`) | 34.9 ms |
| data copy and removal (Node `cpSync`, 100 copies) | 14.2 ms |

- Free reset, no data copy: 219 × 49 ms = 10.7 CPU-s. At 0.47 s of wall per CPU-s (82 / 173) that is 5.1 s. No reset can reach this.
- The reset redoes the migrations and the first Game (about 45 % of the start, so about 15 ms CPU): 219 × 34 ms = 7.4 CPU-s → **3.5 s of wall** [I].
- The reset also puts the data folder back: 219 × 20 ms = 4.4 CPU-s → 2.1 s.

**The other count, for the owner to see.** In test-seconds the bound is larger: (engine start and copy 70 ms + teardown 25 ms − reset 19 ms) × 219 / 2 = 8.3 s. I do not use it: the pool of ticket 09 took the whole start out of every test's path, and the wall time did not fall (+5.6 ± 1.2 s raw, −0.0 ± 1.1 s at equal CPU use of others) [K]. So a test's wait for its engine does not set the length of the step [I].

**Overlap.** [Ticket 22](22-task-fold-browser-tests-that-share-setup.md) removes 41–74 of the 219 engines, so 19–34 % of this saving is the same time. It does not overlap ticket 23.

**Label.** A coverage trade, for a saving under the owner's limit of about 5 s.
