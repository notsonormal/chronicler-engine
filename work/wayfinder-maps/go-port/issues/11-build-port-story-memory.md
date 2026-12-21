# Build: story memory and the Lorebook (S8)

Type: build
Status: resolved
Blocked by: 06

## Question

Does the Go version do what slice S8 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S8. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.

## Done when

The done-when of block S8 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.

## Answer

Slice S8 is complete and merged into Go `main` at `ebb3250` (`Merge S8: Story memory, lorebook placement, and budget cut`) on 2026-12-21 [K].

- **Shared files sync:** Checked `scripts/sync_shared.py --check --from /workspace/chronicler-engine` — `0 shared files changed` (`shared.lock` matches Rust `0ca44729`) [K].
- **What shipped:**
  - **Domain & prompt assembly:** `internal/domain/world/lorebook.go`, `internal/domain/story/{lore,memory,history_cut,card_change}.go`, single-pass `Vars.Render` in `domain/preset`, `internal/application/prompt/{sanitize,budget,story_memory,lore_placement,layers,assemble}.go`, and `internal/application/calls/parse.go` (`JSONObjectIn` separated from outgoing prompt sanitization) [K].
  - **Memory Writer Agent & Job integration:** `internal/application/memory/{agent,parser}.go` (strict JSON parser, retry-once, card-change validation + try-2 recovery), `internal/application/jobbridge/memory.go` (`Bridge.StoryMemory()`, snapshot settings in `CutForJob`/`WriteAheadForJob`, single-history-space cut pinning, chunk-to-chunk card-change chaining, ID-gap `LoadedEntries` anchoring, per-Job `stagedMem`/`chunkOwner` cleanup), wired into `bootstrap.go` and `harness.go`, and `views.StoryLog` `WritesMemory` during `StepWriteAhead` [K].
  - **Prompt proofs (byte-for-byte against Rust):** `authors_note.request.json`, `lore_placement.request.json`, `memory_writer.request.json`, and `budget_cut.request.json` (`state_s8.json`) in `internal/promptproof/promptproof_test.go` [K].
  - **`rapid` property suites:** History cut & `WriterCalls` invariants (`internal/domain/story/history_cut_test.go`), token budget overflow guard, `SanitizeForPrompt` (no surviving `{{...}}`), image removal, and single-pass multi-placeholder `Vars.Render` (`internal/application/prompt/rapid_test.go`) [K].
- **Scenarios covered and skipped (`418 / 843` tagged, `0` gaps, `0` stale skips):**
  - Added **38 new server scenarios**: `story_memory.md` 36 scenarios (`1–16, 18–24, 26–27, 33–39, 41–44`), `actions.md` #10, and `options.md` #30 (`370` server + `48` browser = `418` total) [K].
  - Remaining explicit skips in `story_memory.md`: `17, 25` (`later slice: Triggers` -> S9) and `28, 29, 30, 31, 32, 40` (`later slice: Rewrite` -> S11) [K].
- **Go lines vs guess (`port-plan.md` §2.4 S8 guessed +400):**
  - Real production + guardrails (excluding `internal/testkit/`): `22,404 -> 26,058` (**+3,654 lines** net, including full card-change overlay/parser, lorebook placement, budget overflow guard, and jobbridge memory/write-ahead state machine); `internal/testkit/*`: `14,211 -> 14,247` (**+36 lines**) [K].
  - All files remain well below the 2,000-line per-file cap; 3 SQLite-linked test binaries [K].
- **Full gate (`./scripts/gate.sh` at `adee766`):** Passed in **125 s** (warm Go cache; `drift` 0 s, `public_check` 3 s, `gofmt+vet` 0 s, `golangci-lint` 1 s with 0 issues, `go test -race ./...` 4 s / 32 s cold, 4 `rapid` suites 19 s, all TLC models + live traces, Playwright 48 passed in 51 s after giving `tests/browser/support/engine.ts` Mock Connection a 32,768-token context window and fixing a pre-existing `options.spec.ts` story-log wait race) [K].
- **Group (i) tickets read:**
  - `invariant-audit 04` (size limits of agent calls): Overflow guard (`llm-10`) satisfied in Go — `prompt.TokenBudget` returns `*OverflowError` (`failure.PromptTooLong`) before any model call and never clamps `max_tokens` to 1. (Input length cap / tokenizer / Quantifier cut remain unspec'd future work outside S8.) [K]
  - `invariant-audit 19` (writer call limit): Lone-long-message `WriterCalls` invariant (`max(past, 1)`) documented in `internal/domain/story/history_cut.go` and pinned by unit + `rapid` tests [K].
  - `retro-issue-bucket 212` (prompt and output sanitizing): Outgoing prompt sanitization (`internal/application/prompt/sanitize.go`) is strictly separated from incoming LLM output parsing (`internal/application/calls/parse.go` `JSONObjectIn`) [K].
- **Fit notes (`docs/fit-notes.md`):** Updated scenario counts to `418 / 843` and removed stale `NoopMemory` / later-slice story-memory notes [K].
