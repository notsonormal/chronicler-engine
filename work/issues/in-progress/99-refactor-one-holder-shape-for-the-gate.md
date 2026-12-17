# One holder shape for the gate

Source: the follow-ups of [issue 97](../closed/97-refactor-split-gate-rs-behind-one-game-writer.md), and the reviewers' `Holder { run, jobs }` proposal in that issue. The owner asked for this branch on 2026-12-17.

## Problem

- **Known:** `gate/holder.rs` keeps the busy state of a Game in four nested types: `Holder` (`Job` or `Autoplay`), `JobHolder` (`Active` or `TailOnly`), `NonEmptyTail` and `JobSlotMut`. The reviewers estimated that one shape would remove about 150 lines.
- **Known:** `JobHolder::remove_job` returns true when the holder becomes empty, and `NonEmptyTail::retain_excluding` returns true while the tail stays non-empty. `remove_job` combines them as `!tail.retain_excluding(id)`. The code is correct, but the two opposite meanings invite a bug.
- **Known (Feature Envy):** `JobWriter::release_send` and `Drop for JobWriter` in `job_writer.rs`, and `GameWriter::accept` in `game_writer/accept.rs`, match on the inner shape of `Holder` and `JobHolder`. That knowledge belongs in `holder.rs`.
- **Known (duplicated read):** the block `match self.storage.get_game(...)` with the `Ok(Some)`, missing and unreadable arms appears in `game_writer/story_edits.rs` (`edit`, `set_room`) and in `game_writer/accept.rs` (`require_game_and_persona`).

## Proposed shape

- One `Holder` whose fields name the Autoplay run (if any), the active Job (if any) and the tail. `holder.rs` owns every transition: accept a Job, move the active Job to the tail, end a Job, end a run. Callers outside `holder.rs` ask it questions and call its transitions. They never match on its fields.
- One rule for removal: a transition says whether the Game is free afterwards, with one meaning everywhere.
- One `GameWriter` helper replaces the three copies of the Game read.

## Constraints

- Behaviour does not change. Every gate spec scenario and the TLA+ model (`.agents/skills/verify-gate/`) must hold without a model change. If the new shape needs a model change, stop and report it.
- Today an Autoplay holder has no tail and a `TailOnly` holder is never empty, and the types enforce both. If the new shape can represent a state that the old types could not, say which state, and where the code or a `debug_assert!` keeps it out. If no clean way keeps it out, stop and report it. Do not add a weaker shape.
- The registry lock stays a private field in `gate/registry.rs`.

## Done when

- `holder.rs` is the only file that matches on the holder's fields.
- `python scripts/verify_coverage.py check` is clean after the verify-gate skill's update path (record each changed function, with the reason the model needs no step).
- `python .agents/skills/verify-gate/check.py` reports every config as expected.
- The full gate passes.

## Answer

**Shape chosen.** One private-field struct `Holder { run: Option<RunHold>, active: Option<JobEntry>, tail: Vec<TailEntry> }` in `holder.rs` (the tail runs oldest first). `Holder`, `JobHolder`, `NonEmptyTail` and `JobSlotMut` are gone. This is the reviewers' `Holder { run, jobs }` shape with the jobs split into `active` and `tail`, which is also the shape of the TLA+ model (`kind`, `job`, `tail`), so the model needed no change. I considered a flat three-variant enum, which forbids both invalid states by type. I rejected it because every method would again match three variants, the cost that the issue names.

**Transitions (all in `holder.rs`).** `Holder::of_run`, `Holder::accept_job(holders, game, entry, fences_tail_options)`, `Holder::end_job(holders, game, id)`, `release_send`, `set_step`, `active_job_mut`. Questions: `has_active_job`, `is_autoplay_run`, `has_job`, `send_is_free`, `job_may_write_options`, `locks_game_settings`, `busy_unless_tail_only`, `busy`. `JobEntry` owns its progress: `clear_pending` and `start_generation` replace the field writes of `JobWriter`. The fields of `Holder`, `JobEntry` and `TailEntry` are private to `holder.rs`, so the compiler stops any other file from matching on them.

**One meaning of "free".** Only `end_job` removes a holder because it became free, and only `Holder::is_free` (no run, no active Job, empty tail) defines that. The old `remove_job` and `retain_excluding` returned opposite booleans, and both are gone. Stop, delete, replace and `end_autoplay` remove the whole holder without asking.

**States the new shape could represent, and how they are kept out.**
- A run with a tail: `of_run` builds an empty tail, and `accept_job` builds `run: None`. `accept_job` has `debug_assert!(previous.run.is_none())`. `check_accept_slot` already refuses a run holder through `send_is_free`.
- An empty holder (an empty `TailOnly`): `end_job` removes the holder inside the same hold that empties it. No other transition removes an entry from a holder. `busy()` returns `Option<Busy>`, so an empty holder could not panic, and it would read as idle.

**Duplicated Game read.** `GameWriter::game_or_not_accepted` replaces the three copies (`edit`, `set_room`, `require_game_and_persona`).

**Lines in `gate/` (`wc -l`, all files).** Before: 1805. After: 1804. This includes 49 new test lines (two tests in `game_writer_tests.rs` that pin the free-after-end rule); without them, 1755. `holder.rs` went from 235 to 236 lines. The reviewers' estimate of about 150 lines saved did not hold. The saving is in the callers: `accept.rs`, `job_writer.rs` and `status.rs` lost about 70 lines of matching, and `holder.rs` took them back as transitions.

**Coverage changes.** Removed the stale entries `NonEmptyTail::contains`, `Holder::has_active_job` (the old, wider meaning) and `JobHolder::remove_job`. Added `Holder::accept_job`, `end_job`, `is_free`, `has_active_job`, `send_is_free`, `release_send`, `set_step`, `job_may_write_options`, `busy_unless_tail_only`, `JobEntry::clear_pending`, `JobEntry::start_generation`, `JobWriter::hold_own_job` and `GameWriter::game_or_not_accepted`. `sync_commit` moved to the commit that holds the shape.

**Per re-recorded function: what changed, and why the model has no step for it.** The model's `holder` already has `kind`, `job` and `tail`, and the code now has the same shape. Each change keeps the holder state the same for every input.
- `Holder::has_job`: matches on `Holder`/`JobHolder`/`NonEmptyTail` variants replaced by `active` id or any `tail` id. Same answer.
- `Holder::busy`: variant matches replaced by run, then active, then newest tail entry. It returns `Option`, with `None` only for an empty holder that the registry never keeps.
- `GameWriter::check_accept_slot`: variant matches replaced by `Holder::send_is_free` (no run, and no active Job or one with `send_free`). Same set of accepted holders.
- `GameWriter::accept`: moving the active Job into the tail and clearing `can_write_options` moved into `Holder::accept_job`, with the same result. `fences_tail_options` names the flag.
- `GameWriter::accept_for_autoplay`, `accept_in_autoplay_hold`, `reserve_for_autoplay`: build the holder with `Holder::of_run` instead of `Holder::Autoplay`. Between-jobs is `!has_active_job()`, the same as `job.is_none()`.
- `GameWriter::status_from_loaded`, `status_from_result`, `status`: `holder.has_active_job()` plus `busy()` replaced by `busy_unless_tail_only`. Same answer: a tail-only holder still falls through to the failure line.
- `GameWriter::edit`, `set_room`: the Game read moved into `game_or_not_accepted`, with the same three arms.
- `JobWriter::hold_active`: the id check moved into `Holder::active_job_mut(id)`. Same rule: the active entry must carry this id.
- `JobWriter::hold_any`: the slot enum replaced by `Holder::has_job(id)`. Same rule: active or tail.
- `JobWriter::release_send`: delegates to `hold_own_job` and `Holder::release_send`. `send_free` is set only for the active Job of a plain Job holder, as before.
- `JobWriter::step`: delegates to `hold_own_job` and `Holder::set_step`, which sets the step of the active or tail entry with this id.
- `JobWriter::save`: `entry.clear_pending()` replaces `entry.progress.pending = None`.
- `JobWriter::start_generation`: `entry.start_generation(step, pending)` replaces the rewrite of `entry.progress`, keeping `send_free`.
- `JobWriter::save_memory_entries`, `save_options`: closure argument is `&Holder`. The Options fence is `Holder::job_may_write_options`, true unless the Job is a tail entry with `can_write_options` false.
- `Drop for JobWriter`: variant matches replaced by `Holder::end_job`, the same four cases (run keeps the holder, active Job ends, tail entry ends, free holder is removed).
- `JobEntry::into_tail`: visibility only.

`check.py` ends with every config holding, and `--mutants` catches all 46 mutants. The full gate passed after these changes.
