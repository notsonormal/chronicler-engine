# Chronicler Engine

An interactive fiction engine in Go: an HTTP server with an HTMX dashboard, LLM-driven narration, and game data from JSON files.

## Where to read

- `VISION.md`: read before you judge whether a change fits the product.
- `ARCHITECTURE.md`: the principles that show when the code drifts (single writer, single source of truth, deep modules, hexagonal architecture). Read it before you plan, write or review a code change. An agent never edits it on its own: a principle changes only when the owner says so.
- `CONTEXT.md`: domain glossary. Use its words in code, tests, and docs.
- `CODING_STANDARDS.md`: judgement rules to read before writing or reviewing code, tests, or docs. `scripts/gate.py` enforces mechanical rules.
- `docs/specs/`: the behaviour that a client sees. When you change that behaviour, change its scenario and the tagged test in the same commit.
- `docs/diagrams/README.md`: read when inspecting or regenerating TLA+ model diagrams (`python3 scripts/gen_diagrams.py`).
- `docs/logging.md`: read when adding structured logs or diagnosing runtime failures (`-log-level`).

## Commands

- `scripts/gate.py [--no-browser]` runs the full gate inside `scripts/gate_slot.py` so only one full gate runs at a time. `scripts/gate.py --release` runs every step again with all browser tests on Chromium: run it before a release.
- The normal gate does not build for Windows. After a change of a file that only Windows compiles (`*_windows.go`, or a build tag that names it), run `GOOS=windows CGO_ENABLED=0 go build ./...`.
- `scripts/changed.py [go test flags]` tests packages changed against `HEAD` and their dependents without taking a slot. For one package, run `go test ./internal/<package>/...` and `golangci-lint run ./internal/<package>/...`.
- `scripts/tla_verify.py` runs the fast TLA+ model checks and TLC trace tests (`--full` runs all 11 exhaustive configs). Run it only when editing `models/` or modelled Go rules, following the `verify-models` skill. For Go-only edits, `scripts/gate.py` already runs trace validation.
- Run browser tests only with `python3 tests/browser/run.py [playwright args]`, which acquires `scripts/browser_slot.py` (shared across checkouts on the same host).

## Comments and docs

Keep tickets, plans, work records, and external paths out of comments, docs, test names, and commit messages. `scripts/gate.py` runs `scripts/public_check.py` on tracked files (`--history` also scans commit messages).
