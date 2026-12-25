# Build: catch up with the Rust changes since the last sync

Type: build
Status: resolved
Blocked by: 45, 46, 47, 48, 49, 50, 51, 52, 53

## Question

Does the Go version do everything that Rust `main` did at `8c4dbd92`?

This ticket is the overview of the catch-up. Nine tickets hold the work. This one holds what they share, and it closes the catch-up with a review and the merge.

## The tickets

| Ticket | What | Sync to Rust | Needs | Go lines (inferred) | Agent |
|---|---|---|---|---|---|
| [45](45-build-apply-the-game-rules-when-the-quantifier-fails.md) | Triggers still fire when the Quantifier fails. A fault that Go has today | none | — | under 100 | `implementer` |
| [46](46-build-record-the-prompts-that-rust-sends.md) | A script that records Rust's prompts | none | — | 0 | `implementer` |
| [47](47-build-open-a-database-of-an-older-version.md) | A real older database, and the test that opens it | none | — | 0 | `implementer` |
| [48](48-build-story-frame-and-writing-style.md) | Story frame and Writing style | `84049670` | 45, 46, 47 | 200–300 | `implementer` |
| [49](49-build-objectives-with-needs-and-material.md) | Objectives with `needs` and `material` | `2481a08c` | 48 | 700–900 | `strong-implementer` |
| [50](50-build-trigger-nudges.md) | Trigger nudges | `2a33aaa0` | 49 | 250–350 | `implementer` |
| [51](51-build-settings-and-storage-of-the-objective-check.md) | Settings and storage of the Objective check | `bb8e6d56` | 50 | about 500 | `strong-implementer` |
| [52](52-build-run-the-objective-check-in-the-job.md) | The Objective check in the Job | none | 51 | about 500 | `strong-implementer` |
| [53](53-build-event-narrations-move-the-player-and-the-last-sync.md) | Event Narrations move the player, the dashboard, the last sync | `654b2b7a`, then `8c4dbd92` | 52 | 250–300 | `strong-implementer` |

Tickets 45, 46 and 47 can run at the same time. The rest run one after the other, because they change the same files. The conversions of old databases add lines to 48 to 51 that the guesses do not hold.

## Decisions

1. **An older Go database opens, and its Games go on** (owner, 2026-12-24). Each slice that changes a stored shape converts what is stored. Ticket 47 proves it on a real file.
2. **The end is `8c4dbd92`** (coordinator, 2026-12-24). A later Rust change gets its own ticket before the switch.
3. **No Rust code or spec changes first** (coordinator, 2026-12-24). The scroll fix and the extra scenarios wait until Go owns those files: ticket [19](19-build-close-parity-and-switch.md) lists them.
4. **One branch in the Go repo, `rust-catch-up`.** Each ticket ends with a green gate and a push to it. **Go `main` must not take the branch between 49 and 52**, because an Objective with `done_when` never ends there. After any other ticket it could, when the owner asks for it.

## Rules for every slice (48 to 53)

- Sync first: `python3 scripts/sync_shared.py --from <Rust checkout> --commit <commit>`. Never sync further than the ticket says, or a placeholder such as `{{story_frame}}` reaches the model as text.
- The specs and the data are the contract. Where a spec leaves a case open, read what the Rust code does at that commit.
- **Rewrite the tests of the changed scenarios.** The old ones stay green after a sync, because the guardrail compares tags and not text.
- Each rule R of the report gets a Go test, although no scenario asks for it.
- Read the changed Rust unit tests of the behaviour and copy their cases. The research did not read all of them.
- Record the prompts again at the commit of the ticket, with the script of ticket 46.
- Assert the parsed values of a new data field. Go drops an unknown field in silence, so a file that loads proves nothing.
- A conversion that meets a value it cannot read leaves it as it is and logs it. The program still starts, and only that Game shows the missing-data failure, as today.
- A write goes through `jobs.Engine`. A rule goes in `internal/domain`, never in a store.
- `ports.Store`, both stores and `internal/testkit/storesuite` change together.

**Done when, for a slice:** its scenarios and rules have tests, the prompts match the recordings byte for byte, the old database opens and plays, the full gate is green, and the branch is pushed.

## Context

- **[The report](../assets/rust-catch-up.md)** lists each behaviour (B1 to B9) with its Rust functions, its Go functions and its scenarios, and the rules that no scenario states (R1 to R18). A ticket wins when the two disagree.
- **The range [K].** Go's `shared.lock` names Rust `0ca44729`. Outside `work/`, Rust `main` had not moved past `8c4dbd92` on 2026-12-24.

## Plan of this ticket

1. **The outside check: play one Game in both programs.** Drive the Rust program at `8c4dbd92` and the Go branch with the script of ticket 46, with the same Actions and the same canned model answers. Play The PK Girl for at least 15 turns with a small history budget. Include a Retry, an event Narration, a Retrigger, an Impersonate, a used Draft, a Room change, a nudge with `every`, a failed Quantifier, an Objective that ends and one that is skipped. After each turn, compare each model request and `/debug/state`. The recordings check single prompts; this checks the state that builds up between them. Each difference is a fault or gets a reason.
2. An independent review of the whole branch, then `/simple-after-plan`.
3. Ask the owner for the merge.

## Not in scope

- Rust code, Rust specs, and Rust changes after `8c4dbd92`.
- The inherited defects of ticket [33](33-task-rule-the-inherited-defect-questions.md) and the Character match of ticket [34](34-build-fix-quantifier-character-match.md).
- A check for an Objective that `needs` an unknown key or itself. Rust has none in the engine. It is noted on [invariant-audit 02](../../invariant-audit/issues/02-grilling-runtime-world-validation.md).

## Done when

1. `shared.lock` names `8c4dbd92`. All 858 scenarios have a test, with 0 skipped.
2. Each rule R1 to R18 has a named Go test. The Answer lists them.
3. `scripts/tla_verify.sh` passes, and the diagrams match the models.
4. The Game of the outside check gives the same requests and states in both programs, or each difference has a reason.
5. The review has no open finding. The owner has approved the merge, and it is pushed.

## Answer

Go has every behaviour of Rust `8c4dbd92`. The branch `rust-catch-up` (`8b7129d`, 349 files, +14,910 -2,723) is merged into Go `main` as `1d6c58c`, with the owner's approval of 2026-12-25.

**Proof**

- **Scenarios:** `shared.lock` names `8c4dbd92`, all 858 scenarios have a test, none is skipped.
- **Gate:** passed on `8b7129d` with 256 browser tests.
- **Model check:** `scripts/tla_verify.sh` passed all 11 configurations and the trace tests on `c8241b2` in 2,270 s. The one later commit changes no model and nothing in `internal/application/jobs`.
- **One long Game in both programs** (`assets/record-prompts/compare_game.py`, 75 steps, a restart and a Reset): every model request is equal byte for byte, and so is every stored state.

**The differences that stay, with the reason**

| Where | Rust | Go | Reason |
|---|---|---|---|
| Card changes in the database | `writer` | `memory_writer` | a name of its own; no player sees it |
| `/debug/state` | "OpenCode Go"; six more fields per history row; leaves out empty maps | "OpenCodeGo"; shows empty maps | for debugging only |
| Details of an unreadable model answer | the words of its JSON library | the words of Go's | the same failure |
| Refused Retrigger, incomplete Game form, failed Options | | other words or a full stop | no spec names the words |

**The rules R1 to R18.** R15 and R16 are void (see the notes in the report). The other tests, each proved by a planted fault unless noted:

| Rule | Test |
|---|---|
| R1 | `TestAFailedQuantifierKeepsTheAnswerOfTheObjectiveCheck` |
| R2 | `TestEngine`, "a failed objective check keeps the answer of the quantifier" |
| R3 | `TestWithNothingToAskTheObjectiveCheckReadsNothingThatCouldFailIt` (no fault planted for "no room for an answer") |
| R4 | `TestReadGivesTheObjectivesThatTheAnswerMarksDone`, `TestReadRefusesAWholeAnswerThatItCannotRead` |
| R5 | `TestADoneObjectiveSkipsWhatItNeedsThroughTwoSteps`, `TestAnObjectiveWaitsUntilEveryNeedHasEnded` |
| R6 | `TestADoneByTriggerWithoutAnEventEndsItsObjectiveOnTheMatchingNarration`, `TestTheDoneByTriggerOfANewObjectiveWaitsForTheNextApply` |
| R7 | `TestANewObjectiveLoadsWhatItsDirectionNamesButNotItsMaterial`, `TestAnObjectiveStatusFollowsItsMaterialWhichCountsAsShown` |
| R8 | `TestObjectiveBlocksBehindAHistoryCutEqualTheRustRequests`, `TestObjectiveBlocksInTheStoryEqualTheRustRequests` |
| R9 | `TestOneShotNudgeShowsOnceNeverFiresEventAndRespectsStartingStateRoom`, `TestANudgeWithEveryStaysDueWhenItsKeyHasFired` |
| R10 | `TestRepeatingNudgeFiresEveryThreeObjectiveNarrationsAndStopsWhenConditionFails`, `TestGameLevelRepeatingNudgeTracksGameNarrationsAndEventDoesNotAdvance` (no fault planted for the second) |
| R11 | `TestImpersonateAndTypedInputRewriteSuppressNudgeAndObjective`, `TestNudgeBlocksEqualTheRustRequests` |
| R12 | `TestNudgeTriggerValidationAcceptsAndRefusesFields` |
| R13 | `TestAnAddedRoomTakesTheRegionThatTheReadingNames` |
| R14 | `TestStoryFrameAndWritingStyleRenderAndEmptyLeavesNoTrace` |
| R17 | `TestOneShotNudgeShowsOnceNeverFiresEventAndRespectsStartingStateRoom` |
| R18 | `TestRepeatingNudgeWithLoadsTracksHeldEntriesOnlyWhenDue` |

**What the last phase found**

- **A fault that Go had before the catch-up:** after a Retry of the opening in a World with several Scenarios, the Quantifier read the last Scenario. Only the long Game showed it. Fixed in `8b7129d`, with a test.
- **Portraits** changed places from one Narration to the next. They keep the order of the World, as in Rust.
- **Four reviews of the whole branch** (completeness, standards, docs, screens) found no blocker. Their valid findings are fixed in `c8241b2`. Rejected: an unreadable Persona is reported as the World, and `done_when` is filled from the Persona without Card changes. Rust does both.
- **Faults that Rust and Go share** went into issues [117](../../../issues/pending/117-bug-a-long-dialog-form-hides-why-a-save-was-refused.md), [118](../../../issues/pending/118-bug-small-layout-faults-of-the-dashboard-at-phone-width.md), [119](../../../issues/pending/119-bug-the-story-log-loses-its-end-when-the-window-gets-narrower.md) and [120](../../../issues/pending/120-bug-a-second-retry-of-the-opening-jumps-to-the-last-scenario.md), and into questions 11 to 14 of [ticket 33](33-task-rule-the-inherited-defect-questions.md).
- **Larger cleanups** went into tickets [57](57-build-http-does-not-import-the-driven-ports.md) and [58](58-build-the-game-rules-run-once-per-turn.md).

**Not covered by the long Game:** Novel mode, Stop, timeouts, a failed memory writer, edits of Worlds and presets, and scripts in the browser. The tests of the gate cover them, without a comparison with the running Rust program.

**The whole dashboard on Go `main`** (2026-12-25, a real model, 18 Messages of The PK Girl, all six tabs at 1280, 768 and 375 px): every flow worked, and the page and the server logged no unexpected error. An unchanged Save of The PK Girl in the World form kept all of its data. The faults found are all in the files that Rust and Go share: issue [121](../../../issues/pending/121-bug-the-typed-action-moves-to-another-game.md) and four more faults in issue 118.
