---
diataxis: reference
title: Architecture System
---

## Overview

`bootstrap/` is the composition root: it wires the adapters into the application.

```mermaid
flowchart LR
    subgraph driving["adapters/driving"]
        http["HTTP (Axum)"]
    end

    subgraph core["application + domain"]
        app["application<br/>use cases + orchestration"]
        domain["domain<br/>entities + rules"]
        app --- domain
    end

    subgraph ports["application::ports (traits)"]
        llm["LlmProvider"]
    end

    subgraph driven["adapters/driven"]
        storage["Storage<br/>(Backend enum)"]
        chat["ChatCompletionsBackend<br/>(OpenRouter, OpenCode Go, Ollama)"]
        harper["HarperTextChecker"]
    end

    bootstrap["bootstrap<br/>composition root"]

    http --> app
    http --> harper

    app -. uses .-> llm
    app --> storage

    chat -.-> llm

    bootstrap -. wires .-> driving
    bootstrap -. wires .-> driven
    bootstrap -. wires .-> app
```

`main.rs` reads the command-line arguments (`utils/cli.rs`) and hands them to `bootstrap/`.

## Dependency Invariant

- `domain/` imports no adapter.
- `application/` imports the port trait `LlmProvider`. It imports the concrete `Storage` only in the files of `APPLICATION_STORAGE_IMPORTERS`, and a guardrail fails any other application file.
- Adapters implement the port traits. `application/ports/` owns them.
- The HTTP adapter calls the text-check adapter `HarperTextChecker` directly.
- Only `bootstrap/` wires the adapter impls into the application.

`[[deny-scope-dep]]` rows in `arch-lint.toml` stop `domain/model` and `application` from importing the LLM and text-check adapters.

## Settings

The settings row is the read source for the whole engine. Every consumer reads settings from storage at the point of use. So a connection or preset change takes effect on the next request without a restart.

## Who Owns What

Each part owns one thing and writes only what its row names.

| Part | Owns | May write |
|---|---|---|
| `GameWriter` (`generation/gate/game_writer.rs`) | The busy-state registry (one holder for each busy Game, raising the revision through `Storage` when a busy state changes), the guard, and the transactions of record writes | Every record of a Game's story, and the Display name and the Game settings columns of the Game record. Each write goes through a transaction. |
| `JobWriter` (`generation/gate/job_writer.rs`) | One Job's right to write | For its own Job only, while the active entry or tail of its Game's holder holds its id |
| `Job` (`pipeline/job.rs`) | The plan of one request, its generations and their steps | Nothing directly. It writes through its `JobWriter` and passes ids between steps. |
| `Narrator` (`narration/narrator.rs`) | The assembly and the model call of one Narration | Nothing. It returns text. |
| `AgentRunner` and the Agents | The hooks and the value each hook returns | Nothing. An Agent returns values. |
| `AutoplayRun` (`autoplay/driver.rs`) | One Autoplay run: its budget, its cycles and its cycle rule | Its holder and its progress only, through `GameWriter`. Its Jobs write through their own `JobWriter`. |
| `GameCatalogue` | The lifecycle of Games, and `ActiveGame` | `ActiveGame`. Create, the Save of the Game settings (the Display name with the Game settings), reset and delete go through `GameWriter`. |
| `GameViewQuery` | The read-side views and the read of the change revision for `GET /changes` | Nothing |
| `PromptPresetService` | The preset a Game uses for the Narrator and for each hook, and the rules of a preset save, edit and delete. | Preset rows, through `Storage` |
| `Storage` | The records on disk, the backend mutex, the change revision, and the read handles `stories()` and `docks()` | Its own tables. It writes a Game's story records only inside a `Tx`. It raises the revision after a `StorageCall` that writes succeeds, and after a commit that wrote. |
| `LlmCallRecorder` | The LLM message of each LLM call | `llm_messages` rows, through `SaveLlmMessageFn` |
| HTTP handlers | Request parsing and response rendering | Nothing. |

## Module Shape

`generation/gate/` is a folder, and `GameWriter` is its one public door. `gate/mod.rs` only declares the modules and re-exports their public items.

The lock of the busy state is a private field of `BusyRegistry` in `gate/registry.rs`. That file is the only one that makes a `TxToken`. Rust hides a private field from the parent module and from the sibling modules. So no other file of `gate/` takes the lock, except through `BusyRegistry::hold`. The lock cannot sit in `gate/mod.rs`, because a child module sees each private item of its parent.

| File of `gate/` | Holds |
|---|---|
| `registry.rs` | `BusyRegistry`, its lock, and `TxOpener` |
| `holder.rs` | The holder types: the job entry, the tail entries and the Autoplay run |
| `busy.rs` | The busy read model, Send free, `Status`, `BusySnapshot` and `ScreenSnapshot` |
| `game_writer.rs` | `GameWriter` and the writes of a Game |
| `game_writer/` | More `impl GameWriter` blocks: the accept of a Job or a run, the status reads and the story edits |
| `job_writer.rs` | `JobWriter`, which writes for one Job |
| `refusal.rs` | `NotAccepted`, `JobFailure` and the other answers of the gate |

The `game_writer/` folder exists because of the guardrail for inherent impls. It allows an inherent impl only in the file of its type or in a folder named after the type.

## Deployment Contract

- **HTTP port** — binds a single HTTP port (configurable). It serves the dashboard, the fragment and `POST` endpoints, and `GET /changes`, which the page asks every second. TLS termination and reverse proxying are workspace-operator concerns.
- **SQLite database** — one file per instance, placed by the `--db` flag. The engine creates it on first access.
- **File system** — reads JSON seeds from `data/` and each `--seed-dir` folder, and serves `assets/`, `data/` and each `--seed-dir` folder's `images/`. It writes the SQLite database file. Prompt presets and settings are database rows.
- **Outbound LLM calls** — HTTPS to an OpenAI-compatible chat-completions host (OpenRouter, OpenCode Go, Ollama). The endpoint URL is configurable.
- **In-process text check** — `harper_core` linked into the engine binary.

## Document References

- [`../explanation/architecture.md`](../explanation/architecture.md) — why the dependency rule, the single-process contract and the concurrency model.
