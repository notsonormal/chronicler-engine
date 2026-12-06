---
diataxis: reference
title: Architecture System
---

## Overview

The engine is organised as a hexagon.

## Dependency Invariant

- `domain/` imports no adapter.
- `application/` imports the port traits `LlmProvider` and `TextChecker`, and the concrete `Storage` in the files of `APPLICATION_STORAGE_IMPORTERS`.
- Adapters implement the port traits. `application/ports/` owns them.
- Only `bootstrap/` wires the adapter impls into the application.

`[[deny-scope-dep]]` rows in `arch-lint.toml` stop `domain/model` and `application` from importing the LLM and text-check adapters. They skip `_tests.rs` files.

## Storage Direct Access

`Storage` is a concrete struct with no port trait. Only the files of `APPLICATION_STORAGE_IMPORTERS` in `tests/infrastructure/guardrails/core_boundaries.rs` import it, each with its reason. The guardrail `check_application_storage_importers` fails any other application file.

The record writes of a Game's story exist only on `Tx`, and only `GameWriter` opens a transaction of them (see *Who Owns What*).

## Settings

The settings row is the read source for the whole engine. Every consumer resolves settings from storage at the point of use. So a connection or preset change takes effect on the next request without a restart. A connection reference that names no stored connection fails the operation that needs it instead of falling back to another backend. An empty Impersonate or Options slot names no Connection and uses the Narration Connection.

## Who Owns What

Each part owns one thing and writes only what its row names.

| Part | Owns | May write |
|---|---|---|
| `GameWriter` (`generation/gate.rs`) | The busy-state registry (one holder for each busy Game, and the busy-state number that it raises through `Storage`), the guard, and the transactions of record writes | Every record of a Game's story, and the Display name and the Game settings columns of the Game record. A write goes through a transaction: accept, stop, edit, delete, swipe switch, Game settings save, create, reset, delete of a Game |
| `JobWriter` (`generation/gate.rs`) | One Job's right to write | For its own Job only. This holds while the job entry of its Game's holder holds its id. The writes are: the Input save, the text save, the state update, the failure line, the Options save and the step name |
| `Job` (`pipeline/job.rs`) | The plan of one request, its generations and their steps | Nothing directly. It writes through its `JobWriter` and passes ids between steps. |
| `Narrator` (`narration/narrator.rs`) | The assembly and the model call of one Narration | Nothing. It returns text. |
| `AgentRunner` and the Agents | The hooks and the value each hook returns | Nothing. An Agent returns values. |
| `AutoplayRun` (`autoplay/driver.rs`) | One Autoplay run: its budget, its cycles and its cycle rule | Its holder and its progress only, through `GameWriter`. Its Jobs write through their own `JobWriter`. |
| `GameCatalogue` | The lifecycle of Games, and `ActiveGame` | `ActiveGame`, and the Rename of the Display name, which it writes directly. The Save of the Game settings writes the Display name through `GameWriter` together with the Game settings. The other Game settings writes, create, reset and delete go through `GameWriter`. |
| `GameViewQuery` | The read-side views, the status rule, and the read of the change counters for `GET /changes` | Nothing |
| `PromptPresetService` | The preset a Game uses for the Narrator and for each hook, and the rules of a preset save, edit and delete. | Preset rows, through `Storage` |
| `Storage` | The records on disk, the backend mutex, the change counters, and the read handles `stories()` and `docks()` | Its own tables. It writes a Game's story records only inside a `Tx`. It raises a change counter after a successful call or commit. |
| `LlmCallRecorder` | The LLM message of each LLM call | `llm_messages` rows, through `SaveLlmMessageFn` |
| HTTP handlers | Request parsing and response rendering | Nothing. They call `Job::start`, `AutoplayRun::start`, `GameWriter`, the catalogues and `PromptPresetService`. |

A running Job reads the story and the Game, and the job id check guards each of its writes. Between steps, a Job passes ids and loads each record when its step starts.

## Module Shape

An inherent `impl` of a type lives in the file that defines the type, or in a folder named after the type. For example, `impl Storage` may sit in any file under `storage/`. One file may define more than one type, and then it holds the inherent impl of each. `gate.rs` holds `GameWriter`, `JobWriter` and the types that their signatures need. `Tx` and each read handle (`StoryReads`, `DockReads`) hold their inherent impl in their own file.

`gate.rs` has no child modules, so Rust privacy keeps the registry lock inside it.

## Deployment Contract

- **HTTP port** — binds a single HTTP port (configurable). It serves the dashboard, the fragment and `POST` endpoints, and `GET /changes`, which the page asks every second. TLS termination and reverse proxying are workspace-operator concerns.
- **SQLite database** — one file per instance, placed by the `--db` flag (default `db/chronicler_<port>.db` in the working directory). The engine creates it on first access.
- **File system** — reads JSON seeds from `data/` and serves `assets/`, both in the working directory. It writes the SQLite database file. Prompt presets and settings are database rows.
- **Outbound LLM calls** — HTTPS to an OpenAI-compatible chat-completions host (OpenRouter, OpenCode Go, Ollama). The endpoint URL is configurable.
- **In-process text check** — `harper_core` linked into the engine binary.

## Document References

- [`../explanation/architecture.md`](../explanation/architecture.md) — hexagonal architecture and dependency invariant.
