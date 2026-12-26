# Build: verify the TLA+ models on demand and generate TLC-verified Mermaid diagrams

Type: build
Status: resolved
Blocked by: 21, 22

## Question

Can we give the Go repo one on-demand command that checks the TLA+ models and the code against them, run trace validation in the gate only when the models or the traced code changed (owner decision below), and generate TLC-verified Mermaid diagrams with a staleness check?

## Context

- **Owner direction (2026-12-21):** model checking stays out of the automatic gate because it is slow, and the owner's plan is to run it when the job needs it. The owner also asked: "Wouldn't it logically make sense to say, okay, we're going to do the TLA model, so let's run trace validation just before that?" The coordinator proposed one verification script that runs model checking first and then trace validation, and a gate that runs trace validation only when `models/` or the traced code changed compared with `main`.
- **Decision for the owner at the start of this ticket (recommendation: b):**
  - (a) keep trace validation in every gate, as today (58 s every time);
  - **(b) run trace validation in the gate only when `models/` or the Job, screen-sync or Game-life code changed compared with `main`** (keeps the automatic check and drops the 58 s on unrelated edits);
  - (c) run trace validation only on demand, together with model checking.
  - Ask the owner once with the measured cost and wait for the ruling before changing `scripts/gate.sh`. Until then, leave the gate as it is.
- **Drift 2 (owner-approved home):** no script model-checks the models. TLC runs only `Trace.cfg` (trace validation). The 9 `d1` configs, `ScreenSync.cfg` and `GameLife.cfg` ran by hand once when each slice landed, and the 2 `d1` refused logs run in no test. Ticket 28 must change the `d1` model (the Objective check in the Job) and ticket 26 tells agents to edit models, so a script must re-check an edited model.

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

1. **Add the on-demand model verification script (`scripts/tla_verify.sh` or similar, public-safe name):**
   - Run TLC model checking for every model configuration in the repo: `models/d1/*.cfg` (the 9 configs), `models/screen/ScreenSync.cfg` and `models/game_life/GameLife.cfg` (exclude `models/toy/`).
   - Then run trace validation: the static logs under `models/*/logs/*.ndjson` via `scripts/tlc_check.sh` and the live gated tests (`CHRONICLER_TLC=1`).
   - Print each step's name and time; exit non-zero on the first failure with the failing config or log named. One TLC run uses up to 2 GiB (`TLC_HEAP`); document the memory need.
   - Prove it catches an edited model: change one rule in a model temporarily, show the script fails, restore it.
   - Record the script's run time in this ticket's Answer (expected several minutes; that is why it is not in the gate).
2. **Make trace validation conditional in the gate, following the owner's ruling:**
   - If (b): compute the changed files compared with `main` (or the merge base) with `git diff --name-only`; run the existing `traces()` step when any path under `models/` or the traced code packages changed (`internal/application/jobs`, `jobbridge`, `observe`, `internal/adapters/http/server`, `revision`, `games`, `jobbridge`, `scenarios` trace tests, and the trace toolkit), else print that the step was skipped and which paths trigger it. Keep the guardrail that no gated test is skipped by accident working with this. The gate still runs the fast model-check staleness check.
   - If (c): remove `traces()` from the gate and put trace validation under the on-demand script; document the rule in `AGENTS.md` via ticket 26.
   - Update `scripts/gate.sh` comments and the docs that describe the gate (ticket 23's `docs/testing.md`, ticket 24's `ENVIRONMENT.md` if it names the step).
3. **Record the model-check rule for agents:** write in this ticket's Answer the exact trigger (run `scripts/tla_verify.sh` after editing any file under `models/` or the traced code) so ticket 26 can add it to `AGENTS.md` / `CODING_STANDARDS.md`.
4. **Inspect Rust's diagram pipeline for design patterns (read-only):**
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
2. The on-demand script model-checks every config (`models/d1/*.cfg`, `ScreenSync.cfg`, `GameLife.cfg`, excluding `models/toy/`) and then runs trace validation; it fails on an edited model and its run time is recorded.
3. The owner's ruling on trace validation in the gate is applied: either a conditional step that runs only when `models/` or the traced code changed (b) or an on-demand-only step (c), with the trigger documented in the Answer for ticket 26.
4. A fast (`< 1 s`) staleness check runs in `./scripts/gate.sh` (or `internal/guardrails`), proved to fail on stale input and pass when freshly generated.
5. `./scripts/gate.sh` passes green end-to-end and `./scripts/public_check.sh` reports 0 findings.
6. Changes are merged to Go `main` and pushed, and this ticket's Answer lists the generated diagram files, generator command, staleness check runtime, script run time, the owner's ruling, and commit SHA.

## Answer

Merged to Go `main` at `2e303fe` (pushed to `origin/main`, 2026-12-21).

### Owner ruling on trace validation in the gate

The owner selected **option (b)** (2026-12-21): keep trace validation automatic in `scripts/gate.sh`, running it only when `CHRONICLER_FORCE_TRACES=1`, when `main` cannot be resolved, or when files changed since `merge-base(main, HEAD)` (including untracked files) touch `models/`, trace scripts (`scripts/gate.sh`, `scripts/tlc_check.sh`, `scripts/trace_to_tla.py`, `scripts/tla_verify.sh`), or any traced package:

- `internal/application/jobs/*`, `internal/application/jobspec/*`, `internal/application/jobsteps/*`, `internal/application/games/*`, `internal/application/observe/*`, `internal/application/revision/*`, `internal/application/views/*`
- `internal/adapters/http/httpkit/*`, `internal/adapters/http/render/*`, `internal/adapters/http/server/*`, `internal/adapters/llm/mock/*`
- `internal/scenarios/*`
- `internal/testkit/gate/*`, `internal/testkit/harness/*`, `internal/testkit/jobsuite/*`, `internal/testkit/memstore/*`, `internal/testkit/tlc/*`

Otherwise `scripts/gate.sh` logs the skip and lists the trigger paths. Model checking stays on demand in `scripts/tla_verify.sh`.

### Agent rule for Ticket 26

After editing any file under `models/` or the traced packages above, run `./scripts/tla_verify.sh` before committing (it runs full TLC model checking across all 11 configs, all allowed/refused trace logs, and live gated `CHRONICLER_TLC=1` tests; one TLC run uses up to 2 GiB via `TLC_HEAP`), and regenerate diagrams with `python3 scripts/gen_diagrams.py` if any `.tla` model or trace log changed.

### On-demand verification script (`scripts/tla_verify.sh`)

- **Coverage:** Model-checks all 11 real configs (`models/game_life/GameLife.cfg`, `models/screen/ScreenSync.cfg`, and all 9 `models/d1/*.cfg` excluding `Trace.cfg` and `models/toy/`), validates all 10 allowed trace logs (`models/*/logs/*.ndjson`), asserts all 12 refused logs (`models/*/refused/*.ndjson`, including `models/d1/refused/*.ndjson` — closing Drift 2) exit non-zero, and runs all live gated `CHRONICLER_TLC=1` Go tests.
- **Measured full run time (2026-12-21):** **1,664 s (27m44s)** total — Step 1 model checking 1,578 s (`GameLife` 1 s, `ScreenSync` 9 s, `d1/autoplay` 41 s, `d1/chat` 563 s, `d1/core` 324 s, `d1/games` 188 s, `d1/live` 35 s, `d1/options` 82 s, `d1/rewrite` 266 s, `d1/rungames` 41 s, `d1/runlive` 28 s), Step 2 allowed traces 15 s, Step 3 refused traces 16 s, Step 4 live TLC tests 55 s.
- **Failure proof:** Temporarily broke `ActiveGameValid` in `models/game_life/GameLife.tla`; `./scripts/tla_verify.sh` exited `1` in `1 s`, naming `models/game_life/GameLife.cfg`. Restored cleanly.

### Generated diagrams (`docs/diagrams/`, 13 files)

- **Generator command:** `python3 scripts/gen_diagrams.py` (staleness check: `python3 scripts/gen_diagrams.py --check`, wired unconditionally into `scripts/gate.sh`).
- **Staleness check runtime:** **0.072 s–0.181 s** (`0 s` reported in `scripts/gate.sh`, well under the `< 1 s` cap). Proven to fail on a mutated byte or stray file under `docs/diagrams/`.
- **Files generated (3 `stateDiagram-v2` overviews, 9 TLC-verified `sequenceDiagram` pages derived directly from `models/*/logs/*.ndjson`, plus index):**
  1. `docs/diagrams/README.md`
  2. `docs/diagrams/d1_job_busy_state.md`
  3. `docs/diagrams/d1_autoplay.md`
  4. `docs/diagrams/d1_draft_stop.md`
  5. `docs/diagrams/d1_failures_and_drafts.md`
  6. `docs/diagrams/d1_send_held_through_write_ahead.md`
  7. `docs/diagrams/d1_two_games.md`
  8. `docs/diagrams/screen_sync_state.md`
  9. `docs/diagrams/screen_sync.md`
  10. `docs/diagrams/game_life_state.md`
  11. `docs/diagrams/game_life_lifecycle.md`
  12. `docs/diagrams/game_life_slot_reuse_drop_late.md`
  13. `docs/diagrams/game_life_stop_active_keeps_other_job.md`

### Verification

- Full `./scripts/gate.sh` on `22d7e55`: passed in **332 s** (`219 / 219` Playwright in `162 s`, diagram staleness check `0 s`, trace validation `58 s`, `golangci-lint`: 0 issues).
- Post-review fix (`55b2dce` fixing `d1_job_busy_state.md` slash-options/Autoplay-return edges, `screen_sync_state.md` `DialogWait` note, expanded trace triggers in `scripts/gate.sh`, and `.ndjson` hashing/stray-file checks in `scripts/gen_diagrams.py`): `./scripts/gate.sh --no-browser` passed in **91 s** (`diagram staleness check`: `0 s`, `trace validation`: `57 s`), `./scripts/public_check.sh`: **0 findings**.
