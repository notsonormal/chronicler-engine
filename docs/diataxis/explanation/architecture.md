---
diataxis: explanation
title: Architecture Overview
---

## The dependency rule

The engine is organised around one rule: **domain code imports no adapter, and application code imports no LLM or text-check adapter**. The rule buys two things and costs one.

It buys testability. Domain logic runs without an HTTP server, without SQLite, without an LLM endpoint. The LLM seam is a trait that the application owns and the adapters implement. Tests substitute fakes at that trait. Storage is the concrete `Storage`, and tests run it on SQLite `:memory:`.

It buys substitutability. A backend for another wire format is a new impl and one wiring arm in `bootstrap/`. No application-layer code is edited. The LLM impls exist because the seam makes them cheap. Without the seam, every consumer would carry its own dispatch, and the impls would fan out through the codebase.

It costs a fixed amount of indirection. The application layer reaches the LLM and the text check through port traits. The cost is one trait declaration per seam and one impl per backend. Storage has one impl, so it has no trait. The text check has one impl too, but the application decides whether to check a typed Action, and the trait keeps `harper_core` out of the application. The rule says you only pay for indirection where the substitution or the dependency rule is the point.

## The single-process deployment contract

The engine deploys as one process against one SQLite file. The busy-state registry is process-local. Two engines pointed at the same database would not see each other's busy Games. Each could start a Job on the same Game.

The single-process commitment is the deployment contract. So the architecture is free to use process-local concurrency primitives (the registry lock, RAII drops of a Job's writer) without paying for cross-process coordination.

The holder of a busy Game lives only in the registry, never in a saved record. So a restart cannot leave a Game busy with no Job to finish it. Every transaction that landed before the restart stays.

## Concurrency

The application code is synchronous and does no async I/O. A handler calls it directly, and a Job or an Autoplay run runs it on the Tokio blocking pool. So the storage and service types need no async trait, no type parameter threaded through the application, and no runtime in a unit test.

The blocking pool separates the Axum event loop from the LLM call, which can take seconds. One slow LLM call does not back up unrelated handlers. The synchronous service code runs unchanged inside the pool.

The engine starts no thread of its own. Jobs and Autoplay runs are Tokio tasks on the blocking pool, so the runtime owns every task. Each task has a handle, and a test can wait for it before it checks the records.

A stopped Job runs on until its next step or its next save. Both check its job id against the Game's holder (active entry or tail), and `LlmCallRecorder` drops late LLM message rows for cut Jobs. A late LLM answer therefore cannot change a record. The Job code stays synchronous and needs no cancellation points.

Every `Mutex` site in production code recovers from a poisoned lock with `.into_inner()`. Poisoning is the standard library's signal that a previous holder panicked. That panic is a bug, but the next holder still gets the guarded value as the previous holder left it. So one panicking request cannot take the lock down for the life of the process.

Components read settings at the point of use and pass the value down the call. Nothing holds a long-lived settings handle. The shape serves a read-mostly workload: each read is a short storage call, and writes are rare dashboard requests.

## Document References

- [`../reference/architecture_system.md`](../reference/architecture_system.md) — the layers, the dependency invariant, what each part owns, and the deployment contract.
- [`../reference/game_flow.md`](../reference/game_flow.md) — [§The Gate](../reference/game_flow.md#the-gate): the busy-state registry, the job entry and the id check that cancellation relies on.
