# Build: Trigger nudges

Type: build
Status: resolved
Blocked by: 49

## Question

Can a Trigger hold a nudge in Go, a hint that the narrator may bring up, as in Rust `2a33aaa0`?

## Context

- **Rows of the [report](../assets/rust-catch-up.md):** B3, rules R9, R10, R12, R17 and R18, and the nudge half of R11. Scenarios: `triggers` 10 and 11 (new). Read the shared rules in [ticket 28](28-build-catch-up-with-rust-changes-since-the-last-sync.md) first.
- **Sync:** `2a33aaa0`. **Size:** 250 to 350 lines of production Go (inferred).
- **Go today has nothing [K].** `world.ValidateTriggerFields` refuses a Trigger with no event name, so the Trigger editor could not even save a nudge. The PK Girl gets 14 nudges with the sync of [ticket 51](51-build-settings-and-storage-of-the-objective-check.md), and 16 with the last sync.

## Plan

1. Sync, add a nudge request to the recordings, and record.
2. Domain first: which nudges are due, counted from the state at the start of the turn. Copy the cases of `src/domain/model/utils/nudge_rules_tests.rs`.
3. The `<Nudge>` layer after `</Objective>`. Options get it. Impersonate, a Draft of a typed Input and a Rewrite of an Input do not.
4. The Trigger editor keeps both nudge fields. The export gains `narration_count` and `nudge_first_shown`.
5. **Convert stored Games (migration 9).** The new count of a Swipe state is the number of ordinary Narrations of the Game up to its Message, and a Retry of the opening counts as one. An authored opening, an event Narration and an Impersonate do not count (`game_rules.rs::apply`, `Kind::Narration`). Stored Triggers need nothing.

## Main risk

The schedule: an error of one turn is easy to make and hard to see.

## Done when

The done-when of a slice in [ticket 28](28-build-catch-up-with-rust-changes-since-the-last-sync.md) holds, and the old database of [ticket 47](47-build-open-a-database-of-an-older-version.md) shows the right count in each Game.

## Answer

Yes. Done on 2026-12-24, merged into the Go branch `rust-catch-up` as `e3f6e0b`. The full gate passed with 219 browser tests.

- **Proof:** the running Go program sends all 59 recorded requests byte for byte as Rust `2a33aaa0` does. 8 are new. A test plays 8 turns and a Retry through the server against a schedule that was worked out by hand. An independent review compared the rules with Rust and found no difference.
- **Old databases:** migration 9 (`convert_narration_count.go`) counts the Narrations for every Swipe. The five Games of the old database have 3, 5, 0, 0 and 1. A failed write stops the conversion and keeps the old version.
- **Tests of the rules:** R9 `TestOneShotNudgeShowsOnceNeverFiresEventAndRespectsStartingStateRoom`; R10 `TestRepeatingNudgeFiresEveryThreeObjectiveNarrationsAndStopsWhenConditionFails` and `TestGameLevelRepeatingNudgeTracksGameNarrationsAndEventDoesNotAdvance`; R11 `TestImpersonateAndTypedInputRewriteSuppressNudgeAndObjective`; R12 `TestNudgeTriggerValidationAcceptsAndRefusesFields`; R17 `TestNudgeScheduleThroughHTTPServer`; R18 `TestRepeatingNudgeWithLoadsTracksHeldEntriesOnlyWhenDue`.
- **Kept as in Rust, passed to the owner:** two faults of nudges are questions 11 and 12 of ticket [33](33-task-rule-the-inherited-defect-questions.md).
