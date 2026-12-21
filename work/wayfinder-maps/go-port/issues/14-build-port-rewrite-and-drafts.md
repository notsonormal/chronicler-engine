# Build: Rewrite and Drafts (S11)

Type: build
Status: resolved
Blocked by: 06, 13

## Question

Does the Go version do what slice S11 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S11. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.

## Done when

The done-when of block S11 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.

## Answer

- **Merged commit [K]:** Go `main` at `a4eb255` (`Merge S11: Rewrite, Drafts, word diff, and Model 1 Draft-Stop traces`). Shared files verified unchanged against Rust `main` (`0ca44729`, 0 shared files changed).
- **Scenarios covered and skipped [K]:** **70 new scenarios covered** (`rewrite.md` 47/47, `story_memory.md` #28–32 & #40 -> 44/44, `story_log.md` #24 -> 100%, `screen.md` #26, `browser_rewrite.md` 14/14, `browser_room.md` #2 -> 2/2; upgraded `PARTIAL` tags in `room.md` #3 and `screen.md` #19/#22). Total tagged: **719 / 843** (`524` server + `195` browser). Skipped: only Autoplay (`autoplay.md` 32, `browser_autoplay.md` 8, `changes.md` #6) and World editors (`worlds`, `characters`, `personas`, `triggers`, `screen` #13, and their 4 browser files — in flight on S13).
- **Done-when proof [K]:**
  - Draft Job runs in D1's busy-state draft slot (`jobspec.Status.Draft` ensures non-Draft memory writers never report `"Writing a Draft…"`).
  - All **6 / 6** Rewrite prompt fixtures proved byte-for-byte against Rust (`rewrite_narration`, `rewrite_opening`, `rewrite_input`, `rewrite_another_draft`, `rewrite_followup`, `rewrite_memory_cut` in `internal/promptproof/rewrite_test.go`).
  - **8 / 8** Model 1 Draft-Stop scenarios trace-validated by TLC (`models/d1/logs/draft-stop.ndjson`, 0 errors), covering Stop at each model call of a Draft Job.
  - 100-run `rapid` Draft-lifecycle sequence test (`TestRapidRewriteDraftLifecycle`, `CHRONICLER_FULL_RAPID=1`) passed.
  - Promoted `rewrite-panel` and `.rewrite-btn` in `TestScreenPartDOMParityAgainstRust` (15/16 parts matching Rust on `main`; 16/16 once S13 merges) and removed obsolete S7 `rewrite-panel` stubs in `tests/browser/dashboard_part2.spec.ts`.
  - Owner's manual Rewrite-panel use check (`port-plan.md` S11 done-when) is deferred to S15's 30-minute play session per approved Decision 3A (`execution-plan.md` §9).
- **Go lines added vs guess [K]:** Real production lines grew from `30,091` to `31,101` (**`+1,010`** vs the pre-S1 `180`-line guess; includes Rewrite prompt/domain/views/word-diff/HTTP/template/jobbridge/storage wiring). Testkit lines: `14,705`. Test binaries: **38** (**4** SQLite-linked). Every changed file stays within the 2,000-line budget.
- **Full gate [K]:** `./scripts/gate.sh` passed in **562 s** (`195 / 195` Playwright browser tests green, `golangci-lint`, `go vet`, `-race`, TLC trace validation, `CHRONICLER_FULL_RAPID=1`, and `scripts/public_check.sh` all green).
- **Group (i) ticket disposition [K]:**
  - `work/issues/pending/94-bug-rewrite-delete-other-game-browser-check-flakes-under-load.md`: resolved for Go in `tests/browser/rewrite.spec.ts` using Playwright's virtual clock (`slowTheTimer` + `askNow`); passed 3/3 repeats cleanly and passed in the full 195-test Playwright suite without flake. Noted on issue 94.
- **`docs/fit-notes.md` rows added [K]:** Documented Rewrite/Draft panel notes in Go `docs/fit-notes.md` for owner review at Checkpoint 3.
