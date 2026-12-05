---
diataxis: explanation
title: Architecture Overview
---

## The dependency rule

The engine is organised around one rule: **domain code imports no adapter, and application code imports no LLM or text-check adapter**. The rule buys two things and costs one.

It buys testability. Domain logic runs without an HTTP server, without SQLite, without an LLM endpoint. The LLM seam and the text-check seam are traits that the application owns and the adapters implement. Tests substitute fakes at those traits. Storage is the concrete `Storage`, and tests run it on SQLite `:memory:`.

It buys substitutability. A backend for another wire format is a new impl and one wiring arm in `bootstrap/`. No application-layer code is edited. The LLM impls exist because the seam makes them cheap. Without the seam, every consumer would carry its own dispatch, and the impls would fan out through the codebase.

It costs a fixed amount of indirection. The application layer reaches the LLM and the text check through port traits. The cost is one trait declaration per seam and one impl per backend. Storage has one impl, so it has no trait. The rule says you only pay for indirection where the substitution is the point.

## The shape

Dependency arrows point **inward**. `domain` imports nothing from `application` or `adapters`. `application` imports the port traits. It also imports the concrete `Storage`, in the files that the guardrail `check_application_storage_importers` lists. `adapters` import `application::ports` to implement the traits. `bootstrap` imports everything and wires it. `arch-lint.toml` stops `domain/model` and `application` from importing the LLM and text-check adapters.

```mermaid
flowchart LR
    subgraph driving["adapters/driving"]
        http["HTTP (Axum)"]
        cli["CLI"]
    end

    subgraph core["application + domain (pure core)"]
        app["application<br/>use cases + orchestration"]
        domain["domain<br/>entities + rules"]
        app --- domain
    end

    subgraph ports["application::ports (traits)"]
        llm["LlmProvider"]
        tc["TextChecker"]
    end

    subgraph driven["adapters/driven"]
        storage["Storage<br/>(Backend enum)"]
        chat["ChatCompletionsBackend<br/>(OpenRouter, OpenCode Go, Ollama)"]
        harper["harper_text_checker"]
    end

    bootstrap["bootstrap<br/>composition root"]

    http --> app
    cli --> app

    app -. uses .-> llm
    app -. uses .-> tc
    app --> storage

    chat -.-> llm
    harper -.-> tc

    bootstrap -. wires .-> driving
    bootstrap -. wires .-> driven
    bootstrap -. wires .-> app
```

Two port traits are accepted (`LlmProvider`, `TextChecker`). LLM message persistence runs through a `SaveLlmMessageFn` closure seam (wired to concrete `Storage` in `bootstrap::wiring`). `Storage` is concrete by design. Only the files of `APPLICATION_STORAGE_IMPORTERS` import it. The `Backend` enum and the `Test` failure layer substitute for a port trait at lower cost.

## The single-process deployment contract

The engine deploys as one process against one SQLite file. The busy-state registry is process-local. Two engines pointed at the same database would not see each other's busy Games. Each could start a Job on the same Game.

The single-process commitment is the deployment contract. Horizontal scaling is not on the table. So the architecture is free to use process-local concurrency primitives (the registry lock, RAII drops of a Job's writer) without paying for cross-process coordination.

Restarting the engine is safe because no saved record holds a busy mark. Every Game is idle after a start. Every transaction that landed before the restart stays.

## Architectural commitments

Two guarantees follow from the shape above and the deployment contract:

- Domain purity — domain code has no `tokio`, no I/O, no HTTP types, so it is tested without a runtime.
- Tokio-only concurrency — `spawn_blocking` for synchronous services, and no `std::thread::spawn` in `src/` outside `src/test_support/`.

## Document References

- [`../reference/architecture_system.md`](../reference/architecture_system.md) — dependency invariant, what each part owns, and the storage direct-access carve-out.
