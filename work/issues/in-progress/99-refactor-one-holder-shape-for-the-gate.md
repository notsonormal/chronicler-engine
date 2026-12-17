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
