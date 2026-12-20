# Sequence tests of the dock record and the encounters, and a walk back into an added Room

Source: [Decide the product behaviour, and review the dispositions that cost work](../../_closed/state-machines-next/issues/06-grilling-decide-the-behaviour-and-review-the-dispositions.md), machines B2, B3, B4 and B9 (question 10 of ticket 03), owner, 2026-12-12. Evidence: the B2, B3, B4 and B9 rows and work tickets W2 and W3 of [the ticket 03 dispositions](../../_closed/state-machines-next/assets/03-dispositions.md), and the sketches in [`03-sketches.md`](../../_closed/state-machines-next/assets/03-sketches.md).

## Verification strategy (owner, 2026-12-12)

Pure server logic with many transitions gets fast in-process Rust `proptest` sequence tests. A reference machine lives in the tests only. No diagram is generated from the test tables.

## 1. The dock record (B2)

Nine places in `src/application/generation/gate.rs` write the dock record (the offered set and the Options failure): create, Stop, swipe switch, delete, Options saved, Options failure, the Narration text on a new Message and on a new Swipe. The rules are only in `docs/specs/options.md`.

The behaviour stays as today (owner, 2026-12-12):

- An edit of a Message keeps the failure line and the Options failure (Q1).
- An accept keeps the Options failure (Q13, [issue 13](../closed/13-question-accept-keeps-the-options-failure.md)).
- The offered set after an Input whose Narration fails (N1) moves to [Decide the turn lifecycle: atomic save, Stop and early Send](../../wayfinder-maps/turn-flow/issues/02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md). Under the atomic turn save no Input is left with no answer. Write this transition from the answer of that ticket.

**Goal:** a reference machine of the dock record (offered: empty or a set; failure: none or one), with one transition for each request kind (accept, Narration saved, Options saved, Options failed, impersonate, Stop, swipe switch, delete, edit). Generated sequences drive `GameWriter` in process with `ScriptedModel` answers, and compare `GameViewQuery::dock` after each step.

`Tx::clear_dock` no longer exists (checked 2026-12-12). There is no dead write to delete.

## 2. The encounters and the fire marks (B4, B3)

Three places in two files write the encounters of a Character: the scenario start (`src/domain/model/state/swipe_state.rs`), movement and the enter and leave events (`src/domain/model/utils/game_rules.rs`). One place writes the fire mark of a one-time Trigger (`src/domain/model/generation.rs`).

The behaviour stays as today (owner, 2026-12-12): a one-time Trigger stays unfired when its event Narration fails, so it can fire on the next Action (Q3). The count rule of `times_met` is in [issue 07](../closed/07-bug-times-met-counts-every-entry.md).

**Goal:**

- A reference machine of one Character's encounter (absent or present, `times_met`, the fire marks), in the tests only. Generated sequences of generations (an Action with a destination, an Action with none, an event, a failed event, a Retry) run through `rules::apply` and `GenerationOrder::write`, with no HTTP. The proptest helpers in `src/domain/model/utils/game_rules_tests.rs` are a start.
- Remove `currently_meeting` (`src/domain/model/trigger.rs`) and its writers: no production code reads it (`is_currently_meeting` has no caller in `src/`, checked 2026-12-12). Keep a serde default, so a stored Swipe state that holds the field still reads.

## 3. A walk back into an added Room (B9, Q10)

A return to an added Room makes a new added Room. The Quantifier prompt lists the map Rooms only (`src/application/agents/quantifier/utils/orchestration.rs`), so the model call cannot name the id of an added Room. `walk` (`game_rules.rs`) matches ids through `SwipeState::room_by_id`, which does find added Rooms, but a destination that names an added Room by its name fails the walk, and `attempt_movement` makes a new Room.

**Decision (owner, 2026-12-12):** the Persona can walk back into an existing added Room. Include the added Rooms of the Swipe state in the Quantifier room list, and match a destination against them.

**Goal:** a spec scenario in `docs/specs/` (a Persona leaves an added Room, then walks back into it, and the Swipe state holds one added Room), its test, and the change. Check `docs/diataxis/reference/game_flow.md` (Movement): it must still read true.

## Done when

1. The dock proptest and the encounter proptest run in `python build.py test-pattern` and pass on the current code, with the today behaviours above as their transitions.
2. `currently_meeting` is gone from the domain types, and a unit test reads a stored Swipe state JSON that still has the field.
3. The walk-back scenario passes, and a second walk into the same added Room makes no new Room.
4. `python build.py clippy` and `python build.py validate-docs` pass.

Read each file again first: the line numbers in the evidence date from 2026-11-09.

## Comments

- 2026-12-20 (go-port S6, Go `main` `e848955`): Section 1 (B2 dock sequence tests) addressed in Go via `TestRapidDockReferenceMachine` in `internal/application/jobbridge/dock_rapid_test.go` (100 runs covering all dock transitions). Sections 2 & 3 (encounters & added-Rooms walk-back) remain for Go S9 and the Rust repo.
