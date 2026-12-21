# Build: generate TLC-verified Mermaid diagrams for Go's three TLA+ models

Type: build
Status: open
Blocked by: 21, 22

## Question

Can we generate human-readable, TLC-verified Mermaid state and sequence diagrams from Go's three clean-room TLA+ models (`d1`, `screen`, `game_life`) and catch stale diagrams automatically in the gate?

## Context

- **Repos and baseline [K]:** Go repo at `/workspace/chronicler-engine-go` (start from latest Go `main` after Tickets 21 and 22 merge); Rust archive/tracker at `/workspace/chronicler-engine`. Go toolchain is at `~/.local/go/bin`. Work in a linked Go worktree and merge to Go `main` + push when done.
- **Public-repo hygiene rule [K]:** Every Go branch name, commit message, code comment, doc, and test name must pass `./scripts/public_check.sh` (0 findings). Never write Rust ticket numbers, `ticket`, `issue <n>`, `wayfinder`, `language-port`, `work/`, `/workspace`, or `/home/` in the Go repo.
- **Why this ticket exists:** The Rust repo has 21 TLC-verified Mermaid diagrams in `docs/diataxis/reference/diagrams/` generated from its gate model, with input-hash staleness checks. The Go repo has **3** clean-room TLA+ models (`models/d1/JobBusy.tla`, `models/screen/ScreenSync.tla`, `models/game_life/GameLife.tla`) and 0 generated diagrams, making it hard for a human reader to inspect busy-state, screen-sync, and game-lifecycle transitions without reading raw TLA+.
- **Design reference only (do NOT copy Rust paths, skills, or Rust gate names into Go):**
  - `/workspace/chronicler-engine/.agents/skills/statechart/` (diagram generation concepts & scripts)
  - `/workspace/chronicler-engine/.agents/skills/verify-gate/check.py` and `/workspace/chronicler-engine/.agents/skills/verify-gate/diagrams/` (how Rust declares scenario sequences, validates them via TLC, renders Mermaid pages, and checks staleness)
  - `/workspace/chronicler-engine/docs/diataxis/reference/diagrams/` (example output format and readability)

## What already exists

Verified in `/workspace/chronicler-engine-go` at `9cc7b76`:

1. **Three Go TLA+ models and existing validated trace logs:**
   - **Model 1 (`models/d1/`):** `JobBusy.tla`, `spec.md`, `Trace.tla`, configs (`core.cfg`, `chat.cfg`, `options.cfg`, `rewrite.cfg`, `autoplay.cfg`, `games.cfg`, `live.cfg`, `rungames.cfg`, `runlive.cfg`), and 5 `.ndjson` logs in `models/d1/logs/` (`autoplay`, `draft-stop`, `failures-and-drafts`, `send-held-through-write-ahead`, `two-games`).
   - **Model 2 (`models/screen/`):** `ScreenSync.tla`, `spec.md`, `Trace.tla`, `ScreenSync.cfg`, and `models/screen/logs/screen-sync.ndjson`.
   - **Model 3 (`models/game_life/`):** `GameLife.tla`, `spec.md`, `Trace.tla`, `GameLife.cfg`, and 3 `.ndjson` logs in `models/game_life/logs/` (`lifecycle`, `slot_reuse_drop_late`, `stop_active_keeps_other_job`).
2. **Existing TLA+ tooling in Go repo:**
   - `mise.toml` installs Java + TLC (`tla2tools.jar`).
   - `scripts/tlc_check.sh` and `scripts/trace_to_tla.py` already convert `.ndjson` traces into TLA+ trace modules and run TLC against each model's `Trace.cfg`.

## Plan

1. **Inspect Rust's diagram pipeline for design patterns (read-only):**
   - Read `/workspace/chronicler-engine/.agents/skills/verify-gate/diagrams/` and `check.py` (plus a sample of `docs/diataxis/reference/diagrams/*.md`) to see what makes the generated state and sequence diagrams clear and maintainable (clean labels, plain `CONTEXT.md` words, input-hash header for staleness, TLC verification of every rendered sequence).
2. **Design and build a small, Go-native diagram generator (`scripts/diagrams/` or Go tool under `cmd/`/`scripts/`):**
   - Prefer pure Go or Python (already required by `scripts/gate.sh`) — do **not** add a new runtime dependency just for diagrams unless Node/already-installed tooling is strictly cleaner.
   - Support two outputs under `/workspace/chronicler-engine-go/docs/diagrams/`:
     - **Index (`docs/diagrams/README.md`):** Lists every generated diagram grouped by model (`Job & Busy State`, `Screen Sync`, `Game Lifecycle`), explains how to regenerate them, and notes they are TLC-verified.
     - **State overview diagrams (one per model, 3 total):** Concise Mermaid `stateDiagram-v2` (or `flowchart`) covering the real states and transitions of `JobBusy.tla`, `ScreenSync.tla`, and `GameLife.tla`.
     - **Key sequence diagrams (rendered from TLC-verified `.ndjson` trace logs in `models/*/logs/`):** Render focused, readable Mermaid `sequenceDiagram` pages directly from the repo's TLC-checked trace logs (adding small, focused scenario logs in `models/*/logs/` only if a key flow like Stop-during-write-ahead or Reset-during-Job isn't yet isolated cleanly — and every log under `models/*/logs/` automatically gets TLC-checked by `scripts/gate.sh`).
   - Include a deterministic input-hash marker (covering the `.tla` model file, `.ndjson` log or diagram spec, and generator script) in each generated file (or manifest) so `--check` mode detects staleness in milliseconds without re-running Java/TLC when nothing changed.
3. **Wire staleness check into `./scripts/gate.sh` (or `internal/guardrails`):**
   - Add a fast diagram-staleness check (e.g. `scripts/gen_diagrams.py --check` or Go test in `internal/guardrails`) to `./scripts/gate.sh` so editing any `models/{d1,screen,game_life}/*.tla` or diagram source without regenerating `docs/diagrams/` fails the gate with the exact command to regenerate.
   - Ensure the staleness check adds **< 1 s** to `./scripts/gate.sh` (the TLC proof of every `.ndjson` log already runs in `traces()`).
4. **Verify diagram quality and Mermaid validity:**
   - Check that every generated Mermaid code block uses valid Mermaid syntax (`stateDiagram-v2`, `sequenceDiagram`, quoted labels with special characters, no raw HTML tags) and uses `CONTEXT.md` terminology consistently.
   - Verify `--check` passes cleanly, temporarily mutate one byte of a `.tla` or diagram file to prove `--check` fails with a clear message, then restore it.
5. **Verify with the full gate:**
   - Run `./scripts/gate.sh` (all TLC logs + live traces + Playwright + staleness check) and `./scripts/public_check.sh` (0 findings).
   - Merge to Go `main` and push.

## Not in scope

- Do not copy Rust's `.agents/skills/statechart/` or `.agents/skills/verify-gate/` skill folders into the Go repo (workflow skills stay out of the public Go repo).
- Do not generate user-facing diagrams for `models/toy/` (it is an internal self-test fixture for the TLC harness, not a domain model).
- Do not duplicate Rust's 21 Rust-gate-specific diagrams verbatim when Go's 3 clean-room models structure the flows differently — generate diagrams that reflect Go's actual `JobBusy`, `ScreenSync`, and `GameLife` models.
- Do not change model semantics or production engine behavior.
- Do not edit any of the 6 Rust-owned shared files or Go's `AGENTS.md` (Ticket 26 adds the `docs/diagrams/` pointer to `AGENTS.md`).

## Failure modes

- **Unverified hand-drawn diagrams:** A diagram whose transitions or sequence steps are hand-typed without being tied to `models/*/*.tla` and `models/*/logs/*.ndjson` will drift from the models. Derive sequence steps directly from TLC-validated `.ndjson` logs and hash the `.tla` inputs for state diagrams.
- **Slowing down `scripts/gate.sh`:** Re-invoking Java/TLC inside the diagram check would duplicate `traces()` and add 30+ seconds. Let `traces()` prove every `.ndjson` log against TLC, and let the diagram check verify deterministic hash/output equality in `< 1 s`.
- **Unreadable giant sequence diagrams:** Dumping a 200-step stress log into one Mermaid `sequenceDiagram` produces an unreadable wall. Keep each diagram focused (roughly 5–25 steps per scenario) with human-readable actor and event names.
- **Invalid Mermaid syntax:** Unquoted parentheses/brackets or colons in node/message labels break Mermaid rendering in GitHub. Escape/quote labels cleanly and add a basic syntax check in the generator test.

## Done when

1. `/workspace/chronicler-engine-go/docs/diagrams/README.md` and generated Mermaid state + sequence diagrams exist for all three Go models (`models/d1/`, `models/screen/`, `models/game_life/`), with every sequence backed by a TLC-validated log under `models/*/logs/`.
2. A fast (`< 1 s`) staleness check runs in `./scripts/gate.sh` (or `internal/guardrails`), proved to fail on stale input and pass when freshly generated.
3. `./scripts/gate.sh` passes green end-to-end and `./scripts/public_check.sh` reports 0 findings.
4. Changes are merged to Go `main` and pushed, and this ticket's Answer lists the generated diagram files, generator command, staleness check runtime, and commit SHA.
