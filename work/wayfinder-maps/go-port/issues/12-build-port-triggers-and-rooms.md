# Build: Triggers and Rooms (S9)

Type: build
Status: resolved
Blocked by: 06

## Question

Does the Go version do what slice S9 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S9. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.

## Done when

The done-when of block S9 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.

## Answer

Merged into Go `main` at `134b89b` on 2026-12-21.

- **Shared-file sync:** `sync_shared.py --check` confirmed 0 shared files changed since `0ca44729`.
- **Implementation highlights:**
  - Triggers, event Narration, Retrigger, and Room choice pure domain rules (`internal/domain/rules/triggers.go`, `room.go`, `rules.go`): `ApplyWithTriggers`, `MarkEventFired`, `HeldByRepeatingTriggers`, `ApplyRoomChoice` (zero model calls, `RegionID` inheritance, exact refusal strings), and Added Rooms walk-back (`pending 86` §3: `<AvailableRooms>` sorted by ID + `roomNamed` matching map and added Rooms).
  - Objectives progression (`StartingObjective`, `CountNarration`, `Advance`, `rules.ApplyFor`, Quantifier `done_when` + Trigger `done_by` hold-back, `<Objective>` prompt layer excluded from Impersonate, `/debug/state` null-when-done).
  - SQLite migration 4 (`swipes.event_repeat`), `SwipeState.EventRecord` & `HeldByRepeatingTriggers` persisted across SQLite, `memstore`, `UseDraft`, and `ExportGame` (verified by `internal/testkit/storesuite`).
  - HTTP routes & templates (`POST /retrigger`, `GET /fragment/message/{id}/room`, `POST /message/{id}/room`, serialized under `jobs.engine` `HoldGameIdle`, verbatim `room_dialog.html` + `story_log.html` `.retrigger-btn`/`.room-btn`). Tightened `TestScreenPartDOMParityAgainstRust/story-log` to compare `.room-btn` directly against Rust (passes).
  - Pre-merge review (`strong-reviewer`) caught and fixed two real production bugs: `cutFloors` premature deletion in `clearWriteMeta`/`clearJobMemory` before `stepQuantify` (now cleared only on `takeCutFloor`, failure/cancel, and Job finish, with integration test proving re-anchoring behind history cuts and 0 leaked entries) and SQLite `UseDraft` omitting `event_repeat`.
  - Added 100-run `rapid` sequence tests (`TestRapidEncounterAndAddedRoomWalkBack` and `TestRapidObjectivesRepeatingTriggersAndCutFloor`) in `internal/domain/rules/rapid_test.go`.
- **Prompt proofs (byte-for-byte against captured Rust `llm_messages.raw_request_json`):** 5 new fixtures verified in `internal/promptproof`: `event_narration`, `retrigger`, `objective_narration`, `objective_quantifier`, and `objective_options`.
- **Scenarios covered and skipped (420 server + 178 browser = 598 / 843 tagged; +51 new):**
  - `docs/specs/objectives.md`: **8 / 8** covered (assigned to S9 per Decision 5A).
  - `docs/specs/retrigger.md`: **10 / 10** covered.
  - `docs/specs/room.md`: **10 / 10** covered (`#3` marked `PARTIAL` pending S11 Rewrite).
  - `docs/specs/actions.md`: **+7** (`3, 5, 7–9, 11, 21`).
  - `docs/specs/options.md`: **+4** (`17, 19, 27, 31`; now 33/33).
  - `docs/specs/swipe_new.md`: **+4** (`5, 12, 23, 31`; now 31/31).
  - `docs/specs/story_log.md`: **+1** (`13`; only `#24` Rewrite left).
  - `docs/specs/screen.md`: **+2** (`19, 22`; marked `PARTIAL` pending S11 Rewrite).
  - `docs/specs/failure_display.md`: **+1** (`29`; now 29/29).
  - `docs/specs/games.md`: **+1** (`11`; now 54/54).
  - `docs/specs/story_memory.md`: **+2** (`17, 25`; only `#28–32, #40` Rewrite left).
  - `docs/specs/browser_room.md`: **1 / 2** covered (`tests/browser/room.spec.ts` Scenario 1 + live added-Room creation & reload persistence; Scenario 2 skipped as `"later slice: Rewrite"` because it opens `#rewrite-panel` first).
- **Go lines vs guess:** Real production + guardrails Go lines `27,972` (`+1,203` vs `26,769` after S7; `internal/testkit/*` `14,304`, `+56`).
- **Full gate (`./scripts/gate.sh`):** **312 s** (178/178 Playwright browser tests in 187 s, `go test -race`, 4 `rapid` suites, Model 1 + Model 2 + Model 3 + Toy TLC trace validation, `golangci-lint` 0 issues, `public_check` no finding).
- **Group (i) tickets read and dispositions:**
  - `invariant-audit 01` (Trigger order & Retrigger after deleting one-shot event Narration): Trigger evaluation iterates `w.Triggers` in World file order matching the Go schema; Retrigger matches current Rust behavior and `retrigger.md` while the owner decision on choice 5 remains open.
  - `pending 86` (§3 Added Rooms walk-back): Implemented in `internal/application/quantifier/prompt.go` (`<AvailableRooms>` sorted by ID) and `internal/domain/rules/rules.go` (`roomNamed` exact/normalized ID & name match), proved by 100-run `rapid` test; `Encounter.CurrentlyMeeting` kept while `actions.md` #5 asserts it.
- **New `docs/fit-notes.md` rows:** Updated §1 coverage counts (598/843), §5 S9 architecture fit bullet, and §6 `.room-btn` direct DOM parity note.
