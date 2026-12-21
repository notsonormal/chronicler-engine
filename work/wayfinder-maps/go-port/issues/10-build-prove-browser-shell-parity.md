# Build: browser shell parity (S7)

Type: build
Status: resolved
Blocked by: 05, 08, 09

## Question

Does the Go version do what slice S7 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S7. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **In short:** The 126 browser scenarios of the shell, against everything built so far.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.

## Done when

The done-when of block S7 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.

## Answer

Merged into Go `main` at `bb092b4` on 2026-12-21.

- **Shared-file sync:** `sync_shared.py --check` confirmed 0 shared files changed since `0ca44729`.
- **Implementation & parity highlights:**
  - Ported all 129 new browser shell scenarios in `tests/browser/`: `browser_screen.md` (44/44 in `screen.spec.ts` + `screen_more.spec.ts`), `browser_dashboard.md` (67 new; 72/72 total across `dashboard.spec.ts`, `dashboard_part1.spec.ts`, `dashboard_part2.spec.ts`), and `browser_story_log.md` (23/23 in `story_log.spec.ts`).
  - Pre-merge review eliminated all `slowTheTimer` + background-Job polling races via shared `support/screen.ts` polling helpers (`pollUntilCount`, `pollUntilReady`, `waitUntilEngineIdle`, etc.) and tightened `support/engine.ts` startup timeout cleanup.
  - Added 16-part DOM parity test (`internal/scenarios/invariants_dom_parity_test.go`) against real Rust server snapshots (`internal/adapters/http/render/testdata/dom_parity/`): 6 parts exact byte-for-byte, 7 parts exact after narrow dynamic/whitespace/later-slice normalization, 3 later-slice empty `<template>` parts. Caught and fixed two real Go mismatches: `views.Reader.LLMMessages` reversing the 50 newest calls to chronological order (oldest first, `llm_messages.md` Scenario 2) and `render.StoryLog` keeping trailing `\n` from `markdown.ToHTML`.
  - Added long-story Markdown parity test (`internal/adapters/http/markdown/parity_test.go`) against real Rust `pulldown-cmark` HTML across 5 rich entries: fixed `renderHTMLBlock` (removed extra `<p>` wrapper) and `renderCodeSpan`/`renderCodeBlock`/`renderFencedCodeBlock` (escape `&`, `<`, `>` only, keep literal `"` inside code, soft line breaks -> space), achieving 5/5 byte-for-byte parity.
  - Fixed a real Model 1 (`models/d1/JobBusy.tla` / `Trace.tla`) drift surfaced by `TestEngine/Rapid/TLC` during the S7 gate: `jobs.Engine.Edit` clears `dock.Offered` when editing the last Narration/Event (`fable-audit 02` item 3), so added `EditClearDock` to Model 1 (`options.cfg`: 433,024 distinct states, 0 errors), `Trace.tla`, `jobspec/observer.go`, `jobs/requests.go`, `jobsuite/recorder.go`, and a deterministic TLC trace test (`TestEditLastNarrationClearsDockBeforeAutoplayTraceValid`).
- **Scenarios covered and skipped (370 server + 177 browser = 547 / 843 tagged; +129 new browser scenarios):**
  - `docs/specs/browser_screen.md`: **44 / 44** covered (0 skipped).
  - `docs/specs/browser_dashboard.md`: **72 / 72** covered (67 newly ported, 0 skipped).
  - `docs/specs/browser_story_log.md`: **23 / 23** covered (0 skipped).
  - Remaining skips in `internal/guardrails/skips.go`: all explicitly tagged `"later slice: X"`.
- **Go lines vs guess:** Real production + guardrails Go lines `+76` (`markdown.go`, `render.go`, `llm_messages.go`, `jobs/requests.go`, `jobspec/observer.go`; `26,769` total non-test Go incl. guardrails; `internal/testkit/*` `14,248`, `+1`; browser TypeScript tests `+5,931/-94` across 7 files).
- **Full gate (`./scripts/gate.sh`):** **292 s** (177/177 Playwright browser tests in 191 s, `go test -race`, 4 `rapid` property suites, Model 1 + Model 2 + Model 3 + Toy TLC trace validation, `golangci-lint` 0 issues, `public_check` no finding).
- **Group (i) tickets:** None assigned to S7.
- **New `docs/fit-notes.md` rows:** Added §4 fixes (`llm_messages.go`, `markdown.go`, `render.go`) and §6 recording 16-part DOM parity and long-story Markdown parity.
