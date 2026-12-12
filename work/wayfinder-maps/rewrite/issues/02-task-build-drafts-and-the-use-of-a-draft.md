# Build Drafts and the use of a Draft

Type: task (AFK)
Status: open
Blocked by: 01

## Question

Build the engine part of [the map](../map.md): the chat table, the Job that writes a Draft, and the Job that uses a Draft. Add their routes. Make the scenarios of `docs/specs/rewrite.md` pass.

## Context

- A Job's request is `JobRequest` and its plan is `JobPlan::for_request` (`src/domain/model/generation.rs`). The kinds of generation are `Kind` (`src/domain/model/agent.rs`), and the steps the status line shows are `Step` (`src/domain/model/state/generation_status.rs`). A Draft Job and the use of a Draft fit as new variants. The Options run is the model for a Job that writes no Message.
- Using a Draft runs as a Retry does after its text is saved: the Quantifier, the Game rules, then the Options (`generate` and `run`, `src/application/pipeline/job.rs`).
- The chat table is a new entry at the end of `MIGRATION_STEPS` (`src/adapters/driven/storage/utils/plumbing.rs`). `memory_entries` is the model for a table that hangs on a story record and is deleted with it.
- Add Rewrite and Draft to `CONTEXT.md` with this code, using the definitions in the map's Notes.
- `/verify-gate` covers `src/application/pipeline/job.rs` and `src/application/generation/gate.rs`.

## Done when

- The engine scenarios of `docs/specs/rewrite.md` pass as tests.
- A database from before this change opens, and keeps every Game.
- `CONTEXT.md` has the two words.
- `python build.py` passes, `/verify-gate` runs if a covered function changed, a `/code-review` runs and its findings are fixed, and the owner approves the commit.
