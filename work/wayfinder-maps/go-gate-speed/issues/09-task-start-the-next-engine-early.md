# Task: start the next engine before the test needs it

Type: task
Status: claimed
Blocked by: 01

## Question

Can each worker start the next test's engine while the current test runs, so that `launch()` gets an engine that is already serving? And where do the 135 ms from spawn to "serving" go, when `bootstrap.Build` takes only about 19 ms?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Engine start, from spawn to the `msg=serving` log line, took 135 ms median per test, 29.6 s of test time in total, at Go `dfdd654` [K, [browser speed research](../../go-port/assets/browser-speed-research.md)]. After go-port ticket 35, `bootstrap.Build` takes about 19 ms [K]. The rest of the 135 ms is not explained yet.
- Step 1: profile the start (process start, Go runtime start, SQLite open, listen, log line, and the parse in `tests/browser/support/engine.ts`) and cut what you can without changing the engine's behaviour.
- Step 2: a worker-scoped pool in `tests/browser/support/` keeps one engine ready for the default launch options. A test with other options starts its own. Each test still gets a fresh engine, data folder and SQLite file.
- Label: same coverage.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the start-time profile.
