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

## Proposed shape (from the reviewers, corrected by the plan review)

One public `GameWriter` stays the only door. Its parts move into a folder:

```
src/application/generation/gate/
├── mod.rs          module declarations and `pub use` only (the mod.rs purity guardrail)
├── registry.rs     BusyRegistry with its private lock field, `hold`, TxOpener: the only `TxToken::new`
├── holder.rs       the Job holder state machine (JobEntry, TailEntry, NonEmptyTail, JobHolder, Holder)
├── busy.rs         the busy read model, "Send free", BusySnapshot and ScreenSnapshot
├── game_writer.rs  GameWriter and the Game writes
├── story_edits.rs  delete, swipe switch, Room and preset edits
├── job_writer.rs   JobWriter
└── refusal.rs      NotAccepted and the refusal rules
```

The reviewers put `GameWriter` and the lock in `mod.rs`. That shape fails two checks:

- **Known:** `tests/infrastructure/guardrails/structure.rs:132` (mod.rs purity) refuses any type or function in a `mod.rs`.
- **Known:** Rust privacy does not fence a parent from its children. A child module sees every private item of its parent. So a lock in `gate/mod.rs` is open to every file in `gate/`, and the fence is gone. A private field in `gate/registry.rs` is hidden from the parent and the siblings, so only that shape keeps a compile-time fence.

The reviewers also proposed one `Holder { run, jobs }` type in place of the four tail types, which they estimated would remove about 150 lines. That change also fixes `remove_job` and `retain_excluding`, which return opposite bool meanings today.

## Order

- **Known:** uncomplect ticket 10 (U14) is already built on branch `uncomplect-audit/10-last-message-rules` (worktree `uncomplect-10`, 3 commits, reviewed, not merged). It changes `gate.rs` by 47 lines and moves the last-Message rules into `Tail`.
- So ticket 10 merges first, and this split starts from the main that holds it. The earlier question "split first or ticket 10 first" no longer applies.

## Decisions (owner, 2026-12-17)

1. The lock goes in `gate/registry.rs` as a private field (option B).
2. The `Holder { run, jobs }` change comes in a later branch. This branch is a pure move.
3. This stays a one-off issue.
4. Uncomplect ticket 10 merges first. `strong-implementer` builds this issue, in parallel with issue 98.

## Clashes with the uncomplect map (checked 2026-12-17)

- **Ticket 10 (claimed):** the only clash. Its branch was rewritten to one commit, `8db07fc8`, at 11:12 on 2026-12-17, so work on it is live. Wait for its merge.
- **Ticket 08 (open):** adds a rule 8 row to `walker_rows.rs` for `job.rs`. The same file, but other rows: a plain merge.
- **Ticket 12 (open), U28:** checks the fence gaps that remain. If it runs after this split, it reads the new folder paths.
- **Tickets 05, 06 and 15 (open or claimed):** they touch `llm_recorder.rs`, `job.rs` and the storage `core.rs`, not `gate.rs`.
- **Resolved tickets:** none changed `gate.rs` in its own commit. Ticket 11 was built by simplify ticket 14 (`be062578`). That commit added `GameWriter::busy_snapshot`, the screen snapshot that this split moves to `busy.rs`.

## Questions for the owner (answered above)

1. **How should the registry lock stay private when `gate.rs` has child modules?**
   - (A) The lock in `gate/mod.rs`. *Not possible:* the mod.rs purity guardrail refuses it, and children see a parent's private items.
   - (B) The lock in `gate/registry.rs` with a private field. Only `registry.rs` calls `TxToken::new`. *Recommended: the only shape that keeps a compile-time fence.*
   - (C) Keep one file, and move only the code that needs no lock (the busy read model, the refusal rules, the holder types) to sibling modules outside `gate.rs`.
2. **Should the `Holder` type change be in the same branch, or in a branch after it?** *Recommended:* after it, so that the move commit stays a pure move that a reviewer can check.
3. **Where does this go?** It can stay a one-off issue, or it can become a ticket on the `uncomplect-audit` map next to ticket 10.

## Steps

1. Merge uncomplect ticket 10. Start the branch from that main.
2. Move the code into `gate/`, one commit, with no edit inside a function body.
3. Point the checks at the folder:
   - `walker_rows.rs`: the rule 6 banned-name row scope, the `TxToken::new` allowed list (`gate/registry.rs` only), `WRITER_FILE` (becomes the folder prefix `application/generation/gate/`).
   - `core_boundaries.rs:153`: the allowed file.
   - `walker_tests.rs`: the 13 path strings.
   - The comments in `walkers.rs:418` and `src/adapters/driven/storage/transaction.rs`.
4. Move `gate_tests.rs` (91 lines) beside the module it tests, as `test-structure` requires.
5. Split the one `[[files]]` entry of `.agents/skills/verify-gate/coverage.toml` into one entry for each new file. Keep each hash.
6. Update `architecture_system.md` (3 places, line 84 says the opposite of the new fence), `game_flow.md` and the verify-gate `SKILL.md`.

## Not in scope

- The `Holder { run, jobs }` change (question 2).
- `src/application/pipeline/job.rs` (984 lines). It grew too, but no reviewer asked to split it.
- Any change of behaviour, of a public signature, or of the TLA+ model.

## What already exists

- `BusyRegistry` and `TxOpener` (`gate.rs:343-406`) already hold the whole fence. They move as one unit into `registry.rs`.
- `Scope.under` and the banned-name scope match a path prefix (`walkers.rs:78`), so a folder prefix needs no new guardrail code.
- `scripts/verify_coverage.py` hashes each function by its text. A moved function keeps its hash.

## Failure modes

- **A sibling reaches the lock.** With (B), the compiler refuses it. The `TxToken::new` call-site row still fails a second opener.
- **Rule 18 stops seeing a writer.** `check_writer_holds_the_guard_once` runs on each file under its scope. If `WRITER_FILE` keeps the old file path, the rule checks nothing and passes. Step 3 makes it the folder prefix. A planted second `hold` in `game_writer.rs` must fail it.
- **The rule 6 banned names miss a file.** The same cause and the same fix as the rule above.
- **A move edits a body by mistake.** The outside check below catches it.

## Outside check

- `python scripts/verify_coverage.py` reports no changed hash after step 5. A changed hash means a function body changed in the move.
- Plant one violation for each guardrail in a new `gate/` file (a second `hold`, an `Agent` name, a `TxToken::new` outside `registry.rs`), see each fail, then remove them.

## Done when

- `gate.rs` is a folder. No file in it is over about 500 lines. `GameWriter` is the only public door.
- The guardrails in `walker_rows.rs` and `core_boundaries.rs` name the new place, and they still fail on a Game write outside it and on a planted violation inside it.
- `docs/diataxis/reference/architecture_system.md`, `docs/diataxis/reference/game_flow.md` and `.agents/skills/verify-gate/SKILL.md` name the new paths. `/verify-gate` passes.
- No behaviour changes: the full gate passes with no test edits, except paths in guardrail tests and the move of `gate_tests.rs`. The verify-gate hashes are unchanged.

## Answer

Built on branch `issue-97/split-gate`. The split is a pure move: `tmp/pure_move_check.py` finds the same 28 items and 108 impl functions before and after, with no body changed.

- **Verify-gate hashes.** 7 hashes changed, and only because `pub(super)` now sits on the hashed `fn` line (`BusyRegistry::hold`, `Holder::has_active_job`, `Holder::has_job`, `Holder::busy`, `JobHolder::remove_job`, `JobEntry::of_plan`, `JobEntry::into_tail`). The bodies are identical. They are re-recorded in `3a0136ea`.
- **Layout deviations from the proposed shape:**
  - The `impl GameWriter` blocks are in `gate/game_writer/` (`accept.rs`, `status.rs`, `story_edits.rs`). `check_inherent_impl_locality` allows an inherent impl only in the file of its type or in a folder named after the type, so a sibling `gate/story_edits.rs` fails it.
  - `screen_snapshot` is in `game_writer/status.rs`, with the other status reads.
  - The refusal rules (`require_idle`, `check_accept_slot`) stay as associated functions of `GameWriter`. Moving them would edit bodies.
  - `refusal.rs` is `accept_outcome.rs` (`NotAccepted`, `Decision`, `AutoplayAccept`, `AcceptedJob`). `JobFailure` and `OptionsResult` are in `job_writer.rs`, because they are the failure and the input of `JobWriter` calls.
  - `gate_tests.rs` is `gate/game_writer_tests.rs`, beside the file whose type it tests.
- **Guardrails.** `WRITER_FILE` and the rule 6 scope are the folder prefix. The `TxToken::new` row allows `gate/registry.rs` only. `walker_tests.rs` has a case that runs the real `WRITER_FILE` scope through the sweep on a nested file (`gate/game_writer/accept.rs`).

### Follow-ups for the later `Holder { run, jobs }` branch

- **Feature Envy.** `JobWriter::release_send` and `Drop for JobWriter` in `job_writer.rs` match on the inner shape of `Holder` and `JobHolder`. That knowledge belongs in `holder.rs`.
- **A duplicated read.** The block `match self.storage.get_game(...)` with the `Ok(Some)`, missing and unreadable arms appears in `story_edits.rs` (`edit`, `set_room`) and in `accept.rs` (`require_game_and_persona`). One helper on `GameWriter` can replace the three copies.
