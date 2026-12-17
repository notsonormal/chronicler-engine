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

**Transitions (all in `holder.rs`).** `Holder::of_run`, `Holder::accept_job(holders, game, entry, is_options)`, `Holder::end_job(holders, game, id)`, `release_send`, `set_step`, `active_job_mut`. Questions: `has_running_job`, `is_autoplay_run`, `has_job`, `send_is_free`, `job_may_write_options`, `locks_game_settings`, `active_busy`, `busy`. The fields are private to `holder.rs`, so the compiler stops any other file from matching on them.

**One meaning of "free".** Only `end_job` removes a holder because it became free, and only `Holder::is_free` (no run, no active Job, empty tail) defines that. The old `remove_job` and `retain_excluding` returned opposite booleans, and both are gone. Stop, delete, replace and `end_autoplay` remove the whole holder without asking.

**States the new shape could represent, and how they are kept out.**
- A run with a tail: `of_run` builds an empty tail, and `accept_job` builds `run: None`. `accept_job` has `debug_assert!(previous.run.is_none())`. `check_accept_slot` already refuses a run holder through `send_is_free`.
- An empty holder (an empty `TailOnly`): `end_job` removes the holder inside the same hold that empties it. No other transition removes an entry from a holder. `busy()` returns `Option<Busy>`, so an empty holder could not panic, and it would read as idle.

**Duplicated Game read.** `GameWriter::game_or_not_accepted` replaces the three copies (`edit`, `set_room`, `require_game_and_persona`).

**Lines in `gate/` (`wc -l`, all files).** Before: 1805. After: 1804. This includes 49 new test lines (two tests in `game_writer_tests.rs` that pin the free-after-end rule); without them, 1755. `holder.rs` went from 235 to 236 lines. The reviewers' estimate of about 150 lines saved did not hold. The saving is in the callers: `accept.rs`, `job_writer.rs` and `status.rs` lost about 70 lines of matching, and `holder.rs` took them back as transitions.

**Coverage changes.** Removed the stale entries `NonEmptyTail::contains`, `Holder::has_active_job` and `JobHolder::remove_job`. Added `Holder::accept_job`, `end_job`, `is_free`, `has_running_job`, `send_is_free`, `release_send`, `set_step`, `job_may_write_options`, `active_busy` and `GameWriter::game_or_not_accepted`. Re-recorded the changed functions: `Holder::has_job` and `busy`, `check_accept_slot`, `accept`, `accept_for_autoplay`, `accept_in_autoplay_hold`, `reserve_for_autoplay`, the three status functions, `edit`, `set_room`, `hold_active`, `hold_any`, `release_send`, `save_memory_entries`, `save_options`, `step` and `Drop for JobWriter`. The model has no step for any of these changes: the old and the new code give the same holder state for every input, which I checked case by case for `TheJobEnds`. `check.py` ends with every config holding, and `--mutants` catches all 46. `sync_commit` moved to `f8c0e433`.
