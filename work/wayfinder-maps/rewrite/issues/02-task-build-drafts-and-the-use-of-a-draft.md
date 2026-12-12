# Build Drafts and the use of a Draft

Type: task (AFK)
Status: claimed
Blocked by: 01

## Question

Build the engine part of [the map](../map.md): the chat table, the Job that writes a Draft, and the Job that uses a Draft. Add their routes. Move `assets/spec/rewrite.md` to `docs/specs/rewrite.md`, and make its scenarios pass.

## Context

- A Job's request is `JobRequest` and its plan is `JobPlan::for_request` (`src/domain/model/generation.rs`). The kinds of generation are `Kind` (`src/domain/model/agent.rs`), and the steps the status line shows are `Step` (`src/domain/model/state/generation_status.rs`). A Draft Job and the use of a Draft fit as new variants. The Options run is the model for a Job that writes no Message.
- Using a Draft runs as a Retry does after its text is saved: the Quantifier, the Game rules, then the Options (`generate` and `run`, `src/application/pipeline/job.rs`).
- The chat table is a new entry at the end of `MIGRATION_STEPS` (`src/adapters/driven/storage/utils/plumbing.rs`). `memory_entries` is the model for a table that hangs on a story record and is deleted with it.
- Add Rewrite and Draft to `CONTEXT.md` with this code, using the definitions in the map's Notes. The entry Memory entry changes too. Under the copy rule of `assets/spec/story_memory-changes.md`, an entry belongs to one Swipe. That Swipe is not always the one whose Job wrote it. A glossary change goes through `/domain-modeling`.
- `/verify-gate` covers `src/application/pipeline/job.rs` and `src/application/generation/gate.rs`. The accept of a Draft Job saves the request inside the accept, so the gate model needs that write.
- Other specs and lists change with this build (ticket 01 found them, 2026-12-12):
  - `docs/specs/changes.md`: the field table and Scenario 43.1, for the new `rewrite` change number.
  - `docs/specs/screen.md`: the list of parts and the list of Game-bound routes.
  - `docs/specs/dashboard.md`: the Stop table of Scenario 39.4.
  - The words of each route (`answer_words.rs`), and the busy list of Scenario 45.17.
  - `CONTEXT.md`: the Step entry. The list of Steps is closed in the code (`generation_status.rs`, `endpoints.rs`).
  - The first step of a used Draft reads "Generating narration…" today, through `first_step` (`generation.rs`). It should start at "Quantifying…".

## Done when

- `docs/specs/rewrite.md` is in place, and its scenarios pass as tests. Any change to `docs/specs/story_memory.md` from `assets/spec/` is in place too.
- A database from before this change opens, and keeps every Game.
- `CONTEXT.md` has the two words, and the changed Memory entry and Step entries.
- Every spec and list named in the Context above is updated.
- `python build.py` passes, `/verify-gate` runs if a covered function changed, a `/code-review` runs and its findings are fixed, and the owner approves the commit.
