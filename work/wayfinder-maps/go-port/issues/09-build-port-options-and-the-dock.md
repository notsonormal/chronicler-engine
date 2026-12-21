# Build: Options and the dock (S6)

Type: build
Status: resolved
Blocked by: 06

## Question

Does the Go version do what slice S6 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S6. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.

## Done when

The done-when of block S6 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.

## Answer

Merged into Go `main` at `e848955` on 2026-12-20.

- **Shared-file sync:** `sync_shared.py --check` confirmed 0 shared files changed since `0ca44729`.
- **Implementation highlights:**
  - Ported Options Agent parser (`internal/application/options`), prompt assembly (`prompt.Options`, `{{option_count}}`, `<Direction>`), Job tail & `/options` command wiring (`jobs`, `jobbridge`, `server/action.go`), and full inline-markdown sanitizer (`markdown.ToInlineHTML` dropping links/images/block wrappers).
  - Enforced `fable-audit 06` item 17 (D25 — Options half): `StoppedAtLimit` is refused before parsing (`ports.ErrTooLong`) so attempt 2 runs, and double cut fails with `"Options generation failed: answer limit reached."` (verified end-to-end with cut-then-complete retry test in `internal/application/jobbridge/options_retry_test.go`).
  - Added 100-run `rapid` Dock reference machine (`internal/application/jobbridge/dock_rapid_test.go`, `pending 86` §1 B2) covering accept, Narration saved, Options saved/failed/cut/transport-error, Impersonate, Stop (main/tail/idle), Swipe switch, Delete, and Edit.
  - Added Model 1 TLC trace validation for Options tail + concurrent Actions + Stop + dangling slot (`TestOptionsTailAndConcurrentActionsTraceValid`, `TLC checked 3 logs, refused 0`, wired into `scripts/gate.sh`).
- **Prompt proofs (byte-for-byte against captured Rust `llm_messages.raw_request_json`):** Bare Options (`max_tokens: 27434`) and guided Options (`max_tokens: 27399`) verified byte-for-byte in `internal/promptproof`.
- **Scenarios covered and skipped (214 server + 23 browser = 237 / 843 tagged; +38 over S3):**
  - `docs/specs/options.md`: **24 / 33** covered (9 legitimately deferred: 9, 10, 22, 32 Game settings Save; 17, 19, 27 Triggers; 30 keyed Lorebook; 31 Objectives).
  - `docs/specs/failure_display.md`: **27 / 29** covered (+1: Scenario 26 Options & Job tail).
  - `docs/specs/swipe_new.md`: **27 / 31** covered (+1: Scenario 11 Event Retry -> Quantifier -> Options).
  - `docs/specs/browser_options.md`: **5 / 5** covered (`tests/browser/options.spec.ts`).
  - `docs/specs/browser_slash_menu.md`: **7 / 7** covered (`tests/browser/slash_menu.spec.ts`). Both specs passed 36/36 under `--repeat-each=3`. Upgraded `tests/browser/swipes.spec.ts` to populate dock via `/options`.
- **Go lines and binaries vs guess:** Real production + guardrails `19,416` (+401 vs `19,015` after S3; vs +90 guess, including `options/parse.go` +109 and full `markdown.ToInlineHTML` +169). `internal/testkit/*`: `14,143` (+31). Tests: `16,305` (+2,017). Test binaries: **46** (+2); SQLite-linked test binaries: **4** (unchanged). `internal/application/jobs` is 1,883/2,000 prod lines.
- **Full gate (`./scripts/gate.sh --no-browser` 84 s + `tests/browser/run.py` 26 s):** **110 s** total (23/23 Playwright tests, Model 1 + Model 2 + Toy TLC trace validation, 0 lint/vet/public_check findings).
- **Group (i) tickets read and dispositions:**
  - `pending 86` (§1 B2 dock sequence tests): Closed for Go via `TestRapidDockReferenceMachine` (100 runs); note added on the Rust ticket.
  - `fable-audit 06` (item 17 D25 Options half): Closed for Go via `options.Read` `StoppedAtLimit` refusal + `TestOptionsCutThenCompleteRetriesAndSucceeds`; note added on the Rust ticket.
- **New `docs/fit-notes.md` rows:** None beyond partial-scenario tracking (`options 18`, `swipe_new 11`, `failure_display 27`).
