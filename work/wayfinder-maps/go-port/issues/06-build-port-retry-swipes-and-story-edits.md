# Build: Retry, Swipes, Impersonate and story edits (S3)

Type: build
Status: resolved
Blocked by: 04

## Question

Does the Go version do what slice S3 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S3. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.

## Done when

The done-when of block S3 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.

## Answer

Merged into Go `main` at `10965d0` on 2026-12-20.

- **Shared-file sync:** `sync_shared.py --check` confirmed 0 shared files changed since `0ca44729`.
- **Implementation highlights:**
  - Split `internal/application/joblines` (188 prod lines) out of `internal/application/jobs` (now 1,849 / 2,000 prod lines).
  - Implemented Retry (opening, main, event, impersonate), Swipe switching, Impersonate, Guide, Story Edit & Delete across `domain/story`, `domain/rules`, `domain/settings`, `application/prompt`, `application/jobbridge`, `application/jobs`, `application/views`, `adapters/http/render`, and `adapters/http/server` (`POST /swipe/new`, `POST /message/{id}/swipe/{index}`, `POST /history/delete`, `POST /history/{id}`, all `ScopeGameBound` with `X-Chronicler-Game` / 405 / 415 enforcement).
  - Replaced `AllSkips`'s blanket `browser_*.md` loop in `internal/guardrails/skips.go` with explicit remaining browser-spec entries.
  - Added 100-run `rapid` sequence test (`TestRapidSwipeAndStoryEditSequenceInvariants`) proving opening Scenario swipes, active index bounds, empty-edit refusal, clear-dock on edit, last-message delete protection, and monotonic revision.
- **Prompt proofs (byte-for-byte against captured Rust `llm_messages.raw_request_json`):** Retry, Guide, Impersonate (with direction), and bare Impersonate all verified byte-for-byte in `internal/promptproof`.
- **Scenarios covered and skipped (188 server + 11 browser = 199 / 843 tagged; +55 over S2):**
  - `docs/specs/swipe_switch.md`: **6 / 6** covered (0 skipped).
  - `docs/specs/swipe_new.md`: **26 / 31** covered (5 deferred to later slices: 5, 23 Triggers; 11 Options Agent; 31 Triggers+Options; 12 Retrigger).
  - `docs/specs/story_log.md`: **24 / 26** covered (2 deferred: 13 Retrigger; 24 Rewrite).
  - `docs/specs/actions.md`: **28 / 43** covered (7 newly covered: 28, 29, 31–35; remaining 15 deferred: 3, 5, 7–9, 11, 21 Triggers/Retrigger; 10 Lorebook; 30 Game settings Save; 36–40, 43 Text check).
  - `docs/specs/screen.md`: **21 / 29** covered (+1 newly covered: 24 `POST /history/{id}`).
  - `docs/specs/browser_swipes.md`: **1 / 1** covered (`tests/browser/swipes.spec.ts`, passed 3/3 under `--repeat-each=3`).
- **Go lines and binaries vs guess:** Real production + guardrails `19,015` (+606 vs `18,409` after S2; vs +150 guess, including `joblines`, `domain/story/edits.go`, `jobbridge`, `server/history.go`, and `options-dock` rendering). `internal/testkit/*`: `14,112` (+1). Tests: `14,288` (+2,921). Test binaries: **44** (+2); SQLite-linked test binaries: **4** (unchanged).
- **Full gate (`./scripts/gate.sh`):** **91 s** (drift 0 s, public_check 2 s, gofmt/vet 1 s, golangci-lint 4 s, `go test -race` 34 s, SQLite rapid 2 s, Model 1 + Model 2 + Toy trace validation 33 s, 11/11 Playwright browser tests 15 s).
- **Group (i) tickets read and dispositions:**
  - `invariant-audit 09` (empty Message text): Closed for Go via `story.ValidateEditText` enforced in `jobs.Edit` (400 refusal, no mutation, dock preserved); note added on the Rust ticket.
  - `fable-audit 02` (items 3 & 4): Closed for Go — editing the last Narration clears offered Options, and Impersonate status renders `"Writing an Impersonate Input…"`; note added on the Rust ticket.
- **New `docs/fit-notes.md` rows:** None (removed stale `dashboard 19` partial note now that `/impersonate` is live).
