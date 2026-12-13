# Chronicler Engine

An interactive fiction / text-adventure engine in Rust. An LLM-driven narrative pipeline resolves player actions, persists game state across sessions, and serves an HTMX dashboard over HTTP.

## Prerequisites

- **Rust 1.88.0** — pinned in `rust-toolchain.toml` (edition 2024, requires 1.85+).
- **Python 3.12** — for the build/validate gate (`build.py`, `scripts/`).
- **An LLM provider** — to generate narration at runtime. Not needed to build or run the test suite. Live-LLM tests are `#[ignore]`d by default.

## API keys

`data/settings.json` seeds the Settings on the first boot. After that, the Connections live in the database. The seeded Narrator and Quantifier both use the Connection `opencode-go-deepseek-v4.1-flash` (OpenCode Go). The file also seeds example OpenRouter and Ollama Connections.

A Connection reads its API key from the Settings tab. When that field is empty, it reads the environment variable of its provider:

| Provider | Environment variable |
| --- | --- |
| OpenCode Go | `OPENCODE_GO_API_KEY` |
| OpenRouter | `OPENROUTER_API_KEY` |
| Ollama | None. It needs no key. |

The environment variable goes only to the default address of the provider. A Connection with another Base URL needs its key in Settings. When a role has a Connection with no key, the Settings tab shows a warning. An Action then fails with a line that points to Settings.

## Quick start

```bash
python build.py                  # full gate: fmt + clippy + guardrails + tests
python build.py run -- --port 3000   # run the server (defaults: redmist_estate world, julian persona)
```

Then open `http://localhost:3000`. Use `--list-worlds` to see shipped worlds.

## Where to read next

| For | Read |
| --- | --- |
| Working in this repo — build and test commands, policies | [`AGENTS.md`](AGENTS.md) |
| Domain language (Game, World, Persona, Job, …) | [`CONTEXT.md`](CONTEXT.md) |
| Architecture & design docs | [`docs/diataxis/explanation/`](docs/diataxis/explanation/) |
| Reference docs (one per subject) | [`docs/diataxis/reference/`](docs/diataxis/reference/) |
| Rules for writing docs | [`docs/AGENTS.md`](docs/AGENTS.md) |
| Where a test goes, and the test seams | [`tests/AGENTS.md`](tests/AGENTS.md) |
