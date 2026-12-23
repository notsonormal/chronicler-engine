# Task: fold browser tests that share setup into fewer tests

Type: task
Status: claimed
Blocked by: 01, 03

## Question

How much browser time does it save to fold tests that start the same way into one test with steps, so that one engine and one page serve several checks, with each check kept?

## Context

- Read the map's [Notes](../map.md#notes) first. The fixed cost per test was about 460 ms mean, about 50 s of wall time [K, [browser speed research](../../go-port/assets/browser-speed-research.md), at Go `dfdd654`]. Fewer tests remove that cost at its cause instead of hiding it (second opinion, pre-mortem, 2026-12-21).
- [Ticket 03](03-task-classify-the-browser-tests.md) groups the tests that share setup. Fold within one spec file first. Use Playwright's `test.step` so a failure still names the check, and keep each scenario tag (`internal/guardrails/speccov.go` reads the tags).
- Ticket 03's Comments: about 55–70 % of its 126 "safe to fold" tests really fold. A Mock script is fixed per engine process and read in order, so tests with different scripts cannot share an engine (unless [ticket 08](08-task-replace-mock-delays-with-hold-gates.md)'s control listener can also load a script). Tests with route fakes or open dialogs share the engine but need a new page. A serial block gives up parallelism across the 2 workers: measure that too.
- **Try copies as well as sharing** (owner, 2026-12-21). Folding makes tests run one after another on one engine, and a later check can then depend on what an earlier one left behind. The other way: build the shared start once, copy the SQLite file at that point, and let each test go on from its own copy with its own engine. That keeps the tests apart and keeps both workers busy, but it pays the engine start each time. Copy the database safely (for example `VACUUM INTO`), because a plain file copy of an open database can be torn. A copy cannot hold a running Job or an open dialog. Measure both ways on the same group of tests. [Ticket 23](23-task-start-browser-tests-from-prepared-state.md) uses the same copying for states that are made before the suite starts.
- This ticket owns the 7 `merge` rows of ticket 03's table.
- The trade: a failure in an early step hides the later checks of the same test, and a check may depend on state an earlier step left. Label it a **coverage trade** if any check now runs on a state that differs from its old fresh start; say which.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the test count before and after.
