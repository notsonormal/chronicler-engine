# Split `gate.rs` into a module folder behind one `GameWriter`

Source: the 14-day code review of 2026-12-17 (`tmp/reports/14day-code-change-report/README.md`, finding P1, and `architecture-delta.md`, `architecture-whole-system.md`, `standards-turn-pipeline.md` S1, `thermo-turn-pipeline.md` T1 in that folder). The reports are scratch files in the main checkout. This issue keeps the facts they rest on.

## Problem

`src/application/generation/gate.rs` is the only P1 that every architecture reviewer agreed on. It grew from 943 to 1,600 lines in 34 commits. That was in the 14 days from `2c629fe0` (2026-12-03) to `d2813c07` (2026-12-17). With `src/application/pipeline/job.rs` (621 to 984 lines), it took 1,020 of the 1,300 production lines that the application layer gained.

- **Known:** one file holds five jobs:
  - the Job holder state machine (`TailEntry`, `NonEmptyTail`, `JobHolder`, `JobSlotMut`)
  - the busy read model (`Busy`, "Send free")
  - the screen snapshot
  - the preset and Room rules
  - three writers (`GameWriter`, `JobWriter`, the story edits).
- **Known:** `impl GameWriter` has 20 public functions, against 14 at `2c629fe0`.
- **Known:** each new turn-flow feature lands in this file. The guardrails make sure of it:
  - `tests/infrastructure/guardrails/walker_rows.rs:45-50` lets only `gate.rs` (and `test_support/`) write Game records.
  - `walker_rows.rs:99` names `WRITER_FILE` as `gate.rs`.
  - `walker_rows.rs:15-17` scopes the one-critical-section rule to `gate.rs`.
  - `tests/infrastructure/guardrails/core_boundaries.rs:153` names the file.
  - `docs/diataxis/reference/architecture_system.md:84`: "`gate.rs` has no child modules, so Rust privacy keeps the registry lock inside it."
- **Known:** the cause is older than the 14 days. The single-file rules above made the one file the only legal place for the code.
- **Known:** the uncomplect audit (2026-11-28, `work/wayfinder-maps/uncomplect-audit/`) does not cover this split. It judged the busy state explicit and well guarded. The tail Jobs and most of the growth came after it. Only the story-edit checks are in the audit, as U14 (ticket 10).
- **Known:** the size guardrail allows 2,000 lines, so nothing stops the growth before then.

## Proposed shape (from the reviewers)

One public `GameWriter` stays the only door. Its parts move into a folder:

```
src/application/generation/gate/
├── mod.rs          GameWriter, the registry lock, the guard (private)
├── busy.rs         the busy read model and "Send free"
├── game_writer.rs  the Game writes
├── story_edits.rs  delete, swipe switch, Room and preset edits (meets uncomplect U14)
├── job_writer.rs   JobWriter
└── refusal.rs      refusal rules
```

The reviewers also proposed one `Holder { run, jobs }` type in place of the four tail types, which they estimated would remove about 150 lines. That change also fixes `remove_job` and `retain_excluding`, which return opposite bool meanings today.

## Questions for the owner

1. **How should the registry lock stay private when `gate.rs` has child modules?** Rust privacy no longer keeps the lock in one file.
   - (A) Keep the lock and the guard in `gate/mod.rs`. Child modules get only narrow functions, which `mod.rs` passes the guard to. The guardrails then name the `gate/` folder in place of the file. *Recommended: the smallest change that keeps a compile-time fence.*
   - (B) Move the lock into its own `gate/registry.rs` with a private field, and add a guardrail that no other file names the field.
   - (C) Keep one file, and move only the code that needs no lock (the busy read model, the refusal rules) to sibling modules outside `gate.rs`.
2. **What comes first: this split or uncomplect ticket 10 (U14, story-edit rules)?** Both change the same code. *Recommended:* the split first, as a pure move with no behaviour change. Then ticket 10 works on `story_edits.rs` alone.
3. **Should the `Holder` type change be in the same branch, or in a branch after it?** *Recommended:* after it, so that the move commit stays a pure move that a reviewer can check.
4. **Where does this go?** It can stay a one-off issue, or it can become a ticket on the `uncomplect-audit` map next to ticket 10.

## Done when

- `gate.rs` is a folder. No file in it is over about 500 lines. `GameWriter` is the only public door.
- The guardrails in `walker_rows.rs` and `core_boundaries.rs` name the new place, and they still fail on a Game write outside it.
- `docs/diataxis/reference/architecture_system.md`, `docs/diataxis/reference/game_flow.md` and `.agents/skills/verify-gate/SKILL.md` name the new paths. `/verify-gate` passes.
- No behaviour changes: the full gate passes with no test edits, except paths in guardrail tests.
