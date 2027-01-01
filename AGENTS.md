# Chronicler Engine

An interactive fiction engine in Go: an HTTP server with an HTMX dashboard, LLM-driven narration, and game data from JSON files.

## Where to read

- `VISION.md`: read before you judge whether a change fits the product.
- `ARCHITECTURE.md`: the principles that show when the code drifts (single writer, single source of truth, deep modules, hexagonal architecture). Read it before you plan, write or review a code change. An agent never edits it on its own: a principle changes only when the owner says so.
- `CONTEXT.md`: domain glossary. Code, tests, docs and player-visible text use its words; an entry marked `_Code and docs only_` stays out of player-visible text.
- `CODING_STANDARDS.md`: judgement rules to read before writing or reviewing code, tests, or docs. `scripts/gate.py` enforces mechanical rules.
- `DOCUMENTATION_STANDARDS.md`: read before adding, editing, or reviewing any file in `docs/`.
- `docs/specs/`: the behaviour that a client sees. When you change that behaviour, change its scenario and the tagged test in the same commit.
- `docs/diagrams/README.md`: read when inspecting or regenerating TLA+ model diagrams (`python3 scripts/gen_diagrams.py`).

## Commands

- `scripts/gate.py` checks a change while you work: format, lint and the Go tests without the race detector. For a change that the browser shows, also run the test files that cover it: `python3 tests/browser/run.py <file>`.
- `scripts/gate.py --merge` is the full gate. It adds the race detector, the random-case suites, trace validation and every browser test. GitHub Actions runs the merge gate on every pull request to `main`; the `merge gate` check skips slow steps that no changed file affects. `main` takes changes only through a pull request whose `merge gate` check passed, and the pre-push hook refuses a direct push to `main`.
- `scripts/gate.py --release` runs the merge gate with fresh runs and all browser tests on Chromium: run it before a release.
- Of the gates, only `--release` builds for Windows. After a change of a file that only Windows compiles (`*_windows.go`, or a build tag that names it), run `GOOS=windows CGO_ENABLED=0 go build ./...`.
- `scripts/changed.py [go test flags]` tests packages changed against `HEAD` and their dependents without taking a slot. For one package, run `go test ./internal/<package>/...` and `golangci-lint run ./internal/<package>/...`.
- `scripts/tla_verify.py` runs the fast TLA+ model checks and TLC trace tests (`--full` runs every exhaustive config). Run it only when editing `models/` or modelled Go rules, following the `verify-models` skill. For Go-only edits, the merge gate already runs trace validation.
- Run browser tests only with `python3 tests/browser/run.py [playwright args]`, which acquires `scripts/browser_slot.py` (shared across checkouts on the same host).

## Comments and docs

Keep tickets, plans, work records, and external paths out of comments, docs, test names, and commit messages. `scripts/gate.py` runs `scripts/public_check.py` on tracked files.
