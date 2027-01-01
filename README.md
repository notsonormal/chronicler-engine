# Chronicler Engine

Chronicler Engine is a local interactive fiction engine.
An LLM writes the story of each Game, and the engine keeps the state of each Game in SQLite by default, or in per-visitor memory backed by the browser's IndexedDB across restarts in `browser` storage mode.

Unlike card-based chat apps, a Game takes place in an authored World with a map of Rooms, Characters, Triggers, a Lorebook, Scenarios, and Objectives.
Many Games can share one World.
After each generation, the Quantifier reads the new text and updates the Characters present and the Persona's Room.
After a Narration, the Objective check runs beside the Quantifier and says which Objectives are done.
Two Narrator Modes are available: Novel mode and Interactive Fiction mode.
Autoplay lets the model play the Persona for a set number of Cycles.
You play and tune in one browser dashboard with eight tabs: Game, Context, Story history, Settings, Prompt Presets, Worlds, Games, and LLM Messages.

## Prerequisites

Run `mise install` to install every pinned tool listed in `mise.toml`, or install the required tools directly:

- **Go 1.27.5** to build and run the server and tests.
- **Node 24** for the Playwright browser tests.
- **Lightpanda 1.0.10** for most of the browser tests, on x86-64 Linux. The browser tests need Linux. On another CPU, set `CHRONICLER_BROWSER=chromium`.
- **Python 3** to run repository scripts, slot coordination, browser tests, and diagram checks.
- **golangci-lint, gitleaks, a JDK and tla2tools** for the gate commands, at the versions in `mise.toml`.
- **`harper-ls` 3.4.0** (optional) for Text Check of typed Inputs.
  The release bundles include it. To run from source, put it on `PATH`.
  Text Check is off by default. With Text Check on and no helper, a typed Action is refused with an error.

Install the packages and the Chromium of the browser tests once:

```sh
cd tests/browser
npm ci
npx playwright install chromium-headless-shell
```

## API Keys and Initial Settings

A new database takes its Settings from `data/settings.json` and its Connections from the `connections.json` files of the data folders.
Later starts keep the stored Settings. While the stored Settings hold no Connection, a start also takes the Connections and slots of the `connections.json` files. An invalid `connections.json` stops every start.
This repository ships no Connections. When no `connections.json` file sets the Narrator or Quantifier slot, the first Connection takes it. The first Connection added in Settings becomes Narrator and Quantifier.

You can store an API key on a Connection in the Settings tab, or provide it through a fallback environment variable:

- `OPENCODE_GO_API_KEY` for OpenCode Go Connections at the default address.
- `NANOGPT_API_KEY` for NanoGPT Connections at the default address.
- `NEURALWATT_API_KEY` for NeuralWatt Connections at the default address.
- `OPENROUTER_API_KEY` for OpenRouter Connections at the default address.
- Ollama Connections need no API key.
- A Custom endpoint Connection uses only the key stored on it, and needs one only when its service does.

At startup, the server loads the first `.env` file found by walking the current working directory and its parents, then the executable directory and its parents.
Variables already set in the process environment keep their values.
`.env` is listed in `.gitignore` and must never be committed.

## Quick Start

Start the server from the repository root:

```sh
go run ./cmd/chronicler
```

The server opens the last Game you had open. When no saved Game can open, it makes a new Game in `death_flag`.
It keeps the database in `db/chronicler.sqlite` and creates the folder.
Open `http://127.0.0.1:3000/` in a desktop browser, or `http://<host name>:3000/` from another computer on your network.

The server has no login: anyone who can reach the port can play, change settings, and use your API keys to make calls.
To accept connections from this computer only, start it with `-addr 127.0.0.1:3000`.

### Server Flags

| Flag | Default | Purpose |
| --- | --- | --- |
| `-config` | empty | Path to a JSON Server config file. Explicitly passed CLI flags override values from the file. |
| `-addr` | `0.0.0.0:3000` | Address and port to listen on. `0.0.0.0` accepts connections from other computers. |
| `-storage-mode` | `sqlite` | Storage backend (`sqlite` or `browser`). |
| `-data` | `data` | Folder containing authored Worlds, Characters, Personas, presets, `settings.json`, `connections.json`, and `images/`. Overrides `data_dirs` from a Server config. |
| `-db` | `db/chronicler.sqlite` | Path to the SQLite database file. Its folder is created when missing. |
| `-world` | empty | World key that limits the boot Game to that World. Empty allows any World. The start stops when a new Game needs a World that does not exist. |
| `-persona` | `leon_blackwood` | Persona key tried first when creating the boot Game. |
| `-log-level` | `info` | Minimum log level (`debug`, `info`, `warn`, `error`). Without the flag, `CHRONICLER_LOG_LEVEL` sets it. |

### Server config

Pass `-config <path>` to start a server from a JSON Server config (see [server.example.json](server.example.json)).
A start without `-config` behaves identically to using the default flags.

Supported fields (all optional; unknown fields stop startup):

- `address`: Listen address (`host:port`).
- `storage_mode`: Storage backend (`"sqlite"` or `"browser"`; defaults to `"sqlite"`).
- `database`: Path to the SQLite database file. Relative paths resolve against the current working directory.
- `data_dirs`: Ordered list of data folders loaded together as shipped data. Images under `images/` in every folder are served at `/data/images/` in order. Relative paths resolve against the current working directory. An extra folder needs no `settings.json` and no `prompt_presets/`: it may hold only Worlds (with Characters, World Personas, and `images/`), a `connections.json`, or both. Duplicate World keys, Persona keys, Preset IDs, or `settings.json` across folders stop startup and name both paths. Connections files from all folders join into one list; duplicate Connection IDs or names, two assignments of one slot, a slot naming no Connection, or bad JSON stop startup and name the path.
- `starting_world`: World key filter for the boot Game, following the same rules as `-world`.
- `starting_persona`: Persona key tried first when creating a boot Game, following the same rules as `-persona`.
- `store_prompts`: Boolean controlling whether prompt and reply bodies may be stored (defaults to `true` when omitted).
- `encryption_key_file`: Path to a file holding one or more base64-encoded 32-byte AES-256-GCM keys, separated by commas or newlines. Relative paths resolve against the current working directory. `CHRONICLER_ENCRYPTION_KEY` overrides this file when both are set.
- `demo`: Optional public demo object (`enabled`, `connection`, `provider_label`, `terms_url`, `privacy_url`). When `enabled` is `true`, the server forces `storage_mode` to `"browser"`, forces `store_prompts` to `false`, and disables Text Check and debug routes. Visitors get the locked `openrouter` Connection (`id`, `name`, `provider`, `model`, optional limits, optional `structured_answers`, and optional standard OpenRouter `base_url`) plus their own OpenRouter or OpenCode Go Connections with their own keys. The demo API key comes from `CHRONICLER_DEMO_API_KEY` (falling back to `OPENROUTER_API_KEY` for the locked Connection only).

API keys and passwords come from environment variables or `.env` only. Any secret-bearing field (such as `api_key`, `encryption_key`, `password`, `token`, or `secret`) stops startup, except `encryption_key_file` and the numeric `demo.connection.max_context_tokens`, `demo.connection.max_history_tokens`, and `demo.connection.max_output_tokens` limits.

### Encryption at rest

By default, stored SQLite Connection API keys and browser storage payloads stay plain.
To encrypt them at rest with AES-256-GCM, set `CHRONICLER_ENCRYPTION_KEY` in the environment or `.env`, or set `encryption_key_file` in the Server config.
Provide one or more 32-byte keys encoded in base64, separated by commas or newlines.
The server encrypts new writes with the first key and decrypts with any key in the list, so you can prepend a new key to rotate keys without losing saved data.
In SQLite mode, stored Connection API keys are encrypted on disk. Offline `chronicler export --db` opens the database without the encryption key and omits all API keys.
In browser storage mode, the server seals state, Game, and image payloads before sending them to the browser for IndexedDB storage.

### Extra Data Folders

Set `CHRONICLER_EXTRA_DATA_DIRS` in the process environment or in `.env` to append extra data folders in order after the defaults, `-config`, and `-data` (and for `chronicler export`).
Separate multiple folders with the OS path-list separator (`:` on Linux/macOS, `;` on Windows).
Blank entries are skipped, and paths that already match an earlier entry are not duplicated.

### Export a Game

Export one Game (with API keys omitted) or list Games from a database opened read-only:

```sh
chronicler export --db <path> (--game <id|active> | --list-games) [--data <dir>] [--out <path>]
```

## Development Commands

| Command | Purpose |
| --- | --- |
| `scripts/changed.py [go test flags]` | Test packages changed against `HEAD` and every package that depends on them. |
| `scripts/gate.py` | Check a change while you work: tool check, public check, format, lint, diagram check, and all Go tests without the race detector. |
| `scripts/gate.py --merge` | Run the full gate: the checks of the everyday gate, with the Go tests under `-race`, plus rapid suites, trace validation, browser test types, and browser tests, inside the gate slot. `internal/guardrails` always runs, while the non-guardrail Go `-race` tests, rapid suites, trace validation, and browser tests are skipped when each step already passed with the same inputs. With `--changed-since <rev>`, it skips lint when no Go file, module, lint configuration or `mise.toml` changed between `<rev>` and `HEAD`, and skips race tests, rapid suites, trace validation and browser tests when none of them reads a changed file. GitHub Actions runs the merge gate with `--changed-since` on every pull request to `main` (`.github/workflows/merge-gate.yml`). `main` takes changes only through a pull request whose `merge gate` check passed, and the pre-push hook refuses a direct push to `main`. The first gate run in a clone installs that hook (`core.hooksPath`). |
| `scripts/gate.py --release` | Run the merge gate before a release: reuse no earlier result, build for Windows, and run every browser test on Chromium. |
| `scripts/tla_verify.py` | Run the fast TLA+ model checks (~2 min), allowed and refused trace checks, and live gated TLC tests (`--full` runs every exhaustive config). |
| `python3 tests/browser/run.py` | Run Playwright browser tests inside the shared browser slot. |
| `go run scripts/clean_images.go <data-folder>...` | Run the image check over every shipped image under `images/` and write the cleaned image back under the same name. |

## Release Bundles

`scripts/release.py` builds self-contained Linux (`linux-amd64`) and Windows (`windows-amd64`) bundles with `chronicler`, `data/`, and the pinned `harper-ls` 3.4.0 binary verified by SHA-256:

```sh
scripts/release.py [--out <dir>] [--cache <dir>] [--target <linux|windows|all>]
```

Run `scripts/gate.py --release` first: `release.py` does not run it.

Bundles are written under `tmp/release` by default.

## Where to Read Next

| Document | Topic |
| --- | --- |
| [ARCHITECTURE.md](ARCHITECTURE.md) | The principles that the structure of the code follows. |
| [CONTEXT.md](CONTEXT.md) | Domain glossary used across code, UI, specs, and docs. |
| [docs/diagrams/README.md](docs/diagrams/README.md) | Mermaid statecharts and scenario sequence diagrams generated from TLC and TLA+ models. |
| [docs/explanation/agent-system.md](docs/explanation/agent-system.md) | Reasons behind the Agents. |
| [docs/explanation/dashboard.md](docs/explanation/dashboard.md) | Reasons behind the dashboard. |
| [docs/explanation/prompt-system.md](docs/explanation/prompt-system.md) | Reasons behind the prompts. |
| [docs/reference/game-flow.md](docs/reference/game-flow.md) | Invariants of Jobs, Swipe state, and Game rules. |
| [docs/reference/dashboard.md](docs/reference/dashboard.md) | Invariants of the dashboard and its wire contract. |
| [docs/reference/agent-system.md](docs/reference/agent-system.md) | Invariants of the Agents. |
| [docs/reference/narration-system.md](docs/reference/narration-system.md) | Invariants of model calls, Roles, and Objectives. |
| [docs/reference/prompt-system.md](docs/reference/prompt-system.md) | Invariants of the prompts, with the blocks of each call. |
| [docs/reference/storage.md](docs/reference/storage.md) | Invariants of the two stores. |
| [AGENTS.md](AGENTS.md) | Repository workflow rules for agents. |
| [DOCUMENTATION_STANDARDS.md](DOCUMENTATION_STANDARDS.md) | Documentation layers, writing rules, and the spec contract. |
| [CODING_STANDARDS.md](CODING_STANDARDS.md) | Coding, comment, review, and test standards. |
